package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"

	"zoho-cli/internal/config"
	"zoho-cli/internal/store"
	"zoho-cli/internal/zoho"
)

var (
	bold    = color.New(color.Bold)
	green   = color.New(color.FgGreen)
	yellow  = color.New(color.FgYellow)
	red     = color.New(color.FgRed)
	cyan    = color.New(color.FgCyan)
	gray    = color.New(color.FgHiBlack)
)

// CollectFields interactively asks for all fields of an entity
func CollectFields(client *zoho.Client, entity *config.EntityConfig, existingFields map[string]string) (fields map[string]string, labels map[string]string, err error) {
	fields = map[string]string{}
	labels = map[string]string{}

	// Copy existing fields as defaults
	if existingFields != nil {
		for k, v := range existingFields {
			fields[k] = v
		}
	}

	for _, field := range entity.Fields {
		existingVal := fields[field.Name]

		switch field.Type {
		case "select":
			if field.APISource != "" {
				val, label, err := promptAPISelect(client, &field, fields)
				if err != nil {
					if !field.Required {
						continue
					}
					return nil, nil, err
				}
				fields[field.Name] = val
				labels[field.Name] = label
			} else {
				val, err := promptStaticSelect(&field, existingVal)
				if err != nil {
					return nil, nil, err
				}
				fields[field.Name] = val
				labels[field.Name] = val
			}

		case "multiline":
			val, err := promptMultiline(&field, existingVal)
			if err != nil {
				return nil, nil, err
			}
			fields[field.Name] = val

		case "text", "date", "number":
			val, err := promptText(&field, existingVal)
			if err != nil {
				return nil, nil, err
			}
			fields[field.Name] = val

		default:
			val, err := promptText(&field, existingVal)
			if err != nil {
				return nil, nil, err
			}
			fields[field.Name] = val
		}
	}

	return fields, labels, nil
}

func promptText(field *config.FieldDef, existing string) (string, error) {
	defaultVal := existing
	if defaultVal == "" {
		defaultVal = field.Default
	}

	label := field.Label
	if !field.Required {
		label += gray.Sprint(" (optional)")
	}

	prompt := &survey.Input{
		Message: label + ":",
		Default: defaultVal,
	}

	var result string
	opts := []survey.AskOpt{}
	if field.Required {
		opts = append(opts, survey.WithValidator(survey.Required))
	}

	err := survey.AskOne(prompt, &result, opts...)
	return strings.TrimSpace(result), err
}

func promptMultiline(field *config.FieldDef, existing string) (string, error) {
	label := field.Label
	if !field.Required {
		label += gray.Sprint(" (optional, empty line = done)")
	}

	prompt := &survey.Multiline{
		Message: label + ":",
		Default: existing,
	}

	var result string
	err := survey.AskOne(prompt, &result)
	return strings.TrimSpace(result), err
}

func promptStaticSelect(field *config.FieldDef, existing string) (string, error) {
	label := field.Label

	options := make([]string, len(field.Options))
	copy(options, field.Options)

	if !field.Required {
		options = append([]string{"(skip)"}, options...)
	}

	defaultVal := existing
	if defaultVal == "" {
		defaultVal = field.Default
	}

	prompt := &survey.Select{
		Message: label + ":",
		Options: options,
		Default: defaultVal,
	}

	var result string
	if err := survey.AskOne(prompt, &result); err != nil {
		return "", err
	}

	if result == "(skip)" {
		return "", nil
	}
	return result, nil
}

