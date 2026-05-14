package converter

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// FileFormat represents supported file formats
type FileFormat string

const (
	FormatJSON FileFormat = "json"
	FormatYAML FileFormat = "yaml"
)

// DetectFormat detects the format from a file path extension
func DetectFormat(path string) (FileFormat, error) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	switch ext {
	case "json":
		return FormatJSON, nil
	case "yaml", "yml":
		return FormatYAML, nil
	default:
		return "", fmt.Errorf("unsupported file extension: .%s (supported: .json, .yaml, .yml)", ext)
	}
}

// Convert converts data from one format to another.
// Returns an error if input and output formats are the same.
func Convert(data []byte, inputFormat, outputFormat FileFormat) ([]byte, error) {
	// Edge case: same format in and out
	if inputFormat == outputFormat {
		return nil, fmt.Errorf("requested output must be in a different format than input file (both are %s)", inputFormat)
	}

	// Step 1: Parse input into a generic map
	var intermediate interface{}

	switch inputFormat {
	case FormatJSON:
		if err := json.Unmarshal(data, &intermediate); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	case FormatYAML:
		if err := yaml.Unmarshal(data, &intermediate); err != nil {
			return nil, fmt.Errorf("failed to parse YAML: %w", err)
		}
		// yaml.v3 returns map[string]interface{} — compatible with json.Marshal
		intermediate = normalizeYAMLTypes(intermediate)
	}

	// Step 2: Serialize to output format
	switch outputFormat {
	case FormatJSON:
		out, err := json.MarshalIndent(intermediate, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("failed to serialize to JSON: %w", err)
		}
		return out, nil
	case FormatYAML:
		out, err := yaml.Marshal(intermediate)
		if err != nil {
			return nil, fmt.Errorf("failed to serialize to YAML: %w", err)
		}
		return out, nil
	}

	return nil, fmt.Errorf("unknown output format: %s", outputFormat)
}

// ValidateJSON validates JSON data and returns a detailed error if invalid
func ValidateJSON(data []byte) error {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		if syntaxErr, ok := err.(*json.SyntaxError); ok {
			line, col := byteOffsetToLineCol(data, syntaxErr.Offset)
			return fmt.Errorf("JSON syntax error at line %d, column %d: %s", line, col, syntaxErr.Error())
		}
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

// ValidateYAML validates YAML data and returns a detailed error if invalid
func ValidateYAML(data []byte) error {
	var v interface{}
	if err := yaml.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("invalid YAML: %w", err)
	}
	return nil
}

// FormatJSON pretty-prints JSON
func ExecuteFormatJSON(data []byte) ([]byte, error) {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return json.MarshalIndent(v, "", "  ")
}

// FormatYAML normalizes and re-serializes YAML
func ExecuteFormatYAML(data []byte) ([]byte, error) {
	var v interface{}
	if err := yaml.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}
	return yaml.Marshal(v)
}

// byteOffsetToLineCol converts a byte offset to line/column numbers
func byteOffsetToLineCol(data []byte, offset int64) (line, col int) {
	line = 1
	col = 1
	for i := int64(0); i < offset && i < int64(len(data)); i++ {
		if data[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return
}

// normalizeYAMLTypes recursively converts map[interface{}]interface{} to map[string]interface{}
// so it can be safely marshaled to JSON
func normalizeYAMLTypes(v interface{}) interface{} {
	switch val := v.(type) {
	case map[interface{}]interface{}:
		result := make(map[string]interface{})
		for k, v := range val {
			result[fmt.Sprintf("%v", k)] = normalizeYAMLTypes(v)
		}
		return result
	case map[string]interface{}:
		for k, v := range val {
			val[k] = normalizeYAMLTypes(v)
		}
		return val
	case []interface{}:
		for i, v := range val {
			val[i] = normalizeYAMLTypes(v)
		}
		return val
	default:
		return v
	}
}
