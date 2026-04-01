// Package ui provides unit tests for the dynamic parameter form view.
package ui

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

func TestNewParamForm(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "DescribeInstances",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"InstanceIds": {
					Type: "list",
					Member: &models.Shape{
						Type: "string",
					},
				},
				"MaxResults": {
					Type:     "integer",
					Required: []string{"MaxResults"},
				},
			},
			Required: []string{"MaxResults"},
		},
	}

	form := NewParamForm(ctx, operation)

	if form == nil {
		t.Fatal("NewParamForm returned nil")
	}

	if form.operation != operation {
		t.Errorf("Expected operation %v, got %v", operation, form.operation)
	}

	if len(form.fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(form.fields))
	}

	if form.currentField != 0 {
		t.Errorf("Expected currentField to be 0, got %d", form.currentField)
	}

	if form.values == nil {
		t.Error("Expected values map to be initialized")
	}

	if form.errors == nil {
		t.Error("Expected errors map to be initialized")
	}
}

func TestNewParamForm_WithNilOperation(t *testing.T) {
	ctx := context.Background()
	form := NewParamForm(ctx, nil)

	if form == nil {
		t.Fatal("NewParamForm returned nil")
	}

	if form.operation != nil {
		t.Errorf("Expected operation to be nil, got %v", form.operation)
	}

	if len(form.fields) != 0 {
		t.Errorf("Expected 0 fields, got %d", len(form.fields))
	}
}

func TestParamForm_Init(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "string",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	cmd := form.Init()

	if cmd != nil {
		t.Error("Expected Init to return nil command")
	}
}

func TestParamForm_Update(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "string",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)

	// Test window size message
	msg := tea.WindowSizeMsg{Width: 100, Height: 30}
	view, cmd := form.Update(msg)

	if view != form {
		t.Error("Expected Update to return the same form")
	}

	if cmd != nil {
		t.Error("Expected Update to return nil command")
	}

	if form.width != 100 || form.height != 30 {
		t.Errorf("Expected width=100, height=30, got width=%d, height=%d", form.width, form.height)
	}
}

func TestParamForm_View(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name:          "TestOperation",
		Documentation: "Test operation documentation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type:          "string",
					Documentation: "Test field description",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	view := form.View()

	if view == "" {
		t.Error("Expected View to return non-empty string")
	}

	if !contains(view, "TestOperation") {
		t.Error("Expected view to contain operation name")
	}

	if !contains(view, "Test field description") {
		t.Error("Expected view to contain field description")
	}
}

func TestParamForm_View_WithNilOperation(t *testing.T) {
	ctx := context.Background()
	form := NewParamForm(ctx, nil)
	view := form.View()

	if !contains(view, "No operation selected") {
		t.Error("Expected view to contain error message for nil operation")
	}
}

func TestParamForm_buildFields(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"StringField": {
					Type:          "string",
					Documentation: "A string field",
				},
				"IntField": {
					Type:     "integer",
					Required: []string{"IntField"},
				},
				"BoolField": {
					Type: "boolean",
				},
				"ListField": {
					Type: "list",
					Member: &models.Shape{
						Type: "string",
					},
				},
			},
			Required: []string{"IntField"},
		},
	}

	form := NewParamForm(ctx, operation)

	if len(form.fields) != 4 {
		t.Errorf("Expected 4 fields, got %d", len(form.fields))
	}

	// Check fields by name since map iteration order is not guaranteed
	fieldMap := make(map[string]FormField)
	for _, field := range form.fields {
		fieldMap[field.Name] = field
	}

	// Check string field
	stringField, exists := fieldMap["StringField"]
	if !exists {
		t.Error("Expected StringField to exist")
	} else {
		if stringField.Type != "string" {
			t.Errorf("Expected field type 'string', got '%s'", stringField.Type)
		}
		if stringField.Required {
			t.Error("Expected StringField to not be required")
		}
	}

	// Check integer field
	intField, exists := fieldMap["IntField"]
	if !exists {
		t.Error("Expected IntField to exist")
	} else {
		if intField.Type != "integer" {
			t.Errorf("Expected field type 'integer', got '%s'", intField.Type)
		}
		if !intField.Required {
			t.Error("Expected IntField to be required")
		}
	}

	// Check boolean field
	boolField, exists := fieldMap["BoolField"]
	if !exists {
		t.Error("Expected BoolField to exist")
	} else {
		if boolField.Type != "boolean" {
			t.Errorf("Expected field type 'boolean', got '%s'", boolField.Type)
		}
		if boolField.Required {
			t.Error("Expected BoolField to not be required")
		}
	}

	// Check list field
	listField, exists := fieldMap["ListField"]
	if !exists {
		t.Error("Expected ListField to exist")
	} else {
		if listField.Type != "list" {
			t.Errorf("Expected field type 'list', got '%s'", listField.Type)
		}
		if listField.Required {
			t.Error("Expected ListField to not be required")
		}
	}
}

