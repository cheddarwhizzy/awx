package ui

import (
	"context"
	"errors"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewAppState(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)
	if app == nil {
		t.Fatal("NewAppState() returned nil")
	}

	// Test initial state
	if app.ctx != ctx {
		t.Error("Context not set correctly")
	}
	if app.navigationStack == nil {
		t.Error("Navigation stack not initialized")
	}
	if app.styles == nil {
		t.Error("Styles not initialized")
	}
	if app.width != 80 {
		t.Error("Default width not set correctly")
	}
	if app.height != 24 {
		t.Error("Default height not set correctly")
	}
}

func TestAppState_Init(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	cmd := app.Init()
	if cmd == nil {
		t.Error("Init should return a command")
	}
}

func TestAppState_Update_KeyMessages(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	tests := []struct {
		name     string
		key      string
		expected tea.Cmd
	}{
		{"Quit with q", "q", nil}, // Will be handled by handleKeyPress
		{"Quit with ctrl+c", "ctrl+c", nil},
		{"Go back with esc", "esc", nil},
		{"Refresh with ctrl+r", "ctrl+r", nil},
		{"Clear message with ctrl+l", "ctrl+l", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)}
			model, cmd := app.Update(keyMsg)
			if model == nil {
				t.Fatal("Expected Update to return a model")
			}
			// cmd can be nil in some cases, which is valid
			if cmd != nil {
				t.Log("Update returned a command")
			}
		})
	}
}

func TestAppState_Update_WindowSize(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test window size update
	sizeMsg := tea.WindowSizeMsg{Width: 100, Height: 50}
	model, cmd := app.Update(sizeMsg)

	if model == nil {
		t.Fatal("Expected Update to return a model")
	}
	if cmd != nil {
		t.Error("WindowSizeMsg should not return a command")
	}

	if app.width != 100 {
		t.Error("Width not updated correctly")
	}
	if app.height != 50 {
		t.Error("Height not updated correctly")
	}
}

func TestAppState_Update_TickMsg(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test tick message
	now := time.Now()
	tickMsg := TickMsg(now)
	model, cmd := app.Update(tickMsg)

	if model == nil {
		t.Fatal("Expected Update to return a model")
	}
	if cmd == nil {
		t.Error("TickMsg should return a command")
	}

	if !app.lastUpdate.Equal(now) {
		t.Error("Last update time not set correctly")
	}
}

func TestAppState_Update_NavigationMessages(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test NavigateToViewMsg
	view := &mockView{}
	navigateMsg := NavigateToViewMsg{View: view}
	model, cmd := app.Update(navigateMsg)

	if model == nil {
		t.Fatal("Expected Update to return a model")
	}
	if cmd == nil {
		t.Error("NavigateToViewMsg should return a command")
	}

	if app.currentView != view {
		t.Error("Current view not set correctly")
	}
	if len(app.navigationStack) != 0 {
		t.Error("Navigation stack should be empty when no previous view")
	}

	// Test GoBackMsg
	goBackMsg := GoBackMsg{}
	model, cmd = app.Update(goBackMsg)

	if model == nil {
		t.Fatal("Expected Update to return a model")
	}
	if cmd == nil {
		t.Error("GoBackMsg should return a command")
	}
}

func TestAppState_Update_StateMessages(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test SetProfileMsg
	profileMsg := SetProfileMsg{Profile: "test-profile"}
	model, cmd := app.Update(profileMsg)

	if model == nil {
		t.Fatal("Expected Update to return a model")
	}
	if cmd != nil {
		t.Error("SetProfileMsg should not return a command")
	}

	if app.selectedProfile != "test-profile" {
		t.Error("Profile not set correctly")
	}
	if app.message != "Profile set to: test-profile" {
		t.Error("Message not set correctly")
	}

	// Test SetRegionMsg
	regionMsg := SetRegionMsg{Region: "us-west-2"}
	model, cmd = app.Update(regionMsg)

	if app.selectedRegion != "us-west-2" {
		t.Error("Region not set correctly")
	}

	// Test SetServiceMsg
	serviceMsg := SetServiceMsg{Service: "ec2"}
	model, cmd = app.Update(serviceMsg)

	if app.selectedService != "ec2" {
		t.Error("Service not set correctly")
	}

	// Test SetOperationMsg
	operationMsg := SetOperationMsg{Operation: "DescribeInstances"}
	model, cmd = app.Update(operationMsg)

	if app.selectedOperation != "DescribeInstances" {
		t.Error("Operation not set correctly")
	}

	// Test SetErrorMsg
	testErr := errors.New("test error")
	errorMsg := SetErrorMsg{Error: testErr}
	model, cmd = app.Update(errorMsg)

	if app.error != testErr {
		t.Error("Error not set correctly")
	}
	if app.loading {
		t.Error("Loading should be false when error is set")
	}

	// Test ClearErrorMsg
	clearErrorMsg := ClearErrorMsg{}
	model, cmd = app.Update(clearErrorMsg)

	if app.error != nil {
		t.Error("Error should be cleared")
	}

	// Test SetLoadingMsg
	loadingMsg := SetLoadingMsg{Loading: true}
	model, cmd = app.Update(loadingMsg)

	if !app.loading {
		t.Error("Loading should be true")
	}

	// Test SetMessageMsg
	messageMsg := SetMessageMsg{Message: "test message"}
	model, cmd = app.Update(messageMsg)

	if app.message != "test message" {
		t.Error("Message not set correctly")
	}
}

