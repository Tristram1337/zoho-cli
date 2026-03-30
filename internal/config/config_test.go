package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.APIBase != "https://projectsapi.zoho.eu" {
		t.Errorf("expected EU API base, got %s", cfg.APIBase)
	}
	if cfg.AuthBase != "https://accounts.zoho.eu" {
		t.Errorf("expected EU auth base, got %s", cfg.AuthBase)
	}
	if len(cfg.Entities) != 3 {
		t.Errorf("expected 3 entities, got %d", len(cfg.Entities))
	}

	// Check entity names
	names := map[string]bool{}
	for _, e := range cfg.Entities {
		names[e.Name] = true
	}
	for _, expected := range []string{"task", "issue", "milestone"} {
		if !names[expected] {
			t.Errorf("missing entity: %s", expected)
		}
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg := DefaultConfig()
	cfg.PortalID = "12345"
	cfg.PortalName = "Test Portal"
	cfg.ClientID = "test-client"
	cfg.ClientSecret = "test-secret"
	cfg.RefreshToken = "test-refresh"
	cfg.AccessToken = "test-access"
	cfg.TokenExpiry = time.Now().Add(1 * time.Hour).Truncate(time.Second)

	// Write manually to path
	data, err := yamlMarshal(cfg)
	if err != nil {
		t.Fatalf("yaml marshal: %v", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	// Read back
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg2, err := yamlUnmarshal(raw)
	if err != nil {
		t.Fatalf("yaml unmarshal: %v", err)
	}

	if cfg2.PortalID != "12345" {
		t.Errorf("expected PortalID=12345, got %s", cfg2.PortalID)
	}
	if cfg2.PortalName != "Test Portal" {
		t.Errorf("expected PortalName='Test Portal', got %s", cfg2.PortalName)
	}
	if len(cfg2.Entities) != 3 {
		t.Errorf("expected 3 entities, got %d", len(cfg2.Entities))
	}
}

func TestTokenValid(t *testing.T) {
	cfg := &Config{}
	// No token
	if cfg.TokenValid() {
		t.Error("empty token should be invalid")
	}

	// Token set but no expiry
	cfg.AccessToken = "abc"
	if cfg.TokenValid() {
		t.Error("token without expiry should be invalid")
	}

	// Token expired
	cfg.TokenExpiry = time.Now().Add(-5 * time.Minute)
	if cfg.TokenValid() {
		t.Error("expired token should be invalid")
	}

	// Token about to expire (within 60s margin)
	cfg.TokenExpiry = time.Now().Add(30 * time.Second)
	if cfg.TokenValid() {
		t.Error("token expiring in 30s should be invalid (60s margin)")
	}

	// Token valid
	cfg.TokenExpiry = time.Now().Add(30 * time.Minute)
	if !cfg.TokenValid() {
		t.Error("token valid for 30m should be valid")
	}
}

func TestTaskEntityFields(t *testing.T) {
	cfg := DefaultConfig()
	var taskEntity *EntityConfig
	for i, e := range cfg.Entities {
		if e.Name == "task" {
			taskEntity = &cfg.Entities[i]
			break
		}
	}
	if taskEntity == nil {
		t.Fatal("task entity not found")
	}

	// Check essential fields exist
	fieldNames := map[string]bool{}
	for _, f := range taskEntity.Fields {
		fieldNames[f.Name] = true
	}

	for _, required := range []string{"project_id", "name"} {
		if !fieldNames[required] {
			t.Errorf("task entity missing field: %s", required)
		}
	}

	// project_id should be required
	for _, f := range taskEntity.Fields {
		if f.Name == "project_id" && !f.Required {
			t.Error("project_id should be required")
		}
		if f.Name == "name" && !f.Required {
			t.Error("name should be required")
		}
	}
}

func TestFilePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg := DefaultConfig()
	data, _ := yamlMarshal(cfg)
	os.WriteFile(path, data, 0600)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected 0600 permissions, got %o", info.Mode().Perm())
	}
}

// helpers for testing without depending on ConfigPath (which hits $HOME)

func yamlMarshal(cfg *Config) ([]byte, error) {
	return yaml.Marshal(cfg)
}

func yamlUnmarshal(data []byte) (*Config, error) {
	cfg := &Config{}
	err := yaml.Unmarshal(data, cfg)
	return cfg, err
}
