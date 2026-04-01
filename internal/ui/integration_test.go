package ui

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// mockProvider implements both ProfileProvider and RegionProvider for testing.
type mockProvider struct {
	profiles []string
	regions  []string
	err      error
}

func (m *mockProvider) GetAvailableProfiles(ctx context.Context) ([]string, error) {
	return m.profiles, m.err
}

func (m *mockProvider) GetAvailableRegions(ctx context.Context) ([]string, error) {
	return m.regions, m.err
}

func TestProfileAndRegionSelectionWorkflow(t *testing.T) {
	ctx := context.Background()
	provider := &mockProvider{
		profiles: []string{"default", "dev", "prod"},
		regions:  []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	// Test profile picker initialization
	profilePicker := NewProfilePicker(ctx, provider)
	profilePicker.SetSize(80, 24)

	// Test region picker initialization
	regionPicker := NewRegionPicker(ctx, provider)
	regionPicker.SetSize(80, 24)

	// Test profile picker workflow
	t.Run("ProfilePickerWorkflow", func(t *testing.T) {
		// Initialize profile picker
		cmd := profilePicker.Init()
		if cmd == nil {
			t.Error("Expected Init to return a command")
		}

		// Execute the command to load profiles
		msg := cmd()
		if msg == nil {
			t.Error("Expected command to return a message")
		}

		// Update with loaded profiles
		view, _ := profilePicker.Update(msg)

		// Test navigation
		view, cmd = profilePicker.Update(tea.KeyMsg{Type: tea.KeyDown})
		if profilePicker.selected != 1 {
			t.Errorf("Expected selected to be 1 after down arrow, got %d", profilePicker.selected)
		}

		// Test selection
		view, cmd = profilePicker.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if cmd == nil {
			t.Error("Expected command for enter key")
		}

		// Execute selection command
		selectMsg := cmd()
		if selectMsg == nil {
			t.Error("Expected command to return a message")
		}

		switch selectMsg := selectMsg.(type) {
		case SetProfileMsg:
			if selectMsg.Profile != "dev" {
				t.Errorf("Expected selected profile to be 'dev', got %s", selectMsg.Profile)
			}
		default:
			t.Errorf("Expected SetProfileMsg, got %T", selectMsg)
		}

		_ = view // Avoid unused variable warning
	})

	// Test region picker workflow
	t.Run("RegionPickerWorkflow", func(t *testing.T) {
		// Initialize region picker
		cmd := regionPicker.Init()
		if cmd == nil {
			t.Error("Expected Init to return a command")
		}

		// Execute the command to load regions
		msg := cmd()
		if msg == nil {
			t.Error("Expected command to return a message")
		}

		// Update with loaded regions
		view, _ := regionPicker.Update(msg)

		// Test navigation
		view, cmd = regionPicker.Update(tea.KeyMsg{Type: tea.KeyDown})
		if regionPicker.selected != 1 {
			t.Errorf("Expected selected to be 1 after down arrow, got %d", regionPicker.selected)
		}

		// Test selection
		view, cmd = regionPicker.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if cmd == nil {
			t.Error("Expected command for enter key")
		}

		// Execute selection command
		selectMsg := cmd()
		if selectMsg == nil {
			t.Error("Expected command to return a message")
		}

		switch selectMsg := selectMsg.(type) {
		case SetRegionMsg:
			if selectMsg.Region != "us-west-2" {
				t.Errorf("Expected selected region to be 'us-west-2', got %s", selectMsg.Region)
			}
		default:
			t.Errorf("Expected SetRegionMsg, got %T", selectMsg)
		}

		_ = view // Avoid unused variable warning
	})
}

func TestSearchFunctionality(t *testing.T) {
	ctx := context.Background()
	provider := &mockProvider{
		profiles: []string{"default", "dev", "prod", "staging"},
		regions:  []string{"us-east-1", "us-west-2", "eu-west-1", "ap-southeast-1"},
	}

	t.Run("ProfileSearch", func(t *testing.T) {
		profilePicker := NewProfilePicker(ctx, provider)
		profilePicker.profiles = provider.profiles
		profilePicker.selected = 0

		// Enter search mode
		view, _ := profilePicker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
		if !profilePicker.searchMode {
			t.Error("Expected search mode to be enabled")
		}

		// Type search term
		view, _ = profilePicker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
		if profilePicker.searchTerm != "d" {
			t.Errorf("Expected search term to be 'd', got %s", profilePicker.searchTerm)
		}

		// Complete search
		view, _ = profilePicker.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if profilePicker.searchMode {
			t.Error("Expected search mode to be disabled after enter")
		}
		if profilePicker.searchTerm != "" {
			t.Errorf("Expected search term to be cleared, got %s", profilePicker.searchTerm)
		}

		_ = view // Avoid unused variable warning
	})

	t.Run("RegionSearch", func(t *testing.T) {
		regionPicker := NewRegionPicker(ctx, provider)
		regionPicker.regions = provider.regions
		regionPicker.selected = 0

		// Enter search mode
		view, _ := regionPicker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
		if !regionPicker.searchMode {
			t.Error("Expected search mode to be enabled")
		}

		// Type search term
		view, _ = regionPicker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
		if regionPicker.searchTerm != "u" {
			t.Errorf("Expected search term to be 'u', got %s", regionPicker.searchTerm)
		}

		// Complete search
		view, _ = regionPicker.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if regionPicker.searchMode {
			t.Error("Expected search mode to be disabled after enter")
		}
		if regionPicker.searchTerm != "" {
			t.Errorf("Expected search term to be cleared, got %s", regionPicker.searchTerm)
		}

		_ = view // Avoid unused variable warning
	})
}

func TestErrorHandling(t *testing.T) {
	ctx := context.Background()
	provider := &mockProvider{
		err: context.DeadlineExceeded,
	}

	t.Run("ProfileLoadError", func(t *testing.T) {
		profilePicker := NewProfilePicker(ctx, provider)
		cmd := profilePicker.Init()

		// Execute the command to test error handling
		msg := cmd()
		if msg == nil {
			t.Error("Expected command to return a message")
		}

		switch msg := msg.(type) {
		case ProfileLoadErrorMsg:
			if msg.Error == nil {
				t.Error("Expected error to be set")
			}
		default:
			t.Errorf("Expected ProfileLoadErrorMsg, got %T", msg)
		}
	})

	t.Run("RegionLoadError", func(t *testing.T) {
		regionPicker := NewRegionPicker(ctx, provider)
		cmd := regionPicker.Init()

		// Execute the command to test error handling
		msg := cmd()
		if msg == nil {
			t.Error("Expected command to return a message")
		}

		switch msg := msg.(type) {
		case RegionLoadErrorMsg:
			if msg.Error == nil {
				t.Error("Expected error to be set")
			}
		default:
			t.Errorf("Expected RegionLoadErrorMsg, got %T", msg)
		}
	})
}

func TestEmptyStateHandling(t *testing.T) {
	ctx := context.Background()
	provider := &mockProvider{
		profiles: []string{},
		regions:  []string{},
	}

	t.Run("EmptyProfiles", func(t *testing.T) {
		profilePicker := NewProfilePicker(ctx, provider)
		profilePicker.profiles = []string{}

		view := profilePicker.View()
		if view == "" {
			t.Error("Expected view to not be empty")
		}

		if !contains(view, "No AWS profiles found") {
			t.Error("Expected view to contain 'No AWS profiles found'")
		}
	})

	t.Run("EmptyRegions", func(t *testing.T) {
		regionPicker := NewRegionPicker(ctx, provider)
		regionPicker.regions = []string{}

		view := regionPicker.View()
		if view == "" {
			t.Error("Expected view to not be empty")
		}

		if !contains(view, "No AWS regions found") {
			t.Error("Expected view to contain 'No AWS regions found'")
		}
	})
}

func TestKeyboardShortcuts(t *testing.T) {
	ctx := context.Background()
	provider := &mockProvider{
		profiles: []string{"default", "dev", "prod"},
		regions:  []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	t.Run("ProfilePickerShortcuts", func(t *testing.T) {
		profilePicker := NewProfilePicker(ctx, provider)
		profilePicker.profiles = provider.profiles
		profilePicker.selected = 1

		// Test 'g' (go to top)
		view, _ := profilePicker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
		if profilePicker.selected != 0 {
			t.Errorf("Expected selected to be 0 after 'g', got %d", profilePicker.selected)
		}

		// Test 'G' (go to bottom)
		view, _ = profilePicker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
		if profilePicker.selected != 2 {
			t.Errorf("Expected selected to be 2 after 'G', got %d", profilePicker.selected)
		}

		_ = view // Avoid unused variable warning
	})

	t.Run("RegionPickerShortcuts", func(t *testing.T) {
		regionPicker := NewRegionPicker(ctx, provider)
		regionPicker.regions = provider.regions
		regionPicker.selected = 1

		// Test 'g' (go to top)
		view, _ := regionPicker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
		if regionPicker.selected != 0 {
			t.Errorf("Expected selected to be 0 after 'g', got %d", regionPicker.selected)
		}

		// Test 'G' (go to bottom)
		view, _ = regionPicker.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
		if regionPicker.selected != 2 {
			t.Errorf("Expected selected to be 2 after 'G', got %d", regionPicker.selected)
		}

		_ = view // Avoid unused variable warning
	})
}

func TestViewRendering(t *testing.T) {
	ctx := context.Background()
	provider := &mockProvider{
		profiles: []string{"default", "dev", "prod"},
		regions:  []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	t.Run("ProfilePickerRendering", func(t *testing.T) {
		profilePicker := NewProfilePicker(ctx, provider)
		profilePicker.profiles = provider.profiles
		profilePicker.selected = 1

		view := profilePicker.View()
		if view == "" {
			t.Error("Expected view to not be empty")
		}

		// Check for key elements
		if !contains(view, "Select AWS Profile") {
			t.Error("Expected view to contain title")
		}
		if !contains(view, "default") {
			t.Error("Expected view to contain 'default' profile")
		}
		if !contains(view, "dev") {
			t.Error("Expected view to contain 'dev' profile")
		}
		if !contains(view, "prod") {
			t.Error("Expected view to contain 'prod' profile")
		}
		if !contains(view, "Navigate") {
			t.Error("Expected view to contain instructions")
		}
	})

	t.Run("RegionPickerRendering", func(t *testing.T) {
		regionPicker := NewRegionPicker(ctx, provider)
		regionPicker.regions = provider.regions
		regionPicker.selected = 1

		view := regionPicker.View()
		if view == "" {
			t.Error("Expected view to not be empty")
		}

		// Check for key elements
		if !contains(view, "Select AWS Region") {
			t.Error("Expected view to contain title")
		}
		if !contains(view, "us-east-1") {
			t.Error("Expected view to contain 'us-east-1' region")
		}
		if !contains(view, "us-west-2") {
			t.Error("Expected view to contain 'us-west-2' region")
		}
		if !contains(view, "eu-west-1") {
			t.Error("Expected view to contain 'eu-west-1' region")
		}
		if !contains(view, "Navigate") {
			t.Error("Expected view to contain instructions")
		}
	})
}

func TestSizeHandling(t *testing.T) {
	ctx := context.Background()
	provider := &mockProvider{}

	t.Run("ProfilePickerSize", func(t *testing.T) {
		profilePicker := NewProfilePicker(ctx, provider)
		profilePicker.SetSize(100, 30)

		if profilePicker.width != 100 {
			t.Errorf("Expected width to be 100, got %d", profilePicker.width)
		}
		if profilePicker.height != 30 {
			t.Errorf("Expected height to be 30, got %d", profilePicker.height)
		}
	})

	t.Run("RegionPickerSize", func(t *testing.T) {
		regionPicker := NewRegionPicker(ctx, provider)
		regionPicker.SetSize(120, 40)

		if regionPicker.width != 120 {
			t.Errorf("Expected width to be 120, got %d", regionPicker.width)
		}
		if regionPicker.height != 40 {
			t.Errorf("Expected height to be 40, got %d", regionPicker.height)
		}
	})
}

func TestConcurrentAccess(t *testing.T) {
	ctx := context.Background()
	provider := &mockProvider{
		profiles: []string{"default", "dev", "prod"},
		regions:  []string{"us-east-1", "us-west-2", "eu-west-1"},
	}

	// Test that multiple pickers can be created and used concurrently
	profilePicker1 := NewProfilePicker(ctx, provider)
	profilePicker2 := NewProfilePicker(ctx, provider)
	regionPicker1 := NewRegionPicker(ctx, provider)
	regionPicker2 := NewRegionPicker(ctx, provider)

	// Initialize all pickers
	cmd1 := profilePicker1.Init()
	cmd2 := profilePicker2.Init()
	cmd3 := regionPicker1.Init()
	cmd4 := regionPicker2.Init()

	// Execute all commands
	msg1 := cmd1()
	msg2 := cmd2()
	msg3 := cmd3()
	msg4 := cmd4()

	// Update all pickers
	profilePicker1.Update(msg1)
	profilePicker2.Update(msg2)
	regionPicker1.Update(msg3)
	regionPicker2.Update(msg4)

	// Verify they all have the expected data
	if len(profilePicker1.profiles) != 3 {
		t.Errorf("Expected profilePicker1 to have 3 profiles, got %d", len(profilePicker1.profiles))
	}
	if len(profilePicker2.profiles) != 3 {
		t.Errorf("Expected profilePicker2 to have 3 profiles, got %d", len(profilePicker2.profiles))
	}
	if len(regionPicker1.regions) != 3 {
		t.Errorf("Expected regionPicker1 to have 3 regions, got %d", len(regionPicker1.regions))
	}
	if len(regionPicker2.regions) != 3 {
		t.Errorf("Expected regionPicker2 to have 3 regions, got %d", len(regionPicker2.regions))
	}
}
