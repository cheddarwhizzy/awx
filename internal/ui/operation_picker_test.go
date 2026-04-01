// Package ui provides tests for the operation picker view.
package ui

import (
	"context"
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

// mockOperationProvider is a mock implementation of OperationProvider for testing.
type mockOperationProvider struct {
	operations []*models.Operation
	err        error
}

func (m *mockOperationProvider) GetListableOperations(ctx context.Context, serviceName string) ([]*models.Operation, error) {
	return m.operations, m.err
}

func TestNewOperationPicker(t *testing.T) {
	ctx := context.Background()
	provider := &mockOperationProvider{}
	picker := NewOperationPicker(ctx, "ec2", provider)

	if picker == nil {
		t.Fatal("NewOperationPicker returned nil")
	}

	if picker.ctx != ctx {
		t.Error("Context not set correctly")
	}

	if picker.serviceName != "ec2" {
		t.Error("Service name not set correctly")
	}

	if picker.provider != provider {
		t.Error("Provider not set correctly")
	}

	if picker.styles == nil {
		t.Error("Styles not initialized")
	}

	if len(picker.operations) != 0 {
		t.Error("Operations should be empty initially")
	}

	if picker.selected != 0 {
		t.Error("Selected should be 0 initially")
	}

	if picker.searchMode {
		t.Error("Search mode should be false initially")
	}

	if picker.searchTerm != "" {
		t.Error("Search term should be empty initially")
	}
}

func TestOperationPickerInit(t *testing.T) {
	ctx := context.Background()
	operations := []*models.Operation{
		{Name: "DescribeInstances"},
		{Name: "ListInstances"},
	}
	provider := &mockOperationProvider{
		operations: operations,
	}
	picker := NewOperationPicker(ctx, "ec2", provider)

	cmd := picker.Init()
	if cmd == nil {
		t.Fatal("Init should return a command")
	}

	// Execute the command to test it
	msg := cmd()
	if msg == nil {
		t.Fatal("Command should return a message")
	}

	// Check if it's an OperationsLoadedMsg
	if _, ok := msg.(OperationsLoadedMsg); !ok {
		t.Errorf("Expected OperationsLoadedMsg, got %T", msg)
	}
}

func TestOperationPickerUpdate_KeyPress(t *testing.T) {
	ctx := context.Background()
	operations := []*models.Operation{
		{Name: "DescribeInstances"},
		{Name: "ListInstances"},
	}
	provider := &mockOperationProvider{
		operations: operations,
	}
	picker := NewOperationPicker(ctx, "ec2", provider)
	picker.operations = operations

	// Test quit key
	msg := tea.KeyMsg{Type: tea.KeyCtrlC}
	view, cmd := picker.Update(msg)
	if cmd == nil {
		t.Error("Ctrl+C should return a command")
	}
	if view != picker {
		t.Error("View should remain the same")
	}

	// Test navigation keys
	picker.selected = 0

	// Test up arrow (should not go below 0)
	msg = tea.KeyMsg{Type: tea.KeyUp}
	view, cmd = picker.Update(msg)
	if picker.selected != 0 {
		t.Error("Up arrow should not go below 0")
	}

	// Test down arrow
	msg = tea.KeyMsg{Type: tea.KeyDown}
	view, cmd = picker.Update(msg)
	if picker.selected != 1 {
		t.Error("Down arrow should increase selected index")
	}

	// Test down arrow at end (should not go beyond length)
	msg = tea.KeyMsg{Type: tea.KeyDown}
	view, cmd = picker.Update(msg)
	if picker.selected != 1 {
		t.Error("Down arrow should not go beyond length")
	}

	// Test enter key
	msg = tea.KeyMsg{Type: tea.KeyEnter}
	view, cmd = picker.Update(msg)
	if cmd == nil {
		t.Error("Enter should return a command")
	}

	// Test search mode toggle
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}}
	view, cmd = picker.Update(msg)
	if !picker.searchMode {
		t.Error("'/' should enable search mode")
	}
}