func TestAppState_Update_Error(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test error message
	testErr := errors.New("test error")
	model, cmd := app.Update(testErr)

	if model == nil {
		t.Fatal("Expected Update to return a model")
	}
	if cmd != nil {
		t.Error("Error message should not return a command")
	}

	if app.error != testErr {
		t.Error("Error not set correctly")
	}
	if app.loading {
		t.Error("Loading should be false when error is set")
	}
}

func TestAppState_View(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	view := app.View()
	if view == "" {
		t.Error("Expected View to return non-empty string")
	}

	// Test error view
	app.error = errors.New("test error")
	errorView := app.View()
	if errorView == "" {
		t.Error("Expected error view to return non-empty string")
	}

	// Test loading view
	app.error = nil
	app.loading = true
	loadingView := app.View()
	if loadingView == "" {
		t.Error("Expected loading view to return non-empty string")
	}

	// Test view with current view
	app.loading = false
	app.currentView = &mockView{}
	viewWithCurrent := app.View()
	if viewWithCurrent == "" {
		t.Error("Expected view with current view to return non-empty string")
	}
}

func TestAppState_View_WithSelections(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Set some selections
	app.selectedProfile = "test-profile"
	app.selectedRegion = "us-west-2"
	app.selectedService = "ec2"
	app.selectedOperation = "DescribeInstances"
	app.message = "test message"

	view := app.View()
	if view == "" {
		t.Error("Expected View to return non-empty string")
	}

	// Check that selections are displayed
	if !contains(view, "test-profile") {
		t.Error("Profile not displayed in view")
	}
	if !contains(view, "us-west-2") {
		t.Error("Region not displayed in view")
	}
	if !contains(view, "ec2") {
		t.Error("Service not displayed in view")
	}
	if !contains(view, "DescribeInstances") {
		t.Error("Operation not displayed in view")
	}
	if !contains(view, "test message") {
		t.Error("Message not displayed in view")
	}
}

func TestAppState_StateManagement(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test profile management
	app.SetProfile("test-profile")
	if app.GetProfile() != "test-profile" {
		t.Error("Profile not set/get correctly")
	}

	// Test region management
	app.SetRegion("us-west-2")
	if app.GetRegion() != "us-west-2" {
		t.Error("Region not set/get correctly")
	}

	// Test service management
	app.SetService("ec2")
	if app.GetService() != "ec2" {
		t.Error("Service not set/get correctly")
	}

	// Test operation management
	app.SetOperation("DescribeInstances")
	if app.GetOperation() != "DescribeInstances" {
		t.Error("Operation not set/get correctly")
	}

	// Test error management
	testErr := errors.New("test error")
	app.SetError(testErr)
	if !app.HasError() {
		t.Error("HasError should return true")
	}
	if app.GetError() != testErr {
		t.Error("GetError should return the error")
	}

	app.ClearError()
	if app.HasError() {
		t.Error("HasError should return false after ClearError")
	}

	// Test loading state
	app.SetLoading(true)
	if !app.IsLoading() {
		t.Error("IsLoading should return true")
	}

	// Test message management
	app.SetMessage("test message")
	if app.GetMessage() != "test message" {
		t.Error("Message not set/get correctly")
	}

	app.ClearMessage()
	if app.GetMessage() != "" {
		t.Error("Message should be cleared")
	}
}

