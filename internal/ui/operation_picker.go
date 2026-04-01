// Package ui provides the operation picker view for AWS operation selection.
package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
	"github.com/ktr0731/go-fuzzyfinder"
)

// OperationPicker represents the operation selection view.
type OperationPicker struct {
	ctx         context.Context
	serviceName string
	operations  []*models.Operation
	selected    int
	searchMode  bool
	searchTerm  string
	styles      *Styles
	width       int
	height      int
	provider    OperationProvider
}

// OperationProvider interface for getting available operations.
type OperationProvider interface {
	GetListableOperations(ctx context.Context, serviceName string) ([]*models.Operation, error)
}

// OperationItem represents an operation item in the list.
type OperationItem struct {
	operation *models.Operation
}

// Title returns the operation name as the title.
func (o OperationItem) Title() string {
	return o.operation.Name
}

// Description returns a description for the operation.
func (o OperationItem) Description() string {
	// Get operation type and description
	opType := getOperationType(o.operation.Name)
	description := o.operation.Documentation
	if description == "" {
		description = fmt.Sprintf("AWS %s operation", opType)
	}
	return fmt.Sprintf("%s: %s", opType, description)
}

// FilterValue returns the operation name for filtering.
func (o OperationItem) FilterValue() string {
	return o.operation.Name
}

// NewOperationPicker creates a new operation picker view.
func NewOperationPicker(ctx context.Context, serviceName string, provider OperationProvider) *OperationPicker {
	return &OperationPicker{
		ctx:         ctx,
		serviceName: serviceName,
		operations:  []*models.Operation{},
		selected:    0,
		styles:      NewStyles(),
		width:       80,
		height:      24,
		provider:    provider,
	}
}

// Init initializes the operation picker.
func (o *OperationPicker) Init() tea.Cmd {
	return o.loadOperations
}

// Update handles messages for the operation picker.
func (o *OperationPicker) Update(msg tea.Msg) (View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return o, tea.Quit
		case "esc":
			if o.searchMode {
				o.searchMode = false
				o.searchTerm = ""
				return o, nil
			}
			return o, tea.Quit
		case "enter":
			if o.searchMode {
				if len(o.searchTerm) > 0 {
					o.performSearch()
				}
				o.searchMode = false
				o.searchTerm = ""
				return o, nil
			}
			if len(o.operations) > 0 && o.selected < len(o.operations) {
				selectedOperation := o.operations[o.selected]
				return o, func() tea.Msg {
					return SetOperationMsg{Operation: selectedOperation.Name}
				}
			}
		case "/":
			o.searchMode = true
			o.searchTerm = ""
			return o, nil
		case "up", "k":
			if o.selected > 0 {
				o.selected--
			}
			return o, nil
		case "down", "j":
			if o.selected < len(o.operations)-1 {
				o.selected++
			}
			return o, nil
		case "g":
			o.selected = 0
			return o, nil
		case "G":
			o.selected = len(o.operations) - 1
			return o, nil
		case "r":
			// Refresh operations
			return o, o.loadOperations
		}

		// Handle search input
		if o.searchMode {
			switch msg.String() {
			case "backspace":
				if len(o.searchTerm) > 0 {
					o.searchTerm = o.searchTerm[:len(o.searchTerm)-1]
				}
			default:
				if len(msg.String()) == 1 {
					o.searchTerm += msg.String()
				}
			}
			return o, nil
		}

	case OperationsLoadedMsg:
		o.operations = msg.Operations
		if len(o.operations) > 0 {
			o.selected = 0
		}
		return o, nil

	case OperationsLoadErrorMsg:
		// Handle error - could show error message or fallback
		return o, func() tea.Msg {
			return SetErrorMsg{Error: msg.Error}
		}
	}

	return o, nil
}

