package ui

import (
	"context"
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// mockRegionProvider is a mock implementation of RegionProvider for testing.
type mockRegionProvider struct {
	regions []string
	err     error
}

func (m *mockRegionProvider) GetAvailableRegions(ctx context.Context) ([]string, error) {
	return m.regions, m.err
}

func TestNewRegionPicker(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{
		regions: []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	picker := NewRegionPicker(ctx, provider)

	if picker.ctx != ctx {
		t.Errorf("Expected ctx to be set, got %v", picker.ctx)
	}

	if picker.executor != provider {
		t.Errorf("Expected executor to be set, got %v", picker.executor)
	}

	if picker.styles == nil {
		t.Error("Expected styles to be initialized")
	}

	if picker.width != 80 {
		t.Errorf("Expected default width to be 80, got %d", picker.width)
	}

	if picker.height != 24 {
		t.Errorf("Expected default height to be 24, got %d", picker.height)
	}
}

func TestRegionPicker_Init(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{
		regions: []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	picker := NewRegionPicker(ctx, provider)
	cmd := picker.Init()

	if cmd == nil {
		t.Error("Expected Init to return a command")
	}

	// Execute the command to test it
	msg := cmd()
	if msg == nil {
		t.Error("Expected command to return a message")
	}

	switch msg := msg.(type) {
	case RegionLoadedMsg:
		if len(msg.Regions) != 3 {
			t.Errorf("Expected 3 regions, got %d", len(msg.Regions))
		}
		expected := []string{"us-east-1", "us-west-2", "eu-west-1"}
		for i, region := range msg.Regions {
			if region != expected[i] {
				t.Errorf("Expected region %d to be %s, got %s", i, expected[i], region)
			}
		}
	default:
		t.Errorf("Expected RegionLoadedMsg, got %T", msg)
	}
}

func TestRegionPicker_Init_Error(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{
		err: errors.New("failed to load regions"),
	}

	picker := NewRegionPicker(ctx, provider)
	cmd := picker.Init()

	// Execute the command to test it
	msg := cmd()
	if msg == nil {
		t.Error("Expected command to return a message")
	}

	switch msg := msg.(type) {
	case RegionLoadErrorMsg:
		if msg.Error == nil {
			t.Error("Expected error to be set")
		}
		if msg.Error.Error() != "failed to load regions" {
			t.Errorf("Expected error message 'failed to load regions', got %s", msg.Error.Error())
		}
	default:
		t.Errorf("Expected RegionLoadErrorMsg, got %T", msg)
	}
}

func TestRegionPicker_Update_KeyNavigation(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{
		regions: []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	picker := NewRegionPicker(ctx, provider)
	picker.regions = []string{"us-east-1", "us-west-2", "eu-west-1"}
	picker.selected = 1

	// Test up arrow
	view, cmd := picker.Update(tea.KeyMsg{Type: tea.KeyUp})
	if picker.selected != 0 {
		t.Errorf("Expected selected to be 0 after up arrow, got %d", picker.selected)
	}
	if cmd != nil {
		t.Error("Expected no command for up arrow")
	}

	// Test down arrow
	view, cmd = picker.Update(tea.KeyMsg{Type: tea.KeyDown})
	if picker.selected != 1 {
		t.Errorf("Expected selected to be 1 after down arrow, got %d", picker.selected)
	}
	if cmd != nil {
		t.Error("Expected no command for down arrow")
	}

	// Test 'g' (go to top)
	view, cmd = picker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	if picker.selected != 0 {
		t.Errorf("Expected selected to be 0 after 'g', got %d", picker.selected)
	}

	// Test 'G' (go to bottom)
	view, cmd = picker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	if picker.selected != 2 {
		t.Errorf("Expected selected to be 2 after 'G', got %d", picker.selected)
	}

	_ = view // Avoid unused variable warning
}

func TestRegionPicker_Update_Enter(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{
		regions: []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	picker := NewRegionPicker(ctx, provider)
	picker.regions = []string{"us-east-1", "us-west-2", "eu-west-1"}
	picker.selected = 1

	view, cmd := picker.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if cmd == nil {
		t.Error("Expected command for enter key")
	}

	// Execute the command to test it
	msg := cmd()
	if msg == nil {
		t.Error("Expected command to return a message")
	}

	switch msg := msg.(type) {
	case SetRegionMsg:
		if msg.Region != "us-west-2" {
			t.Errorf("Expected selected region to be 'us-west-2', got %s", msg.Region)
		}
	default:
		t.Errorf("Expected SetRegionMsg, got %T", msg)
	}

	_ = view // Avoid unused variable warning
}

func TestRegionPicker_Update_SearchMode(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{
		regions: []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	picker := NewRegionPicker(ctx, provider)
	picker.regions = []string{"us-east-1", "us-west-2", "eu-west-1"}

	// Test entering search mode
	view, cmd := picker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if !picker.searchMode {
		t.Error("Expected search mode to be enabled")
	}
	if cmd != nil {
		t.Error("Expected no command for search mode toggle")
	}

	// Test search input
	view, cmd = picker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if picker.searchTerm != "u" {
		t.Errorf("Expected search term to be 'u', got %s", picker.searchTerm)
	}

	// Test search completion
	view, cmd = picker.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if picker.searchMode {
		t.Error("Expected search mode to be disabled after enter")
	}
	if picker.searchTerm != "" {
		t.Errorf("Expected search term to be cleared, got %s", picker.searchTerm)
	}

	_ = view // Avoid unused variable warning
}

func TestRegionPicker_Update_RegionLoaded(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{}

	picker := NewRegionPicker(ctx, provider)

	msg := RegionLoadedMsg{Regions: []string{"us-east-1", "us-west-2", "eu-west-1"}}
	view, cmd := picker.Update(msg)

	if len(picker.regions) != 3 {
		t.Errorf("Expected 3 regions to be loaded, got %d", len(picker.regions))
	}

	if picker.selected != 0 {
		t.Errorf("Expected selected to be 0, got %d", picker.selected)
	}

	if cmd != nil {
		t.Error("Expected no command for region loaded message")
	}

	_ = view // Avoid unused variable warning
}

func TestRegionPicker_Update_RegionLoadError(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{}

	picker := NewRegionPicker(ctx, provider)

	msg := RegionLoadErrorMsg{Error: errors.New("test error")}
	view, cmd := picker.Update(msg)

	if cmd == nil {
		t.Error("Expected command for region load error")
	}

	// Execute the command to test it
	errorMsg := cmd()
	if errorMsg == nil {
		t.Error("Expected command to return a message")
	}

	switch errorMsg := errorMsg.(type) {
	case SetErrorMsg:
		if errorMsg.Error == nil {
			t.Error("Expected error to be set")
		}
		if errorMsg.Error.Error() != "test error" {
			t.Errorf("Expected error message 'test error', got %s", errorMsg.Error.Error())
		}
	default:
		t.Errorf("Expected SetErrorMsg, got %T", errorMsg)
	}

	_ = view // Avoid unused variable warning
}

func TestRegionPicker_View_EmptyState(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{}

	picker := NewRegionPicker(ctx, provider)
	picker.regions = []string{}

	view := picker.View()

	if view == "" {
		t.Error("Expected view to not be empty")
	}

	// Check that it contains error message
	if !contains(view, "No AWS regions found") {
		t.Error("Expected view to contain 'No AWS regions found'")
	}
}

func TestRegionPicker_View_WithRegions(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{}

	picker := NewRegionPicker(ctx, provider)
	picker.regions = []string{"us-east-1", "us-west-2", "eu-west-1"}
	picker.selected = 1

	view := picker.View()

	if view == "" {
		t.Error("Expected view to not be empty")
	}

	// Check that it contains the title
	if !contains(view, "Select AWS Region") {
		t.Error("Expected view to contain 'Select AWS Region'")
	}

	// Check that it contains the regions
	if !contains(view, "us-east-1") {
		t.Error("Expected view to contain 'us-east-1' region")
	}
	if !contains(view, "us-west-2") {
		t.Error("Expected view to contain 'us-west-2' region")
	}
	if !contains(view, "eu-west-1") {
		t.Error("Expected view to contain 'eu-west-1' region")
	}
}

func TestRegionPicker_View_SearchMode(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{}

	picker := NewRegionPicker(ctx, provider)
	picker.regions = []string{"us-east-1", "us-west-2", "eu-west-1"}
	picker.searchMode = true
	picker.searchTerm = "us"

	view := picker.View()

	if view == "" {
		t.Error("Expected view to not be empty")
	}

	// Check that it contains search prompt
	if !contains(view, "Search: us_") {
		t.Error("Expected view to contain search prompt")
	}
}

func TestRegionPicker_GetRegionDescription(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{}

	picker := NewRegionPicker(ctx, provider)

	// Test known regions
	testCases := []struct {
		region   string
		expected string
	}{
		{"us-east-1", "US East (N. Virginia)"},
		{"us-west-2", "US West (Oregon)"},
		{"eu-west-1", "Europe (Ireland)"},
		{"ap-southeast-1", "Asia Pacific (Singapore)"},
		{"unknown-region", ""},
	}

	for _, tc := range testCases {
		desc := picker.getRegionDescription(tc.region)
		if desc != tc.expected {
			t.Errorf("Expected description for %s to be '%s', got '%s'", tc.region, tc.expected, desc)
		}
	}
}

func TestRegionPicker_SetSize(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{}

	picker := NewRegionPicker(ctx, provider)
	picker.SetSize(100, 30)

	if picker.width != 100 {
		t.Errorf("Expected width to be 100, got %d", picker.width)
	}

	if picker.height != 30 {
		t.Errorf("Expected height to be 30, got %d", picker.height)
	}
}

func TestRegionPicker_GetSelectedRegion(t *testing.T) {
	ctx := context.Background()
	provider := &mockRegionProvider{}

	picker := NewRegionPicker(ctx, provider)
	picker.regions = []string{"us-east-1", "us-west-2", "eu-west-1"}
	picker.selected = 1

	selected := picker.GetSelectedRegion()
	if selected != "us-west-2" {
		t.Errorf("Expected selected region to be 'us-west-2', got %s", selected)
	}

	// Test with invalid selection
	picker.selected = -1
	selected = picker.GetSelectedRegion()
	if selected != "" {
		t.Errorf("Expected selected region to be empty for invalid selection, got %s", selected)
	}
}

func TestRegionItem(t *testing.T) {
	item := RegionItem{region: "us-east-1"}

	if item.Title() != "us-east-1" {
		t.Errorf("Expected title to be 'us-east-1', got %s", item.Title())
	}

	expectedDesc := "AWS Region: us-east-1"
	if item.Description() != expectedDesc {
		t.Errorf("Expected description to be '%s', got %s", expectedDesc, item.Description())
	}

	if item.FilterValue() != "us-east-1" {
		t.Errorf("Expected filter value to be 'us-east-1', got %s", item.FilterValue())
	}
}
