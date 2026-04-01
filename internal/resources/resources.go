package resources

import "context"

// ResourceItem represents a generic AWS resource row that can be displayed to users.
type ResourceItem struct {
	ID    string            `json:"id"`
	Name  string            `json:"name"`
	Type  string            `json:"type"`
	Arn   string            `json:"arn"`
	Extra map[string]string `json:"extra"`
}

// ResourceProvider describes a lazy loader that can list resources for a specific service.
type ResourceProvider interface {
	Service() string
	ResourceKind() string
	List(ctx context.Context) ([]ResourceItem, error)
	Formatter() ColumnFormatter
}

// ColumnFormatter defines how resources are rendered into fzf-friendly rows.
type ColumnFormatter interface {
	FormatHeader() string
	FormatItem(item ResourceItem) string
	ParseSelection(selected string) (string, error)
}
