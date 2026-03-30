package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"zoho-cli/internal/store"
	"zoho-cli/internal/ui"
)

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete [id]",
		Short: "Delete a staged item",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireUnlocked(); err != nil {
				return err
			}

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
					fmt.Println("No items to delete.")
					return nil
				}
				itemID, err = ui.SelectItem(pending, "Which item to delete?")
				if err != nil {
					return err
				}
			}

			item := s.GetByID(itemID)
			if item == nil {
				return fmt.Errorf("item #%d not found", itemID)
			}

			if !ui.ConfirmAction(fmt.Sprintf("Delete #%d (%s)?", itemID, getItemName(*item))) {
				fmt.Println("Cancelled.")
				return nil
			}

			s.Delete(itemID)
			if err := s.Save(); err != nil {
				return err
			}

			red.Printf("#%d deleted\n", itemID)
			return nil
		},
	}
}
