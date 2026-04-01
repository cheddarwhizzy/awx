package ui

import (
	"testing"
)

func TestNewStyles(t *testing.T) {
	styles := NewStyles()
	if styles == nil {
		t.Fatal("NewStyles() returned nil")
	}

	// Check that theme is set
	if styles.Theme == nil {
		t.Error("Expected theme to be set")
	}

	// Check that colors are set
	if styles.Primary == "" {
		t.Error("Expected Primary color to be set")
	}
	if styles.Background == "" {
		t.Error("Expected Background color to be set")
	}
}

func TestNewStylesWithTheme(t *testing.T) {
	theme := DarkTheme()
	styles := NewStylesWithTheme(theme)

	if styles == nil {
		t.Fatal("NewStylesWithTheme() returned nil")
	}

	if styles.Theme != theme {
		t.Error("Expected theme to match the provided theme")
	}

	if styles.Primary != theme.Primary {
		t.Error("Expected Primary color to match theme")
	}
}

func TestDefaultTheme(t *testing.T) {
	theme := DefaultTheme()
	if theme == nil {
		t.Fatal("DefaultTheme() returned nil")
	}

	if theme.Name != "default" {
		t.Errorf("Expected theme name to be 'default', got %s", theme.Name)
	}

	if theme.Primary == "" {
		t.Error("Expected Primary color to be set")
	}
}

func TestDarkTheme(t *testing.T) {
	theme := DarkTheme()
	if theme == nil {
		t.Fatal("DarkTheme() returned nil")
	}

	if theme.Name != "dark" {
		t.Errorf("Expected theme name to be 'dark', got %s", theme.Name)
	}
}

func TestLightTheme(t *testing.T) {
	theme := LightTheme()
	if theme == nil {
		t.Fatal("LightTheme() returned nil")
	}

	if theme.Name != "light" {
		t.Errorf("Expected theme name to be 'light', got %s", theme.Name)
	}
}

func TestStyles_GetTitleStyle(t *testing.T) {
	styles := NewStyles()

	style := styles.GetTitleStyle()
	if style.String() == "" {
		t.Error("Expected GetTitleStyle to return a valid style")
	}
}

func TestStyles_RenderTitle(t *testing.T) {
	styles := NewStyles()

	rendered := styles.RenderTitle("Test Title")
	if rendered == "" {
		t.Error("Expected RenderTitle to return non-empty string")
	}
}

func TestStyles_SetTheme(t *testing.T) {
	styles := NewStyles()
	originalPrimary := styles.Primary

	// Change to dark theme
	darkTheme := DarkTheme()
	styles.SetTheme(darkTheme)

	if styles.Theme != darkTheme {
		t.Error("Expected theme to be updated")
	}

	if styles.Primary == originalPrimary {
		t.Error("Expected Primary color to be updated")
	}

	if styles.Primary != darkTheme.Primary {
		t.Error("Expected Primary color to match new theme")
	}
}

func TestStyles_SetScreenSize(t *testing.T) {
	styles := NewStyles()

	styles.SetScreenSize(100, 30)

	if styles.ScreenWidth != 100 {
		t.Errorf("Expected ScreenWidth to be 100, got %d", styles.ScreenWidth)
	}

	if styles.ScreenHeight != 30 {
		t.Errorf("Expected ScreenHeight to be 30, got %d", styles.ScreenHeight)
	}
}

func TestStyles_IsSmallScreen(t *testing.T) {
	styles := NewStyles()

	// Test small screen
	styles.SetScreenSize(60, 20)
	if !styles.IsSmallScreen() {
		t.Error("Expected IsSmallScreen to return true for 60x20")
	}

	// Test medium screen
	styles.SetScreenSize(100, 30)
	if styles.IsSmallScreen() {
		t.Error("Expected IsSmallScreen to return false for 100x30")
	}
}

