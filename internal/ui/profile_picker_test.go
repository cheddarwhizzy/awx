package ui

import (
	"context"
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// mockProfileProvider is a mock implementation of ProfileProvider for testing.
type mockProfileProvider struct {
	profiles []string
	err      error
}

func (m *mockProfileProvider) GetAvailableProfiles(ctx context.Context) ([]string, error) {
	return m.profiles, m.err
}

func TestNewProfilePicker(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{
		profiles: []string{"default", "dev", "prod"},
	}

	picker := NewProfilePicker(ctx, provider)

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

func TestProfilePicker_Init(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{
		profiles: []string{"default", "dev", "prod"},
	}

	picker := NewProfilePicker(ctx, provider)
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
	case ProfileLoadedMsg:
		if len(msg.Profiles) != 3 {
			t.Errorf("Expected 3 profiles, got %d", len(msg.Profiles))
		}
		expected := []string{"default", "dev", "prod"}
		for i, profile := range msg.Profiles {
			if profile != expected[i] {
				t.Errorf("Expected profile %d to be %s, got %s", i, expected[i], profile)
			}
		}
	default:
		t.Errorf("Expected ProfileLoadedMsg, got %T", msg)
	}
}

func TestProfilePicker_Init_Error(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{
		err: errors.New("failed to load profiles"),
	}

	picker := NewProfilePicker(ctx, provider)
	cmd := picker.Init()

	// Execute the command to test it
	msg := cmd()
	if msg == nil {
		t.Error("Expected command to return a message")
	}

	switch msg := msg.(type) {
	case ProfileLoadErrorMsg:
		if msg.Error == nil {
			t.Error("Expected error to be set")
		}
		if msg.Error.Error() != "failed to load profiles" {
			t.Errorf("Expected error message 'failed to load profiles', got %s", msg.Error.Error())
		}
	default:
		t.Errorf("Expected ProfileLoadErrorMsg, got %T", msg)
	}
}

func TestProfilePicker_Update_KeyNavigation(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{
		profiles: []string{"default", "dev", "prod"},
	}

	picker := NewProfilePicker(ctx, provider)
	picker.profiles = []string{"default", "dev", "prod"}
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

func TestProfilePicker_Update_Enter(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{
		profiles: []string{"default", "dev", "prod"},
	}

	picker := NewProfilePicker(ctx, provider)
	picker.profiles = []string{"default", "dev", "prod"}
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
	case SetProfileMsg:
		if msg.Profile != "dev" {
			t.Errorf("Expected selected profile to be 'dev', got %s", msg.Profile)
		}
	default:
		t.Errorf("Expected SetProfileMsg, got %T", msg)
	}

	_ = view // Avoid unused variable warning
}

func TestProfilePicker_Update_SearchMode(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{
		profiles: []string{"default", "dev", "prod"},
	}

	picker := NewProfilePicker(ctx, provider)
	picker.profiles = []string{"default", "dev", "prod"}

	// Test entering search mode
	view, cmd := picker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if !picker.searchMode {
		t.Error("Expected search mode to be enabled")
	}
	if cmd != nil {
		t.Error("Expected no command for search mode toggle")
	}

	// Test search input
	view, cmd = picker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if picker.searchTerm != "d" {
		t.Errorf("Expected search term to be 'd', got %s", picker.searchTerm)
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

func TestProfilePicker_Update_ProfileLoaded(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{}

	picker := NewProfilePicker(ctx, provider)

	msg := ProfileLoadedMsg{Profiles: []string{"default", "dev", "prod"}}
	view, cmd := picker.Update(msg)

	if len(picker.profiles) != 3 {
		t.Errorf("Expected 3 profiles to be loaded, got %d", len(picker.profiles))
	}

	if picker.selected != 0 {
		t.Errorf("Expected selected to be 0, got %d", picker.selected)
	}

	if cmd != nil {
		t.Error("Expected no command for profile loaded message")
	}

	_ = view // Avoid unused variable warning
}

func TestProfilePicker_Update_ProfileLoadError(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{}

	picker := NewProfilePicker(ctx, provider)

	msg := ProfileLoadErrorMsg{Error: errors.New("test error")}
	view, cmd := picker.Update(msg)

	if cmd == nil {
		t.Error("Expected command for profile load error")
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

func TestProfilePicker_View_EmptyState(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{}

	picker := NewProfilePicker(ctx, provider)
	picker.profiles = []string{}

	view := picker.View()

	if view == "" {
		t.Error("Expected view to not be empty")
	}

	// Check that it contains error message
	if !contains(view, "No AWS profiles found") {
		t.Error("Expected view to contain 'No AWS profiles found'")
	}
}

func TestProfilePicker_View_WithProfiles(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{}

	picker := NewProfilePicker(ctx, provider)
	picker.profiles = []string{"default", "dev", "prod"}
	picker.selected = 1

	view := picker.View()

	if view == "" {
		t.Error("Expected view to not be empty")
	}

	// Check that it contains the title
	if !contains(view, "Select AWS Profile") {
		t.Error("Expected view to contain 'Select AWS Profile'")
	}

	// Check that it contains the profiles
	if !contains(view, "default") {
		t.Error("Expected view to contain 'default' profile")
	}
	if !contains(view, "dev") {
		t.Error("Expected view to contain 'dev' profile")
	}
	if !contains(view, "prod") {
		t.Error("Expected view to contain 'prod' profile")
	}
}

func TestProfilePicker_View_SearchMode(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{}

	picker := NewProfilePicker(ctx, provider)
	picker.profiles = []string{"default", "dev", "prod"}
	picker.searchMode = true
	picker.searchTerm = "dev"

	view := picker.View()

	if view == "" {
		t.Error("Expected view to not be empty")
	}

	// Check that it contains search prompt
	if !contains(view, "Search: dev_") {
		t.Error("Expected view to contain search prompt")
	}
}

func TestProfilePicker_SetSize(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{}

	picker := NewProfilePicker(ctx, provider)
	picker.SetSize(100, 30)

	if picker.width != 100 {
		t.Errorf("Expected width to be 100, got %d", picker.width)
	}

	if picker.height != 30 {
		t.Errorf("Expected height to be 30, got %d", picker.height)
	}
}

func TestProfilePicker_GetSelectedProfile(t *testing.T) {
	ctx := context.Background()
	provider := &mockProfileProvider{}

	picker := NewProfilePicker(ctx, provider)
	picker.profiles = []string{"default", "dev", "prod"}
	picker.selected = 1

	selected := picker.GetSelectedProfile()
	if selected != "dev" {
		t.Errorf("Expected selected profile to be 'dev', got %s", selected)
	}

	// Test with invalid selection
	picker.selected = -1
	selected = picker.GetSelectedProfile()
	if selected != "" {
		t.Errorf("Expected selected profile to be empty for invalid selection, got %s", selected)
	}
}

func TestProfileItem(t *testing.T) {
	item := ProfileItem{profile: "test-profile"}

	if item.Title() != "test-profile" {
		t.Errorf("Expected title to be 'test-profile', got %s", item.Title())
	}

	expectedDesc := "AWS Profile: test-profile"
	if item.Description() != expectedDesc {
		t.Errorf("Expected description to be '%s', got %s", expectedDesc, item.Description())
	}

	if item.FilterValue() != "test-profile" {
		t.Errorf("Expected filter value to be 'test-profile', got %s", item.FilterValue())
	}
}
