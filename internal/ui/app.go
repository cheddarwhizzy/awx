// Package ui provides the TUI application state machine.
// This package manages navigation between different views using Bubble Tea.
package ui

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Message types for the TUI application
type (
	// Navigation messages
	NavigateToViewMsg struct {
		View View
	}
	GoBackMsg struct{}
	QuitMsg   struct{}

	// State update messages
	SetProfileMsg   struct{ Profile string }
	SetRegionMsg    struct{ Region string }
	SetServiceMsg   struct{ Service string }
	SetOperationMsg struct{ Operation string }
	SetErrorMsg     struct{ Error error }
	ClearErrorMsg   struct{}
	SetLoadingMsg   struct{ Loading bool }
	SetMessageMsg   struct{ Message string }

	// Timer messages
	TickMsg time.Time
)

// AppState represents the main application state.
type AppState struct {
	ctx               context.Context
	currentView       View
	navigationStack   []View
	selectedProfile   string
	selectedRegion    string
	selectedService   string
	selectedOperation string
	error             error
	loading           bool
	message           string
	styles            *Styles
	width             int
	height            int
	lastUpdate        time.Time
}

// View represents a TUI view interface.
type View interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (View, tea.Cmd)
	View() string
}

// NewAppState creates a new application state.
func NewAppState(ctx context.Context) *AppState {
	return &AppState{
		ctx:             ctx,
		navigationStack: make([]View, 0),
		styles:          NewStyles(),
		width:           80,
		height:          24,
		lastUpdate:      time.Now(),
	}
}

// Init initializes the application state.
func (a *AppState) Init() tea.Cmd {
	// Initialize with a welcome view
	// TODO: Initialize with profile picker view when implemented
	// TODO: Load AWS profiles when implemented

	// Start the ticker for periodic updates
	return tea.Batch(
		tickCmd(),
	)
}

// Update handles application state updates.
func (a *AppState) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		cmd = a.handleKeyPress(msg)
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil
	case TickMsg:
		a.lastUpdate = time.Time(msg)
		return a, tickCmd()
	case NavigateToViewMsg:
		cmd = a.navigateTo(msg.View)
	case GoBackMsg:
		cmd = a.goBack()
	case QuitMsg:
		return a, tea.Quit
	case SetProfileMsg:
		a.selectedProfile = msg.Profile
		a.message = fmt.Sprintf("Profile set to: %s", msg.Profile)
	case SetRegionMsg:
		a.selectedRegion = msg.Region
		a.message = fmt.Sprintf("Region set to: %s", msg.Region)
	case SetServiceMsg:
		a.selectedService = msg.Service
		a.message = fmt.Sprintf("Service set to: %s", msg.Service)
	case SetOperationMsg:
		a.selectedOperation = msg.Operation
		a.message = fmt.Sprintf("Operation set to: %s", msg.Operation)
	case SetErrorMsg:
		a.error = msg.Error
		a.loading = false
	case ClearErrorMsg:
		a.error = nil
	case SetLoadingMsg:
		a.loading = msg.Loading
	case SetMessageMsg:
		a.message = msg.Message
	case error:
		a.error = msg
		a.loading = false
	default:
		// Delegate to current view if it exists
		if a.currentView != nil {
			var viewCmd tea.Cmd
			a.currentView, viewCmd = a.currentView.Update(msg)
			cmd = viewCmd
		}
	}

	return a, cmd
}

// handleKeyPress handles global keyboard shortcuts.
func (a *AppState) handleKeyPress(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "ctrl+c", "q":
		return func() tea.Msg { return QuitMsg{} }
	case "esc":
		return func() tea.Msg { return GoBackMsg{} }
	case "ctrl+r":
		// Refresh current view
		if a.currentView != nil {
			return a.currentView.Init()
		}
	case "ctrl+l":
		// Clear message
		return func() tea.Msg { return SetMessageMsg{Message: ""} }
	default:
		// Delegate to current view
		if a.currentView != nil {
			var cmd tea.Cmd
			a.currentView, cmd = a.currentView.Update(msg)
			return cmd
		}
	}
	return nil
}

// View renders the application.
func (a *AppState) View() string {
	if a.error != nil {
		return a.renderErrorView()
	}

	if a.loading {
		return a.renderLoadingView()
	}

	if a.currentView != nil {
		return a.renderWithLayout(a.currentView.View())
	}

	return a.renderWelcomeView()
}