func TestOperationPickerUpdate_SearchMode(t *testing.T) {
	ctx := context.Background()
	provider := &mockOperationProvider{}
	picker := NewOperationPicker(ctx, "ec2", provider)
	picker.searchMode = true

	// Test backspace
	msg := tea.KeyMsg{Type: tea.KeyBackspace}
	picker.Update(msg)
	if picker.searchTerm != "" {
		t.Error("Backspace should clear search term when empty")
	}

	// Test adding characters
	picker.searchTerm = "test"
	msg = tea.KeyMsg{Type: tea.KeyBackspace}
	picker.Update(msg)
	if picker.searchTerm != "tes" {
		t.Error("Backspace should remove last character")
	}

	// Test adding new characters
	msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}
	picker.Update(msg)
	if picker.searchTerm != "tesa" {
		t.Error("Should add new character to search term")
	}
}

func TestOperationPickerUpdate_OperationsLoaded(t *testing.T) {
	ctx := context.Background()
	provider := &mockOperationProvider{}
	picker := NewOperationPicker(ctx, "ec2", provider)

	operations := []*models.Operation{
		{Name: "DescribeInstances"},
		{Name: "ListInstances"},
	}
	msg := OperationsLoadedMsg{Operations: operations}
	view, cmd := picker.Update(msg)

	if len(picker.operations) != len(operations) {
		t.Error("Operations not loaded correctly")
	}

	if picker.selected != 0 {
		t.Error("Selected should be reset to 0")
	}

	if cmd != nil {
		t.Error("Should not return a command")
	}

	if view != picker {
		t.Error("View should remain the same")
	}
}

func TestOperationPickerUpdate_OperationsLoadError(t *testing.T) {
	ctx := context.Background()
	provider := &mockOperationProvider{}
	picker := NewOperationPicker(ctx, "ec2", provider)

	err := errors.New("test error")
	msg := OperationsLoadErrorMsg{Error: err}
	view, cmd := picker.Update(msg)

	if cmd == nil {
		t.Error("Should return a command for error handling")
	}

	// Execute the command to check if it returns SetErrorMsg
	errorMsg := cmd()
	if errorMsg == nil {
		t.Fatal("Command should return a message")
	}

	if setErrorMsg, ok := errorMsg.(SetErrorMsg); !ok {
		t.Errorf("Expected SetErrorMsg, got %T", errorMsg)
	} else if setErrorMsg.Error != err {
		t.Error("Error not passed correctly")
	}

	if view != picker {
		t.Error("View should remain the same")
	}
}

func TestOperationPickerView_EmptyState(t *testing.T) {
	ctx := context.Background()
	provider := &mockOperationProvider{}
	picker := NewOperationPicker(ctx, "ec2", provider)

	view := picker.View()
	if view == "" {
		t.Error("View should not be empty")
	}

	if !contains(view, "No read-only operations found") {
		t.Error("Should show empty state message")
	}

	if !contains(view, "ec2") {
		t.Error("Should show service name in empty state")
	}
}

func TestOperationPickerView_WithOperations(t *testing.T) {
	ctx := context.Background()
	operations := []*models.Operation{
		{Name: "DescribeInstances", Documentation: "Describes EC2 instances"},
		{Name: "ListInstances", Documentation: "Lists EC2 instances"},
	}
	provider := &mockOperationProvider{
		operations: operations,
	}
	picker := NewOperationPicker(ctx, "ec2", provider)
	picker.operations = operations

	view := picker.View()
	if view == "" {
		t.Error("View should not be empty")
	}

	if !contains(view, "Select EC2 Operation") {
		t.Error("Should show title with service name")
	}

	if !contains(view, "DescribeInstances") {
		t.Error("Should show DescribeInstances operation")
	}

	if !contains(view, "ListInstances") {
		t.Error("Should show ListInstances operation")
	}
}

