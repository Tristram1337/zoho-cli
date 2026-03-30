package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"zoho-cli/internal/config"
	"zoho-cli/internal/logging"
	"zoho-cli/internal/store"
	"zoho-cli/internal/ui"
	"zoho-cli/internal/zoho"
)

func newPushCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "push",
		Short: "Push approved (ready) items to Zoho Projects",
		RunE:  runPush,
	}
	cmd.Flags().Bool("dry-run", false, "Preview what would be pushed without actually pushing")
	return cmd
}

func runPush(cmd *cobra.Command, args []string) error {
	if err := requireUnlocked(); err != nil {
		return err
	}

	dryRun, _ := cmd.Flags().GetBool("dry-run")

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	client := zoho.NewClient(cfg)
	s, err := store.Load()
	if err != nil {
		return err
	}

	ready := s.FilterByStatus(store.StatusReady)
	if len(ready) == 0 {
		fmt.Println("No items ready to push. Run 'zoho-cli review' to approve items.")
		return nil
	}

	if dryRun {
		bold.Printf("\nDry-run: %d items would be pushed:\n\n", len(ready))
		ui.PrintItemTable(ready)

		for _, item := range ready {
			entityCfg := findEntity(cfg, item.Entity)
			ui.PrintItemDetail(&item, entityCfg)
		}

		cyan.Println("No items were pushed (dry-run).")
		return nil
	}

	bold.Printf("\nPush: %d items to send\n\n", len(ready))
	ui.PrintItemTable(ready)

	if !ui.ConfirmAction(fmt.Sprintf("\nPush %d items to Zoho?", len(ready))) {
		fmt.Println("Cancelled.")
		return nil
	}
	fmt.Println()

	success := 0
	errors := 0
	for _, item := range ready {
		fmt.Printf("  Pushing #%d (%s)... ", item.ID, getItemName(item))

		zohoID, zohoKey, err := client.Push(item.Entity, item.Fields)
		if err != nil {
			red.Printf("FAIL %v\n", err)
			s.MarkError(item.ID, err.Error())
			logging.Errorf("Push #%d failed: %v", item.ID, err)
			errors++
			continue
		}

		s.MarkPushed(item.ID, zohoID, zohoKey)
		if zohoKey != "" {
			green.Printf("OK %s\n", zohoKey)
		} else {
			green.Printf("OK ID: %s\n", zohoID)
		}
		logging.Infof("Push #%d OK: id=%s key=%s", item.ID, zohoID, zohoKey)
		success++
	}

	if err := s.Save(); err != nil {
		return err
	}

	fmt.Printf("\nResult: %s pushed, %s errors\n",
		green.Sprintf("%d", success),
		red.Sprintf("%d", errors),
	)

	return nil
}
