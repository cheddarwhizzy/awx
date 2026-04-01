// Package ui provides the results list view for displaying AWS operation results.
package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ResultsList represents the results display view.
type ResultsList struct {
	ctx          context.Context
	data         []map[string]interface{}
	filteredData []map[string]interface{}
	columns      []string
	selectedCols map[string]bool
	selectedRow  int
	searchMode   bool
	searchTerm   string
	pageSize     int
	currentPage  int
	totalPages   int
	styles       *Styles
	width        int
	height       int
	loading      bool
	error        error
	message      string
	showHelp     bool
	lastUpdate   time.Time
}

// ResultsListMsg represents messages for the results list.
type (
	SetDataMsg struct {
		Data    []map[string]interface{}
		Columns []string
	}
	ToggleColumnMsg struct {
		Column string
	}
	SetPageMsg struct {
		Page int
	}
	SetSearchMsg struct {
		Term string
	}
	ToggleSearchMsg struct{}
	ToggleHelpMsg   struct{}
	RefreshMsg      struct{}
)

// NewResultsList creates a new results list view.
func NewResultsList(ctx context.Context, styles *Styles) *ResultsList {
	return &ResultsList{
		ctx:          ctx,
		columns:      []string{},
		selectedCols: make(map[string]bool),
		pageSize:     20,
		currentPage:  0,
		styles:       styles,
		width:        80,
		height:       24,
		loading:      false,
		showHelp:     false,
		lastUpdate:   time.Now(),
	}
}

// Init initializes the results list.
func (r *ResultsList) Init() tea.Cmd {
	return nil
}

// Update handles messages for the results list.
func (r *ResultsList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return r.handleKeyPress(msg)
	case SetDataMsg:
		return r.handleSetData(msg)
	case SetErrorMsg:
		return r.handleSetError(msg)
	case SetLoadingMsg:
		return r.handleSetLoading(msg)
	case SetMessageMsg:
		return r.handleSetMessage(msg)
	case ToggleColumnMsg:
		return r.handleToggleColumn(msg)
	case SetPageMsg:
		return r.handleSetPage(msg)
	case SetSearchMsg:
		return r.handleSetSearch(msg)
	case ToggleSearchMsg:
		return r.handleToggleSearch()
	case ToggleHelpMsg:
		return r.handleToggleHelp()
	case RefreshMsg:
		return r.handleRefresh()
	case tea.WindowSizeMsg:
		r.width = msg.Width
		r.height = msg.Height
		return r, nil
	}
	return r, nil
}

// View renders the results list.
func (r *ResultsList) View() string {
	if r.loading {
		return r.renderLoading()
	}

	if r.error != nil {
		return r.renderError()
	}

	if len(r.data) == 0 {
		return r.renderEmpty()
	}

	return r.renderTable()
}

// handleKeyPress handles keyboard input.
func (r *ResultsList) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return r, tea.Quit
	case "esc":
		if r.searchMode {
			r.searchMode = false
			r.searchTerm = ""
			r.filteredData = r.data
			return r, nil
		}
		return r, tea.Quit
	case "/":
		r.searchMode = true
		return r, nil
	case "h":
		r.showHelp = !r.showHelp
		return r, nil
	case "c":
		return r, r.toggleCurrentColumn()
	case "p":
		return r, r.showColumnPicker()
	case "r":
		return r, r.refresh()
	case "j", "down":
		return r, r.moveDown()
	case "k", "up":
		return r, r.moveUp()
	case "g":
		return r, r.goToTop()
	case "G":
		return r, r.goToBottom()
	case "n":
		return r, r.nextPage()
	case "b":
		return r, r.previousPage()
	case "enter":
		return r, r.selectRow()
	case "left":
		return r, r.moveLeft()
	case "right":
		return r, r.moveRight()
	}

	// Handle search input
	if r.searchMode {
		switch msg.String() {
		case "backspace":
			if len(r.searchTerm) > 0 {
				r.searchTerm = r.searchTerm[:len(r.searchTerm)-1]
			}
		case "enter":
			r.searchMode = false
		default:
			if len(msg.String()) == 1 {
				r.searchTerm += msg.String()
			}
		}
		r.filterData()
		return r, nil
	}

	return r, nil
}