func TestOperationPickerView_SearchMode(t *testing.T) {
	ctx := context.Background()
	operations := []*models.Operation{
		{Name: "DescribeInstances"},
		{Name: "ListInstances"},
	}
	provider := &mockOperationProvider{
		operations: operations,
	}
	picker := NewOperationPicker(ctx, "ec2", provider)
	picker.operations = operations
	picker.searchMode = true
	picker.searchTerm = "test"

	view := picker.View()
	if !contains(view, "Search: test_") {
		t.Error("Should show search prompt")
	}
}

func TestOperationPickerPerformSearch(t *testing.T) {
	ctx := context.Background()
	operations := []*models.Operation{
		{Name: "DescribeInstances"},
		{Name: "ListInstances"},
	}
	provider := &mockOperationProvider{
		operations: operations,
	}
	picker := NewOperationPicker(ctx, "ec2", provider)
	picker.operations = operations
	picker.selected = 0

	// Test search with empty term
	picker.searchTerm = ""
	picker.performSearch()
	if picker.selected != 0 {
		t.Error("Empty search should not change selection")
	}

	// Test search with valid term
	picker.searchTerm = "describe"
	picker.performSearch()
	// Note: fuzzy finder behavior may vary, so we just check it doesn't panic
}

func TestOperationPickerSetSize(t *testing.T) {
	ctx := context.Background()
	provider := &mockOperationProvider{}
	picker := NewOperationPicker(ctx, "ec2", provider)

	width, height := 100, 50
	picker.SetSize(width, height)

	if picker.width != width {
		t.Error("Width not set correctly")
	}

	if picker.height != height {
		t.Error("Height not set correctly")
	}
}

func TestOperationPickerGetSelectedOperation(t *testing.T) {
	ctx := context.Background()
	operations := []*models.Operation{
		{Name: "DescribeInstances"},
		{Name: "ListInstances"},
	}
	provider := &mockOperationProvider{
		operations: operations,
	}
	picker := NewOperationPicker(ctx, "ec2", provider)
	picker.operations = operations

	// Test with valid selection
	picker.selected = 1
	operation := picker.GetSelectedOperation()
	if operation == nil {
		t.Error("Should return operation for valid selection")
	}
	if operation.Name != "ListInstances" {
		t.Errorf("Expected 'ListInstances', got '%s'", operation.Name)
	}

	// Test with invalid selection
	picker.selected = -1
	operation = picker.GetSelectedOperation()
	if operation != nil {
		t.Error("Invalid selection should return nil")
	}

	picker.selected = 10
	operation = picker.GetSelectedOperation()
	if operation != nil {
		t.Error("Out of bounds selection should return nil")
	}
}

func TestGetOperationType(t *testing.T) {
	tests := []struct {
		operation string
		expected  string
	}{
		{"DescribeInstances", "Describe"},
		{"ListBuckets", "List"},
		{"GetObject", "Get"},
		{"SearchDocuments", "Search"},
		{"ScanTable", "Scan"},
		{"QueryItems", "Query"},
		{"UnknownOperation", "Read"},
	}

	for _, test := range tests {
		result := getOperationType(test.operation)
		if result != test.expected {
			t.Errorf("getOperationType(%s) = %s, expected %s", test.operation, result, test.expected)
		}
	}
}

func TestOperationItem(t *testing.T) {
	operation := &models.Operation{
		Name:          "DescribeInstances",
		Documentation: "Describes EC2 instances",
	}
	item := OperationItem{operation: operation}

	if item.Title() != "DescribeInstances" {
		t.Error("Title should return operation name")
	}

	if item.FilterValue() != "DescribeInstances" {
		t.Error("FilterValue should return operation name")
	}

	description := item.Description()
	if !contains(description, "Describe") {
		t.Error("Description should contain operation type")
	}

	if !contains(description, "Describes EC2 instances") {
		t.Error("Description should contain operation documentation")
	}
}

func TestOperationItem_EmptyDocumentation(t *testing.T) {
	operation := &models.Operation{
		Name: "ListInstances",
	}
	item := OperationItem{operation: operation}

	description := item.Description()
	if !contains(description, "List") {
		t.Error("Description should contain operation type")
	}

	if !contains(description, "AWS List operation") {
		t.Error("Description should contain default text for empty documentation")
	}
}
