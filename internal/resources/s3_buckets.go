package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// S3BucketsProvider lists S3 buckets.
type S3BucketsProvider struct {
	executor  *awscli.Executor
	profile   string
	region    string
	formatter ColumnFormatter
}

// NewS3BucketsProvider creates a provider for S3 buckets.
func NewS3BucketsProvider(executor *awscli.Executor, profile, region string) *S3BucketsProvider {
	return &S3BucketsProvider{
		executor:  executor,
		profile:   profile,
		region:    region,
		formatter: NewS3BucketFormatter(),
	}
}

// Service returns service name.
func (p *S3BucketsProvider) Service() string {
	return "s3"
}

// ResourceKind returns resource kind.
func (p *S3BucketsProvider) ResourceKind() string {
	return "bucket"
}

// Formatter returns column formatter.
func (p *S3BucketsProvider) Formatter() ColumnFormatter {
	return p.formatter
}

// List returns bucket summaries.
func (p *S3BucketsProvider) List(ctx context.Context) ([]ResourceItem, error) {
	output, err := p.executor.Execute(ctx, p.profile, p.region, "s3api", "list-buckets", map[string]interface{}{})
	if err != nil {
		return nil, fmt.Errorf("list-buckets failed: %w", err)
	}

	var resp listBucketsResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse list-buckets output: %w", err)
	}

	items := make([]ResourceItem, 0, len(resp.Buckets))
	for _, bucket := range resp.Buckets {
		creation := bucket.CreationDate
		if creation != "" {
			if t, err := time.Parse(time.RFC3339, creation); err == nil {
				creation = t.Format(time.RFC3339)
			}
		}

		items = append(items, ResourceItem{
			ID:   bucket.Name,
			Name: bucket.Name,
			Type: "s3.bucket",
			Extra: map[string]string{
				"creationDate": creation,
			},
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})

	return items, nil
}

type listBucketsResponse struct {
	Buckets []struct {
		Name         string `json:"Name"`
		CreationDate string `json:"CreationDate"`
	} `json:"Buckets"`
	Owner struct {
		ID          string `json:"ID"`
		DisplayName string `json:"DisplayName"`
	} `json:"Owner"`
}