func TestParamForm_getValueForType(t *testing.T) {
	ctx := context.Background()
	form := NewParamForm(ctx, nil)

	tests := []struct {
		shapeType string
		expected  interface{}
	}{
		{"string", ""},
		{"integer", 0},
		{"long", 0},
		{"boolean", false},
		{"list", []interface{}{}},
		{"map", map[string]interface{}{}},
		{"unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.shapeType, func(t *testing.T) {
			result := form.getValueForType(tt.shapeType)

			// Handle slice comparison specially
			if tt.shapeType == "list" {
				if resultSlice, ok := result.([]interface{}); ok {
					if len(resultSlice) != 0 {
						t.Errorf("getValueForType(%s) = %v, want empty slice", tt.shapeType, result)
					}
				} else {
					t.Errorf("getValueForType(%s) = %v, want []interface{}", tt.shapeType, result)
				}
			} else if tt.shapeType == "map" {
				if resultMap, ok := result.(map[string]interface{}); ok {
					if len(resultMap) != 0 {
						t.Errorf("getValueForType(%s) = %v, want empty map", tt.shapeType, result)
					}
				} else {
					t.Errorf("getValueForType(%s) = %v, want map[string]interface{}", tt.shapeType, result)
				}
			} else {
				if result != tt.expected {
					t.Errorf("getValueForType(%s) = %v, want %v", tt.shapeType, result, tt.expected)
				}
			}
		})
	}
}

func TestParamForm_handleKeyPress(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "string",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)

	// Test tab navigation
	tabMsg := tea.KeyMsg{Type: tea.KeyTab}
	_, cmd := form.Update(tabMsg)
	if cmd != nil {
		t.Error("Expected tab navigation to return nil command")
	}

	// Test shift+tab navigation
	shiftTabMsg := tea.KeyMsg{Type: tea.KeyShiftTab}
	_, cmd = form.Update(shiftTabMsg)
	if cmd != nil {
		t.Error("Expected shift+tab navigation to return nil command")
	}

	// Test enter submission
	enterMsg := tea.KeyMsg{Type: tea.KeyEnter}
	_, cmd = form.Update(enterMsg)
	if cmd == nil {
		t.Error("Expected enter to return a command")
	}

	// Test escape
	escMsg := tea.KeyMsg{Type: tea.KeyEsc}
	_, cmd = form.Update(escMsg)
	if cmd == nil {
		t.Error("Expected escape to return a command")
	}
}

func TestParamForm_nextField(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"Field1": {Type: "string"},
				"Field2": {Type: "string"},
				"Field3": {Type: "string"},
			},
		},
	}

	form := NewParamForm(ctx, operation)

	// Test normal navigation
	form.nextField()
	if form.currentField != 1 {
		t.Errorf("Expected currentField to be 1, got %d", form.currentField)
	}

	form.nextField()
	if form.currentField != 2 {
		t.Errorf("Expected currentField to be 2, got %d", form.currentField)
	}

	// Test boundary
	form.nextField()
	if form.currentField != 2 {
		t.Errorf("Expected currentField to stay at 2, got %d", form.currentField)
	}
}

func TestParamForm_previousField(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"Field1": {Type: "string"},
				"Field2": {Type: "string"},
				"Field3": {Type: "string"},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	form.currentField = 2

	// Test normal navigation
	form.previousField()
	if form.currentField != 1 {
		t.Errorf("Expected currentField to be 1, got %d", form.currentField)
	}

	form.previousField()
	if form.currentField != 0 {
		t.Errorf("Expected currentField to be 0, got %d", form.currentField)
	}

	// Test boundary
	form.previousField()
	if form.currentField != 0 {
		t.Errorf("Expected currentField to stay at 0, got %d", form.currentField)
	}
}

func TestParamForm_handleStringInput(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "string",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	field := &form.fields[0]

	// Test character input
	charMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}
	form.handleStringInput(field, charMsg)

	if field.Value != "a" {
		t.Errorf("Expected field value to be 'a', got '%v'", field.Value)
	}

	// Test backspace
	backspaceMsg := tea.KeyMsg{Type: tea.KeyBackspace}
	form.handleStringInput(field, backspaceMsg)

	if field.Value != "" {
		t.Errorf("Expected field value to be empty after backspace, got '%v'", field.Value)
	}
}

func TestParamForm_handleIntegerInput(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "integer",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	field := &form.fields[0]

	// Test digit input
	digitMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}}
	form.handleIntegerInput(field, digitMsg)

	if field.Value != "1" {
		t.Errorf("Expected field value to be '1', got '%v'", field.Value)
	}

	// Test another digit
	digitMsg2 := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}}
	form.handleIntegerInput(field, digitMsg2)

	if field.Value != "12" {
		t.Errorf("Expected field value to be '12', got '%v'", field.Value)
	}
}

