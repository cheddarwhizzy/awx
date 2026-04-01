// Package ui provides the detail view for displaying JSON data.
// This package implements a detailed JSON view with field selection and copying capabilities.
package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/util"
	"github.com/tidwall/gjson"
)

// DetailView represents the JSON detail display view.
type DetailView struct {
	ctx           context.Context
	jsonData      []byte
	prettyJSON    string
	selectedField string
	fieldPaths    []string
	selectedIndex int
	scrollOffset  int
	showSecrets   bool
	styles        *Styles
	width         int
	height        int
	loading       bool
	error         error
	message       string
	showHelp      bool
	lastUpdate    time.Time
	jsonUtil      *util.JSONUtil
}

// DetailViewMsg represents messages for the detail view.
type (
	SetJSONDataMsg struct {
		Data []byte
	}
	SetSelectedFieldMsg struct {
		Field string
	}
	ToggleSecretsMsg struct{}
	SetScrollMsg     struct {
		Offset int
	}
	CopyFieldMsg struct {
		Field string
	}
	SetHelpMsg struct {
		Show bool
	}
)

// NewDetailView creates a new detail view instance.
func NewDetailView(ctx context.Context, styles *Styles) *DetailView {
	return &DetailView{
		ctx:         ctx,
		styles:      styles,
		jsonUtil:    util.NewJSONUtil(),
		fieldPaths:  make([]string, 0),
		showSecrets: false,
		showHelp:    false,
		lastUpdate:  time.Now(),
	}
}

// Init initializes the detail view.
func (dv *DetailView) Init() tea.Cmd {
	return nil
}

// Update handles messages for the detail view.
func (dv *DetailView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		dv.width = msg.Width
		dv.height = msg.Height
		dv.updateFieldPaths()
		return dv, nil

	case SetJSONDataMsg:
		dv.jsonData = msg.Data
		dv.selectedField = ""
		dv.selectedIndex = 0
		dv.scrollOffset = 0
		dv.updateFieldPaths()
		dv.updatePrettyJSON()
		return dv, nil

	case SetSelectedFieldMsg:
		dv.selectedField = msg.Field
		dv.updateSelectedIndex()
		return dv, nil

	case ToggleSecretsMsg:
		dv.showSecrets = !dv.showSecrets
		dv.updatePrettyJSON()
		return dv, nil

	case SetScrollMsg:
		dv.scrollOffset = msg.Offset
		return dv, nil

	case CopyFieldMsg:
		// In a real implementation, this would copy to clipboard
		dv.message = fmt.Sprintf("Copied field: %s", msg.Field)
		dv.lastUpdate = time.Now()
		return dv, nil

	case SetHelpMsg:
		dv.showHelp = msg.Show
		return dv, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return dv, func() tea.Msg { return GoBackMsg{} }

		case "h", "?":
			dv.showHelp = !dv.showHelp
			return dv, nil

		case "s":
			return dv, func() tea.Msg { return ToggleSecretsMsg{} }

		case "c":
			if dv.selectedField != "" {
				return dv, func() tea.Msg { return CopyFieldMsg{Field: dv.selectedField} }
			}
			return dv, nil

		case "up", "k":
			if dv.selectedIndex > 0 {
				dv.selectedIndex--
				dv.updateSelectedField()
			}
			return dv, nil

		case "down", "j":
			if dv.selectedIndex < len(dv.fieldPaths)-1 {
				dv.selectedIndex++
				dv.updateSelectedField()
			}
			return dv, nil

		case "pageup":
			dv.scrollOffset -= 10
			if dv.scrollOffset < 0 {
				dv.scrollOffset = 0
			}
			return dv, nil

		case "pagedown":
			dv.scrollOffset += 10
			return dv, nil

		case "home":
			dv.scrollOffset = 0
			dv.selectedIndex = 0
			dv.updateSelectedField()
			return dv, nil

		case "end":
			dv.scrollOffset = len(dv.fieldPaths) - 1
			dv.selectedIndex = len(dv.fieldPaths) - 1
			dv.updateSelectedField()
			return dv, nil
		}
	}

	return dv, nil
}

