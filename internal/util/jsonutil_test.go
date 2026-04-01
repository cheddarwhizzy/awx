package util

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestNewJSONUtil(t *testing.T) {
	util := NewJSONUtil()
	if util == nil {
		t.Fatal("NewJSONUtil() returned nil")
	}
}

func TestJSONUtil_PrettyPrint(t *testing.T) {
	util := NewJSONUtil()
	input := []byte(`{"key":"value","number":123}`)

	result, err := util.PrettyPrint(input)
	if err != nil {
		t.Fatalf("PrettyPrint failed: %v", err)
	}
	if result == "" {
		t.Error("Expected PrettyPrint to return non-empty string")
	}
}

func TestJSONUtil_ExtractField(t *testing.T) {
	util := NewJSONUtil()
	input := []byte(`{"data":{"items":[{"id":"1","name":"test"}]}}`)
	path := "data.items.0.name"

	result := util.ExtractField(input, path)
	if !result.Exists() {
		t.Error("Expected field to exist")
	}
	if result.String() != "test" {
		t.Errorf("Expected 'test', got '%s'", result.String())
	}
}

func TestJSONUtil_ExtractField_Simple(t *testing.T) {
	util := NewJSONUtil()
	input := []byte(`{"name":"test","id":"1"}`)
	path := "name"

	result := util.ExtractField(input, path)
	if !result.Exists() {
		t.Error("Expected field to exist")
	}
	if result.String() != "test" {
		t.Errorf("Expected 'test', got '%s'", result.String())
	}
}

func TestJSONUtil_DetectArrayPath(t *testing.T) {
	util := NewJSONUtil()
	input := []byte(`{"data":{"items":[{"id":"1"}]}}`)

	path := util.DetectArrayPath(input)
	if path == "" {
		t.Error("Expected DetectArrayPath to return non-empty path")
	}
}

func TestJSONUtil_RedactSecrets(t *testing.T) {
	util := NewJSONUtil()
	input := []byte(`{"password":"secret123","token":"abc123"}`)
	fields := []string{"password", "token"}

	result := util.RedactSecrets(input, fields)
	if len(result) == 0 {
		t.Error("Expected RedactSecrets to return non-empty result")
	}
	if string(result) == string(input) {
		t.Error("Expected secrets to be redacted")
	}
}

func TestJSONUtil_ExtractFields(t *testing.T) {
	util := NewJSONUtil()
	input := []byte(`{"data":{"items":[{"id":"1","name":"test"}]}}`)
	paths := []string{"data.items.0.id", "data.items.0.name"}

	results := util.ExtractFields(input, paths)
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}
	if results["data.items.0.id"].String() != "1" {
		t.Errorf("Expected '1', got '%s'", results["data.items.0.id"].String())
	}
	if results["data.items.0.name"].String() != "test" {
		t.Errorf("Expected 'test', got '%s'", results["data.items.0.name"].String())
	}
}

