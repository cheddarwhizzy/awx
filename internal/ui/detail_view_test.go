// Package ui provides tests for the detail view.
package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDetailView_Init(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	cmd := dv.Init()
	if cmd != nil {
		t.Error("Expected Init to return nil command")
	}
}

func TestDetailView_Update_SetJSONData(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test JSON data
	jsonData := []byte(`{"name": "test", "value": 123, "nested": {"key": "value"}}`)

	// Send SetJSONDataMsg
	msg := SetJSONDataMsg{Data: jsonData}
	model, cmd := dv.Update(msg)

	// Verify the model is updated
	updatedDV, ok := model.(*DetailView)
	if !ok {
		t.Fatal("Expected DetailView model")
	}

	if string(updatedDV.jsonData) != string(jsonData) {
		t.Errorf("Expected jsonData to be set, got %s", string(updatedDV.jsonData))
	}

	if len(updatedDV.fieldPaths) == 0 {
		t.Error("Expected field paths to be extracted")
	}

	if updatedDV.prettyJSON == "" {
		t.Error("Expected pretty JSON to be generated")
	}

	if cmd != nil {
		t.Error("Expected no command")
	}
}

func TestDetailView_Update_WindowSize(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Set some JSON data first
	jsonData := []byte(`{"name": "test", "value": 123}`)
	dv.Update(SetJSONDataMsg{Data: jsonData})

	// Test window size message
	msg := tea.WindowSizeMsg{Width: 100, Height: 50}
	model, cmd := dv.Update(msg)

	updatedDV, ok := model.(*DetailView)
	if !ok {
		t.Fatal("Expected DetailView model")
	}

	if updatedDV.width != 100 {
		t.Errorf("Expected width to be 100, got %d", updatedDV.width)
	}

	if updatedDV.height != 50 {
		t.Errorf("Expected height to be 50, got %d", updatedDV.height)
	}

	if cmd != nil {
		t.Error("Expected no command")
	}
}

func TestDetailView_Update_KeyMessages(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Set some JSON data first
	jsonData := []byte(`{"name": "test", "value": 123}`)
	dv.Update(SetJSONDataMsg{Data: jsonData})

	tests := []struct {
		name     string
		key      string
		expected func(*DetailView) bool
	}{
		{
			name: "Toggle help",
			key:  "h",
			expected: func(dv *DetailView) bool {
				return dv.showHelp
			},
		},
		{
			name: "Toggle secrets",
			key:  "s",
			expected: func(dv *DetailView) bool {
				return dv.showSecrets
			},
		},
		{
			name: "Navigate up",
			key:  "up",
			expected: func(dv *DetailView) bool {
				return dv.selectedIndex == 0
			},
		},
		{
			name: "Navigate down",
			key:  "down",
			expected: func(dv *DetailView) bool {
				return dv.selectedIndex == 1
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)}
			model, cmd := dv.Update(msg)

			updatedDV, ok := model.(*DetailView)
			if !ok {
				t.Fatal("Expected DetailView model")
			}

			// Process command if it exists (for keys that return commands)
			if cmd != nil {
				cmdMsg := cmd()
				model, _ = updatedDV.Update(cmdMsg)
				updatedDV, ok = model.(*DetailView)
				if !ok {
					t.Fatal("Expected DetailView model after command")
				}
			}

			if !tt.expected(updatedDV) {
				t.Errorf("Expected condition to be true for key %s", tt.key)
			}

			// Some keys should return commands
			if tt.key == "q" || tt.key == "esc" || tt.key == "s" {
				if cmd == nil {
					t.Error("Expected command for key that should return command")
				}
			}
		})
	}
}

func TestDetailView_Update_FieldSelection(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Set JSON data with multiple fields
	jsonData := []byte(`{"name": "test", "value": 123, "nested": {"key": "value"}}`)
	dv.Update(SetJSONDataMsg{Data: jsonData})

	// Test field selection
	msg := SetSelectedFieldMsg{Field: "name"}
	model, cmd := dv.Update(msg)

	updatedDV, ok := model.(*DetailView)
	if !ok {
		t.Fatal("Expected DetailView model")
	}

	if updatedDV.selectedField != "name" {
		t.Errorf("Expected selected field to be 'name', got %s", updatedDV.selectedField)
	}

	if cmd != nil {
		t.Error("Expected no command")
	}
}

func TestDetailView_View_Empty(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	view := dv.View()
	if view == "" {
		t.Error("Expected non-empty view")
	}

	if !strings.Contains(view, "No JSON data to display") {
		t.Error("Expected message about no JSON data")
	}
}

func TestDetailView_View_WithData(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Set JSON data
	jsonData := []byte(`{"name": "test", "value": 123}`)
	dv.Update(SetJSONDataMsg{Data: jsonData})

	view := dv.View()
	if view == "" {
		t.Error("Expected non-empty view")
	}

	// Check for expected elements
	expectedElements := []string{
		"JSON Detail View",
		"Available Fields:",
		"JSON Content:",
		"name",
		"value",
	}

	for _, element := range expectedElements {
		if !strings.Contains(view, element) {
			t.Errorf("Expected view to contain '%s'", element)
		}
	}
}

func TestDetailView_View_Help(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Enable help
	dv.showHelp = true

	view := dv.View()
	if view == "" {
		t.Error("Expected non-empty view")
	}

	// Check for help elements
	expectedElements := []string{
		"Detail View Help",
		"Navigation:",
		"Actions:",
		"Field Selection:",
	}

	for _, element := range expectedElements {
		if !strings.Contains(view, element) {
			t.Errorf("Expected help view to contain '%s'", element)
		}
	}
}