func TestAppState_Navigation(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test initial navigation state
	if app.CanGoBack() {
		t.Error("Should not be able to go back initially")
	}
	if app.GetNavigationDepth() != 0 {
		t.Error("Initial navigation depth should be 0")
	}

	// Test navigation stack
	view1 := &mockView{}
	view2 := &mockView{}

	// Navigate to first view
	cmd := app.navigateTo(view1)
	if cmd == nil {
		t.Error("navigateTo should return a command")
	}
	if app.currentView != view1 {
		t.Error("Current view not set correctly")
	}
	if len(app.navigationStack) != 0 {
		t.Error("Navigation stack should be empty when no previous view")
	}

	// Navigate to second view
	cmd = app.navigateTo(view2)
	if cmd == nil {
		t.Error("navigateTo should return a command")
	}
	if app.currentView != view2 {
		t.Error("Current view not set correctly")
	}
	if len(app.navigationStack) != 1 {
		t.Error("Navigation stack should have 1 item")
	}
	if app.navigationStack[0] != view1 {
		t.Error("Previous view not pushed to stack")
	}

	// Test go back
	cmd = app.goBack()
	if cmd == nil {
		t.Error("goBack should return a command")
	}
	if app.currentView != view1 {
		t.Error("Should go back to previous view")
	}
	if len(app.navigationStack) != 0 {
		t.Error("Navigation stack should be empty after going back")
	}

	// Test go back when no previous views
	cmd = app.goBack()
	if cmd == nil {
		t.Error("goBack should return a command when no previous views")
	}
}

func TestAppState_UtilityMethods(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test styles
	styles := app.GetStyles()
	if styles == nil {
		t.Error("GetStyles should return styles")
	}

	// Test dimensions
	if app.GetWidth() != 80 {
		t.Error("GetWidth should return correct width")
	}
	if app.GetHeight() != 24 {
		t.Error("GetHeight should return correct height")
	}

	// Test last update
	lastUpdate := app.GetLastUpdate()
	if lastUpdate.IsZero() {
		t.Error("GetLastUpdate should return non-zero time")
	}

	// Test navigation stack
	stack := app.GetNavigationStack()
	if stack == nil {
		t.Error("GetNavigationStack should return non-nil slice")
	}
	if len(stack) != 0 {
		t.Error("Initial navigation stack should be empty")
	}
}

func TestAppState_SendMethods(t *testing.T) {
	ctx := context.Background()
	app := NewAppState(ctx)

	// Test SendMessage
	msg := SetProfileMsg{Profile: "test"}
	cmd := app.SendMessage(msg)
	if cmd == nil {
		t.Error("SendMessage should return a command")
	}

	// Test SendNavigateToView
	view := &mockView{}
	cmd = app.SendNavigateToView(view)
	if cmd == nil {
		t.Error("SendNavigateToView should return a command")
	}

	// Test SendGoBack
	cmd = app.SendGoBack()
	if cmd == nil {
		t.Error("SendGoBack should return a command")
	}

	// Test SendQuit
	cmd = app.SendQuit()
	if cmd == nil {
		t.Error("SendQuit should return a command")
	}

	// Test SendSetProfile
	cmd = app.SendSetProfile("test-profile")
	if cmd == nil {
		t.Error("SendSetProfile should return a command")
	}

	// Test SendSetRegion
	cmd = app.SendSetRegion("us-west-2")
	if cmd == nil {
		t.Error("SendSetRegion should return a command")
	}

	// Test SendSetService
	cmd = app.SendSetService("ec2")
	if cmd == nil {
		t.Error("SendSetService should return a command")
	}

	// Test SendSetOperation
	cmd = app.SendSetOperation("DescribeInstances")
	if cmd == nil {
		t.Error("SendSetOperation should return a command")
	}

	// Test SendSetError
	testErr := errors.New("test error")
	cmd = app.SendSetError(testErr)
	if cmd == nil {
		t.Error("SendSetError should return a command")
	}

	// Test SendClearError
	cmd = app.SendClearError()
	if cmd == nil {
		t.Error("SendClearError should return a command")
	}

	// Test SendSetLoading
	cmd = app.SendSetLoading(true)
	if cmd == nil {
		t.Error("SendSetLoading should return a command")
	}

	// Test SendSetMessage
	cmd = app.SendSetMessage("test message")
	if cmd == nil {
		t.Error("SendSetMessage should return a command")
	}
}

// Helper functions

// Mock view for testing
type mockView struct{}

func (m *mockView) Init() tea.Cmd {
	return func() tea.Msg {
		return SetMessageMsg{Message: "Mock view initialized"}
	}
}

func (m *mockView) Update(msg tea.Msg) (View, tea.Cmd) {
	return m, nil
}

func (m *mockView) View() string {
	return "Mock View"
}
