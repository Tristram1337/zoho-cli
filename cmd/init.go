package cmd

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"

	"zoho-cli/internal/config"
	"zoho-cli/internal/logging"
	"zoho-cli/internal/zoho"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Setup wizard: configure portal and tokens",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.DefaultConfig()

			bold.Println("\nZoho CLI Setup")

			// API Base
			var apiBase string
			survey.AskOne(&survey.Select{
				Message: "Datacenter:",
				Options: []string{
					"EU (zoho.eu)",
					"US (zoho.com)",
					"IN (zoho.in)",
					"AU (zoho.com.au)",
				},
				Default: "EU (zoho.eu)",
			}, &apiBase)

			switch apiBase {
			case "US (zoho.com)":
				cfg.APIBase = "https://projectsapi.zoho.com"
				cfg.AuthBase = "https://accounts.zoho.com"
			case "IN (zoho.in)":
				cfg.APIBase = "https://projectsapi.zoho.in"
				cfg.AuthBase = "https://accounts.zoho.in"
			case "AU (zoho.com.au)":
				cfg.APIBase = "https://projectsapi.zoho.com.au"
				cfg.AuthBase = "https://accounts.zoho.com.au"
			default:
				cfg.APIBase = "https://projectsapi.zoho.eu"
				cfg.AuthBase = "https://accounts.zoho.eu"
			}

			// Credentials
			survey.AskOne(&survey.Input{Message: "Client ID:"}, &cfg.ClientID, survey.WithValidator(survey.Required))
			survey.AskOne(&survey.Password{Message: "Client Secret:"}, &cfg.ClientSecret, survey.WithValidator(survey.Required))
			survey.AskOne(&survey.Password{Message: "Refresh Token:"}, &cfg.RefreshToken, survey.WithValidator(survey.Required))

			// Test connection
			fmt.Println("\nObtaining access token...")
			client := zoho.NewClient(cfg)
			if err := client.RefreshAccessToken(); err != nil {
				red.Printf("Error: %v\n", err)
				return err
			}
			green.Println("Access token OK")
			logging.Info("Init: access token obtained")

			// Get portals
			fmt.Println("Loading portals...")
			portals, err := client.GetPortals()
			if err != nil {
				red.Printf("Error: %v\n", err)
				return err
			}

			if len(portals) == 0 {
				red.Println("No portals found")
				return fmt.Errorf("no portals")
			}

			if len(portals) == 1 {
				cfg.PortalID = fmt.Sprintf("%v", portals[0]["id"])
				cfg.PortalName = fmt.Sprintf("%v", portals[0]["portal_name"])
				green.Printf("Portal: %s (ID: %s)\n", cfg.PortalName, cfg.PortalID)
			} else {
				options := []string{}
				portalMap := map[string]map[string]interface{}{}
				for _, p := range portals {
					name := fmt.Sprintf("%v", p["portal_name"])
					options = append(options, name)
					portalMap[name] = p
				}
				var selected string
				survey.AskOne(&survey.Select{
					Message: "Select portal:",
					Options: options,
				}, &selected)
				p := portalMap[selected]
				cfg.PortalID = fmt.Sprintf("%v", p["id"])
				cfg.PortalName = selected
			}

			if err := cfg.Save(); err != nil {
				red.Printf("Save error: %v\n", err)
				return err
			}

			path, _ := config.ConfigPath()
			green.Printf("\nConfig saved: %s\n", path)
			fmt.Println("Run 'zoho-cli i' for interactive mode or 'zoho-cli add' to stage an item.")
			logging.Infof("Init complete: portal=%s", cfg.PortalName)

			return nil
		},
	}
}