// handleSetData handles setting the data for display.
func (r *ResultsList) handleSetData(msg SetDataMsg) (tea.Model, tea.Cmd) {
	r.data = msg.Data
	r.columns = msg.Columns
	r.selectedRow = 0
	r.currentPage = 0
	r.searchTerm = ""
	r.searchMode = false
	r.error = nil
	r.message = ""

	// Initialize selected columns (select all by default)
	r.selectedCols = make(map[string]bool)
	for _, col := range r.columns {
		r.selectedCols[col] = true
	}

	r.filterData()
	r.calculatePagination()
	r.lastUpdate = time.Now()

	return r, nil
}

// handleSetError handles setting an error message.
func (r *ResultsList) handleSetError(msg SetErrorMsg) (tea.Model, tea.Cmd) {
	r.error = msg.Error
	r.loading = false
	return r, nil
}

// handleSetLoading handles setting the loading state.
func (r *ResultsList) handleSetLoading(msg SetLoadingMsg) (tea.Model, tea.Cmd) {
	r.loading = msg.Loading
	return r, nil
}

// handleSetMessage handles setting a message.
func (r *ResultsList) handleSetMessage(msg SetMessageMsg) (tea.Model, tea.Cmd) {
	r.message = msg.Message
	return r, nil
}

// handleToggleColumn handles toggling column visibility.
func (r *ResultsList) handleToggleColumn(msg ToggleColumnMsg) (tea.Model, tea.Cmd) {
	if _, exists := r.selectedCols[msg.Column]; exists {
		r.selectedCols[msg.Column] = !r.selectedCols[msg.Column]
	}
	return r, nil
}

// handleSetPage handles setting the current page.
func (r *ResultsList) handleSetPage(msg SetPageMsg) (tea.Model, tea.Cmd) {
	if msg.Page >= 0 && msg.Page < r.totalPages {
		r.currentPage = msg.Page
		r.selectedRow = 0
	}
	return r, nil
}

// handleSetSearch handles setting the search term.
func (r *ResultsList) handleSetSearch(msg SetSearchMsg) (tea.Model, tea.Cmd) {
	r.searchTerm = msg.Term
	r.filterData()
	return r, nil
}

// handleToggleSearch handles toggling search mode.
func (r *ResultsList) handleToggleSearch() (tea.Model, tea.Cmd) {
	r.searchMode = !r.searchMode
	if !r.searchMode {
		r.searchTerm = ""
		r.filteredData = r.data
	}
	return r, nil
}

// handleToggleHelp handles toggling help display.
func (r *ResultsList) handleToggleHelp() (tea.Model, tea.Cmd) {
	r.showHelp = !r.showHelp
	return r, nil
}

// handleRefresh handles refreshing the data.
func (r *ResultsList) handleRefresh() (tea.Model, tea.Cmd) {
	r.filterData()
	r.calculatePagination()
	r.lastUpdate = time.Now()
	return r, nil
}

// filterData applies the current search filter to the data.
func (r *ResultsList) filterData() {
	if r.searchTerm == "" {
		r.filteredData = r.data
		return
	}

	var filtered []map[string]interface{}
	for _, row := range r.data {
		if r.matchesSearch(row, r.searchTerm) {
			filtered = append(filtered, row)
		}
	}
	r.filteredData = filtered
}

// matchesSearch checks if a row matches the search term.
func (r *ResultsList) matchesSearch(row map[string]interface{}, term string) bool {
	term = strings.ToLower(term)
	for _, col := range r.columns {
		if r.selectedCols[col] {
			if value, exists := row[col]; exists {
				valueStr := fmt.Sprintf("%v", value)
				if strings.Contains(strings.ToLower(valueStr), term) {
					return true
				}
			}
		}
	}
	return false
}

// calculatePagination calculates pagination information.
func (r *ResultsList) calculatePagination() {
	if len(r.filteredData) == 0 {
		r.totalPages = 0
		return
	}
	r.totalPages = (len(r.filteredData) + r.pageSize - 1) / r.pageSize
	if r.currentPage >= r.totalPages {
		r.currentPage = 0
	}
}

// getCurrentColumn returns the currently selected column.
func (r *ResultsList) getCurrentColumn() string {
	visibleCols := r.getVisibleColumns()
	if len(visibleCols) == 0 {
		return ""
	}
	colIndex := r.selectedRow % len(visibleCols)
	return visibleCols[colIndex]
}

