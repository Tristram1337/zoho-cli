package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"zoho-cli/internal/config"
	"zoho-cli/internal/store"
	"zoho-cli/internal/ui"
	"zoho-cli/internal/zoho"
)

func newReviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "review",
		Short: "Review and approve staged items",
		RunE:  runReview,
	}
}

func runReview(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	client := zoho.NewClient(cfg)
	s, err := store.Load()
	if err != nil {
		return err
	}

	pending := s.Pending()
	if len(pending) == 0 {
		fmt.Println("No items to review.")
		return nil
	}

	bold.Printf("\nReview: %d items\n", len(pending))

	for _, item := range pending {
		entityCfg := findEntity(cfg, item.Entity)
		action, err := ui.ReviewItem(&item, entityCfg)
		if err != nil {
			return err
		}

		switch action {
		case "ready":
			s.MarkReady(item.ID)
			green.Printf("  #%d marked ready\n", item.ID)
		case "draft":
			s.MarkDraft(item.ID)
			fmt.Printf("  #%d moved back to draft\n", item.ID)
		case "edit":
			storeItem := s.GetByID(item.ID)
			if storeItem != nil && entityCfg != nil {
				fields, labels, err := ui.CollectFields(client, entityCfg, storeItem.Fields)
				if err == nil {
					storeItem.Fields = fields
					storeItem.Labels = labels
					green.Printf("  #%d updated\n", item.ID)
				}
			}
		case "delete":
			if ui.ConfirmAction(fmt.Sprintf("Delete #%d?", item.ID)) {
				s.Delete(item.ID)
					red.Printf("  #%d deleted\n", item.ID)
			}
		case "stop":
			goto done
		}
	}
done:

	if err := s.Save(); err != nil {
		return err
	}

	fmt.Println()
	ui.PrintSummary(s)
	return nil
}
