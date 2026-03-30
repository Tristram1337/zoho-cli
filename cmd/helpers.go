package cmd

import (
	"zoho-cli/internal/config"
	"zoho-cli/internal/store"
)

func findEntity(cfg *config.Config, name string) *config.EntityConfig {
	for i, e := range cfg.Entities {
		if e.Name == name {
			return &cfg.Entities[i]
		}
	}
	return nil
}

func getItemName(item store.Item) string {
	for _, key := range []string{"name", "title"} {
		if v, ok := item.Fields[key]; ok && v != "" {
			return v
		}
	}
	return "(untitled)"
}
