// Package ui provides the dynamic parameter form view for AWS operation parameters.
// This package implements a form that dynamically builds input fields based on operation input shapes.
package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

// ParamForm represents the dynamic parameter form view.
type ParamForm struct {
	ctx           context.Context
	operation     *models.Operation
	fields        []FormField
	currentField  int
	values        map[string]interface{}
	errors        map[string]string
	styles        *Styles
	width         int
	height        int
	submitted     bool
	validationErr error
}

// FormField represents a form field.
type FormField struct {
	Name        string
	Type        string
	Required    bool
	Description string
	Enum        []string
	Min         *int
	Max         *int
	Pattern     string
	Value       interface{}
	Error       string
}

// FormSubmittedMsg is sent when the form is submitted.
type FormSubmittedMsg struct {
	Values map[string]interface{}
}

// FormValidationMsg is sent when form validation occurs.
type FormValidationMsg struct {
	Valid bool
	Error error
}

// NewParamForm creates a new parameter form view.
func NewParamForm(ctx context.Context, operation *models.Operation) *ParamForm {
	form := &ParamForm{
		ctx:       ctx,
		operation: operation,
		fields:    make([]FormField, 0),
		values:    make(map[string]interface{}),
		errors:    make(map[string]string),
		styles:    NewStyles(),
		width:     80,
		height:    24,
	}

	// Build form fields from operation input shape
	form.buildFields()

	return form
}

// Init initializes the parameter form.
func (f *ParamForm) Init() tea.Cmd {
	return nil
}

// Update handles form updates.
func (f *ParamForm) Update(msg tea.Msg) (View, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		cmd = f.handleKeyPress(msg)
	case tea.WindowSizeMsg:
		f.width = msg.Width
		f.height = msg.Height
		return f, nil
	}

	return f, cmd
}

// View renders the parameter form.
func (f *ParamForm) View() string {
	if f.operation == nil {
		return f.styles.ErrorText.Render("No operation selected")
	}

	var content strings.Builder

	// Title
	title := f.styles.Title.Render(fmt.Sprintf("Parameters for %s", f.operation.Name))
	content.WriteString(title + "\n\n")

	// Description
	if f.operation.Documentation != "" {
		desc := f.styles.Caption.Render(f.operation.Documentation)
		content.WriteString(desc + "\n\n")
	}

	// Form fields
	for i, field := range f.fields {
		fieldView := f.renderField(field, i == f.currentField)
		content.WriteString(fieldView + "\n")
	}

	// Validation error
	if f.validationErr != nil {
		errorText := f.styles.ErrorText.Render(fmt.Sprintf("Validation Error: %s", f.validationErr.Error()))
		content.WriteString("\n" + errorText + "\n")
	}

	// Instructions
	instructions := f.styles.Caption.Render("Use Tab/Shift+Tab to navigate, Enter to submit, Esc to cancel")
	content.WriteString("\n" + instructions)

	return content.String()
}

// buildFields builds form fields from the operation input shape.
func (f *ParamForm) buildFields() {
	if f.operation == nil || f.operation.Input == nil {
		return
	}

	inputShape := f.operation.Input
	if inputShape.Members == nil {
		return
	}

	for fieldName, fieldShape := range inputShape.Members {
		field := FormField{
			Name:        fieldName,
			Type:        fieldShape.Type,
			Required:    inputShape.IsRequired(fieldName),
			Description: fieldShape.Documentation,
			Enum:        fieldShape.Enum,
			Min:         fieldShape.Min,
			Max:         fieldShape.Max,
			Pattern:     fieldShape.Pattern,
			Value:       f.getValueForType(fieldShape.Type),
		}

		f.fields = append(f.fields, field)
		f.values[fieldName] = field.Value
	}
}

// getValueForType returns a default value for a given type.
func (f *ParamForm) getValueForType(shapeType string) interface{} {
	switch shapeType {
	case "string":
		return ""
	case "integer", "long":
		return 0
	case "boolean":
		return false
	case "list":
		return []interface{}{}
	case "map":
		return map[string]interface{}{}
	default:
		return ""
	}
}

// renderField renders a single form field.
func (f *ParamForm) renderField(field FormField, selected bool) string {
	var content strings.Builder

	// Field label
	label := field.Name
	if field.Required {
		label += " *"
	}
	if selected {
		label = f.styles.Highlight.Render(label)
	} else {
		label = f.styles.Body.Render(label)
	}
	content.WriteString(label + "\n")

	// Field description
	if field.Description != "" {
		desc := f.styles.Caption.Render(field.Description)
		content.WriteString("  " + desc + "\n")
	}

	// Field input
	input := f.renderFieldInput(field, selected)
	content.WriteString("  " + input + "\n")

	// Field error
	if field.Error != "" {
		errorText := f.styles.ErrorText.Render(field.Error)
		content.WriteString("  " + errorText + "\n")
	}

	return content.String()
}

