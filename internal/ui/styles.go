// Package ui provides styling and theming for the TUI application.
// This package implements consistent styling using Lip Gloss with responsive layouts,
// loading indicators, and comprehensive error/warning styling.
package ui

import (
	"github.com/charmbracelet/lipgloss"
)

// Theme represents a color theme for the application.
type Theme struct {
	Name       string
	Primary    lipgloss.Color
	Secondary  lipgloss.Color
	Success    lipgloss.Color
	Warning    lipgloss.Color
	Error      lipgloss.Color
	Muted      lipgloss.Color
	Background lipgloss.Color
	Foreground lipgloss.Color
}

// Styles defines the application's styling system with responsive layouts.
type Styles struct {
	// Current theme
	Theme *Theme

	// Colors
	Primary    lipgloss.Color
	Secondary  lipgloss.Color
	Success    lipgloss.Color
	Warning    lipgloss.Color
	Error      lipgloss.Color
	Muted      lipgloss.Color
	Background lipgloss.Color
	Foreground lipgloss.Color

	// Text styles
	Title       lipgloss.Style
	Subtitle    lipgloss.Style
	Body        lipgloss.Style
	Caption     lipgloss.Style
	ErrorText   lipgloss.Style
	SuccessText lipgloss.Style
	WarningText lipgloss.Style
	InfoText    lipgloss.Style

	// UI elements
	Border    lipgloss.Style
	Button    lipgloss.Style
	Input     lipgloss.Style
	Table     lipgloss.Style
	Header    lipgloss.Style
	Row       lipgloss.Style
	Selected  lipgloss.Style
	Highlight lipgloss.Style

	// Loading indicators
	Spinner     lipgloss.Style
	ProgressBar lipgloss.Style
	LoadingText lipgloss.Style

	// Responsive layouts
	Container lipgloss.Style
	Sidebar   lipgloss.Style
	Main      lipgloss.Style
	Footer    lipgloss.Style

	// Screen size breakpoints
	ScreenWidth  int
	ScreenHeight int
}

// DefaultTheme returns the default color theme.
func DefaultTheme() *Theme {
	return &Theme{
		Name:       "default",
		Primary:    lipgloss.Color("205"), // Magenta
		Secondary:  lipgloss.Color("240"), // Gray
		Success:    lipgloss.Color("42"),  // Green
		Warning:    lipgloss.Color("214"), // Orange
		Error:      lipgloss.Color("196"), // Red
		Muted:      lipgloss.Color("240"), // Gray
		Background: lipgloss.Color("0"),   // Black
		Foreground: lipgloss.Color("255"), // White
	}
}

// DarkTheme returns a dark color theme.
func DarkTheme() *Theme {
	return &Theme{
		Name:       "dark",
		Primary:    lipgloss.Color("75"),  // Blue
		Secondary:  lipgloss.Color("245"), // Light Gray
		Success:    lipgloss.Color("46"),  // Bright Green
		Warning:    lipgloss.Color("226"), // Yellow
		Error:      lipgloss.Color("203"), // Light Red
		Muted:      lipgloss.Color("238"), // Dark Gray
		Background: lipgloss.Color("0"),   // Black
		Foreground: lipgloss.Color("255"), // White
	}
}

// LightTheme returns a light color theme.
func LightTheme() *Theme {
	return &Theme{
		Name:       "light",
		Primary:    lipgloss.Color("21"),  // Dark Blue
		Secondary:  lipgloss.Color("8"),   // Dark Gray
		Success:    lipgloss.Color("22"),  // Dark Green
		Warning:    lipgloss.Color("130"), // Dark Orange
		Error:      lipgloss.Color("88"),  // Dark Red
		Muted:      lipgloss.Color("8"),   // Dark Gray
		Background: lipgloss.Color("255"), // White
		Foreground: lipgloss.Color("0"),   // Black
	}
}

// NewStyles creates a new styling system with default theme.
func NewStyles() *Styles {
	return NewStylesWithTheme(DefaultTheme())
}