func TestStyles_IsMediumScreen(t *testing.T) {
	styles := NewStyles()

	// Test medium screen
	styles.SetScreenSize(100, 30)
	if !styles.IsMediumScreen() {
		t.Error("Expected IsMediumScreen to return true for 100x30")
	}

	// Test small screen
	styles.SetScreenSize(60, 20)
	if styles.IsMediumScreen() {
		t.Error("Expected IsMediumScreen to return false for 60x20")
	}

	// Test large screen
	styles.SetScreenSize(150, 40)
	if styles.IsMediumScreen() {
		t.Error("Expected IsMediumScreen to return false for 150x40")
	}
}

func TestStyles_IsLargeScreen(t *testing.T) {
	styles := NewStyles()

	// Test large screen
	styles.SetScreenSize(150, 40)
	if !styles.IsLargeScreen() {
		t.Error("Expected IsLargeScreen to return true for 150x40")
	}

	// Test medium screen
	styles.SetScreenSize(100, 30)
	if styles.IsLargeScreen() {
		t.Error("Expected IsLargeScreen to return false for 100x30")
	}
}

func TestStyles_GetResponsiveContainer(t *testing.T) {
	styles := NewStyles()

	// Test small screen
	styles.SetScreenSize(60, 20)
	container := styles.GetResponsiveContainer()
	if container.String() == "" {
		t.Error("Expected GetResponsiveContainer to return a valid style")
	}

	// Test medium screen
	styles.SetScreenSize(100, 30)
	container = styles.GetResponsiveContainer()
	if container.String() == "" {
		t.Error("Expected GetResponsiveContainer to return a valid style")
	}

	// Test large screen
	styles.SetScreenSize(150, 40)
	container = styles.GetResponsiveContainer()
	if container.String() == "" {
		t.Error("Expected GetResponsiveContainer to return a valid style")
	}
}

func TestStyles_GetResponsiveSidebar(t *testing.T) {
	styles := NewStyles()

	// Test small screen
	styles.SetScreenSize(60, 20)
	sidebar := styles.GetResponsiveSidebar()
	if sidebar.String() == "" {
		t.Error("Expected GetResponsiveSidebar to return a valid style")
	}

	// Test medium screen
	styles.SetScreenSize(100, 30)
	sidebar = styles.GetResponsiveSidebar()
	if sidebar.String() == "" {
		t.Error("Expected GetResponsiveSidebar to return a valid style")
	}

	// Test large screen
	styles.SetScreenSize(150, 40)
	sidebar = styles.GetResponsiveSidebar()
	if sidebar.String() == "" {
		t.Error("Expected GetResponsiveSidebar to return a valid style")
	}
}

func TestStyles_RenderSpinner(t *testing.T) {
	styles := NewStyles()

	// Test different frames
	for i := 0; i < 10; i++ {
		spinner := styles.RenderSpinner(i)
		if spinner == "" {
			t.Errorf("Expected RenderSpinner(%d) to return non-empty string", i)
		}
	}
}

func TestStyles_RenderProgressBar(t *testing.T) {
	styles := NewStyles()

	// Test different percentages
	testCases := []struct {
		percent int
		width   int
	}{
		{0, 20},
		{25, 20},
		{50, 20},
		{75, 20},
		{100, 20},
		{50, 10},
		{50, 30},
		{-10, 20}, // Should be clamped to 0
		{150, 20}, // Should be clamped to 100
	}

	for _, tc := range testCases {
		bar := styles.RenderProgressBar(tc.percent, tc.width)
		if bar == "" {
			t.Errorf("Expected RenderProgressBar(%d, %d) to return non-empty string", tc.percent, tc.width)
		}
	}
}

func TestStyles_RenderLoadingMessage(t *testing.T) {
	styles := NewStyles()

	message := styles.RenderLoadingMessage("Loading...", 0)
	if message == "" {
		t.Error("Expected RenderLoadingMessage to return non-empty string")
	}
}

func TestStyles_RenderErrorBox(t *testing.T) {
	styles := NewStyles()

	box := styles.RenderErrorBox("Error message")
	if box == "" {
		t.Error("Expected RenderErrorBox to return non-empty string")
	}
}

func TestStyles_RenderWarningBox(t *testing.T) {
	styles := NewStyles()

	box := styles.RenderWarningBox("Warning message")
	if box == "" {
		t.Error("Expected RenderWarningBox to return non-empty string")
	}
}

