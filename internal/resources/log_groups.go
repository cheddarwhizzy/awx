package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// LogGroupsProvider lists CloudWatch log groups.
type LogGroupsProvider struct {
	executor  *awscli.Executor
	profile   string
	region    string
	formatter ColumnFormatter
}

// NewLogGroupsProvider creates a provider for CloudWatch log groups.
func NewLogGroupsProvider(executor *awscli.Executor, profile, region string) *LogGroupsProvider {
	return &LogGroupsProvider{
		executor:  executor,
		profile:   profile,
		region:    region,
		formatter: NewLogGroupFormatter(),
	}
}

// Service returns service name.
func (p *LogGroupsProvider) Service() string {
	return "logs"
}

// ResourceKind returns resource kind.
func (p *LogGroupsProvider) ResourceKind() string {
	return "log-group"
}

// Formatter returns column formatter.
func (p *LogGroupsProvider) Formatter() ColumnFormatter {
	return p.formatter
}

// List returns CloudWatch log groups.
func (p *LogGroupsProvider) List(ctx context.Context) ([]ResourceItem, error) {
	output, err := p.executor.Execute(ctx, p.profile, p.region, "logs", "describe-log-groups", map[string]interface{}{})
	if err != nil {
		return nil, fmt.Errorf("describe-log-groups failed: %w", err)
	}

	var resp describeLogGroupsResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse describe-log-groups output: %w", err)
	}

	items := make([]ResourceItem, 0, len(resp.LogGroups))
	for _, lg := range resp.LogGroups {
		creationTime := "-"
		if lg.CreationTime > 0 {
			t := time.Unix(lg.CreationTime/1000, 0)
			creationTime = t.Format(time.RFC3339)
		}

		storedBytes := "-"
		if lg.StoredBytes > 0 {
			storedBytes = formatBytes(lg.StoredBytes)
		}

		items = append(items, ResourceItem{
			ID:   lg.LogGroupName,
			Name: lg.LogGroupName,
			Type: "logs.log-group",
			Arn:  lg.Arn,
			Extra: map[string]string{
				"creationTime": creationTime,
				"storedBytes":  storedBytes,
			},
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})

	return items, nil
}

type describeLogGroupsResponse struct {
	LogGroups []struct {
		LogGroupName string `json:"logGroupName"`
		Arn          string `json:"arn"`
		CreationTime int64  `json:"creationTime"`
		StoredBytes  int64  `json:"storedBytes"`
	} `json:"logGroups"`
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return strconv.FormatInt(bytes, 10) + " B"
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

