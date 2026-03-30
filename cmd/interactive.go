package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"zoho-cli/internal/config"
	"zoho-cli/internal/store"
	"zoho-cli/internal/ui"
)

func newInteractiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "i",
		Aliases: []string{"interactive"},
		Short:   "Interactive mode (main menu)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			s, err := store.Load()
			if err != nil {
				return err
			}

			bold.Println("\nZoho CLI - Interactive Mode")
			bold.Printf("  Portal: %s\n", cfg.PortalName)
			ui.PrintSummary(s)
			fmt.Println()

			for {
				action := ui.SelectAction()

				switch action {
				case "add":
					runAdd(cmd, nil)
					s, _ = store.Load()
				case "list":
					s, _ = store.Load()
					pending := s.Pending()
					bold.Println("\nCurrent Items")
					ui.PrintItemTable(pending)
					fmt.Println()
				case "review":
					runReview(cmd, nil)
					s, _ = store.Load()
				case "push":
					runPush(cmd, nil)
					s, _ = store.Load()
				case "edit":
					newEditCmd().RunE(cmd, nil)
					s, _ = store.Load()
				case "delete":
					newDeleteCmd().RunE(cmd, nil)
					s, _ = store.Load()
				case "status":
					ui.PrintSummary(s)
				case "quit":
					fmt.Println("Bye.")
					return nil
				}

				fmt.Println()
			}
		},
	}
}
