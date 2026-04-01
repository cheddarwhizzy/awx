package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// RDSInstancesProvider lists AWS RDS DB instances.
type RDSInstancesProvider struct {
	executor  *awscli.Executor
	profile   string
	region    string
	formatter ColumnFormatter
}

// NewRDSInstancesProvider creates a provider for RDS DB instances.
func NewRDSInstancesProvider(executor *awscli.Executor, profile, region string) *RDSInstancesProvider {
	return &RDSInstancesProvider{
		executor:  executor,
		profile:   profile,
		region:    region,
		formatter: NewRDSInstanceFormatter(),
	}
}

// Service returns the AWS service name.
func (p *RDSInstancesProvider) Service() string {
	return "rds"
}

// ResourceKind describes the resource type.
func (p *RDSInstancesProvider) ResourceKind() string {
	return "db-instance"
}

// Formatter provides the column formatter for RDS instances.
func (p *RDSInstancesProvider) Formatter() ColumnFormatter {
	return p.formatter
}

// List returns available RDS DB instances in the region.
func (p *RDSInstancesProvider) List(ctx context.Context) ([]ResourceItem, error) {
	output, err := p.executor.Execute(ctx, p.profile, p.region, "rds", "describe-db-instances", map[string]interface{}{})
	if err != nil {
		return nil, fmt.Errorf("describe-db-instances failed: %w", err)
	}

	var resp describeDBInstancesResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse describe-db-instances output: %w", err)
	}

	items := make([]ResourceItem, 0, len(resp.DBInstances))
	for _, inst := range resp.DBInstances {
		endpoint := "-"
		port := "-"
		if inst.Endpoint.Address != "" {
			endpoint = inst.Endpoint.Address
		}
		if inst.Endpoint.Port != 0 {
			port = fmt.Sprintf("%d", inst.Endpoint.Port)
		}

		items = append(items, ResourceItem{
			ID:   inst.DBInstanceIdentifier,
			Name: inst.DBInstanceIdentifier,
			Type: "rds.instance",
			Extra: map[string]string{
				"engine":   inst.Engine,
				"status":   inst.DBInstanceStatus,
				"endpoint": endpoint,
				"port":     port,
				"dbName":   inst.DBName,
			},
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})

	return items, nil
}

type describeDBInstancesResponse struct {
	DBInstances []struct {
		DBInstanceIdentifier string `json:"DBInstanceIdentifier"`
		DBName               string `json:"DBName"`
		Engine               string `json:"Engine"`
		DBInstanceStatus     string `json:"DBInstanceStatus"`
		Endpoint             struct {
			Address string `json:"Address"`
			Port    int64  `json:"Port"`
		} `json:"Endpoint"`
	} `json:"DBInstances"`
}
