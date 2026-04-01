// Package ui provides tests for the results list view.
package ui

import (
	"context"
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewResultsList(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	if rl == nil {
		t.Fatal("NewResultsList returned nil")
	}

	if rl.ctx != ctx {
		t.Error("Context not set correctly")
	}

	if rl.styles != styles {
		t.Error("Styles not set correctly")
	}

	if rl.pageSize != 20 {
		t.Errorf("Expected page size 20, got %d", rl.pageSize)
	}

	if rl.width != 80 {
		t.Errorf("Expected width 80, got %d", rl.width)
	}

	if rl.height != 24 {
		t.Errorf("Expected height 24, got %d", rl.height)
	}

	if rl.selectedCols == nil {
		t.Error("Selected columns map not initialized")
	}
}

func TestResultsListInit(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	cmd := rl.Init()
	if cmd != nil {
		t.Error("Init should return nil command")
	}
}

func TestResultsListUpdate_SetData(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	testData := []map[string]interface{}{
		{"id": "1", "name": "test1", "status": "active"},
		{"id": "2", "name": "test2", "status": "inactive"},
		{"id": "3", "name": "test3", "status": "active"},
	}
	testColumns := []string{"id", "name", "status"}

	msg := SetDataMsg{
		Data:    testData,
		Columns: testColumns,
	}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if len(updatedRL.data) != len(testData) {
		t.Errorf("Expected %d data items, got %d", len(testData), len(updatedRL.data))
	}

	if len(updatedRL.columns) != len(testColumns) {
		t.Errorf("Expected %d columns, got %d", len(testColumns), len(updatedRL.columns))
	}

	if len(updatedRL.selectedCols) != len(testColumns) {
		t.Errorf("Expected %d selected columns, got %d", len(testColumns), len(updatedRL.selectedCols))
	}

	// Check that all columns are selected by default
	for _, col := range testColumns {
		if !updatedRL.selectedCols[col] {
			t.Errorf("Column %s should be selected by default", col)
		}
	}

	if updatedRL.selectedRow != 0 {
		t.Errorf("Expected selected row 0, got %d", updatedRL.selectedRow)
	}

	if updatedRL.currentPage != 0 {
		t.Errorf("Expected current page 0, got %d", updatedRL.currentPage)
	}

	if cmd != nil {
		t.Error("SetData should not return a command")
	}
}

func TestResultsListUpdate_SetError(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	testError := &testError{message: "test error"}
	msg := SetErrorMsg{Error: testError}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if updatedRL.error != testError {
		t.Error("Error not set correctly")
	}

	if updatedRL.loading {
		t.Error("Loading should be false when error is set")
	}

	if cmd != nil {
		t.Error("SetError should not return a command")
	}
}

func TestResultsListUpdate_SetLoading(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	msg := SetLoadingMsg{Loading: true}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if !updatedRL.loading {
		t.Error("Loading should be true")
	}

	if cmd != nil {
		t.Error("SetLoading should not return a command")
	}
}

func TestResultsListUpdate_SetMessage(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	testMessage := "test message"
	msg := SetMessageMsg{Message: testMessage}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if updatedRL.message != testMessage {
		t.Errorf("Expected message '%s', got '%s'", testMessage, updatedRL.message)
	}

	if cmd != nil {
		t.Error("SetMessage should not return a command")
	}
}

func TestResultsListUpdate_ToggleColumn(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Set up test data
	testData := []map[string]interface{}{
		{"id": "1", "name": "test1", "status": "active"},
	}
	testColumns := []string{"id", "name", "status"}

	rl.data = testData
	rl.columns = testColumns
	rl.selectedCols = map[string]bool{
		"id":     true,
		"name":   true,
		"status": true,
	}

	// Toggle a column
	msg := ToggleColumnMsg{Column: "name"}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if updatedRL.selectedCols["name"] {
		t.Error("Column 'name' should be toggled off")
	}

	if !updatedRL.selectedCols["id"] {
		t.Error("Column 'id' should still be selected")
	}

	if !updatedRL.selectedCols["status"] {
		t.Error("Column 'status' should still be selected")
	}

	if cmd != nil {
		t.Error("ToggleColumn should not return a command")
	}
}

func TestResultsListUpdate_SetPage(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Set up test data with multiple pages
	testData := make([]map[string]interface{}, 50)
	for i := 0; i < 50; i++ {
		testData[i] = map[string]interface{}{
			"id":   i,
			"name": fmt.Sprintf("test%d", i),
		}
	}
	testColumns := []string{"id", "name"}

	rl.data = testData
	rl.columns = testColumns
	rl.selectedCols = map[string]bool{"id": true, "name": true}
	rl.filteredData = testData
	rl.calculatePagination()

	// Set page to 1
	msg := SetPageMsg{Page: 1}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if updatedRL.currentPage != 1 {
		t.Errorf("Expected current page 1, got %d", updatedRL.currentPage)
	}

	if updatedRL.selectedRow != 0 {
		t.Errorf("Expected selected row 0, got %d", updatedRL.selectedRow)
	}

	if cmd != nil {
		t.Error("SetPage should not return a command")
	}
}

func TestResultsListUpdate_SetSearch(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Set up test data
	testData := []map[string]interface{}{
		{"id": "1", "name": "apple", "status": "active"},
		{"id": "2", "name": "banana", "status": "inactive"},
		{"id": "3", "name": "cherry", "status": "active"},
	}
	testColumns := []string{"id", "name", "status"}

	rl.data = testData
	rl.columns = testColumns
	rl.selectedCols = map[string]bool{"id": true, "name": true, "status": true}

	// Set search term
	msg := SetSearchMsg{Term: "apple"}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if updatedRL.searchTerm != "apple" {
		t.Errorf("Expected search term 'apple', got '%s'", updatedRL.searchTerm)
	}

	if len(updatedRL.filteredData) != 1 {
		t.Errorf("Expected 1 filtered item, got %d", len(updatedRL.filteredData))
	}

	if cmd != nil {
		t.Error("SetSearch should not return a command")
	}
}

func TestResultsListUpdate_ToggleSearch(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Toggle search mode on
	msg := ToggleSearchMsg{}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if !updatedRL.searchMode {
		t.Error("Search mode should be true")
	}

	if cmd != nil {
		t.Error("ToggleSearch should not return a command")
	}

	// Toggle search mode off
	model, cmd = updatedRL.Update(ToggleSearchMsg{})

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok = model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if updatedRL.searchMode {
		t.Error("Search mode should be false")
	}

	if updatedRL.searchTerm != "" {
		t.Errorf("Expected empty search term, got '%s'", updatedRL.searchTerm)
	}
}

func TestResultsListUpdate_ToggleHelp(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Toggle help on
	msg := ToggleHelpMsg{}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if !updatedRL.showHelp {
		t.Error("Help should be shown")
	}

	if cmd != nil {
		t.Error("ToggleHelp should not return a command")
	}

	// Toggle help off
	model, cmd = updatedRL.Update(ToggleHelpMsg{})

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok = model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if updatedRL.showHelp {
		t.Error("Help should be hidden")
	}
}

func TestResultsListUpdate_Refresh(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Set up test data
	testData := []map[string]interface{}{
		{"id": "1", "name": "test1", "status": "active"},
	}
	testColumns := []string{"id", "name", "status"}

	rl.data = testData
	rl.columns = testColumns
	rl.selectedCols = map[string]bool{"id": true, "name": true, "status": true}
	rl.searchTerm = "test"
	rl.filteredData = []map[string]interface{}{}

	// Refresh
	msg := RefreshMsg{}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if len(updatedRL.filteredData) != 1 {
		t.Errorf("Expected 1 filtered item after refresh, got %d", len(updatedRL.filteredData))
	}

	if cmd != nil {
		t.Error("Refresh should not return a command")
	}
}

func TestResultsListUpdate_WindowSize(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	msg := tea.WindowSizeMsg{Width: 100, Height: 30}

	model, cmd := rl.Update(msg)

	if model == nil {
		t.Fatal("Update returned nil model")
	}

	updatedRL, ok := model.(*ResultsList)
	if !ok {
		t.Fatal("Update returned wrong model type")
	}

	if updatedRL.width != 100 {
		t.Errorf("Expected width 100, got %d", updatedRL.width)
	}

	if updatedRL.height != 30 {
		t.Errorf("Expected height 30, got %d", updatedRL.height)
	}

	if cmd != nil {
		t.Error("WindowSize should not return a command")
	}
}

func TestResultsListKeyPress(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Set up test data
	testData := []map[string]interface{}{
		{"id": "1", "name": "test1", "status": "active"},
		{"id": "2", "name": "test2", "status": "inactive"},
	}
	testColumns := []string{"id", "name", "status"}

	rl.data = testData
	rl.columns = testColumns
	rl.selectedCols = map[string]bool{"id": true, "name": true, "status": true}
	rl.filteredData = testData
	rl.calculatePagination()

	tests := []struct {
		name     string
		key      string
		expected func(*ResultsList) bool
	}{
		{
			name: "Search mode toggle",
			key:  "/",
			expected: func(rl *ResultsList) bool {
				return rl.searchMode
			},
		},
		{
			name: "Help toggle",
			key:  "h",
			expected: func(rl *ResultsList) bool {
				return rl.showHelp
			},
		},
		{
			name: "Move down",
			key:  "j",
			expected: func(rl *ResultsList) bool {
				return rl.selectedRow == 1
			},
		},
		{
			name: "Move up",
			key:  "k",
			expected: func(rl *ResultsList) bool {
				// After moving down to row 1, moving up should go back to row 0
				return rl.selectedRow == 0
			},
		},
		{
			name: "Go to top",
			key:  "g",
			expected: func(rl *ResultsList) bool {
				return rl.selectedRow == 0
			},
		},
		{
			name: "Go to bottom",
			key:  "G",
			expected: func(rl *ResultsList) bool {
				return rl.selectedRow == 1
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset state
			rl.selectedRow = 0
			rl.searchMode = false
			rl.showHelp = false

			// For move up test, first move down to row 1
			if tt.name == "Move up" {
				rl.selectedRow = 1
			}

			msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tt.key)}
			model, _ := rl.Update(msg)

			updatedRL, ok := model.(*ResultsList)
			if !ok {
				t.Fatal("Update returned wrong model type")
			}

			if !tt.expected(updatedRL) {
				t.Errorf("Key press '%s' did not produce expected result", tt.key)
			}
		})
	}
}