// renderFieldInput renders the input for a specific field type.
func (f *ParamForm) renderFieldInput(field FormField, selected bool) string {
	switch field.Type {
	case "string":
		return f.renderStringInput(field, selected)
	case "integer", "long":
		return f.renderIntegerInput(field, selected)
	case "boolean":
		return f.renderBooleanInput(field, selected)
	case "list":
		return f.renderListInput(field, selected)
	default:
		return f.renderStringInput(field, selected)
	}
}

// renderStringInput renders a string input field.
func (f *ParamForm) renderStringInput(field FormField, selected bool) string {
	value := ""
	if field.Value != nil {
		value = fmt.Sprintf("%v", field.Value)
	}

	// Handle enum values
	if len(field.Enum) > 0 {
		return f.renderEnumInput(field, selected)
	}

	// Regular string input
	input := f.styles.Input.Render(fmt.Sprintf("[%s]", value))
	if selected {
		input = f.styles.Highlight.Render(input)
	}

	return input
}

// renderEnumInput renders an enum input field.
func (f *ParamForm) renderEnumInput(field FormField, selected bool) string {
	value := ""
	if field.Value != nil {
		value = fmt.Sprintf("%v", field.Value)
	}

	var options []string
	for _, option := range field.Enum {
		if option == value {
			option = "✓ " + option
		} else {
			option = "  " + option
		}
		options = append(options, option)
	}

	input := strings.Join(options, "\n")
	if selected {
		input = f.styles.Highlight.Render(input)
	}

	return input
}

// renderIntegerInput renders an integer input field.
func (f *ParamForm) renderIntegerInput(field FormField, selected bool) string {
	value := 0
	if field.Value != nil {
		if v, ok := field.Value.(int); ok {
			value = v
		}
	}

	input := f.styles.Input.Render(fmt.Sprintf("[%d]", value))
	if selected {
		input = f.styles.Highlight.Render(input)
	}

	return input
}

// renderBooleanInput renders a boolean input field.
func (f *ParamForm) renderBooleanInput(field FormField, selected bool) string {
	value := false
	if field.Value != nil {
		if v, ok := field.Value.(bool); ok {
			value = v
		}
	}

	text := "false"
	if value {
		text = "true"
	}

	input := f.styles.Input.Render(fmt.Sprintf("[%s]", text))
	if selected {
		input = f.styles.Highlight.Render(input)
	}

	return input
}

// renderListInput renders a list input field.
func (f *ParamForm) renderListInput(field FormField, selected bool) string {
	value := "[]"
	if field.Value != nil {
		if list, ok := field.Value.([]interface{}); ok {
			value = fmt.Sprintf("[%d items]", len(list))
		}
	}

	input := f.styles.Input.Render(fmt.Sprintf("[%s]", value))
	if selected {
		input = f.styles.Highlight.Render(input)
	}

	return input
}

// handleKeyPress handles keyboard input.
func (f *ParamForm) handleKeyPress(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "tab":
		f.nextField()
		return nil
	case "shift+tab":
		f.previousField()
		return nil
	case "enter":
		return f.submitForm()
	case "esc":
		return func() tea.Msg {
			return GoBackMsg{}
		}
	case "up", "k":
		f.previousField()
		return nil
	case "down", "j":
		f.nextField()
		return nil
	case "space":
		if f.currentField < len(f.fields) {
			field := &f.fields[f.currentField]
			if field.Type == "boolean" {
				field.Value = !field.Value.(bool)
				f.values[field.Name] = field.Value
			}
		}
		return nil
	}

	// Handle text input for current field
	if f.currentField < len(f.fields) {
		f.handleFieldInput(msg)
	}

	return nil
}

// nextField moves to the next field.
func (f *ParamForm) nextField() {
	if f.currentField < len(f.fields)-1 {
		f.currentField++
	}
}

// previousField moves to the previous field.
func (f *ParamForm) previousField() {
	if f.currentField > 0 {
		f.currentField--
	}
}

// handleFieldInput handles input for the current field.
func (f *ParamForm) handleFieldInput(msg tea.KeyMsg) {
	if f.currentField >= len(f.fields) {
		return
	}

	field := &f.fields[f.currentField]

	// Handle different input types
	switch field.Type {
	case "string":
		f.handleStringInput(field, msg)
	case "integer", "long":
		f.handleIntegerInput(field, msg)
	case "boolean":
		// Boolean is handled in handleKeyPress with space key
		return
	case "list":
		// List input is complex, for now just show placeholder
		return
	}
}

// handleStringInput handles string input.
func (f *ParamForm) handleStringInput(field *FormField, msg tea.KeyMsg) {
	key := msg.String()

	// Handle special keys
	switch key {
	case "backspace":
		if str, ok := field.Value.(string); ok && len(str) > 0 {
			field.Value = str[:len(str)-1]
		}
	case "ctrl+c":
		return
	default:
		// Add character if it's printable
		if len(key) == 1 && key >= " " && key <= "~" {
			if str, ok := field.Value.(string); ok {
				field.Value = str + key
			} else {
				field.Value = key
			}
		}
	}

	f.values[field.Name] = field.Value
}

