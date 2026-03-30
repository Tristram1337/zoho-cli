package cmd

import (
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	bold  = color.New(color.Bold)
	green = color.New(color.FgGreen)
	red   = color.New(color.FgRed)
	cyan  = color.New(color.FgCyan)
)

// NewRootCmd creates the top-level cobra command.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "zoho-cli",
		Short: "Interactive CLI for Zoho Projects",
		Long:  "Stage items locally, review them, and push to Zoho Projects.",
	}

	root.AddCommand(newInitCmd())
	root.AddCommand(newAddCmd())
	root.AddCommand(newListCmd())
	root.AddCommand(newReviewCmd())
	root.AddCommand(newPushCmd())
	root.AddCommand(newEditCmd())
	root.AddCommand(newDeleteCmd())
	root.AddCommand(newStatusCmd())
	root.AddCommand(newInteractiveCmd())
	root.AddCommand(newConfigShowCmd())
	root.AddCommand(newLockCmd())
	root.AddCommand(newUnlockCmd())
	root.AddCommand(newWhoamiCmd())
	root.AddCommand(newSetUserCmd())

	return root
}
