// Package ui provides the profile picker view for AWS profile selection.
package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ktr0731/go-fuzzyfinder"
)

// ProfilePicker represents the profile selection view.
type ProfilePicker struct {
	ctx        context.Context
	profiles   []string
	selected   int
	searchMode bool
	searchTerm string
	styles     *Styles
	width      int
	height     int
	executor   ProfileProvider
}

// ProfileProvider interface for getting available profiles.
type ProfileProvider interface {
	GetAvailableProfiles(ctx context.Context) ([]string, error)
}

// ProfileItem represents a profile item in the list.
type ProfileItem struct {
	profile string
}

// Title returns the profile name as the title.
func (p ProfileItem) Title() string {
	return p.profile
}

// Description returns a description for the profile.
func (p ProfileItem) Description() string {
	return fmt.Sprintf("AWS Profile: %s", p.profile)
}

// FilterValue returns the profile name for filtering.
func (p ProfileItem) FilterValue() string {
	return p.profile
}

// NewProfilePicker creates a new profile picker view.
func NewProfilePicker(ctx context.Context, executor ProfileProvider) *ProfilePicker {
	return &ProfilePicker{
		ctx:      ctx,
		profiles: []string{},
		selected: 0,
		styles:   NewStyles(),
		width:    80,
		height:   24,
		executor: executor,
	}
}

// Init initializes the profile picker.
func (p *ProfilePicker) Init() tea.Cmd {
	return p.loadProfiles
}

// Update handles messages for the profile picker.
func (p *ProfilePicker) Update(msg tea.Msg) (View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return p, tea.Quit
		case "esc":
			if p.searchMode {
				p.searchMode = false
				p.searchTerm = ""
				return p, nil
			}
			return p, tea.Quit
		case "enter":
			if p.searchMode {
				if len(p.searchTerm) > 0 {
					p.performSearch()
				}
				p.searchMode = false
				p.searchTerm = ""
				return p, nil
			}
			if len(p.profiles) > 0 && p.selected < len(p.profiles) {
				selectedProfile := p.profiles[p.selected]
				return p, func() tea.Msg {
					return SetProfileMsg{Profile: selectedProfile}
				}
			}
		case "/":
			p.searchMode = true
			p.searchTerm = ""
			return p, nil
		case "up", "k":
			if p.selected > 0 {
				p.selected--
			}
			return p, nil
		case "down", "j":
			if p.selected < len(p.profiles)-1 {
				p.selected++
			}
			return p, nil
		case "g":
			p.selected = 0
			return p, nil
		case "G":
			p.selected = len(p.profiles) - 1
			return p, nil
		}

		// Handle search input
		if p.searchMode {
			switch msg.String() {
			case "backspace":
				if len(p.searchTerm) > 0 {
					p.searchTerm = p.searchTerm[:len(p.searchTerm)-1]
				}
			default:
				if len(msg.String()) == 1 {
					p.searchTerm += msg.String()
				}
			}
			return p, nil
		}

	case ProfileLoadedMsg:
		p.profiles = msg.Profiles
		if len(p.profiles) > 0 {
			p.selected = 0
		}
		return p, nil

	case ProfileLoadErrorMsg:
		// Handle error - could show error message or fallback
		return p, func() tea.Msg {
			return SetErrorMsg{Error: msg.Error}
		}
	}

	return p, nil
}

// View renders the profile picker.
func (p *ProfilePicker) View() string {
	if len(p.profiles) == 0 {
		return p.renderEmptyState()
	}

	var content strings.Builder

	// Title
	title := p.styles.RenderTitle("Select AWS Profile")
	content.WriteString(title)
	content.WriteString("\n\n")

	// Search mode indicator
	if p.searchMode {
		searchPrompt := p.styles.RenderCaption(fmt.Sprintf("Search: %s_", p.searchTerm))
		content.WriteString(searchPrompt)
		content.WriteString("\n\n")
	}

	// Profile list
	content.WriteString(p.renderProfileList())

	// Instructions
	instructions := p.styles.RenderCaption("↑/↓: Navigate • Enter: Select • /: Search • Esc: Back • q: Quit")
	content.WriteString("\n\n")
	content.WriteString(instructions)

	return p.styles.GetBorderStyle().Render(content.String())
}

// renderEmptyState renders the empty state when no profiles are available.
func (p *ProfilePicker) renderEmptyState() string {
	content := p.styles.RenderError("No AWS profiles found")
	content += "\n\n" + p.styles.RenderCaption("Please configure AWS CLI with 'aws configure' or set up profiles")
	content += "\n\n" + p.styles.RenderCaption("Press 'q' to quit")
	return p.styles.GetBorderStyle().Render(content)
}

// renderProfileList renders the list of profiles.
func (p *ProfilePicker) renderProfileList() string {
	var content strings.Builder

	for i, profile := range p.profiles {
		item := ProfileItem{profile: profile}
		itemStr := item.Title()

		// Highlight selected item
		if i == p.selected {
			itemStr = p.styles.RenderSelected("▶ " + itemStr)
		} else {
			itemStr = p.styles.RenderBody("  " + itemStr)
		}

		content.WriteString(itemStr)
		content.WriteString("\n")
	}

	return content.String()
}

// loadProfiles loads available profiles from the executor.
func (p *ProfilePicker) loadProfiles() tea.Msg {
	profiles, err := p.executor.GetAvailableProfiles(p.ctx)
	if err != nil {
		return ProfileLoadErrorMsg{Error: err}
	}
	return ProfileLoadedMsg{Profiles: profiles}
}

// performSearch performs fuzzy search on profiles.
func (p *ProfilePicker) performSearch() {
	if p.searchTerm == "" {
		return
	}

	// Use fuzzy finder to search profiles
	index, err := fuzzyfinder.Find(
		p.profiles,
		func(i int) string {
			return p.profiles[i]
		},
		fuzzyfinder.WithQuery(p.searchTerm),
	)

	if err == nil && index >= 0 {
		p.selected = index
	}
}

// SetSize sets the size of the profile picker.
func (p *ProfilePicker) SetSize(width, height int) {
	p.width = width
	p.height = height
}

// GetSelectedProfile returns the currently selected profile.
func (p *ProfilePicker) GetSelectedProfile() string {
	if p.selected >= 0 && p.selected < len(p.profiles) {
		return p.profiles[p.selected]
	}
	return ""
}

// Message types for profile picker
type (
	ProfileLoadedMsg struct {
		Profiles []string
	}
	ProfileLoadErrorMsg struct {
		Error error
	}
)
