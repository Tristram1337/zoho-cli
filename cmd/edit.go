package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"zoho-cli/internal/config"
	"zoho-cli/internal/store"
	"zoho-cli/internal/ui"
	"zoho-cli/internal/zoho"
)

func newEditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "edit [id]",
		Short: "Edit a staged item",
		RunE: func(cmd *cobra.Command, args []string) error {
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

			var itemID int
			if len(args) > 0 {
				itemID, err = ui.ParseID(args[0])
				if err != nil {
					return fmt.Errorf("invalid ID: %s", args[0])
				}
			} else {
				pending := s.Pending()
				if len(pending) == 0 {
					fmt.Println("No items to edit.")
					return nil
				}
				itemID, err = ui.SelectItem(pending, "Which item to edit?")
				if err != nil {
					return err
				}
			}

			item := s.GetByID(itemID)
			if item == nil {
				return fmt.Errorf("item #%d not found", itemID)
			}

			entityCfg := findEntity(cfg, item.Entity)
			if entityCfg == nil {
				return fmt.Errorf("unknown type: %s", item.Entity)
			}

			bold.Printf("\nEditing #%d (%s)\n\n", item.ID, entityCfg.Label)

			fields, labels, err := ui.CollectFields(client, entityCfg, item.Fields)
			if err != nil {
				return err
			}

			item.Fields = fields
			item.Labels = labels
			if err := s.Save(); err != nil {
				return err
			}

			green.Printf("#%d updated\n", item.ID)
			return nil
		},
	}
}
