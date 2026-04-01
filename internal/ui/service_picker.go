// Package ui provides the service picker view for AWS service selection.
package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ktr0731/go-fuzzyfinder"
)

// ServicePicker represents the service selection view.
type ServicePicker struct {
	ctx        context.Context
	services   []string
	selected   int
	searchMode bool
	searchTerm string
	styles     *Styles
	width      int
	height     int
	registry   ServiceProvider
}

// ServiceProvider interface for getting available services.
type ServiceProvider interface {
	GetAvailableServices(ctx context.Context) ([]string, error)
}

// ServiceItem represents a service item in the list.
type ServiceItem struct {
	service string
}

// Title returns the service name as the title.
func (s ServiceItem) Title() string {
	return s.service
}

// Description returns a description for the service.
func (s ServiceItem) Description() string {
	// Get service category for better UX
	category := getServiceCategory(s.service)
	return fmt.Sprintf("AWS Service: %s (%s)", s.service, category)
}

// FilterValue returns the service name for filtering.
func (s ServiceItem) FilterValue() string {
	return s.service
}

// NewServicePicker creates a new service picker view.
func NewServicePicker(ctx context.Context, registry ServiceProvider) *ServicePicker {
	return &ServicePicker{
		ctx:      ctx,
		services: []string{},
		selected: 0,
		styles:   NewStyles(),
		width:    80,
		height:   24,
		registry: registry,
	}
}

// Init initializes the service picker.
func (s *ServicePicker) Init() tea.Cmd {
	return s.loadServices
}

// Update handles messages for the service picker.
func (s *ServicePicker) Update(msg tea.Msg) (View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return s, tea.Quit
		case "esc":
			if s.searchMode {
				s.searchMode = false
				s.searchTerm = ""
				return s, nil
			}
			return s, tea.Quit
		case "enter":
			if s.searchMode {
				if len(s.searchTerm) > 0 {
					s.performSearch()
				}
				s.searchMode = false
				s.searchTerm = ""
				return s, nil
			}
			if len(s.services) > 0 && s.selected < len(s.services) {
				selectedService := s.services[s.selected]
				return s, func() tea.Msg {
					return SetServiceMsg{Service: selectedService}
				}
			}
		case "/":
			s.searchMode = true
			s.searchTerm = ""
			return s, nil
		case "up", "k":
			if s.selected > 0 {
				s.selected--
			}
			return s, nil
		case "down", "j":
			if s.selected < len(s.services)-1 {
				s.selected++
			}
			return s, nil
		case "g":
			s.selected = 0
			return s, nil
		case "G":
			s.selected = len(s.services) - 1
			return s, nil
		case "r":
			// Refresh services
			return s, s.loadServices
		}

		// Handle search input
		if s.searchMode {
			switch msg.String() {
			case "backspace":
				if len(s.searchTerm) > 0 {
					s.searchTerm = s.searchTerm[:len(s.searchTerm)-1]
				}
			default:
				if len(msg.String()) == 1 {
					s.searchTerm += msg.String()
				}
			}
			return s, nil
		}

	case ServicesLoadedMsg:
		s.services = msg.Services
		if len(s.services) > 0 {
			s.selected = 0
		}
		return s, nil

	case ServicesLoadErrorMsg:
		// Handle error - could show error message or fallback
		return s, func() tea.Msg {
			return SetErrorMsg{Error: msg.Error}
		}
	}

	return s, nil
}

// View renders the service picker.
func (s *ServicePicker) View() string {
	if len(s.services) == 0 {
		return s.renderEmptyState()
	}

	var content strings.Builder

	// Title
	title := s.styles.RenderTitle("Select AWS Service")
	content.WriteString(title)
	content.WriteString("\n\n")

	// Search mode indicator
	if s.searchMode {
		searchPrompt := s.styles.RenderCaption(fmt.Sprintf("Search: %s_", s.searchTerm))
		content.WriteString(searchPrompt)
		content.WriteString("\n\n")
	}

	// Service list
	content.WriteString(s.renderServiceList())

	// Instructions
	instructions := s.styles.RenderCaption("↑/↓: Navigate • Enter: Select • /: Search • r: Refresh • Esc: Back • q: Quit")
	content.WriteString("\n\n")
	content.WriteString(instructions)

	return s.styles.GetBorderStyle().Render(content.String())
}