// NewStylesWithTheme creates a new styling system with the specified theme.
func NewStylesWithTheme(theme *Theme) *Styles {
	return &Styles{
		// Theme
		Theme: theme,

		// Colors
		Primary:    theme.Primary,
		Secondary:  theme.Secondary,
		Success:    theme.Success,
		Warning:    theme.Warning,
		Error:      theme.Error,
		Muted:      theme.Muted,
		Background: theme.Background,
		Foreground: theme.Foreground,

		// Text styles
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Primary).
			Margin(1, 0),

		Subtitle: lipgloss.NewStyle().
			Foreground(theme.Secondary).
			Margin(0, 0, 1, 0),

		Body: lipgloss.NewStyle().
			Foreground(theme.Foreground).
			Margin(0, 1),

		Caption: lipgloss.NewStyle().
			Foreground(theme.Muted).
			Italic(true),

		ErrorText: lipgloss.NewStyle().
			Foreground(theme.Error).
			Bold(true).
			Background(theme.Background),

		SuccessText: lipgloss.NewStyle().
			Foreground(theme.Success).
			Bold(true).
			Background(theme.Background),

		WarningText: lipgloss.NewStyle().
			Foreground(theme.Warning).
			Bold(true).
			Background(theme.Background),

		InfoText: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Italic(true).
			Background(theme.Background),

		// UI elements
		Border: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Secondary).
			Padding(1, 2).
			Background(theme.Background),

		Button: lipgloss.NewStyle().
			Foreground(theme.Foreground).
			Background(theme.Primary).
			Padding(0, 1).
			Margin(0, 1).
			Bold(true),

		Input: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Primary).
			Padding(0, 1).
			Margin(0, 1).
			Background(theme.Background).
			Foreground(theme.Foreground),

		Table: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Secondary).
			Padding(0, 1).
			Background(theme.Background),

		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.Primary).
			Padding(0, 1).
			Background(theme.Background),

		Row: lipgloss.NewStyle().
			Foreground(theme.Foreground).
			Padding(0, 1).
			Background(theme.Background),

		Selected: lipgloss.NewStyle().
			Foreground(theme.Foreground).
			Background(theme.Primary).
			Padding(0, 1).
			Bold(true),

		Highlight: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Bold(true).
			Background(theme.Background),

		// Loading indicators
		Spinner: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Bold(true),

		ProgressBar: lipgloss.NewStyle().
			Foreground(theme.Primary).
			Background(theme.Secondary).
			Padding(0, 1),

		LoadingText: lipgloss.NewStyle().
			Foreground(theme.Muted).
			Italic(true).
			Background(theme.Background),

		// Responsive layouts
		Container: lipgloss.NewStyle().
			Padding(1, 2).
			Background(theme.Background),

		Sidebar: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Secondary).
			Padding(1).
			Background(theme.Background).
			Width(30),

		Main: lipgloss.NewStyle().
			Padding(1).
			Background(theme.Background),

		Footer: lipgloss.NewStyle().
			Foreground(theme.Muted).
			Background(theme.Background).
			Padding(0, 1).
			Italic(true),

		// Screen size breakpoints
		ScreenWidth:  80,
		ScreenHeight: 24,
	}
}

// GetTitleStyle returns the title style.
func (s *Styles) GetTitleStyle() lipgloss.Style {
	return s.Title
}

// GetSubtitleStyle returns the subtitle style.
func (s *Styles) GetSubtitleStyle() lipgloss.Style {
	return s.Subtitle
}

// GetBodyStyle returns the body text style.
func (s *Styles) GetBodyStyle() lipgloss.Style {
	return s.Body
}

// GetCaptionStyle returns the caption style.
func (s *Styles) GetCaptionStyle() lipgloss.Style {
	return s.Caption
}

// GetErrorStyle returns the error style.
func (s *Styles) GetErrorStyle() lipgloss.Style {
	return s.ErrorText
}