func TestDetailView_View_Error(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Set error
	dv.error = fmt.Errorf("test error")

	view := dv.View()
	if view == "" {
		t.Error("Expected non-empty view")
	}

	if !strings.Contains(view, "Error: test error") {
		t.Error("Expected error message in view")
	}
}

func TestDetailView_View_Loading(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Set loading
	dv.loading = true

	view := dv.View()
	if view == "" {
		t.Error("Expected non-empty view")
	}

	if !strings.Contains(view, "Loading JSON data...") {
		t.Error("Expected loading message in view")
	}
}

func TestDetailView_UpdateFieldPaths(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test with empty data
	dv.updateFieldPaths()
	if len(dv.fieldPaths) != 0 {
		t.Error("Expected empty field paths for empty data")
	}

	// Test with simple JSON
	jsonData := []byte(`{"name": "test", "value": 123}`)
	dv.jsonData = jsonData
	dv.updateFieldPaths()

	if len(dv.fieldPaths) == 0 {
		t.Error("Expected field paths to be extracted")
	}

	// Check for expected fields
	expectedFields := []string{"name", "value"}
	for _, field := range expectedFields {
		found := false
		for _, path := range dv.fieldPaths {
			if path == field {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected field '%s' to be found", field)
		}
	}
}

func TestDetailView_UpdatePrettyJSON(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test with empty data
	dv.updatePrettyJSON()
	if dv.prettyJSON != "" {
		t.Error("Expected empty pretty JSON for empty data")
	}

	// Test with valid JSON
	jsonData := []byte(`{"name":"test","value":123}`)
	dv.jsonData = jsonData
	dv.updatePrettyJSON()

	if dv.prettyJSON == "" {
		t.Error("Expected pretty JSON to be generated")
	}

	// Check that it's properly formatted
	if !strings.Contains(dv.prettyJSON, "  ") {
		t.Error("Expected pretty JSON to be indented")
	}
}

func TestDetailView_RedactSecrets(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test JSON with secrets
	jsonWithSecrets := `{"name": "test", "password": "secret123", "key": "private"}`
	redacted := dv.redactSecrets(jsonWithSecrets)

	if strings.Contains(redacted, "secret123") {
		t.Error("Expected password to be redacted")
	}

	if strings.Contains(redacted, "private") {
		t.Error("Expected key to be redacted")
	}

	if !strings.Contains(redacted, "***REDACTED***") {
		t.Error("Expected redaction markers")
	}
}

func TestDetailView_HighlightField(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test JSON with field to highlight
	json := `{"name": "test", "value": 123}`
	highlighted := dv.highlightField(json, "name")

	if !strings.Contains(highlighted, "name") {
		t.Error("Expected field to be highlighted")
	}
}

func TestDetailView_GetSelectedField(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test empty field
	if dv.GetSelectedField() != "" {
		t.Error("Expected empty selected field initially")
	}

	// Set selected field
	dv.selectedField = "test"
	if dv.GetSelectedField() != "test" {
		t.Error("Expected selected field to be 'test'")
	}
}

func TestDetailView_IsShowingSecrets(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test default state
	if dv.IsShowingSecrets() {
		t.Error("Expected secrets to be hidden by default")
	}

	// Toggle secrets
	dv.showSecrets = true
	if !dv.IsShowingSecrets() {
		t.Error("Expected secrets to be shown")
	}
}

func TestDetailView_GetFieldCount(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test empty field count
	if dv.GetFieldCount() != 0 {
		t.Error("Expected empty field count initially")
	}

	// Set field paths
	dv.fieldPaths = []string{"field1", "field2", "field3"}
	if dv.GetFieldCount() != 3 {
		t.Error("Expected field count to be 3")
	}
}

func TestDetailView_SetJSONData(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test setting JSON data
	jsonData := []byte(`{"name": "test", "value": 123}`)
	dv.SetJSONData(jsonData)

	if string(dv.jsonData) != string(jsonData) {
		t.Error("Expected JSON data to be set")
	}

	if len(dv.fieldPaths) == 0 {
		t.Error("Expected field paths to be extracted")
	}

	if dv.prettyJSON == "" {
		t.Error("Expected pretty JSON to be generated")
	}
}

func TestDetailView_MessageHandling(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test copy field message
	msg := CopyFieldMsg{Field: "test"}
	model, cmd := dv.Update(msg)

	updatedDV, ok := model.(*DetailView)
	if !ok {
		t.Fatal("Expected DetailView model")
	}

	if !strings.Contains(updatedDV.message, "Copied field: test") {
		t.Error("Expected copy message to be set")
	}

	if cmd != nil {
		t.Error("Expected no command")
	}
}

func TestDetailView_ScrollHandling(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Set up some field paths
	dv.fieldPaths = make([]string, 20)
	for i := 0; i < 20; i++ {
		dv.fieldPaths[i] = fmt.Sprintf("field%d", i)
	}

	// Test scroll down
	msg := SetScrollMsg{Offset: 10}
	model, cmd := dv.Update(msg)

	updatedDV, ok := model.(*DetailView)
	if !ok {
		t.Fatal("Expected DetailView model")
	}

	if updatedDV.scrollOffset != 10 {
		t.Errorf("Expected scroll offset to be 10, got %d", updatedDV.scrollOffset)
	}

	if cmd != nil {
		t.Error("Expected no command")
	}
}

func TestDetailView_HelpToggle(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	dv := NewDetailView(ctx, styles)

	// Test help toggle
	msg := SetHelpMsg{Show: true}
	model, cmd := dv.Update(msg)

	updatedDV, ok := model.(*DetailView)
	if !ok {
		t.Fatal("Expected DetailView model")
	}

	if !updatedDV.showHelp {
		t.Error("Expected help to be shown")
	}

	if cmd != nil {
		t.Error("Expected no command")
	}
}
