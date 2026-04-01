// Package ui provides the region picker view for AWS region selection.
package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ktr0731/go-fuzzyfinder"
)

// RegionPicker represents the region selection view.
type RegionPicker struct {
	ctx        context.Context
	regions    []string
	selected   int
	searchMode bool
	searchTerm string
	styles     *Styles
	width      int
	height     int
	executor   RegionProvider
}

// RegionProvider interface for getting available regions.
type RegionProvider interface {
	GetAvailableRegions(ctx context.Context) ([]string, error)
}

// RegionItem represents a region item in the list.
type RegionItem struct {
	region string
}

// Title returns the region name as the title.
func (r RegionItem) Title() string {
	return r.region
}

// Description returns a description for the region.
func (r RegionItem) Description() string {
	return fmt.Sprintf("AWS Region: %s", r.region)
}

// FilterValue returns the region name for filtering.
func (r RegionItem) FilterValue() string {
	return r.region
}

// NewRegionPicker creates a new region picker view.
func NewRegionPicker(ctx context.Context, executor RegionProvider) *RegionPicker {
	return &RegionPicker{
		ctx:      ctx,
		regions:  []string{},
		selected: 0,
		styles:   NewStyles(),
		width:    80,
		height:   24,
		executor: executor,
	}
}

// Init initializes the region picker.
func (r *RegionPicker) Init() tea.Cmd {
	return r.loadRegions
}

// Update handles messages for the region picker.
func (r *RegionPicker) Update(msg tea.Msg) (View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return r, tea.Quit
		case "esc":
			if r.searchMode {
				r.searchMode = false
				r.searchTerm = ""
				return r, nil
			}
			return r, tea.Quit
		case "enter":
			if r.searchMode {
				if len(r.searchTerm) > 0 {
					r.performSearch()
				}
				r.searchMode = false
				r.searchTerm = ""
				return r, nil
			}
			if len(r.regions) > 0 && r.selected < len(r.regions) {
				selectedRegion := r.regions[r.selected]
				return r, func() tea.Msg {
					return SetRegionMsg{Region: selectedRegion}
				}
			}
		case "/":
			r.searchMode = true
			r.searchTerm = ""
			return r, nil
		case "up", "k":
			if r.selected > 0 {
				r.selected--
			}
			return r, nil
		case "down", "j":
			if r.selected < len(r.regions)-1 {
				r.selected++
			}
			return r, nil
		case "g":
			r.selected = 0
			return r, nil
		case "G":
			r.selected = len(r.regions) - 1
			return r, nil
		}

		// Handle search input
		if r.searchMode {
			switch msg.String() {
			case "backspace":
				if len(r.searchTerm) > 0 {
					r.searchTerm = r.searchTerm[:len(r.searchTerm)-1]
				}
			default:
				if len(msg.String()) == 1 {
					r.searchTerm += msg.String()
				}
			}
			return r, nil
		}

	case RegionLoadedMsg:
		r.regions = msg.Regions
		if len(r.regions) > 0 {
			r.selected = 0
		}
		return r, nil

	case RegionLoadErrorMsg:
		// Handle error - could show error message or fallback
		return r, func() tea.Msg {
			return SetErrorMsg{Error: msg.Error}
		}
	}

	return r, nil
}

// View renders the region picker.
func (r *RegionPicker) View() string {
	if len(r.regions) == 0 {
		return r.renderEmptyState()
	}

	var content strings.Builder

	// Title
	title := r.styles.RenderTitle("Select AWS Region")
	content.WriteString(title)
	content.WriteString("\n\n")

	// Search mode indicator
	if r.searchMode {
		searchPrompt := r.styles.RenderCaption(fmt.Sprintf("Search: %s_", r.searchTerm))
		content.WriteString(searchPrompt)
		content.WriteString("\n\n")
	}

	// Region list
	content.WriteString(r.renderRegionList())

	// Instructions
	instructions := r.styles.RenderCaption("↑/↓: Navigate • Enter: Select • /: Search • Esc: Back • q: Quit")
	content.WriteString("\n\n")
	content.WriteString(instructions)

	return r.styles.GetBorderStyle().Render(content.String())
}

// renderEmptyState renders the empty state when no regions are available.
func (r *RegionPicker) renderEmptyState() string {
	content := r.styles.RenderError("No AWS regions found")
	content += "\n\n" + r.styles.RenderCaption("Please check your AWS CLI configuration")
	content += "\n\n" + r.styles.RenderCaption("Press 'q' to quit")
	return r.styles.GetBorderStyle().Render(content)
}

// renderRegionList renders the list of regions.
func (r *RegionPicker) renderRegionList() string {
	var content strings.Builder

	for i, region := range r.regions {
		item := RegionItem{region: region}
		itemStr := item.Title()

		// Add region description
		description := r.getRegionDescription(region)
		if description != "" {
			itemStr += " - " + description
		}

		// Highlight selected item
		if i == r.selected {
			itemStr = r.styles.RenderSelected("▶ " + itemStr)
		} else {
			itemStr = r.styles.RenderBody("  " + itemStr)
		}

		content.WriteString(itemStr)
		content.WriteString("\n")
	}

	return content.String()
}

// getRegionDescription returns a human-readable description for a region.
func (r *RegionPicker) getRegionDescription(region string) string {
	descriptions := map[string]string{
		"us-east-1":      "US East (N. Virginia)",
		"us-east-2":      "US East (Ohio)",
		"us-west-1":      "US West (N. California)",
		"us-west-2":      "US West (Oregon)",
		"eu-west-1":      "Europe (Ireland)",
		"eu-west-2":      "Europe (London)",
		"eu-west-3":      "Europe (Paris)",
		"eu-central-1":   "Europe (Frankfurt)",
		"ap-southeast-1": "Asia Pacific (Singapore)",
		"ap-southeast-2": "Asia Pacific (Sydney)",
		"ap-northeast-1": "Asia Pacific (Tokyo)",
		"ap-northeast-2": "Asia Pacific (Seoul)",
		"ap-south-1":     "Asia Pacific (Mumbai)",
		"ca-central-1":   "Canada (Central)",
		"sa-east-1":      "South America (São Paulo)",
	}

	if desc, exists := descriptions[region]; exists {
		return desc
	}
	return ""
}

// loadRegions loads available regions from the executor.
func (r *RegionPicker) loadRegions() tea.Msg {
	regions, err := r.executor.GetAvailableRegions(r.ctx)
	if err != nil {
		return RegionLoadErrorMsg{Error: err}
	}
	return RegionLoadedMsg{Regions: regions}
}

// performSearch performs fuzzy search on regions.
func (r *RegionPicker) performSearch() {
	if r.searchTerm == "" {
		return
	}

	// Use fuzzy finder to search regions
	index, err := fuzzyfinder.Find(
		r.regions,
		func(i int) string {
			return r.regions[i]
		},
		fuzzyfinder.WithQuery(r.searchTerm),
	)

	if err == nil && index >= 0 {
		r.selected = index
	}
}

// SetSize sets the size of the region picker.
func (r *RegionPicker) SetSize(width, height int) {
	r.width = width
	r.height = height
}

// GetSelectedRegion returns the currently selected region.
func (r *RegionPicker) GetSelectedRegion() string {
	if r.selected >= 0 && r.selected < len(r.regions) {
		return r.regions[r.selected]
	}
	return ""
}

// Message types for region picker
type (
	RegionLoadedMsg struct {
		Regions []string
	}
	RegionLoadErrorMsg struct {
		Error error
	}
)
