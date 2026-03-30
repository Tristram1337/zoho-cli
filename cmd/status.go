package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"zoho-cli/internal/config"
	"zoho-cli/internal/store"
	"zoho-cli/internal/ui"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show staging summary",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Load()
			if err != nil {
				return err
			}

			bold.Println("\nStaging Status")
			fmt.Println()
			ui.PrintSummary(s)
			return nil
		},
	}
}

func newConfigShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Show config path and entity settings",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, _ := config.ConfigPath()
			fmt.Printf("Config: %s\n", path)

			cfg, err := config.Load()
			if err != nil {
				return err
			}

			fmt.Printf("Portal: %s (ID: %s)\n", cfg.PortalName, cfg.PortalID)
			fmt.Printf("API: %s\n", cfg.APIBase)
			if !cfg.TokenExpiry.IsZero() {
				fmt.Printf("Token valid until: %s\n", cfg.TokenExpiry.Format("15:04:05"))
			}
			fmt.Printf("\nEntity types:\n")
			for _, e := range cfg.Entities {
				fmt.Printf("  %s (%d fields)\n", e.Label, len(e.Fields))
			}
			return nil
		},
	}
}