func TestResultsListFilterData(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	testData := []map[string]interface{}{
		{"id": "item1", "name": "apple", "status": "active"},
		{"id": "item2", "name": "banana", "status": "stopped"},
		{"id": "item3", "name": "cherry", "status": "active"},
		{"id": "item4", "name": "date", "status": "pending"},
	}
	testColumns := []string{"id", "name", "status"}

	rl.data = testData
	rl.columns = testColumns
	rl.selectedCols = map[string]bool{"id": true, "name": true, "status": true}

	tests := []struct {
		name          string
		searchTerm    string
		expectedCount int
		expectedFirst string
	}{
		{
			name:          "No search term",
			searchTerm:    "",
			expectedCount: 4,
			expectedFirst: "item1",
		},
		{
			name:          "Search by name",
			searchTerm:    "apple",
			expectedCount: 1,
			expectedFirst: "item1",
		},
		{
			name:          "Search by status",
			searchTerm:    "active",
			expectedCount: 2,
			expectedFirst: "item1",
		},
		{
			name:          "Search by partial name",
			searchTerm:    "a",
			expectedCount: 4,
			expectedFirst: "item1",
		},
		{
			name:          "Search case insensitive",
			searchTerm:    "APPLE",
			expectedCount: 1,
			expectedFirst: "item1",
		},
		{
			name:          "Search not found",
			searchTerm:    "xyz",
			expectedCount: 0,
			expectedFirst: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl.searchTerm = tt.searchTerm
			rl.filterData()

			if len(rl.filteredData) != tt.expectedCount {
				t.Errorf("Expected %d filtered items, got %d", tt.expectedCount, len(rl.filteredData))
			}

			if tt.expectedCount > 0 && tt.expectedFirst != "" {
				if rl.filteredData[0]["id"] != tt.expectedFirst {
					t.Errorf("Expected first item id '%s', got '%v'", tt.expectedFirst, rl.filteredData[0]["id"])
				}
			}
		})
	}
}