func promptAPISelect(client *zoho.Client, field *config.FieldDef, currentFields map[string]string) (value string, label string, err error) {
	// Get depends-on value if needed
	dependsOnValue := ""
	if field.DependsOn != "" {
		dependsOnValue = currentFields[field.DependsOn]
		if dependsOnValue == "" {
			return "", "", fmt.Errorf("field %s requires %s first", field.Name, field.DependsOn)
		}
	}

	cyan.Printf("  Loading %s...\n", field.APISource)
	items, err := client.FetchAPIOptions(field.APISource, dependsOnValue)
	if err != nil {
		return "", "", fmt.Errorf("error loading %s: %w", field.APISource, err)
	}

	if len(items) == 0 {
		if !field.Required {
			yellow.Println("  No items found, skipping.")
			return "", "", nil
		}
		return "", "", fmt.Errorf("no %s found", field.APISource)
	}

	// Build options
	type option struct {
		display string
		value   string
	}

	var opts []option
	for _, item := range items {
		display := fmt.Sprintf("%v", item[field.APIDisplay])
		value := fmt.Sprintf("%v", item[field.APIField])
		opts = append(opts, option{display: display, value: value})
	}

	displayOptions := []string{}
	for _, o := range opts {
		displayOptions = append(displayOptions, o.display)
	}

	if !field.Required {
		displayOptions = append([]string{"(skip)"}, displayOptions...)
	}

	prompt := &survey.Select{
		Message: field.Label + ":",
		Options: displayOptions,
	}

	var selected string
	if err := survey.AskOne(prompt, &selected); err != nil {
		return "", "", err
	}

	if selected == "(skip)" {
		return "", "", nil
	}

	for _, o := range opts {
		if o.display == selected {
			return o.value, o.display, nil
		}
	}

	return "", "", fmt.Errorf("invalid selection")
}

// PrintItemTable prints items in a nice table
func PrintItemTable(items []store.Item) {
	if len(items) == 0 {
		yellow.Println("No items.")
		return
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"ID", "Type", "Name", "Status", "Created"})
	table.SetBorder(false)
	table.SetColumnSeparator("│")
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
	)

	for _, item := range items {
		name := getItemName(item)
		status := formatStatus(item.Status)
		created := item.CreatedAt.Format("02.01. 15:04")

		table.Append([]string{
			fmt.Sprintf("#%d", item.ID),
			item.Entity,
			truncate(name, 40),
			status,
			created,
		})
	}

	table.Render()
}

// PrintItemDetail prints detailed info about a single item
func PrintItemDetail(item *store.Item, entityCfg *config.EntityConfig) {
	bold.Printf("\n═══ #%d %s ═══\n", item.ID, strings.ToUpper(item.Entity))
	fmt.Printf("Status: %s\n", formatStatus(item.Status))
	fmt.Printf("Created: %s\n", item.CreatedAt.Format("02.01.2006 15:04"))

	if item.ZohoKey != "" {
		green.Printf("Zoho: %s (ID: %s)\n", item.ZohoKey, item.ZohoID)
	}
	if item.Error != "" {
		red.Printf("Error: %s\n", item.Error)
	}

	fmt.Println()

	if entityCfg != nil {
		for _, field := range entityCfg.Fields {
			val := item.Fields[field.Name]
			label := item.Labels[field.Name]
			if val == "" {
				continue
			}
			display := val
			if label != "" {
				display = fmt.Sprintf("%s (%s)", label, val)
			}
			fmt.Printf("  %-20s %s\n", cyan.Sprint(field.Label+":"), display)
		}
	} else {
		for k, v := range item.Fields {
			if v == "" {
				continue
			}
			fmt.Printf("  %-20s %s\n", cyan.Sprint(k+":"), v)
		}
	}
	fmt.Println()
}

// PrintSummary shows a summary of the store
func PrintSummary(s *store.Store) {
	counts := s.Summary()
	total := len(s.Items)

	if total == 0 {
		gray.Println("Staging is empty.")
		return
	}

	fmt.Printf("Total: %d items  ", total)
	if n := counts[store.StatusDraft]; n > 0 {
		yellow.Printf("%d draft  ", n)
	}
	if n := counts[store.StatusReady]; n > 0 {
		cyan.Printf("%d ready  ", n)
	}
	if n := counts[store.StatusPushed]; n > 0 {
		green.Printf("%d pushed  ", n)
	}
	if n := counts[store.StatusError]; n > 0 {
		red.Printf("%d error  ", n)
	}
	fmt.Println()
}

// ConfirmAction asks for yes/no confirmation
func ConfirmAction(message string) bool {
	var confirmed bool
	prompt := &survey.Confirm{
		Message: message,
		Default: false,
	}
	survey.AskOne(prompt, &confirmed)
	return confirmed
}