// getVisibleColumns returns the currently visible columns.
func (r *ResultsList) getVisibleColumns() []string {
	var visible []string
	for _, col := range r.columns {
		if r.selectedCols[col] {
			visible = append(visible, col)
		}
	}
	return visible
}

// getCurrentPageData returns the data for the current page.
func (r *ResultsList) getCurrentPageData() []map[string]interface{} {
	start := r.currentPage * r.pageSize
	end := start + r.pageSize
	if end > len(r.filteredData) {
		end = len(r.filteredData)
	}
	if start >= len(r.filteredData) {
		return []map[string]interface{}{}
	}
	return r.filteredData[start:end]
}

// moveDown moves the selection down.
func (r *ResultsList) moveDown() tea.Cmd {
	pageData := r.getCurrentPageData()
	if len(pageData) == 0 {
		return nil
	}
	r.selectedRow = (r.selectedRow + 1) % len(pageData)
	return nil
}

// moveUp moves the selection up.
func (r *ResultsList) moveUp() tea.Cmd {
	pageData := r.getCurrentPageData()
	if len(pageData) == 0 {
		return nil
	}
	r.selectedRow = (r.selectedRow - 1 + len(pageData)) % len(pageData)
	return nil
}

// goToTop goes to the first row.
func (r *ResultsList) goToTop() tea.Cmd {
	r.selectedRow = 0
	return nil
}

// goToBottom goes to the last row.
func (r *ResultsList) goToBottom() tea.Cmd {
	pageData := r.getCurrentPageData()
	if len(pageData) > 0 {
		r.selectedRow = len(pageData) - 1
	}
	return nil
}

// nextPage goes to the next page.
func (r *ResultsList) nextPage() tea.Cmd {
	if r.currentPage < r.totalPages-1 {
		r.currentPage++
		r.selectedRow = 0
	}
	return nil
}

// previousPage goes to the previous page.
func (r *ResultsList) previousPage() tea.Cmd {
	if r.currentPage > 0 {
		r.currentPage--
		r.selectedRow = 0
	}
	return nil
}

// selectRow selects the current row.
func (r *ResultsList) selectRow() tea.Cmd {
	pageData := r.getCurrentPageData()
	if r.selectedRow < len(pageData) {
		// Return the selected row data
		selectedData := pageData[r.selectedRow]
		return func() tea.Msg {
			return SelectedRowMsg{Data: selectedData}
		}
	}
	return nil
}

// moveLeft moves the column selection left.
func (r *ResultsList) moveLeft() tea.Cmd {
	// Implementation for column navigation
	return nil
}

// moveRight moves the column selection right.
func (r *ResultsList) moveRight() tea.Cmd {
	// Implementation for column navigation
	return nil
}

// toggleCurrentColumn toggles the current column visibility.
func (r *ResultsList) toggleCurrentColumn() tea.Cmd {
	col := r.getCurrentColumn()
	if col != "" {
		return func() tea.Msg {
			return ToggleColumnMsg{Column: col}
		}
	}
	return nil
}

// refresh refreshes the data.
func (r *ResultsList) refresh() tea.Cmd {
	return func() tea.Msg {
		return RefreshMsg{}
	}
}

// showColumnPicker shows the column picker.
func (r *ResultsList) showColumnPicker() tea.Cmd {
	return func() tea.Msg {
		return ShowColumnPickerMsg{}
	}
}

// renderLoading renders the loading state.
func (r *ResultsList) renderLoading() string {
	content := r.styles.Title.Render("Loading results...")
	content += "\n\n"
	content += r.styles.Body.Render("Please wait while we fetch the data...")
	return lipgloss.Place(r.width, r.height, lipgloss.Center, lipgloss.Center, content)
}

// renderError renders the error state.
func (r *ResultsList) renderError() string {
	content := r.styles.ErrorText.Render("Error loading results")
	content += "\n\n"
	content += r.styles.Body.Render(r.error.Error())
	content += "\n\n"
	content += r.styles.Caption.Render("Press 'q' to quit or 'r' to retry")
	return lipgloss.Place(r.width, r.height, lipgloss.Center, lipgloss.Center, content)
}