// GetSuccessStyle returns the success style.
func (s *Styles) GetSuccessStyle() lipgloss.Style {
	return s.SuccessText
}

// GetWarningStyle returns the warning style.
func (s *Styles) GetWarningStyle() lipgloss.Style {
	return s.WarningText
}

// GetBorderStyle returns the border style.
func (s *Styles) GetBorderStyle() lipgloss.Style {
	return s.Border
}

// GetButtonStyle returns the button style.
func (s *Styles) GetButtonStyle() lipgloss.Style {
	return s.Button
}

// GetInputStyle returns the input style.
func (s *Styles) GetInputStyle() lipgloss.Style {
	return s.Input
}

// GetTableStyle returns the table style.
func (s *Styles) GetTableStyle() lipgloss.Style {
	return s.Table
}

// GetHeaderStyle returns the header style.
func (s *Styles) GetHeaderStyle() lipgloss.Style {
	return s.Header
}

// GetRowStyle returns the row style.
func (s *Styles) GetRowStyle() lipgloss.Style {
	return s.Row
}

// GetSelectedStyle returns the selected item style.
func (s *Styles) GetSelectedStyle() lipgloss.Style {
	return s.Selected
}

// GetHighlightStyle returns the highlight style.
func (s *Styles) GetHighlightStyle() lipgloss.Style {
	return s.Highlight
}

// RenderTitle renders a title with the title style.
func (s *Styles) RenderTitle(text string) string {
	return s.Title.Render(text)
}

// RenderSubtitle renders a subtitle with the subtitle style.
func (s *Styles) RenderSubtitle(text string) string {
	return s.Subtitle.Render(text)
}

// RenderBody renders body text with the body style.
func (s *Styles) RenderBody(text string) string {
	return s.Body.Render(text)
}

// RenderCaption renders a caption with the caption style.
func (s *Styles) RenderCaption(text string) string {
	return s.Caption.Render(text)
}

// RenderError renders an error message with the error style.
func (s *Styles) RenderError(text string) string {
	return s.ErrorText.Render(text)
}

// RenderSuccess renders a success message with the success style.
func (s *Styles) RenderSuccess(text string) string {
	return s.SuccessText.Render(text)
}

// RenderWarning renders a warning message with the warning style.
func (s *Styles) RenderWarning(text string) string {
	return s.WarningText.Render(text)
}

// RenderButton renders a button with the button style.
func (s *Styles) RenderButton(text string) string {
	return s.Button.Render(text)
}

// RenderInput renders an input field with the input style.
func (s *Styles) RenderInput(text string) string {
	return s.Input.Render(text)
}

// RenderTable renders a table with the table style.
func (s *Styles) RenderTable(text string) string {
	return s.Table.Render(text)
}

// RenderHeader renders a table header with the header style.
func (s *Styles) RenderHeader(text string) string {
	return s.Header.Render(text)
}

// RenderRow renders a table row with the row style.
func (s *Styles) RenderRow(text string) string {
	return s.Row.Render(text)
}

// RenderSelected renders a selected item with the selected style.
func (s *Styles) RenderSelected(text string) string {
	return s.Selected.Render(text)
}

// RenderHighlight renders highlighted text with the highlight style.
func (s *Styles) RenderHighlight(text string) string {
	return s.Highlight.Render(text)
}

// RenderSelectedDescription renders a selected item description with a muted style.
func (s *Styles) RenderSelectedDescription(text string) string {
	return s.Caption.Foreground(s.Primary).Render(text)
}

// SetTheme changes the current theme and updates all styles.
func (s *Styles) SetTheme(theme *Theme) {
	s.Theme = theme
	s.Primary = theme.Primary
	s.Secondary = theme.Secondary
	s.Success = theme.Success
	s.Warning = theme.Warning
	s.Error = theme.Error
	s.Muted = theme.Muted
	s.Background = theme.Background
	s.Foreground = theme.Foreground

	// Update all styles with new theme
	s.updateStyles()
}