func TestJSONUtil_DetectArrayPath_Complex(t *testing.T) {
	util := NewJSONUtil()

	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "Root array",
			input:    []byte(`[{"id":"1"},{"id":"2"}]`),
			expected: "[]",
		},
		{
			name:     "Nested array",
			input:    []byte(`{"data":{"items":[{"id":"1"}]}}`),
			expected: "data.items[]",
		},
		{
			name:     "EC2 pattern",
			input:    []byte(`{"Reservations":[{"Instances":[{"InstanceId":"i-123"}]}]}`),
			expected: "Reservations[]",
		},
		{
			name:     "No array",
			input:    []byte(`{"key":"value"}`),
			expected: "[]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := util.DetectArrayPath(tt.input)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestJSONUtil_RedactSecrets_Complex(t *testing.T) {
	util := NewJSONUtil()

	tests := []struct {
		name     string
		input    []byte
		fields   []string
		expected string
	}{
		{
			name:     "Simple redaction",
			input:    []byte(`{"password":"secret123","name":"test"}`),
			fields:   []string{"password"},
			expected: `{"name":"test","password":"[REDACTED]"}`,
		},
		{
			name:     "Nested redaction",
			input:    []byte(`{"user":{"password":"secret","name":"test"},"token":"abc123"}`),
			fields:   []string{"password", "token"},
			expected: `{"token":"[REDACTED]","user":{"name":"test","password":"[REDACTED]"}}`,
		},
		{
			name:     "Array redaction",
			input:    []byte(`{"users":[{"password":"secret1"},{"password":"secret2"}]}`),
			fields:   []string{"password"},
			expected: `{"users":[{"password":"[REDACTED]"},{"password":"[REDACTED]"}]}`,
		},
		{
			name:     "Pattern matching",
			input:    []byte(`{"apiKey":"secret","secretToken":"abc123","name":"test"}`),
			fields:   []string{},
			expected: `{"apiKey":"[REDACTED]","name":"test","secretToken":"[REDACTED]"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := util.RedactSecrets(tt.input, tt.fields)

			// Parse both expected and result to compare structure
			var expectedObj, resultObj interface{}
			json.Unmarshal([]byte(tt.expected), &expectedObj)
			json.Unmarshal(result, &resultObj)

			// Compare the structures
			if !compareJSONObjects(expectedObj, resultObj) {
				t.Errorf("Expected %s, got %s", tt.expected, string(result))
			}
		})
	}
}

func TestJSONUtil_IsValidJSON(t *testing.T) {
	util := NewJSONUtil()

	tests := []struct {
		name     string
		input    []byte
		expected bool
	}{
		{"Valid JSON object", []byte(`{"key":"value"}`), true},
		{"Valid JSON array", []byte(`[1,2,3]`), true},
		{"Valid JSON string", []byte(`"hello"`), true},
		{"Invalid JSON", []byte(`{key:"value"}`), false},
		{"Empty string", []byte(``), false},
		{"Null", []byte(`null`), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := util.IsValidJSON(tt.input)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestJSONUtil_GetJSONType(t *testing.T) {
	util := NewJSONUtil()

	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{"Object", []byte(`{"key":"value"}`), "object"},
		{"Array", []byte(`[1,2,3]`), "array"},
		{"String", []byte(`"hello"`), "string"},
		{"Number", []byte(`123`), "number"},
		{"Boolean", []byte(`true`), "boolean"},
		{"Null", []byte(`null`), "null"},
		{"Invalid", []byte(`{key:"value"}`), "invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := util.GetJSONType(tt.input)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestJSONUtil_FlattenJSON(t *testing.T) {
	util := NewJSONUtil()

	tests := []struct {
		name     string
		input    []byte
		expected map[string]interface{}
	}{
		{
			name:  "Simple object",
			input: []byte(`{"a":1,"b":2}`),
			expected: map[string]interface{}{
				"a": float64(1),
				"b": float64(2),
			},
		},
		{
			name:  "Nested object",
			input: []byte(`{"user":{"name":"test","age":30}}`),
			expected: map[string]interface{}{
				"user.name": "test",
				"user.age":  float64(30),
			},
		},
		{
			name:  "Array",
			input: []byte(`{"items":[{"id":1},{"id":2}]}`),
			expected: map[string]interface{}{
				"items[0].id": float64(1),
				"items[1].id": float64(2),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := util.FlattenJSON(tt.input)
			if !compareFlattenedMaps(result, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestJSONUtil_FormatValue(t *testing.T) {
	util := NewJSONUtil()

	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{"String", "hello", "hello"},
		{"Number", 3.14159, "3.14"},
		{"Boolean", true, "true"},
		{"Null", nil, "null"},
		{"Integer", 42, "42"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := util.FormatValue(tt.input)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

// Helper functions for testing

func compareJSONObjects(obj1, obj2 interface{}) bool {
	// Simple comparison for testing purposes
	return fmt.Sprintf("%v", obj1) == fmt.Sprintf("%v", obj2)
}

func compareFlattenedMaps(map1, map2 map[string]interface{}) bool {
	if len(map1) != len(map2) {
		return false
	}
	for k, v1 := range map1 {
		v2, exists := map2[k]
		if !exists || fmt.Sprintf("%v", v1) != fmt.Sprintf("%v", v2) {
			return false
		}
	}
	return true
}
