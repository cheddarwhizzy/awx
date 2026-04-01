// Package util provides JSON processing utilities.
// This package handles pretty printing, field extraction, and array path detection.
package util

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tidwall/gjson"
)

// JSONUtil provides JSON processing functionality.
type JSONUtil struct {
	// TODO: Add configuration for secret redaction, etc.
}

// NewJSONUtil creates a new JSON utility instance.
func NewJSONUtil() *JSONUtil {
	return &JSONUtil{}
}

// PrettyPrint formats JSON with proper indentation.
func (ju *JSONUtil) PrettyPrint(data []byte) (string, error) {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	pretty, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return string(pretty), nil
}

// ExtractField extracts a field value from JSON using GJSON.
func (ju *JSONUtil) ExtractField(data []byte, path string) gjson.Result {
	return gjson.GetBytes(data, path)
}

// ExtractFields extracts multiple field values from JSON.
func (ju *JSONUtil) ExtractFields(data []byte, paths []string) map[string]gjson.Result {
	results := make(map[string]gjson.Result)
	for _, path := range paths {
		results[path] = gjson.GetBytes(data, path)
	}
	return results
}

// DetectArrayPath detects the array path in JSON data.
func (ju *JSONUtil) DetectArrayPath(data []byte) string {
	// Parse JSON structure to find arrays
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "[]"
	}

	// Look for arrays at different levels
	path := ju.detectArrayPathInValue("", obj)
	if path != "" {
		return path
	}

	// Fallback to common AWS patterns
	patterns := []string{
		"Reservations[].Instances[]", // EC2
		"Parameters[]",               // SSM
		"Functions[]",                // Lambda
		"Items[]",                    // Generic
		"[]",                         // Root array
	}

	for _, pattern := range patterns {
		if gjson.GetBytes(data, pattern).Exists() {
			return pattern
		}
	}

	return "[]"
}

// detectArrayPathInValue recursively searches for arrays in JSON structure.
func (ju *JSONUtil) detectArrayPathInValue(prefix string, value interface{}) string {
	switch v := value.(type) {
	case []interface{}:
		// Found an array
		if prefix == "" {
			return "[]"
		}
		return prefix + "[]"
	case map[string]interface{}:
		// Search in object properties
		for key, val := range v {
			newPrefix := key
			if prefix != "" {
				newPrefix = prefix + "." + key
			}
			if path := ju.detectArrayPathInValue(newPrefix, val); path != "" {
				return path
			}
		}
	}
	return ""
}

// RedactSecrets redacts sensitive values in JSON data.
func (ju *JSONUtil) RedactSecrets(data []byte, fields []string) []byte {
	// Parse JSON to preserve structure
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		// If JSON is invalid, return original data
		return data
	}

	// Redact sensitive fields
	redactedObj := ju.redactSecretsInValue(obj, fields)

	// Marshal back to JSON
	redactedData, err := json.Marshal(redactedObj)
	if err != nil {
		// If marshaling fails, return original data
		return data
	}

	return redactedData
}

// redactSecretsInValue recursively redacts sensitive fields in JSON structure.
func (ju *JSONUtil) redactSecretsInValue(value interface{}, fields []string) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		redacted := make(map[string]interface{})
		for key, val := range v {
			if ju.isSensitiveField(key, fields) {
				redacted[key] = "[REDACTED]"
			} else {
				redacted[key] = ju.redactSecretsInValue(val, fields)
			}
		}
		return redacted
	case []interface{}:
		redacted := make([]interface{}, len(v))
		for i, val := range v {
			redacted[i] = ju.redactSecretsInValue(val, fields)
		}
		return redacted
	default:
		return value
	}
}

// isSensitiveField checks if a field name matches sensitive patterns.
func (ju *JSONUtil) isSensitiveField(fieldName string, fields []string) bool {
	// Check explicit field names
	for _, field := range fields {
		if strings.EqualFold(fieldName, field) {
			return true
		}
	}

	// Check common sensitive patterns
	sensitivePatterns := []string{
		"password", "secret", "key", "token", "credential",
		"auth", "authorization", "access", "private",
	}

	fieldLower := strings.ToLower(fieldName)
	for _, pattern := range sensitivePatterns {
		if strings.Contains(fieldLower, pattern) {
			return true
		}
	}

	return false
}

// IsValidJSON checks if data is valid JSON.
func (ju *JSONUtil) IsValidJSON(data []byte) bool {
	var obj interface{}
	return json.Unmarshal(data, &obj) == nil
}

// GetJSONType returns the type of JSON data (object, array, string, etc.).
func (ju *JSONUtil) GetJSONType(data []byte) string {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "invalid"
	}

	switch obj.(type) {
	case map[string]interface{}:
		return "object"
	case []interface{}:
		return "array"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

// FlattenJSON flattens nested JSON into key-value pairs.
func (ju *JSONUtil) FlattenJSON(data []byte) map[string]interface{} {
	var obj interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil
	}

	flattened := make(map[string]interface{})
	ju.flattenValue("", obj, flattened)
	return flattened
}

// flattenValue recursively flattens a JSON value.
func (ju *JSONUtil) flattenValue(prefix string, value interface{}, result map[string]interface{}) {
	switch v := value.(type) {
	case map[string]interface{}:
		for key, val := range v {
			newPrefix := key
			if prefix != "" {
				newPrefix = prefix + "." + key
			}
			ju.flattenValue(newPrefix, val, result)
		}
	case []interface{}:
		for i, val := range v {
			newPrefix := fmt.Sprintf("%s[%d]", prefix, i)
			ju.flattenValue(newPrefix, val, result)
		}
	default:
		result[prefix] = value
	}
}

// FormatValue formats a value for display.
func (ju *JSONUtil) FormatValue(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%.2f", v)
	case bool:
		return fmt.Sprintf("%t", v)
	case nil:
		return "null"
	default:
		return fmt.Sprintf("%v", v)
	}
}