func TestParamForm_validateForm(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"RequiredField": {
					Type: "string",
				},
				"OptionalField": {
					Type: "string",
				},
			},
			Required: []string{"RequiredField"},
		},
	}

	form := NewParamForm(ctx, operation)

	// Test with missing required field
	err := form.validateForm()
	if err == nil {
		t.Error("Expected validation to fail for missing required field")
	}

	// Test with required field filled
	form.SetValue("RequiredField", "test value")
	err = form.validateForm()
	if err != nil {
		t.Errorf("Expected validation to pass, got error: %v", err)
	}
}

func TestParamForm_validateStringField(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "string",
					Min:  intPtr(3),
					Max:  intPtr(10),
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	field := form.fields[0]

	// Test valid string
	err := form.validateStringField(field, "test")
	if err != nil {
		t.Errorf("Expected validation to pass, got error: %v", err)
	}

	// Test string too short
	err = form.validateStringField(field, "ab")
	if err == nil {
		t.Error("Expected validation to fail for string too short")
	}

	// Test string too long
	err = form.validateStringField(field, "this is too long")
	if err == nil {
		t.Error("Expected validation to fail for string too long")
	}

	// Test invalid type
	err = form.validateStringField(field, 123)
	if err == nil {
		t.Error("Expected validation to fail for non-string type")
	}
}

func TestParamForm_validateIntegerField(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "integer",
					Min:  intPtr(1),
					Max:  intPtr(100),
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	field := form.fields[0]

	// Test valid integer
	err := form.validateIntegerField(field, 50)
	if err != nil {
		t.Errorf("Expected validation to pass, got error: %v", err)
	}

	// Test integer too small
	err = form.validateIntegerField(field, 0)
	if err == nil {
		t.Error("Expected validation to fail for integer too small")
	}

	// Test integer too large
	err = form.validateIntegerField(field, 101)
	if err == nil {
		t.Error("Expected validation to fail for integer too large")
	}

	// Test valid string integer
	err = form.validateIntegerField(field, "50")
	if err != nil {
		t.Errorf("Expected validation to pass for string integer, got error: %v", err)
	}

	// Test invalid string
	err = form.validateIntegerField(field, "abc")
	if err == nil {
		t.Error("Expected validation to fail for invalid string")
	}
}

func TestParamForm_validateBooleanField(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "boolean",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	field := form.fields[0]

	// Test valid boolean
	err := form.validateBooleanField(field, true)
	if err != nil {
		t.Errorf("Expected validation to pass, got error: %v", err)
	}

	err = form.validateBooleanField(field, false)
	if err != nil {
		t.Errorf("Expected validation to pass, got error: %v", err)
	}

	// Test invalid type
	err = form.validateBooleanField(field, "true")
	if err == nil {
		t.Error("Expected validation to fail for non-boolean type")
	}
}

func TestParamForm_validateListField(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "list",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	field := form.fields[0]

	// Test valid list
	err := form.validateListField(field, []interface{}{"item1", "item2"})
	if err != nil {
		t.Errorf("Expected validation to pass, got error: %v", err)
	}

	// Test invalid type
	err = form.validateListField(field, "not a list")
	if err == nil {
		t.Error("Expected validation to fail for non-list type")
	}
}

func TestParamForm_GetValues(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "string",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	values := form.GetValues()

	if values == nil {
		t.Error("Expected GetValues to return non-nil map")
	}

	if len(values) != 1 {
		t.Errorf("Expected 1 value, got %d", len(values))
	}
}

func TestParamForm_SetValue(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "string",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	form.SetValue("TestField", "new value")

	if form.values["TestField"] != "new value" {
		t.Errorf("Expected value to be 'new value', got '%v'", form.values["TestField"])
	}

	// Check that the field was also updated
	field := form.fields[0]
	if field.Value != "new value" {
		t.Errorf("Expected field value to be 'new value', got '%v'", field.Value)
	}
}

func TestParamForm_IsValid(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"RequiredField": {
					Type: "string",
				},
			},
			Required: []string{"RequiredField"},
		},
	}

	form := NewParamForm(ctx, operation)

	// Test invalid form
	if form.IsValid() {
		t.Error("Expected form to be invalid with missing required field")
	}

	// Test valid form
	form.SetValue("RequiredField", "test value")
	if !form.IsValid() {
		t.Error("Expected form to be valid with required field filled")
	}
}

func TestParamForm_GetErrors(t *testing.T) {
	ctx := context.Background()
	operation := &models.Operation{
		Name: "TestOperation",
		Input: &models.Shape{
			Type: "structure",
			Members: map[string]*models.Shape{
				"TestField": {
					Type: "string",
				},
			},
		},
	}

	form := NewParamForm(ctx, operation)
	errors := form.GetErrors()

	if errors == nil {
		t.Error("Expected GetErrors to return non-nil map")
	}
}

// Helper functions

func intPtr(i int) *int {
	return &i
}