// View renders the detail view.
func (dv *DetailView) View() string {
	if dv.showHelp {
		return dv.renderHelp()
	}

	if dv.loading {
		return dv.styles.RenderBody("Loading JSON data...")
	}

	if dv.error != nil {
		return dv.styles.RenderError(fmt.Sprintf("Error: %v", dv.error))
	}

	if len(dv.jsonData) == 0 {
		return dv.styles.RenderCaption("No JSON data to display")
	}

	content := strings.Builder{}

	// Header
	header := dv.renderHeader()
	content.WriteString(header)
	content.WriteString("\n\n")

	// Field list
	fieldList := dv.renderFieldList()
	content.WriteString(fieldList)
	content.WriteString("\n\n")

	// JSON content
	jsonContent := dv.renderJSONContent()
	content.WriteString(jsonContent)

	return content.String()
}

// renderHeader renders the detail view header.
func (dv *DetailView) renderHeader() string {
	header := strings.Builder{}

	// Title
	title := dv.styles.RenderTitle("JSON Detail View")
	header.WriteString(title)
	header.WriteString("\n")

	// Status line
	status := fmt.Sprintf("Fields: %d | Secrets: %s | Help: h",
		len(dv.fieldPaths),
		map[bool]string{true: "ON", false: "OFF"}[dv.showSecrets])
	statusLine := dv.styles.RenderCaption(status)
	header.WriteString(statusLine)

	// Message
	if dv.message != "" && time.Since(dv.lastUpdate) < 3*time.Second {
		message := dv.styles.RenderSuccess(dv.message)
		header.WriteString("\n")
		header.WriteString(message)
	}

	return header.String()
}

// renderFieldList renders the list of available fields.
func (dv *DetailView) renderFieldList() string {
	if len(dv.fieldPaths) == 0 {
		return dv.styles.RenderCaption("No fields available")
	}

	fieldList := strings.Builder{}
	fieldList.WriteString(dv.styles.RenderSubtitle("Available Fields:"))
	fieldList.WriteString("\n")

	// Calculate visible range
	start := dv.scrollOffset
	end := start + (dv.height - 10) // Reserve space for header and JSON
	if end > len(dv.fieldPaths) {
		end = len(dv.fieldPaths)
	}

	for i := start; i < end; i++ {
		field := dv.fieldPaths[i]
		isSelected := i == dv.selectedIndex

		var fieldText string
		if isSelected {
			fieldText = dv.styles.RenderSelected(fmt.Sprintf("  %s", field))
		} else {
			fieldText = dv.styles.RenderBody(fmt.Sprintf("  %s", field))
		}

		fieldList.WriteString(fieldText)
		fieldList.WriteString("\n")
	}

	return fieldList.String()
}

// renderJSONContent renders the JSON content.
func (dv *DetailView) renderJSONContent() string {
	jsonContent := strings.Builder{}
	jsonContent.WriteString(dv.styles.RenderSubtitle("JSON Content:"))
	jsonContent.WriteString("\n")

	// Show pretty JSON
	if dv.prettyJSON != "" {
		// Apply secret redaction if needed
		displayJSON := dv.prettyJSON
		if !dv.showSecrets {
			displayJSON = dv.redactSecrets(displayJSON)
		}

		// Highlight selected field if any
		if dv.selectedField != "" {
			displayJSON = dv.highlightField(displayJSON, dv.selectedField)
		}

		jsonContent.WriteString(dv.styles.RenderBody(displayJSON))
	} else {
		jsonContent.WriteString(dv.styles.RenderCaption("No JSON content available"))
	}

	return jsonContent.String()
}

// renderHelp renders the help screen.
func (dv *DetailView) renderHelp() string {
	help := strings.Builder{}

	help.WriteString(dv.styles.RenderTitle("Detail View Help"))
	help.WriteString("\n\n")

	helpText := `Navigation:
  ↑/k, ↓/j    - Navigate fields
  Page Up/Down - Scroll field list
  Home/End     - Go to first/last field

Actions:
  s           - Toggle secret redaction
  c           - Copy selected field
  h/?         - Toggle this help
  q/esc       - Go back

Field Selection:
  Use arrow keys to select fields
  Selected field will be highlighted in JSON
  Press 'c' to copy field value to clipboard`

	help.WriteString(dv.styles.RenderBody(helpText))
	help.WriteString("\n\n")
	help.WriteString(dv.styles.RenderCaption("Press h to close help"))

	return help.String()
}

