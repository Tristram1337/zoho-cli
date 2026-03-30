package cmd

import (
	"github.com/spf13/cobra"

	"zoho-cli/internal/config"
	"zoho-cli/internal/logging"
	"zoho-cli/internal/store"
	"zoho-cli/internal/ui"
	"zoho-cli/internal/validate"
	"zoho-cli/internal/zoho"
)

func newAddCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add",
		Short: "Stage a new item (task / bug / milestone)",
		RunE:  runAdd,
	}
}

func runAdd(cmd *cobra.Command, args []string) error {
	if err := requireUnlocked(); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client := zoho.NewClient(cfg)
	s, err := store.Load()
	if err != nil {
		return err
	}

	entity, err := ui.SelectEntity(cfg.Entities)
	if err != nil {
		return err
	}

	bold.Printf("\nNew %s\n\n", entity.Label)

	fields, labels, err := ui.CollectFields(client, entity, nil)
	if err != nil {
		return err
	}

	// Auto-fill person_responsible from default user if not set
	if cfg.DefaultUserID != "" {
		if _, exists := fields["person_responsible"]; !exists || fields["person_responsible"] == "" {
			fields["person_responsible"] = cfg.DefaultUserID
			labels["person_responsible"] = cfg.DefaultUserName
			cyan.Printf("  Assigned: %s (default user)\n", cfg.DefaultUserName)
		}
	}

	// Validate fields
	if err := validate.Fields(entity, fields); err != nil {
		red.Printf("Validation error: %v\n", err)
		return err
	}

	item := s.Add(entity.Name, fields, labels)
	if err := s.Save(); err != nil {
		return err
	}

	green.Printf("\n%s #%d added to staging (draft)\n", entity.Label, item.ID)
	logging.Infof("Added %s #%d", entity.Name, item.ID)

	if ui.ConfirmAction("Add another?") {
		return runAdd(cmd, args)
	}

	return nil
}