// renderEmpty renders the empty state.
func (r *ResultsList) renderEmpty() string {
	content := r.styles.Title.Render("No results found")
	content += "\n\n"
	content += r.styles.Body.Render("No data available to display.")
	content += "\n\n"
	content += r.styles.Caption.Render("Press 'q' to quit")
	return lipgloss.Place(r.width, r.height, lipgloss.Center, lipgloss.Center, content)
}

// renderTable renders the results table.
func (r *ResultsList) renderTable() string {
	var content strings.Builder

	// Header
	content.WriteString(r.renderHeader())
	content.WriteString("\n")

	// Table
	content.WriteString(r.renderTableContent())
	content.WriteString("\n")

	// Footer
	content.WriteString(r.renderFooter())

	return content.String()
}

// renderHeader renders the table header.
func (r *ResultsList) renderHeader() string {
	var header strings.Builder

	// Title
	title := fmt.Sprintf("Results (%d items)", len(r.filteredData))
	if r.searchTerm != "" {
		title += fmt.Sprintf(" - Filtered by: '%s'", r.searchTerm)
	}
	header.WriteString(r.styles.Title.Render(title))
	header.WriteString("\n\n")

	// Search indicator
	if r.searchMode {
		header.WriteString(r.styles.Input.Render(fmt.Sprintf("Search: %s_", r.searchTerm)))
		header.WriteString("\n")
	}

	// Column headers
	visibleCols := r.getVisibleColumns()
	if len(visibleCols) > 0 {
		header.WriteString(r.renderColumnHeaders(visibleCols))
		header.WriteString("\n")
	}

	return header.String()
}

// renderColumnHeaders renders the column headers.
func (r *ResultsList) renderColumnHeaders(columns []string) string {
	var headers []string
	for _, col := range columns {
		header := r.styles.Header.Render(col)
		headers = append(headers, header)
	}
	return strings.Join(headers, " | ")
}

// renderTableContent renders the table content.
func (r *ResultsList) renderTableContent() string {
	pageData := r.getCurrentPageData()
	if len(pageData) == 0 {
		return r.styles.Body.Render("No data to display")
	}

	var rows []string
	visibleCols := r.getVisibleColumns()

	for i, row := range pageData {
		var cells []string
		for _, col := range visibleCols {
			value := ""
			if val, exists := row[col]; exists {
				value = fmt.Sprintf("%v", val)
			}

			// Truncate long values
			if len(value) > 30 {
				value = value[:27] + "..."
			}

			cell := r.styles.Body.Render(value)
			if i == r.selectedRow {
				cell = r.styles.Selected.Render(value)
			}
			cells = append(cells, cell)
		}
		rows = append(rows, strings.Join(cells, " | "))
	}

	return strings.Join(rows, "\n")
}

// renderFooter renders the table footer.
func (r *ResultsList) renderFooter() string {
	var footer strings.Builder

	// Pagination info
	if r.totalPages > 1 {
		pagination := fmt.Sprintf("Page %d of %d", r.currentPage+1, r.totalPages)
		footer.WriteString(r.styles.Caption.Render(pagination))
		footer.WriteString("\n")
	}

	// Help text
	if r.showHelp {
		footer.WriteString(r.renderHelp())
	} else {
		footer.WriteString(r.styles.Caption.Render("Press 'h' for help, 'q' to quit"))
	}

	return footer.String()
}

// renderHelp renders the help text.
func (r *ResultsList) renderHelp() string {
	help := []string{
		"Keyboard Shortcuts:",
		"  / - Search mode",
		"  h - Toggle help",
		"  c - Toggle current column",
		"  p - Column picker",
		"  r - Refresh data",
		"  j/↓ - Move down",
		"  k/↑ - Move up",
		"  g - Go to top",
		"  G - Go to bottom",
		"  n - Next page",
		"  b - Previous page",
		"  Enter - Select row",
		"  Esc - Exit search/quit",
		"  q - Quit",
	}

	return r.styles.Caption.Render(strings.Join(help, "\n"))
}

// SelectedRowMsg represents a message when a row is selected.
type SelectedRowMsg struct {
	Data map[string]interface{}
}

// ShowColumnPickerMsg represents a message to show the column picker.
type ShowColumnPickerMsg struct{}
