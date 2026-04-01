// Package ui provides tests for the service picker view.
package ui

import (
	"context"
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// mockServiceProvider is a mock implementation of ServiceProvider for testing.
type mockServiceProvider struct {
	services []string
	err      error
}

func (m *mockServiceProvider) GetAvailableServices(ctx context.Context) ([]string, error) {
	return m.services, m.err
}

func TestNewServicePicker(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{}
	picker := NewServicePicker(ctx, provider)

	if picker == nil {
		t.Fatal("NewServicePicker returned nil")
	}

	if picker.ctx != ctx {
		t.Error("Context not set correctly")
	}

	if picker.registry != provider {
		t.Error("Registry not set correctly")
	}

	if picker.styles == nil {
		t.Error("Styles not initialized")
	}

	if len(picker.services) != 0 {
		t.Error("Services should be empty initially")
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

func TestServicePickerInit(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{
		services: []string{"ec2", "s3", "lambda"},
	}
	picker := NewServicePicker(ctx, provider)

	cmd := picker.Init()
	if cmd == nil {
		t.Fatal("Init should return a command")
	}

	// Execute the command to test it
	msg := cmd()
	if msg == nil {
		t.Fatal("Command should return a message")
	}

	// Check if it's a ServicesLoadedMsg
	if _, ok := msg.(ServicesLoadedMsg); !ok {
		t.Errorf("Expected ServicesLoadedMsg, got %T", msg)
	}
}

func TestServicePickerUpdate_KeyPress(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{
		services: []string{"ec2", "s3", "lambda"},
	}
	picker := NewServicePicker(ctx, provider)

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
	picker.services = []string{"ec2", "s3", "lambda"}
	picker.selected = 1

	// Test up arrow
	msg = tea.KeyMsg{Type: tea.KeyUp}
	view, cmd = picker.Update(msg)
	if picker.selected != 0 {
		t.Error("Up arrow should decrease selected index")
	}

	// Test down arrow
	msg = tea.KeyMsg{Type: tea.KeyDown}
	view, cmd = picker.Update(msg)
	if picker.selected != 1 {
		t.Error("Down arrow should increase selected index")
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

func TestServicePickerUpdate_SearchMode(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{
		services: []string{"ec2", "s3", "lambda"},
	}
	picker := NewServicePicker(ctx, provider)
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

func TestServicePickerUpdate_ServicesLoaded(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{}
	picker := NewServicePicker(ctx, provider)

	services := []string{"ec2", "s3", "lambda"}
	msg := ServicesLoadedMsg{Services: services}
	view, cmd := picker.Update(msg)

	if len(picker.services) != len(services) {
		t.Error("Services not loaded correctly")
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

func TestServicePickerUpdate_ServicesLoadError(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{}
	picker := NewServicePicker(ctx, provider)

	err := errors.New("test error")
	msg := ServicesLoadErrorMsg{Error: err}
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

func TestServicePickerView_EmptyState(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{}
	picker := NewServicePicker(ctx, provider)

	view := picker.View()
	if view == "" {
		t.Error("View should not be empty")
	}

	if !contains(view, "No AWS services found") {
		t.Error("Should show empty state message")
	}
}

func TestServicePickerView_WithServices(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{
		services: []string{"ec2", "s3", "lambda"},
	}
	picker := NewServicePicker(ctx, provider)
	picker.services = []string{"ec2", "s3", "lambda"}

	view := picker.View()
	if view == "" {
		t.Error("View should not be empty")
	}

	if !contains(view, "Select AWS Service") {
		t.Error("Should show title")
	}

	if !contains(view, "ec2") {
		t.Error("Should show ec2 service")
	}

	if !contains(view, "s3") {
		t.Error("Should show s3 service")
	}

	if !contains(view, "lambda") {
		t.Error("Should show lambda service")
	}
}

func TestServicePickerView_SearchMode(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{
		services: []string{"ec2", "s3", "lambda"},
	}
	picker := NewServicePicker(ctx, provider)
	picker.services = []string{"ec2", "s3", "lambda"}
	picker.searchMode = true
	picker.searchTerm = "test"

	view := picker.View()
	if !contains(view, "Search: test_") {
		t.Error("Should show search prompt")
	}
}

func TestServicePickerPerformSearch(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{
		services: []string{"ec2", "s3", "lambda"},
	}
	picker := NewServicePicker(ctx, provider)
	picker.services = []string{"ec2", "s3", "lambda"}
	picker.selected = 0

	// Test search with empty term
	picker.searchTerm = ""
	picker.performSearch()
	if picker.selected != 0 {
		t.Error("Empty search should not change selection")
	}

	// Test search with valid term
	picker.searchTerm = "ec2"
	picker.performSearch()
	// Note: fuzzy finder behavior may vary, so we just check it doesn't panic
}

func TestServicePickerSetSize(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{}
	picker := NewServicePicker(ctx, provider)

	width, height := 100, 50
	picker.SetSize(width, height)

	if picker.width != width {
		t.Error("Width not set correctly")
	}

	if picker.height != height {
		t.Error("Height not set correctly")
	}
}

func TestServicePickerGetSelectedService(t *testing.T) {
	ctx := context.Background()
	provider := &mockServiceProvider{
		services: []string{"ec2", "s3", "lambda"},
	}
	picker := NewServicePicker(ctx, provider)
	picker.services = []string{"ec2", "s3", "lambda"}

	// Test with valid selection
	picker.selected = 1
	service := picker.GetSelectedService()
	if service != "s3" {
		t.Errorf("Expected 's3', got '%s'", service)
	}

	// Test with invalid selection
	picker.selected = -1
	service = picker.GetSelectedService()
	if service != "" {
		t.Error("Invalid selection should return empty string")
	}

	picker.selected = 10
	service = picker.GetSelectedService()
	if service != "" {
		t.Error("Out of bounds selection should return empty string")
	}
}

func TestGetServiceCategory(t *testing.T) {
	tests := []struct {
		service  string
		expected string
	}{
		{"ec2", "Compute"},
		{"s3", "Storage"},
		{"rds", "Database"},
		{"vpc", "Networking"},
		{"iam", "Security"},
		{"cloudwatch", "Management"},
		{"kinesis", "Analytics"},
		{"sagemaker", "AI/ML"},
		{"codecommit", "Developer Tools"},
		{"dms", "Migration"},
		{"unknown", "Other"},
	}

	for _, test := range tests {
		result := getServiceCategory(test.service)
		if result != test.expected {
			t.Errorf("getServiceCategory(%s) = %s, expected %s", test.service, result, test.expected)
		}
	}
}

func TestServiceItem(t *testing.T) {
	item := ServiceItem{service: "ec2"}

	if item.Title() != "ec2" {
		t.Error("Title should return service name")
	}

	if item.FilterValue() != "ec2" {
		t.Error("FilterValue should return service name")
	}

	description := item.Description()
	if !contains(description, "ec2") {
		t.Error("Description should contain service name")
	}

	if !contains(description, "Compute") {
		t.Error("Description should contain category")
	}
}