// SelectItem lets user pick an item by ID
func SelectItem(items []store.Item, message string) (int, error) {
	if len(items) == 0 {
		return 0, fmt.Errorf("no items to select")
	}

	options := []string{}
	idMap := map[string]int{}
	for _, item := range items {
		name := getItemName(item)
		opt := fmt.Sprintf("#%d [%s] %s (%s)", item.ID, item.Entity, truncate(name, 35), item.Status)
		options = append(options, opt)
		idMap[opt] = item.ID
	}

	var selected string
	prompt := &survey.Select{
		Message:  message,
		Options:  options,
		PageSize: 15,
	}

	if err := survey.AskOne(prompt, &selected); err != nil {
		return 0, err
	}

	return idMap[selected], nil
}

// SelectEntity lets user pick which entity type to create
func SelectEntity(entities []config.EntityConfig) (*config.EntityConfig, error) {
	options := []string{}
	for _, e := range entities {
		options = append(options, e.Label)
	}

	var selected string
	prompt := &survey.Select{
		Message: "What do you want to create?",
		Options: options,
	}

	if err := survey.AskOne(prompt, &selected); err != nil {
		return nil, err
	}

	for i, e := range entities {
		if e.Label == selected {
			return &entities[i], nil
		}
	}

	return nil, fmt.Errorf("invalid selection")
}

// ReviewItem shows an item and asks what to do with it
func ReviewItem(item *store.Item, entityCfg *config.EntityConfig) (action string, err error) {
	PrintItemDetail(item, entityCfg)

	options := []string{
		"[R] Ready (approve for push)",
		"[E] Edit",
		"[S] Skip",
		"[D] Delete",
		"[Q] Stop (end review)",
	}

	if item.Status == store.StatusReady {
		options[0] = "[R] Draft (move back to draft)"
	}

	var selected string
	prompt := &survey.Select{
		Message: fmt.Sprintf("Action for #%d?", item.ID),
		Options: options,
	}

	if err := survey.AskOne(prompt, &selected); err != nil {
		return "stop", err
	}

	switch {
	case strings.HasPrefix(selected, "[R]"):
		if item.Status == store.StatusReady {
			return "draft", nil
		}
		return "ready", nil
	case strings.HasPrefix(selected, "[E]"):
		return "edit", nil
	case strings.HasPrefix(selected, "[S]"):
		return "skip", nil
	case strings.HasPrefix(selected, "[D]"):
		return "delete", nil
	default:
		return "stop", nil
	}
}

// SelectAction asks what the user wants to do (main menu)
func SelectAction() string {
	options := []string{
		"[A] Add new item",
		"[L] List items",
		"[R] Review (approve items)",
		"[P] Push (send approved to Zoho)",
		"[E] Edit item",
		"[D] Delete item",
		"[S] Status",
		"[Q] Quit",
	}

	var selected string
	prompt := &survey.Select{
		Message: "What do you want to do?",
		Options: options,
		PageSize: 10,
	}

	survey.AskOne(prompt, &selected)

	switch {
	case strings.HasPrefix(selected, "[A]"):
		return "add"
	case strings.HasPrefix(selected, "[L]"):
		return "list"
	case strings.HasPrefix(selected, "[R]"):
		return "review"
	case strings.HasPrefix(selected, "[P]"):
		return "push"
	case strings.HasPrefix(selected, "[E]"):
		return "edit"
	case strings.HasPrefix(selected, "[D]"):
		return "delete"
	case strings.HasPrefix(selected, "[S]"):
		return "status"
	default:
		return "quit"
	}
}

// helper functions

func getItemName(item store.Item) string {
	for _, key := range []string{"name", "title"} {
		if v, ok := item.Fields[key]; ok && v != "" {
			return v
		}
	}
	return "(untitled)"
}

func formatStatus(status store.ItemStatus) string {
	switch status {
	case store.StatusDraft:
		return yellow.Sprint("draft")
	case store.StatusReady:
		return cyan.Sprint("ready")
	case store.StatusPushed:
		return green.Sprint("pushed")
	case store.StatusError:
		return red.Sprint("error")
	default:
		return string(status)
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}

// ParseID extracts item ID from user input like "#3" or "3"
func ParseID(input string) (int, error) {
	input = strings.TrimPrefix(strings.TrimSpace(input), "#")
	return strconv.Atoi(input)
}