// updateStyles updates all styles with the current theme.
func (s *Styles) updateStyles() {
	// Text styles
	s.Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(s.Primary).
		Margin(1, 0)

	s.Subtitle = lipgloss.NewStyle().
		Foreground(s.Secondary).
		Margin(0, 0, 1, 0)

	s.Body = lipgloss.NewStyle().
		Foreground(s.Foreground).
		Margin(0, 1)

	s.Caption = lipgloss.NewStyle().
		Foreground(s.Muted).
		Italic(true)

	s.ErrorText = lipgloss.NewStyle().
		Foreground(s.Error).
		Bold(true).
		Background(s.Background)

	s.SuccessText = lipgloss.NewStyle().
		Foreground(s.Success).
		Bold(true).
		Background(s.Background)

	s.WarningText = lipgloss.NewStyle().
		Foreground(s.Warning).
		Bold(true).
		Background(s.Background)

	s.InfoText = lipgloss.NewStyle().
		Foreground(s.Primary).
		Italic(true).
		Background(s.Background)

	// UI elements
	s.Border = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Secondary).
		Padding(1, 2).
		Background(s.Background)

	s.Button = lipgloss.NewStyle().
		Foreground(s.Foreground).
		Background(s.Primary).
		Padding(0, 1).
		Margin(0, 1).
		Bold(true)

	s.Input = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Primary).
		Padding(0, 1).
		Margin(0, 1).
		Background(s.Background).
		Foreground(s.Foreground)

	s.Table = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Secondary).
		Padding(0, 1).
		Background(s.Background)

	s.Header = lipgloss.NewStyle().
		Bold(true).
		Foreground(s.Primary).
		Padding(0, 1).
		Background(s.Background)

	s.Row = lipgloss.NewStyle().
		Foreground(s.Foreground).
		Padding(0, 1).
		Background(s.Background)

	s.Selected = lipgloss.NewStyle().
		Foreground(s.Foreground).
		Background(s.Primary).
		Padding(0, 1).
		Bold(true)

	s.Highlight = lipgloss.NewStyle().
		Foreground(s.Primary).
		Bold(true).
		Background(s.Background)

	// Loading indicators
	s.Spinner = lipgloss.NewStyle().
		Foreground(s.Primary).
		Bold(true)

	s.ProgressBar = lipgloss.NewStyle().
		Foreground(s.Primary).
		Background(s.Secondary).
		Padding(0, 1)

	s.LoadingText = lipgloss.NewStyle().
		Foreground(s.Muted).
		Italic(true).
		Background(s.Background)

	// Responsive layouts
	s.Container = lipgloss.NewStyle().
		Padding(1, 2).
		Background(s.Background)

	s.Sidebar = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Secondary).
		Padding(1).
		Background(s.Background).
		Width(30)

	s.Main = lipgloss.NewStyle().
		Padding(1).
		Background(s.Background)

	s.Footer = lipgloss.NewStyle().
		Foreground(s.Muted).
		Background(s.Background).
		Padding(0, 1).
		Italic(true)
}

// SetScreenSize updates the screen size for responsive layouts.
func (s *Styles) SetScreenSize(width, height int) {
	s.ScreenWidth = width
	s.ScreenHeight = height
}

// IsSmallScreen returns true if the screen is considered small.
func (s *Styles) IsSmallScreen() bool {
	return s.ScreenWidth < 80 || s.ScreenHeight < 24
}

// IsMediumScreen returns true if the screen is considered medium.
func (s *Styles) IsMediumScreen() bool {
	return s.ScreenWidth >= 80 && s.ScreenWidth < 120
}

// IsLargeScreen returns true if the screen is considered large.
func (s *Styles) IsLargeScreen() bool {
	return s.ScreenWidth >= 120
}