// renderErrorView renders the error view.
func (a *AppState) renderErrorView() string {
	content := a.styles.RenderError(fmt.Sprintf("Error: %v", a.error))
	content += "\n\n" + a.styles.RenderCaption("Press 'q' to quit, 'Esc' to go back")
	return a.styles.GetBorderStyle().Render(content)
}

// renderLoadingView renders the loading view.
func (a *AppState) renderLoadingView() string {
	content := a.styles.RenderBody("Loading...")
	if a.message != "" {
		content += "\n" + a.styles.RenderCaption(a.message)
	}
	return a.styles.GetBorderStyle().Render(content)
}

// renderWelcomeView renders the welcome view.
func (a *AppState) renderWelcomeView() string {
	title := a.styles.RenderTitle("🚀 AWS FZF Tool")
	subtitle := a.styles.RenderSubtitle("Interactive TUI wrapper around AWS CLI")

	content := title + "\n" + subtitle + "\n\n"

	// Show current selections
	if a.selectedProfile != "" {
		content += a.styles.RenderBody(fmt.Sprintf("Profile: %s", a.selectedProfile)) + "\n"
	}
	if a.selectedRegion != "" {
		content += a.styles.RenderBody(fmt.Sprintf("Region: %s", a.selectedRegion)) + "\n"
	}
	if a.selectedService != "" {
		content += a.styles.RenderBody(fmt.Sprintf("Service: %s", a.selectedService)) + "\n"
	}
	if a.selectedOperation != "" {
		content += a.styles.RenderBody(fmt.Sprintf("Operation: %s", a.selectedOperation)) + "\n"
	}

	// Show message if any
	if a.message != "" {
		content += "\n" + a.styles.RenderSuccess(a.message) + "\n"
	}

	content += "\n" + a.styles.RenderCaption("Press 'q' to quit")

	return a.styles.GetBorderStyle().Render(content)
}

// renderWithLayout renders a view with the application layout.
func (a *AppState) renderWithLayout(viewContent string) string {
	// Add header with current selections
	header := a.renderHeader()

	// Add footer with shortcuts
	footer := a.renderFooter()

	// Combine header, content, and footer
	content := header + "\n" + viewContent + "\n" + footer

	return content
}

// renderHeader renders the application header.
func (a *AppState) renderHeader() string {
	header := a.styles.RenderTitle("AWS FZF Tool")

	// Add current selections
	selections := ""
	if a.selectedProfile != "" {
		selections += a.styles.RenderCaption(fmt.Sprintf("Profile: %s", a.selectedProfile)) + " "
	}
	if a.selectedRegion != "" {
		selections += a.styles.RenderCaption(fmt.Sprintf("Region: %s", a.selectedRegion)) + " "
	}
	if a.selectedService != "" {
		selections += a.styles.RenderCaption(fmt.Sprintf("Service: %s", a.selectedService)) + " "
	}
	if a.selectedOperation != "" {
		selections += a.styles.RenderCaption(fmt.Sprintf("Operation: %s", a.selectedOperation)) + " "
	}

	if selections != "" {
		header += "\n" + selections
	}

	return header
}

// renderFooter renders the application footer.
func (a *AppState) renderFooter() string {
	shortcuts := "q: quit | Esc: back | Ctrl+r: refresh | Ctrl+l: clear message"
	return a.styles.RenderCaption(shortcuts)
}

// tickCmd returns a command that sends a tick message.
func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// goBack navigates back to the previous view.
func (a *AppState) goBack() tea.Cmd {
	if len(a.navigationStack) == 0 {
		return func() tea.Msg { return QuitMsg{} }
	}

	// Pop the last view from the stack
	a.currentView = a.navigationStack[len(a.navigationStack)-1]
	a.navigationStack = a.navigationStack[:len(a.navigationStack)-1]

	// Initialize the view if it exists
	if a.currentView != nil {
		return a.currentView.Init()
	}
	return nil
}

// navigateTo pushes a new view onto the navigation stack.
func (a *AppState) navigateTo(view View) tea.Cmd {
	if a.currentView != nil {
		a.navigationStack = append(a.navigationStack, a.currentView)
	}

	a.currentView = view
	if view != nil {
		return view.Init()
	}
	return nil
}

// SetProfile sets the selected AWS profile.
func (a *AppState) SetProfile(profile string) {
	a.selectedProfile = profile
}

// SetRegion sets the selected AWS region.
func (a *AppState) SetRegion(region string) {
	a.selectedRegion = region
}

// SetService sets the selected AWS service.
func (a *AppState) SetService(service string) {
	a.selectedService = service
}

// SetOperation sets the selected AWS operation.
func (a *AppState) SetOperation(operation string) {
	a.selectedOperation = operation
}

