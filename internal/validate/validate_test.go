package validate

import (
	"testing"

	"zoho-cli/internal/config"
)

func TestValidateDate(t *testing.T) {
	f := &config.FieldDef{Name: "test", Label: "Test", Type: "date"}

	tests := []struct {
		input string
		ok    bool
	}{
		{"2024-12-31", true},
		{"2025-01-01", true},
		{"2025-02-28", true},
		{"not-a-date", false},
		{"31-12-2024", false},
		{"2024/12/31", false},
		{"2024-13-01", false},
		{"2024-02-30", false},
		{"", true}, // empty is ok for non required
	}

	for _, tt := range tests {
		_, err := Field(f, tt.input)
		if tt.ok && err != nil {
			t.Errorf("Field(%q) unexpected error: %v", tt.input, err)
		}
		if !tt.ok && err == nil {
			t.Errorf("Field(%q) expected error, got nil", tt.input)
		}
	}
}

func TestValidateDateRequired(t *testing.T) {
	f := &config.FieldDef{Name: "test", Label: "Test", Type: "date", Required: true}
	_, err := Field(f, "")
	if err == nil {
		t.Error("empty required date should fail")
	}
}

func TestValidateNumber(t *testing.T) {
	f := &config.FieldDef{Name: "test", Label: "Test", Type: "number"}

	tests := []struct {
		input string
		ok    bool
	}{
		{"42", true},
		{"3.14", true},
		{"-100", true},
		{"0", true},
		{"abc", false},
		{"12abc", false},
		{"", true},
	}

	for _, tt := range tests {
		_, err := Field(f, tt.input)
		if tt.ok && err != nil {
			t.Errorf("Field(%q) unexpected error: %v", tt.input, err)
		}
		if !tt.ok && err == nil {
			t.Errorf("Field(%q) expected error, got nil", tt.input)
		}
	}
}

func TestValidateText(t *testing.T) {
	f := &config.FieldDef{Name: "test", Label: "Test", Type: "text"}

	// Normal text should be fine
	_, err := Field(f, "Hello world")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Whitespace is trimmed
	val, _ := Field(f, "  trimmed  ")
	if val != "trimmed" {
		t.Errorf("expected trimmed, got %q", val)
	}
}

func TestValidateTextTooLong(t *testing.T) {
	f := &config.FieldDef{Name: "test", Label: "Test", Type: "text"}

	long := make([]byte, 501)
	for i := range long {
		long[i] = 'a'
	}
	_, err := Field(f, string(long))
	if err == nil {
		t.Error("text >500 chars should fail")
	}
}

func TestValidateSelect(t *testing.T) {
	f := &config.FieldDef{
		Name:    "priority",
		Label:   "Priority",
		Type:    "select",
		Options: []string{"Low", "Medium", "High"},
	}

	_, err := Field(f, "Medium")
	if err != nil {
		t.Errorf("valid option failed: %v", err)
	}

	_, err = Field(f, "Extreme")
	if err == nil {
		t.Error("invalid option should fail")
	}
}

func TestValidateSelectAPISource(t *testing.T) {
	f := &config.FieldDef{
		Name:      "project_id",
		Label:     "Project",
		Type:      "select",
		APISource: "projects",
	}

	// API-sourced selects should accept any value (IDs)
	_, err := Field(f, "12345")
	if err != nil {
		t.Errorf("API select should accept any value: %v", err)
	}
}

func TestValidateRequired(t *testing.T) {
	f := &config.FieldDef{Name: "name", Label: "Name", Type: "text", Required: true}

	_, err := Field(f, "")
	if err == nil {
		t.Error("empty required field should fail")
	}

	_, err = Field(f, "  ")
	if err == nil {
		t.Error("whitespace-only required field should fail")
	}
}

func TestValidateFields(t *testing.T) {
	entity := &config.EntityConfig{
		Name:  "task",
		Label: "Task",
		Fields: []config.FieldDef{
			{Name: "name", Label: "Name", Type: "text", Required: true},
			{Name: "end_date", Label: "Deadline", Type: "date", Required: false},
		},
	}

	// Valid
	err := Fields(entity, map[string]string{"name": "Test", "end_date": "2025-06-01"})
	if err != nil {
		t.Errorf("valid fields failed: %v", err)
	}

	// Missing required
	err = Fields(entity, map[string]string{"name": "", "end_date": "2025-06-01"})
	if err == nil {
		t.Error("missing required field should fail")
	}

	// Invalid date
	err = Fields(entity, map[string]string{"name": "Test", "end_date": "not-a-date"})
	if err == nil {
		t.Error("invalid date should fail")
	}
}