func TestStyles_RenderSuccessBox(t *testing.T) {
	styles := NewStyles()

	box := styles.RenderSuccessBox("Success message")
	if box == "" {
		t.Error("Expected RenderSuccessBox to return non-empty string")
	}
}

func TestStyles_RenderInfoBox(t *testing.T) {
	styles := NewStyles()

	box := styles.RenderInfoBox("Info message")
	if box == "" {
		t.Error("Expected RenderInfoBox to return non-empty string")
	}
}

func TestStyles_RenderFooter(t *testing.T) {
	styles := NewStyles()

	footer := styles.RenderFooter("Footer content")
	if footer == "" {
		t.Error("Expected RenderFooter to return non-empty string")
	}
}

func TestStyles_RenderLayout(t *testing.T) {
	styles := NewStyles()

	sidebar := "Sidebar content"
	main := "Main content"

	// Test small screen (should stack vertically)
	styles.SetScreenSize(60, 20)
	layout := styles.RenderLayout(sidebar, main)
	if layout == "" {
		t.Error("Expected RenderLayout to return non-empty string")
	}

	// Test large screen (should be side by side)
	styles.SetScreenSize(150, 40)
	layout = styles.RenderLayout(sidebar, main)
	if layout == "" {
		t.Error("Expected RenderLayout to return non-empty string")
	}
}

func TestGetAvailableThemes(t *testing.T) {
	themes := GetAvailableThemes()
	if len(themes) == 0 {
		t.Error("Expected GetAvailableThemes to return at least one theme")
	}

	// Check that we have the expected themes
	themeNames := make(map[string]bool)
	for _, theme := range themes {
		themeNames[theme.Name] = true
	}

	expectedThemes := []string{"default", "dark", "light"}
	for _, expected := range expectedThemes {
		if !themeNames[expected] {
			t.Errorf("Expected theme '%s' to be available", expected)
		}
	}
}

func TestGetThemeByName(t *testing.T) {
	// Test existing theme
	theme := GetThemeByName("dark")
	if theme == nil {
		t.Fatal("Expected GetThemeByName to return a theme")
	}
	if theme.Name != "dark" {
		t.Errorf("Expected theme name to be 'dark', got %s", theme.Name)
	}

	// Test non-existing theme (should return default)
	theme = GetThemeByName("nonexistent")
	if theme == nil {
		t.Fatal("Expected GetThemeByName to return default theme for nonexistent theme")
	}
	if theme.Name != "default" {
		t.Errorf("Expected default theme, got %s", theme.Name)
	}
}

func TestStyles_RenderMethods(t *testing.T) {
	styles := NewStyles()

	// Test all render methods
	renderMethods := []struct {
		name string
		fn   func() string
	}{
		{"RenderTitle", func() string { return styles.RenderTitle("Test") }},
		{"RenderSubtitle", func() string { return styles.RenderSubtitle("Test") }},
		{"RenderBody", func() string { return styles.RenderBody("Test") }},
		{"RenderCaption", func() string { return styles.RenderCaption("Test") }},
		{"RenderError", func() string { return styles.RenderError("Test") }},
		{"RenderSuccess", func() string { return styles.RenderSuccess("Test") }},
		{"RenderWarning", func() string { return styles.RenderWarning("Test") }},
		{"RenderButton", func() string { return styles.RenderButton("Test") }},
		{"RenderInput", func() string { return styles.RenderInput("Test") }},
		{"RenderTable", func() string { return styles.RenderTable("Test") }},
		{"RenderHeader", func() string { return styles.RenderHeader("Test") }},
		{"RenderRow", func() string { return styles.RenderRow("Test") }},
		{"RenderSelected", func() string { return styles.RenderSelected("Test") }},
		{"RenderHighlight", func() string { return styles.RenderHighlight("Test") }},
		{"RenderSelectedDescription", func() string { return styles.RenderSelectedDescription("Test") }},
	}

	for _, method := range renderMethods {
		t.Run(method.name, func(t *testing.T) {
			result := method.fn()
			if result == "" {
				t.Errorf("Expected %s to return non-empty string", method.name)
			}
		})
	}
}