// renderEmptyState renders the empty state when no services are available.
func (s *ServicePicker) renderEmptyState() string {
	content := s.styles.RenderError("No AWS services found")
	content += "\n\n" + s.styles.RenderCaption("Please check your AWS CLI configuration and try refreshing")
	content += "\n\n" + s.styles.RenderCaption("Press 'r' to refresh or 'q' to quit")
	return s.styles.GetBorderStyle().Render(content)
}

// renderServiceList renders the list of services.
func (s *ServicePicker) renderServiceList() string {
	var content strings.Builder

	for i, service := range s.services {
		item := ServiceItem{service: service}
		itemStr := item.Title()
		description := item.Description()

		// Highlight selected item
		if i == s.selected {
			itemStr = s.styles.RenderSelected("▶ " + itemStr)
			description = s.styles.RenderSelectedDescription(description)
		} else {
			itemStr = s.styles.RenderBody("  " + itemStr)
			description = s.styles.RenderCaption(description)
		}

		content.WriteString(itemStr)
		content.WriteString("\n")
		content.WriteString(description)
		content.WriteString("\n\n")
	}

	return content.String()
}

// loadServices loads available services from the registry.
func (s *ServicePicker) loadServices() tea.Msg {
	services, err := s.registry.GetAvailableServices(s.ctx)
	if err != nil {
		return ServicesLoadErrorMsg{Error: err}
	}
	return ServicesLoadedMsg{Services: services}
}

// performSearch performs fuzzy search on services.
func (s *ServicePicker) performSearch() {
	if s.searchTerm == "" {
		return
	}

	// Use fuzzy finder to search services
	index, err := fuzzyfinder.Find(
		s.services,
		func(i int) string {
			return s.services[i]
		},
		fuzzyfinder.WithQuery(s.searchTerm),
	)

	if err == nil && index >= 0 {
		s.selected = index
	}
}

// SetSize sets the size of the service picker.
func (s *ServicePicker) SetSize(width, height int) {
	s.width = width
	s.height = height
}

// GetSelectedService returns the currently selected service.
func (s *ServicePicker) GetSelectedService() string {
	if s.selected >= 0 && s.selected < len(s.services) {
		return s.services[s.selected]
	}
	return ""
}

// getServiceCategory returns the category for a service.
func getServiceCategory(service string) string {
	// Service categorization for better UX
	categories := map[string]string{
		// Compute
		"ec2":       "Compute",
		"lambda":    "Compute",
		"ecs":       "Compute",
		"eks":       "Compute",
		"batch":     "Compute",
		"lightsail": "Compute",
		"fargate":   "Compute",

		// Storage
		"s3":             "Storage",
		"ebs":            "Storage",
		"efs":            "Storage",
		"fsx":            "Storage",
		"storagegateway": "Storage",

		// Database
		"rds":         "Database",
		"dynamodb":    "Database",
		"elasticache": "Database",
		"redshift":    "Database",
		"neptune":     "Database",
		"documentdb":  "Database",

		// Networking
		"vpc":           "Networking",
		"cloudfront":    "Networking",
		"route53":       "Networking",
		"apigateway":    "Networking",
		"elb":           "Networking",
		"elbv2":         "Networking",
		"directconnect": "Networking",

		// Security
		"iam":            "Security",
		"kms":            "Security",
		"secretsmanager": "Security",
		"ssm":            "Security",
		"guardduty":      "Security",
		"securityhub":    "Security",
		"inspector":      "Security",

		// Management
		"cloudwatch":     "Management",
		"cloudtrail":     "Management",
		"config":         "Management",
		"systemsmanager": "Management",
		"trustedadvisor": "Management",

		// Analytics
		"kinesis":    "Analytics",
		"emr":        "Analytics",
		"athena":     "Analytics",
		"quicksight": "Analytics",
		"glue":       "Analytics",

		// AI/ML
		"sagemaker":   "AI/ML",
		"comprehend":  "AI/ML",
		"rekognition": "AI/ML",
		"textract":    "AI/ML",
		"transcribe":  "AI/ML",
		"translate":   "AI/ML",

		// Developer Tools
		"codecommit":   "Developer Tools",
		"codebuild":    "Developer Tools",
		"codedeploy":   "Developer Tools",
		"codepipeline": "Developer Tools",
		"codestar":     "Developer Tools",

		// Migration
		"dms":                    "Migration",
		"sms":                    "Migration",
		"servermigrationservice": "Migration",
	}

	if category, exists := categories[strings.ToLower(service)]; exists {
		return category
	}
	return "Other"
}

// Message types for service picker
type (
	ServicesLoadedMsg struct {
		Services []string
	}
	ServicesLoadErrorMsg struct {
		Error error
	}
)
