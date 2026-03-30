package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"zoho-cli/internal/store"
	"zoho-cli/internal/ui"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list [status]",
		Short: "Show staged items",
		Long:  "Show staged items. Filter: draft, ready, pushed, error, all (default: pending)",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Load()
			if err != nil {
				return err
			}

			filter := "pending"
			if len(args) > 0 {
				filter = args[0]
			}

			var items []store.Item
			switch filter {
			case "all":
				items = s.Items
			case "draft":
				items = s.FilterByStatus(store.StatusDraft)
			case "ready":
				items = s.FilterByStatus(store.StatusReady)
			case "pushed":
				items = s.FilterByStatus(store.StatusPushed)
			case "error":
				items = s.FilterByStatus(store.StatusError)
			default:
				items = s.Pending()
			}

			bold.Printf("\nItems (%s)\n\n", filter)
			ui.PrintItemTable(items)
			fmt.Println()
			ui.PrintSummary(s)

			return nil
		},
	}
}