func TestResultsListCalculatePagination(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	tests := []struct {
		name          string
		dataCount     int
		pageSize      int
		expectedPages int
	}{
		{
			name:          "No data",
			dataCount:     0,
			pageSize:      20,
			expectedPages: 0,
		},
		{
			name:          "Single page",
			dataCount:     10,
			pageSize:      20,
			expectedPages: 1,
		},
		{
			name:          "Multiple pages",
			dataCount:     50,
			pageSize:      20,
			expectedPages: 3,
		},
		{
			name:          "Exact page boundary",
			dataCount:     40,
			pageSize:      20,
			expectedPages: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl.filteredData = make([]map[string]interface{}, tt.dataCount)
			rl.pageSize = tt.pageSize
			rl.calculatePagination()

			if rl.totalPages != tt.expectedPages {
				t.Errorf("Expected %d pages, got %d", tt.expectedPages, rl.totalPages)
			}
		})
	}
}

func TestResultsListGetCurrentPageData(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Set up test data
	testData := make([]map[string]interface{}, 50)
	for i := 0; i < 50; i++ {
		testData[i] = map[string]interface{}{
			"id":   i,
			"name": fmt.Sprintf("test%d", i),
		}
	}

	rl.filteredData = testData
	rl.pageSize = 20

	tests := []struct {
		name          string
		currentPage   int
		expectedLen   int
		expectedFirst int
		expectedLast  int
	}{
		{
			name:          "First page",
			currentPage:   0,
			expectedLen:   20,
			expectedFirst: 0,
			expectedLast:  19,
		},
		{
			name:          "Second page",
			currentPage:   1,
			expectedLen:   20,
			expectedFirst: 20,
			expectedLast:  39,
		},
		{
			name:          "Last page",
			currentPage:   2,
			expectedLen:   10,
			expectedFirst: 40,
			expectedLast:  49,
		},
		{
			name:          "Beyond last page",
			currentPage:   5,
			expectedLen:   0,
			expectedFirst: 0,
			expectedLast:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl.currentPage = tt.currentPage
			pageData := rl.getCurrentPageData()

			if len(pageData) != tt.expectedLen {
				t.Errorf("Expected %d items, got %d", tt.expectedLen, len(pageData))
			}

			if tt.expectedLen > 0 {
				if pageData[0]["id"] != tt.expectedFirst {
					t.Errorf("Expected first item id %d, got %v", tt.expectedFirst, pageData[0]["id"])
				}
				if pageData[len(pageData)-1]["id"] != tt.expectedLast {
					t.Errorf("Expected last item id %d, got %v", tt.expectedLast, pageData[len(pageData)-1]["id"])
				}
			}
		})
	}
}

func TestResultsListView(t *testing.T) {
	ctx := context.Background()
	styles := NewStyles()
	rl := NewResultsList(ctx, styles)

	// Test loading state
	rl.loading = true
	view := rl.View()
	if view == "" {
		t.Error("Loading view should not be empty")
	}

	// Test error state
	rl.loading = false
	rl.error = &testError{message: "test error"}
	view = rl.View()
	if view == "" {
		t.Error("Error view should not be empty")
	}

	// Test empty state
	rl.error = nil
	rl.data = []map[string]interface{}{}
	view = rl.View()
	if view == "" {
		t.Error("Empty view should not be empty")
	}

	// Test table state
	rl.data = []map[string]interface{}{
		{"id": "1", "name": "test1", "status": "active"},
	}
	rl.columns = []string{"id", "name", "status"}
	rl.selectedCols = map[string]bool{"id": true, "name": true, "status": true}
	rl.filteredData = rl.data
	rl.calculatePagination()
	view = rl.View()
	if view == "" {
		t.Error("Table view should not be empty")
	}
}

// testError is a simple error type for testing
type testError struct {
	message string
}

func (e *testError) Error() string {
	return e.message
}