// View renders the operation picker.
func (o *OperationPicker) View() string {
	if len(o.operations) == 0 {
		return o.renderEmptyState()
	}

	var content strings.Builder

	// Title
	title := o.styles.RenderTitle(fmt.Sprintf("Select %s Operation", strings.ToUpper(o.serviceName)))
	content.WriteString(title)
	content.WriteString("\n\n")

	// Search mode indicator
	if o.searchMode {
		searchPrompt := o.styles.RenderCaption(fmt.Sprintf("Search: %s_", o.searchTerm))
		content.WriteString(searchPrompt)
		content.WriteString("\n\n")
	}

	// Operation list
	content.WriteString(o.renderOperationList())

	// Instructions
	instructions := o.styles.RenderCaption("↑/↓: Navigate • Enter: Select • /: Search • r: Refresh • Esc: Back • q: Quit")
	content.WriteString("\n\n")
	content.WriteString(instructions)

	return o.styles.GetBorderStyle().Render(content.String())
}

// renderEmptyState renders the empty state when no operations are available.
func (o *OperationPicker) renderEmptyState() string {
	content := o.styles.RenderError(fmt.Sprintf("No read-only operations found for %s", o.serviceName))
	content += "\n\n" + o.styles.RenderCaption("This service may not have any List*, Describe*, or Get* operations")
	content += "\n\n" + o.styles.RenderCaption("Press 'r' to refresh or 'q' to quit")
	return o.styles.GetBorderStyle().Render(content)
}

// renderOperationList renders the list of operations.
func (o *OperationPicker) renderOperationList() string {
	var content strings.Builder

	for i, operation := range o.operations {
		item := OperationItem{operation: operation}
		itemStr := item.Title()
		description := item.Description()

		// Highlight selected item
		if i == o.selected {
			itemStr = o.styles.RenderSelected("▶ " + itemStr)
			description = o.styles.RenderSelectedDescription(description)
		} else {
			itemStr = o.styles.RenderBody("  " + itemStr)
			description = o.styles.RenderCaption(description)
		}

		content.WriteString(itemStr)
		content.WriteString("\n")
		content.WriteString(description)
		content.WriteString("\n\n")
	}

	return content.String()
}

// loadOperations loads available operations from the provider.
func (o *OperationPicker) loadOperations() tea.Msg {
	operations, err := o.provider.GetListableOperations(o.ctx, o.serviceName)
	if err != nil {
		return OperationsLoadErrorMsg{Error: err}
	}
	return OperationsLoadedMsg{Operations: operations}
}

// performSearch performs fuzzy search on operations.
func (o *OperationPicker) performSearch() {
	if o.searchTerm == "" {
		return
	}

	// Use fuzzy finder to search operations
	index, err := fuzzyfinder.Find(
		o.operations,
		func(i int) string {
			return o.operations[i].Name
		},
		fuzzyfinder.WithQuery(o.searchTerm),
	)

	if err == nil && index >= 0 {
		o.selected = index
	}
}

// SetSize sets the size of the operation picker.
func (o *OperationPicker) SetSize(width, height int) {
	o.width = width
	o.height = height
}

// GetSelectedOperation returns the currently selected operation.
func (o *OperationPicker) GetSelectedOperation() *models.Operation {
	if o.selected >= 0 && o.selected < len(o.operations) {
		return o.operations[o.selected]
	}
	return nil
}

// getOperationType returns the type of operation based on its name.
func getOperationType(operationName string) string {
	name := strings.ToLower(operationName)

	if strings.HasPrefix(name, "list") {
		return "List"
	}
	if strings.HasPrefix(name, "describe") {
		return "Describe"
	}
	if strings.HasPrefix(name, "get") {
		return "Get"
	}
	if strings.HasPrefix(name, "search") {
		return "Search"
	}
	if strings.HasPrefix(name, "scan") {
		return "Scan"
	}
	if strings.HasPrefix(name, "query") {
		return "Query"
	}

	return "Read"
}

// Message types for operation picker
type (
	OperationsLoadedMsg struct {
		Operations []*models.Operation
	}
	OperationsLoadErrorMsg struct {
		Error error
	}
)
