package validate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"zoho-cli/internal/config"
)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Field validates a single field value against its definition.
// Returns a cleaned value and an error if invalid.
func Field(field *config.FieldDef, value string) (string, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		if field.Required {
			return "", fmt.Errorf("field '%s' is required", field.Label)
		}
		return "", nil
	}

	switch field.Type {
	case "date":
		return validateDate(field, value)
	case "number":
		return validateNumber(field, value)
	case "text":
		return validateText(field, value)
	case "select":
		return validateSelect(field, value)
	case "multiline":
		return validateMultiline(field, value)
	}

	return value, nil
}

func validateDate(field *config.FieldDef, value string) (string, error) {
	if !dateRe.MatchString(value) {
		return "", fmt.Errorf("field '%s': expected format YYYY-MM-DD, got '%s'", field.Label, value)
	}
	_, err := time.Parse("2006-01-02", value)
	if err != nil {
		return "", fmt.Errorf("field '%s': invalid date '%s'", field.Label, value)
	}
	return value, nil
}

func validateNumber(field *config.FieldDef, value string) (string, error) {
	if _, err := strconv.ParseFloat(value, 64); err != nil {
		return "", fmt.Errorf("field '%s': expected a number, got '%s'", field.Label, value)
	}
	return value, nil
}

func validateText(field *config.FieldDef, value string) (string, error) {
	if utf8.RuneCountInString(value) > 500 {
		return "", fmt.Errorf("field '%s': max 500 characters (currently %d)", field.Label, utf8.RuneCountInString(value))
	}
	return value, nil
}

func validateSelect(field *config.FieldDef, value string) (string, error) {
	// For API-sourced selects, value is an ID - can't validate statically
	if field.APISource != "" {
		return value, nil
	}
	if len(field.Options) > 0 {
		for _, opt := range field.Options {
			if opt == value {
				return value, nil
			}
		}
		return "", fmt.Errorf("field '%s': invalid value '%s' (allowed: %s)",
			field.Label, value, strings.Join(field.Options, ", "))
	}
	return value, nil
}

func validateMultiline(field *config.FieldDef, value string) (string, error) {
	if utf8.RuneCountInString(value) > 5000 {
		return "", fmt.Errorf("field '%s': max 5000 characters (currently %d)", field.Label, utf8.RuneCountInString(value))
	}
	return value, nil
}

// Fields validates all field values for an entity.
func Fields(entity *config.EntityConfig, fields map[string]string) error {
	for _, fieldDef := range entity.Fields {
		val := fields[fieldDef.Name]
		if _, err := Field(&fieldDef, val); err != nil {
			return err
		}
	}
	return nil
}
