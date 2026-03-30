package cmd

import (
	"fmt"

	"zoho-cli/internal/config"

	"github.com/spf13/cobra"
)

func newLockCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "lock",
		Short: "Lock CLI (requires 'unlock' for push/add/edit/delete)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			cfg.Lock()
			if err := cfg.Save(); err != nil {
				return err
			}
			fmt.Println("CLI locked.")
			return nil
		},
	}
}

func newUnlockCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unlock [minutes]",
		Short: "Unlock CLI permanently, or for N minutes if specified",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			if len(args) == 1 {
				var mins int
				if _, err := fmt.Sscanf(args[0], "%d", &mins); err != nil || mins < 0 {
					return fmt.Errorf("invalid number of minutes: %s", args[0])
				}
				if mins == 0 {
					cfg.Unlock()
					if err := cfg.Save(); err != nil {
						return err
					}
					fmt.Println("CLI unlocked permanently.")
					return nil
				}
				cfg.UnlockFor(mins)
				if err := cfg.Save(); err != nil {
					return err
				}
				fmt.Printf("CLI unlocked until %s (%d min)\n",
					cfg.UnlockedUntil.Format("15:04"), mins)
				return nil
			}

			cfg.Unlock()
			if err := cfg.Save(); err != nil {
				return err
			}
			fmt.Println("CLI unlocked.")
			return nil
		},
	}
	return cmd
}

// requireUnlocked checks if the CLI is locked and returns an error if so.
func requireUnlocked() error {
	cfg, err := config.Load()
	if err != nil {
		return nil
	}
	if cfg.IsLocked() {
		return fmt.Errorf("CLI is locked. Run 'zoho-cli unlock' to unlock")
	}
	return nil
}
