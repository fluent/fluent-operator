package params

import (
	"fmt"
	"strings"
)

// lineBreaks are the characters that can end a line early in the classic format.
const lineBreaks = "\r\n\x00"

// yamlLineBreaks adds NEL, LS and PS, which only YAML treats as line breaks.
const yamlLineBreaks = lineBreaks + "\u0085\u2028\u2029"

// ValidateNoNewline rejects a value containing a line break or NUL. Fluent Bit's classic config
// format is line-based with no way to escape a newline, so a newline in a
// tenant-supplied value could inject an arbitrary [SECTION] into the shared config
// (GHSA-2j8x-46rv-qmpq). A NUL ends the line early and joins it with the next one.
// field is used only for the error message.
func ValidateNoNewline(field, value string) error {
	if strings.ContainsAny(value, lineBreaks) {
		return &InvalidValueError{Field: field}
	}
	return nil
}

// ValidateYamlNoNewline is ValidateNoNewline for the YAML format.
func ValidateYamlNoNewline(field, value string) error {
	if strings.ContainsAny(value, yamlLineBreaks) {
		return &InvalidValueError{Field: field}
	}
	return nil
}

// ValidateKeyValue applies ValidateNoNewline to both the key and the value of a property.
func ValidateKeyValue(key, value string) error {
	if err := ValidateNoNewline(key, key); err != nil {
		return err
	}
	return ValidateNoNewline(key, value)
}

// ValidateYamlKeyValue is ValidateKeyValue for the YAML format.
func ValidateYamlKeyValue(key, value string) error {
	if err := ValidateYamlNoNewline(key, key); err != nil {
		return err
	}
	return ValidateYamlNoNewline(key, value)
}

// InvalidValueError is returned for a value that is not allowed in the config, as opposed to a failure to read
// something the config needs. The user has to change the value for the config to render.
type InvalidValueError struct {
	Field string
}

func (e *InvalidValueError) Error() string {
	return fmt.Sprintf("invalid value for %q: must not contain line breaks or NUL characters (would allow Fluent Bit config injection)", e.Field)
}