// handleIntegerInput handles integer input.
func (f *ParamForm) handleIntegerInput(field *FormField, msg tea.KeyMsg) {
	key := msg.String()

	// Handle special keys
	switch key {
	case "backspace":
		if str, ok := field.Value.(string); ok && len(str) > 0 {
			field.Value = str[:len(str)-1]
		}
	case "ctrl+c":
		return
	default:
		// Add digit if it's a number
		if key >= "0" && key <= "9" {
			if str, ok := field.Value.(string); ok {
				field.Value = str + key
			} else {
				field.Value = key
			}
		}
	}

	// Convert to integer
	if str, ok := field.Value.(string); ok {
		if val, err := strconv.Atoi(str); err == nil {
			f.values[field.Name] = val
		}
	}
}

// submitForm submits the form and validates it.
func (f *ParamForm) submitForm() tea.Cmd {
	// Validate form
	if err := f.validateForm(); err != nil {
		f.validationErr = err
		return nil
	}

	// Clear validation error
	f.validationErr = nil

	// Send form submitted message
	return func() tea.Msg {
		return FormSubmittedMsg{
			Values: f.values,
		}
	}
}

// validateForm validates the form data.
func (f *ParamForm) validateForm() error {
	// Check required fields
	for _, field := range f.fields {
		if field.Required {
			value := f.values[field.Name]
			if value == nil || value == "" || value == 0 {
				return fmt.Errorf("field %s is required", field.Name)
			}
		}

		// Type-specific validation
		if err := f.validateField(field); err != nil {
			return err
		}
	}

	return nil
}

// validateField validates a specific field.
func (f *ParamForm) validateField(field FormField) error {
	value := f.values[field.Name]

	// Skip validation for empty optional fields
	if !field.Required && (value == nil || value == "") {
		return nil
	}

	switch field.Type {
	case "string":
		return f.validateStringField(field, value)
	case "integer", "long":
		return f.validateIntegerField(field, value)
	case "boolean":
		return f.validateBooleanField(field, value)
	case "list":
		return f.validateListField(field, value)
	}

	return nil
}

// validateStringField validates a string field.
func (f *ParamForm) validateStringField(field FormField, value interface{}) error {
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("field %s must be a string", field.Name)
	}

	// Check min/max length
	if field.Min != nil && len(str) < *field.Min {
		return fmt.Errorf("field %s must be at least %d characters", field.Name, *field.Min)
	}
	if field.Max != nil && len(str) > *field.Max {
		return fmt.Errorf("field %s must be at most %d characters", field.Name, *field.Max)
	}

	// Check pattern
	if field.Pattern != "" {
		// Simple pattern matching - in a real implementation, use regexp
		if !strings.Contains(str, field.Pattern) {
			return fmt.Errorf("field %s does not match required pattern", field.Name)
		}
	}

	return nil
}

// validateIntegerField validates an integer field.
func (f *ParamForm) validateIntegerField(field FormField, value interface{}) error {
	var intVal int
	switch v := value.(type) {
	case int:
		intVal = v
	case string:
		var err error
		intVal, err = strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("field %s must be a valid integer", field.Name)
		}
	default:
		return fmt.Errorf("field %s must be an integer", field.Name)
	}

	// Check min/max values
	if field.Min != nil && intVal < *field.Min {
		return fmt.Errorf("field %s must be at least %d", field.Name, *field.Min)
	}
	if field.Max != nil && intVal > *field.Max {
		return fmt.Errorf("field %s must be at most %d", field.Name, *field.Max)
	}

	return nil
}

// validateBooleanField validates a boolean field.
func (f *ParamForm) validateBooleanField(field FormField, value interface{}) error {
	_, ok := value.(bool)
	if !ok {
		return fmt.Errorf("field %s must be a boolean", field.Name)
	}
	return nil
}

// validateListField validates a list field.
func (f *ParamForm) validateListField(field FormField, value interface{}) error {
	_, ok := value.([]interface{})
	if !ok {
		return fmt.Errorf("field %s must be a list", field.Name)
	}
	return nil
}

// GetValues returns the current form values.
func (f *ParamForm) GetValues() map[string]interface{} {
	return f.values
}

// SetValue sets a value for a specific field.
func (f *ParamForm) SetValue(fieldName string, value interface{}) {
	f.values[fieldName] = value

	// Update the field in the fields slice
	for i := range f.fields {
		if f.fields[i].Name == fieldName {
			f.fields[i].Value = value
			break
		}
	}
}

// IsValid returns true if the form is valid.
func (f *ParamForm) IsValid() bool {
	return f.validateForm() == nil
}

// GetErrors returns the current validation errors.
func (f *ParamForm) GetErrors() map[string]string {
	return f.errors
}