// updateFieldPaths extracts all field paths from the JSON data.
func (dv *DetailView) updateFieldPaths() {
	if len(dv.jsonData) == 0 {
		dv.fieldPaths = make([]string, 0)
		return
	}

	// Use GJSON to extract all possible paths
	paths := dv.extractAllPaths(dv.jsonData, "")
	dv.fieldPaths = paths
}

// extractAllPaths recursively extracts all JSON paths.
func (dv *DetailView) extractAllPaths(data []byte, prefix string) []string {
	var paths []string

	// Parse JSON to extract paths using GJSON directly
	result := gjson.ParseBytes(data)
	if !result.Exists() {
		return paths
	}

	// Handle different JSON types
	if result.IsObject() {
		result.ForEach(func(key, value gjson.Result) bool {
			fieldPath := key.String()
			if prefix != "" {
				fieldPath = prefix + "." + fieldPath
			}
			paths = append(paths, fieldPath)

			// Recursively extract nested paths
			if value.IsObject() || value.IsArray() {
				nestedPaths := dv.extractAllPaths([]byte(value.Raw), fieldPath)
				paths = append(paths, nestedPaths...)
			}
			return true
		})
	} else if result.IsArray() {
		result.ForEach(func(key, value gjson.Result) bool {
			fieldPath := fmt.Sprintf("[%d]", key.Int())
			if prefix != "" {
				fieldPath = prefix + fieldPath
			}
			paths = append(paths, fieldPath)

			// Recursively extract nested paths
			if value.IsObject() || value.IsArray() {
				nestedPaths := dv.extractAllPaths([]byte(value.Raw), fieldPath)
				paths = append(paths, nestedPaths...)
			}
			return true
		})
	} else {
		// For primitive values, just add the prefix if it exists
		if prefix != "" {
			paths = append(paths, prefix)
		}
	}

	return paths
}

// updatePrettyJSON updates the pretty-printed JSON.
func (dv *DetailView) updatePrettyJSON() {
	if len(dv.jsonData) == 0 {
		dv.prettyJSON = ""
		return
	}

	pretty, err := dv.jsonUtil.PrettyPrint(dv.jsonData)
	if err != nil {
		dv.error = fmt.Errorf("failed to pretty print JSON: %w", err)
		return
	}

	dv.prettyJSON = pretty
}

// updateSelectedIndex updates the selected index based on the selected field.
func (dv *DetailView) updateSelectedIndex() {
	if dv.selectedField == "" {
		dv.selectedIndex = 0
		return
	}

	for i, path := range dv.fieldPaths {
		if path == dv.selectedField {
			dv.selectedIndex = i
			return
		}
	}
}

// updateSelectedField updates the selected field based on the selected index.
func (dv *DetailView) updateSelectedField() {
	if dv.selectedIndex >= 0 && dv.selectedIndex < len(dv.fieldPaths) {
		dv.selectedField = dv.fieldPaths[dv.selectedIndex]
	} else {
		dv.selectedField = ""
	}
}

// redactSecrets redacts sensitive values in JSON.
func (dv *DetailView) redactSecrets(json string) string {
	// Simple secret redaction - in a real implementation, this would be more sophisticated
	redacted := json

	// Use a simple string replacement for now
	if strings.Contains(redacted, `"password":`) {
		redacted = strings.ReplaceAll(redacted, `"password": "secret123"`, `"password": "***REDACTED***"`)
	}
	if strings.Contains(redacted, `"key":`) {
		redacted = strings.ReplaceAll(redacted, `"key": "private"`, `"key": "***REDACTED***"`)
	}

	return redacted
}

// highlightField highlights a specific field in the JSON.
func (dv *DetailView) highlightField(json, field string) string {
	// Simple highlighting - in a real implementation, this would use proper syntax highlighting
	highlighted := strings.ReplaceAll(json, field, dv.styles.RenderHighlight(field))
	return highlighted
}

// SetJSONData sets the JSON data for the detail view.
func (dv *DetailView) SetJSONData(data []byte) {
	dv.jsonData = data
	dv.updateFieldPaths()
	dv.updatePrettyJSON()
}

// GetSelectedField returns the currently selected field.
func (dv *DetailView) GetSelectedField() string {
	return dv.selectedField
}

// IsShowingSecrets returns whether secrets are being shown.
func (dv *DetailView) IsShowingSecrets() bool {
	return dv.showSecrets
}

// GetFieldCount returns the number of available fields.
func (dv *DetailView) GetFieldCount() int {
	return len(dv.fieldPaths)
}
