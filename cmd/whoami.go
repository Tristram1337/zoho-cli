package cmd

import (
	"fmt"

	"zoho-cli/internal/config"
	"zoho-cli/internal/zoho"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

func newWhoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show configured default user",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if cfg.DefaultUserID == "" {
				fmt.Println("No default user set. Run: zoho-cli set-user")
				return nil
			}
			green.Printf("%s (ID: %s)\n", cfg.DefaultUserName, cfg.DefaultUserID)
			return nil
		},
	}
}

func newSetUserCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set-user",
		Short: "Set default user (auto-assigned to new tasks)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			if cfg.PortalID == "" {
				return fmt.Errorf("run 'zoho-cli init' first")
			}

			// Need a project to fetch users - pick the first one
			client := zoho.NewClient(cfg)
			projects, err := client.GetProjects()
			if err != nil {
				return fmt.Errorf("failed to load projects: %w", err)
			}
			if len(projects) == 0 {
				return fmt.Errorf("no projects found in portal")
			}

			// Use first project to get user list
			projID := fmt.Sprintf("%v", projects[0]["id"])
			users, err := client.GetUsers(projID)
			if err != nil {
				return fmt.Errorf("failed to load users: %w", err)
			}

			options := make([]string, len(users))
			for i, u := range users {
				options[i] = fmt.Sprintf("%v", u["name"])
			}

			var selected int
			prompt := &survey.Select{
				Message: "Select yourself:",
				Options: options,
			}
			if err := survey.AskOne(prompt, &selected); err != nil {
				return err
			}

			cfg.DefaultUserID = fmt.Sprintf("%v", users[selected]["id"])
			cfg.DefaultUserName = fmt.Sprintf("%v", users[selected]["name"])

			if err := cfg.Save(); err != nil {
				return err
			}

			green.Printf("Default user set: %s (ID: %s)\n", cfg.DefaultUserName, cfg.DefaultUserID)
			return nil
		},
	}
}