// GetProfile returns the selected AWS profile.
func (a *AppState) GetProfile() string {
	return a.selectedProfile
}

// GetRegion returns the selected AWS region.
func (a *AppState) GetRegion() string {
	return a.selectedRegion
}

// GetService returns the selected AWS service.
func (a *AppState) GetService() string {
	return a.selectedService
}

// GetOperation returns the selected AWS operation.
func (a *AppState) GetOperation() string {
	return a.selectedOperation
}

// ClearError clears the current error.
func (a *AppState) ClearError() {
	a.error = nil
}

// SetError sets an error message.
func (a *AppState) SetError(err error) {
	a.error = err
}

// HasError returns true if there's an error.
func (a *AppState) HasError() bool {
	return a.error != nil
}

// GetError returns the current error.
func (a *AppState) GetError() error {
	return a.error
}

// IsLoading returns true if the application is in loading state.
func (a *AppState) IsLoading() bool {
	return a.loading
}

// GetMessage returns the current message.
func (a *AppState) GetMessage() string {
	return a.message
}

// GetStyles returns the application styles.
func (a *AppState) GetStyles() *Styles {
	return a.styles
}

// GetWidth returns the current terminal width.
func (a *AppState) GetWidth() int {
	return a.width
}

// GetHeight returns the current terminal height.
func (a *AppState) GetHeight() int {
	return a.height
}

// GetLastUpdate returns the time of the last update.
func (a *AppState) GetLastUpdate() time.Time {
	return a.lastUpdate
}

// GetNavigationStack returns a copy of the navigation stack.
func (a *AppState) GetNavigationStack() []View {
	stack := make([]View, len(a.navigationStack))
	copy(stack, a.navigationStack)
	return stack
}

// GetNavigationDepth returns the current navigation depth.
func (a *AppState) GetNavigationDepth() int {
	return len(a.navigationStack)
}

// CanGoBack returns true if there are views in the navigation stack.
func (a *AppState) CanGoBack() bool {
	return len(a.navigationStack) > 0
}

// ClearMessage clears the current message.
func (a *AppState) ClearMessage() {
	a.message = ""
}

// SetMessage sets a message to display to the user.
func (a *AppState) SetMessage(message string) {
	a.message = message
}

// SetLoading sets the loading state.
func (a *AppState) SetLoading(loading bool) {
	a.loading = loading
}

// SendMessage sends a message to the application.
func (a *AppState) SendMessage(msg tea.Msg) tea.Cmd {
	return func() tea.Msg {
		return msg
	}
}

// SendNavigateToView sends a NavigateToViewMsg.
func (a *AppState) SendNavigateToView(view View) tea.Cmd {
	return a.SendMessage(NavigateToViewMsg{View: view})
}

// SendGoBack sends a GoBackMsg.
func (a *AppState) SendGoBack() tea.Cmd {
	return a.SendMessage(GoBackMsg{})
}

// SendQuit sends a QuitMsg.
func (a *AppState) SendQuit() tea.Cmd {
	return a.SendMessage(QuitMsg{})
}

// SendSetProfile sends a SetProfileMsg.
func (a *AppState) SendSetProfile(profile string) tea.Cmd {
	return a.SendMessage(SetProfileMsg{Profile: profile})
}

// SendSetRegion sends a SetRegionMsg.
func (a *AppState) SendSetRegion(region string) tea.Cmd {
	return a.SendMessage(SetRegionMsg{Region: region})
}

// SendSetService sends a SetServiceMsg.
func (a *AppState) SendSetService(service string) tea.Cmd {
	return a.SendMessage(SetServiceMsg{Service: service})
}

// SendSetOperation sends a SetOperationMsg.
func (a *AppState) SendSetOperation(operation string) tea.Cmd {
	return a.SendMessage(SetOperationMsg{Operation: operation})
}

// SendSetError sends a SetErrorMsg.
func (a *AppState) SendSetError(err error) tea.Cmd {
	return a.SendMessage(SetErrorMsg{Error: err})
}

// SendClearError sends a ClearErrorMsg.
func (a *AppState) SendClearError() tea.Cmd {
	return a.SendMessage(ClearErrorMsg{})
}

// SendSetLoading sends a SetLoadingMsg.
func (a *AppState) SendSetLoading(loading bool) tea.Cmd {
	return a.SendMessage(SetLoadingMsg{Loading: loading})
}

// SendSetMessage sends a SetMessageMsg.
func (a *AppState) SendSetMessage(message string) tea.Cmd {
	return a.SendMessage(SetMessageMsg{Message: message})
}