// GetResponsiveContainer returns a container style adjusted for screen size.
func (s *Styles) GetResponsiveContainer() lipgloss.Style {
	style := s.Container.Copy()

	if s.IsSmallScreen() {
		style = style.Padding(0, 1)
	} else if s.IsMediumScreen() {
		style = style.Padding(1, 2)
	} else {
		style = style.Padding(2, 3)
	}

	return style
}

// GetResponsiveSidebar returns a sidebar style adjusted for screen size.
func (s *Styles) GetResponsiveSidebar() lipgloss.Style {
	style := s.Sidebar.Copy()

	if s.IsSmallScreen() {
		style = style.Width(20)
	} else if s.IsMediumScreen() {
		style = style.Width(25)
	} else {
		style = style.Width(30)
	}

	return style
}

// RenderSpinner renders a loading spinner with the specified frame.
func (s *Styles) RenderSpinner(frame int) string {
	spinnerChars := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	char := spinnerChars[frame%len(spinnerChars)]
	return s.Spinner.Render(char)
}

// RenderProgressBar renders a progress bar with the specified percentage.
func (s *Styles) RenderProgressBar(percent int, width int) string {
	if width <= 0 {
		width = 20
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	filled := (percent * width) / 100
	bar := ""
	for i := 0; i < width; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}

	return s.ProgressBar.Render(bar)
}

// RenderLoadingMessage renders a loading message with spinner.
func (s *Styles) RenderLoadingMessage(message string, frame int) string {
	spinner := s.RenderSpinner(frame)
	text := s.LoadingText.Render(message)
	return lipgloss.JoinHorizontal(lipgloss.Left, spinner, " ", text)
}

// RenderErrorBox renders an error message in a bordered box.
func (s *Styles) RenderErrorBox(message string) string {
	errorStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Error).
		Padding(1, 2).
		Background(s.Background).
		Foreground(s.Error).
		Bold(true)

	return errorStyle.Render(message)
}

// RenderWarningBox renders a warning message in a bordered box.
func (s *Styles) RenderWarningBox(message string) string {
	warningStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Warning).
		Padding(1, 2).
		Background(s.Background).
		Foreground(s.Warning).
		Bold(true)

	return warningStyle.Render(message)
}

// RenderSuccessBox renders a success message in a bordered box.
func (s *Styles) RenderSuccessBox(message string) string {
	successStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Success).
		Padding(1, 2).
		Background(s.Background).
		Foreground(s.Success).
		Bold(true)

	return successStyle.Render(message)
}

// RenderInfoBox renders an info message in a bordered box.
func (s *Styles) RenderInfoBox(message string) string {
	infoStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Primary).
		Padding(1, 2).
		Background(s.Background).
		Foreground(s.Primary).
		Italic(true)

	return infoStyle.Render(message)
}

// RenderFooter renders a footer with the specified content.
func (s *Styles) RenderFooter(content string) string {
	return s.Footer.Render(content)
}

// RenderLayout renders a responsive layout with sidebar and main content.
func (s *Styles) RenderLayout(sidebar, main string) string {
	sidebarStyle := s.GetResponsiveSidebar()
	mainStyle := s.Main.Copy()

	if s.IsSmallScreen() {
		// Stack vertically on small screens
		return lipgloss.JoinVertical(lipgloss.Left, sidebar, main)
	}

	// Side by side on larger screens
	sidebarRendered := sidebarStyle.Render(sidebar)
	mainRendered := mainStyle.Render(main)
	return lipgloss.JoinHorizontal(lipgloss.Left, sidebarRendered, mainRendered)
}

// GetAvailableThemes returns a list of available themes.
func GetAvailableThemes() []*Theme {
	return []*Theme{
		DefaultTheme(),
		DarkTheme(),
		LightTheme(),
	}
}

// GetThemeByName returns a theme by name.
func GetThemeByName(name string) *Theme {
	themes := GetAvailableThemes()
	for _, theme := range themes {
		if theme.Name == name {
			return theme
		}
	}
	return DefaultTheme()
}
