package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// FieldDef defines a single field that the CLI will ask about
type FieldDef struct {
	Name       string   `yaml:"name"`
	Label      string   `yaml:"label"`
	Type       string   `yaml:"type"` // text, select, date, multiline, number
	Required   bool     `yaml:"required"`
	Default    string   `yaml:"default"`
	Options    []string `yaml:"options"`
	APISource  string   `yaml:"api_source"`  // "projects", "tasklists", "users"
	APIField   string   `yaml:"api_field"`   // field from API response to use as value
	APIDisplay string   `yaml:"api_display"` // field from API response to display
	DependsOn  string   `yaml:"depends_on"`  // field this depends on
}

// EntityConfig defines a type of thing to create (task, issue, milestone)
type EntityConfig struct {
	Name    string     `yaml:"name"`
	Label   string     `yaml:"label"`
	APIPath string     `yaml:"api_path"`
	Fields  []FieldDef `yaml:"fields"`
}

// Config holds all configuration
type Config struct {
	PortalID        string         `yaml:"portal_id"`
	PortalName      string         `yaml:"portal_name"`
	ClientID        string         `yaml:"client_id"`
	ClientSecret    string         `yaml:"client_secret"`
	RefreshToken    string         `yaml:"refresh_token"`
	AccessToken     string         `yaml:"access_token"`
	TokenExpiry     time.Time      `yaml:"token_expiry,omitempty"`
	APIBase         string         `yaml:"api_base"`
	AuthBase        string         `yaml:"auth_base"`
	DefaultUserID   string         `yaml:"default_user_id,omitempty"`
	DefaultUserName string         `yaml:"default_user_name,omitempty"`
	Locked          bool           `yaml:"locked,omitempty"`
	UnlockedUntil   time.Time      `yaml:"unlocked_until,omitempty"`
	Entities        []EntityConfig `yaml:"entities"`
}

// TokenValid returns true if the access token is likely still valid (with 60s margin).
func (c *Config) TokenValid() bool {
	if c.AccessToken == "" {
		return false
	}
	if c.TokenExpiry.IsZero() {
		return false
	}
	return time.Now().Add(60 * time.Second).Before(c.TokenExpiry)
}

// IsLocked returns true if write commands should be blocked.
func (c *Config) IsLocked() bool {
	if !c.Locked {
		return false
	}
	// If there's a timed unlock that hasn't expired, allow
	if !c.UnlockedUntil.IsZero() && time.Now().Before(c.UnlockedUntil) {
		return false
	}
	return true
}

// Unlock permanently unlocks the CLI.
func (c *Config) Unlock() {
	c.Locked = false
	c.UnlockedUntil = time.Time{}
}

// UnlockFor unlocks the CLI for the given number of minutes.
func (c *Config) UnlockFor(minutes int) {
	c.UnlockedUntil = time.Now().Add(time.Duration(minutes) * time.Minute)
}

// Lock immediately locks the CLI.
func (c *Config) Lock() {
	c.Locked = true
	c.UnlockedUntil = time.Time{}
}

func DefaultConfig() *Config {
	return &Config{
		APIBase:  "https://projectsapi.zoho.eu",
		AuthBase: "https://accounts.zoho.eu",
		Entities: []EntityConfig{
			{
				Name:    "task",
				Label:   "Task",
				APIPath: "/api/v3/portal/{{portal_id}}/projects/{{project_id}}/tasks",
				Fields: []FieldDef{
					{Name: "project_id", Label: "Project", Type: "select", Required: true, APISource: "projects", APIField: "id", APIDisplay: "name"},
					{Name: "tasklist_id", Label: "Tasklist", Type: "select", Required: false, APISource: "tasklists", APIField: "id", APIDisplay: "name", DependsOn: "project_id"},
					{Name: "name", Label: "Task Name", Type: "text", Required: true},
					{Name: "description", Label: "Description", Type: "multiline", Required: false},
					{Name: "priority", Label: "Priority", Type: "select", Required: false, Default: "None", Options: []string{"None", "Low", "Medium", "High"}},
					{Name: "start_date", Label: "Start Date (YYYY-MM-DD)", Type: "date", Required: false},
					{Name: "end_date", Label: "Deadline (YYYY-MM-DD)", Type: "date", Required: false},
					{Name: "person_responsible", Label: "Assignee", Type: "select", Required: false, APISource: "users", APIField: "id", APIDisplay: "name"},
				},
			},
			{
				Name:    "issue",
				Label:   "Issue / Bug",
				APIPath: "/api/v3/portal/{{portal_id}}/projects/{{project_id}}/bugs",
				Fields: []FieldDef{
					{Name: "project_id", Label: "Project", Type: "select", Required: true, APISource: "projects", APIField: "id", APIDisplay: "name"},
					{Name: "title", Label: "Issue Title", Type: "text", Required: true},
					{Name: "description", Label: "Description", Type: "multiline", Required: false},
					{Name: "severity", Label: "Severity", Type: "select", Required: false, Options: []string{"Showstopper", "Critical", "Major", "Minor", "Feature(New)", "Trivial"}},
				},
			},
			{
				Name:    "milestone",
				Label:   "Milestone",
				APIPath: "/api/v3/portal/{{portal_id}}/projects/{{project_id}}/milestones",
				Fields: []FieldDef{
					{Name: "project_id", Label: "Project", Type: "select", Required: true, APISource: "projects", APIField: "id", APIDisplay: "name"},
					{Name: "name", Label: "Milestone Name", Type: "text", Required: true},
					{Name: "start_date", Label: "Start Date (YYYY-MM-DD)", Type: "date", Required: true},
					{Name: "end_date", Label: "Deadline (YYYY-MM-DD)", Type: "date", Required: true},
					{Name: "flag", Label: "Type", Type: "select", Required: false, Default: "internal", Options: []string{"internal", "external"}},
				},
			},
		},
	}
}

func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".config", "zoho-cli")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return dir, nil
}

func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config not found, run 'zoho-cli init' first")
		}
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("error parsing config.yaml: %w", err)
	}
	cfg.applyEnvOverrides()
	return cfg, nil
}

// applyEnvOverrides lets environment variables override config file values.
// Supported: ZOHO_CLIENT_ID, ZOHO_CLIENT_SECRET, ZOHO_REFRESH_TOKEN, ZOHO_PORTAL_ID.
func (c *Config) applyEnvOverrides() {
	if v := os.Getenv("ZOHO_CLIENT_ID"); v != "" {
		c.ClientID = v
	}
	if v := os.Getenv("ZOHO_CLIENT_SECRET"); v != "" {
		c.ClientSecret = v
	}
	if v := os.Getenv("ZOHO_REFRESH_TOKEN"); v != "" {
		c.RefreshToken = v
	}
	if v := os.Getenv("ZOHO_PORTAL_ID"); v != "" {
		c.PortalID = v
	}
}

func (c *Config) Save() error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}
