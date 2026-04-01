package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// ECSServicesProvider lists ECS services.
type ECSServicesProvider struct {
	executor  *awscli.Executor
	profile   string
	region    string
	formatter ColumnFormatter
}

// NewECSServicesProvider creates a provider for ECS services.
func NewECSServicesProvider(executor *awscli.Executor, profile, region string) *ECSServicesProvider {
	return &ECSServicesProvider{
		executor:  executor,
		profile:   profile,
		region:    region,
		formatter: NewECSServiceFormatter(),
	}
}

// Service returns service name.
func (p *ECSServicesProvider) Service() string {
	return "ecs"
}

// ResourceKind returns resource kind.
func (p *ECSServicesProvider) ResourceKind() string {
	return "service"
}

// Formatter returns column formatter.
func (p *ECSServicesProvider) Formatter() ColumnFormatter {
	return p.formatter
}

// List returns ECS services across all clusters.
func (p *ECSServicesProvider) List(ctx context.Context) ([]ResourceItem, error) {
	// First, list all clusters
	clustersOutput, err := p.executor.Execute(ctx, p.profile, p.region, "ecs", "list-clusters", map[string]interface{}{})
	if err != nil {
		return nil, fmt.Errorf("list-clusters failed: %w", err)
	}

	var clustersResp listClustersResponse
	if err := json.Unmarshal(clustersOutput, &clustersResp); err != nil {
		return nil, fmt.Errorf("failed to parse list-clusters output: %w", err)
	}

	if len(clustersResp.ClusterArns) == 0 {
		return []ResourceItem{}, nil
	}

	// Extract cluster names from ARNs
	clusterNames := make([]string, 0, len(clustersResp.ClusterArns))
	for _, arn := range clustersResp.ClusterArns {
		parts := strings.Split(arn, "/")
		if len(parts) > 0 {
			clusterNames = append(clusterNames, parts[len(parts)-1])
		}
	}

	// List services for each cluster
	var allItems []ResourceItem
	for _, clusterName := range clusterNames {
		servicesOutput, err := p.executor.Execute(ctx, p.profile, p.region, "ecs", "list-services", map[string]interface{}{
			"cluster": clusterName,
		})
		if err != nil {
			continue // Skip clusters that fail
		}

		var servicesResp listServicesResponse
		if err := json.Unmarshal(servicesOutput, &servicesResp); err != nil {
			continue
		}

		if len(servicesResp.ServiceArns) == 0 {
			continue
		}

		// Describe services to get details
		serviceArns := servicesResp.ServiceArns
		describeOutput, err := p.executor.Execute(ctx, p.profile, p.region, "ecs", "describe-services", map[string]interface{}{
			"cluster":  clusterName,
			"services": serviceArns,
		})
		if err != nil {
			continue
		}

		var describeResp describeServicesResponse
		if err := json.Unmarshal(describeOutput, &describeResp); err != nil {
			continue
		}

		for _, svc := range describeResp.Services {
			serviceName := svc.ServiceName
			parts := strings.Split(svc.ServiceArn, "/")
			if len(parts) > 0 {
				serviceName = parts[len(parts)-1]
			}

			allItems = append(allItems, ResourceItem{
				ID:   fmt.Sprintf("%s/%s", clusterName, serviceName),
				Name: serviceName,
				Type: "ecs.service",
				Arn:  svc.ServiceArn,
				Extra: map[string]string{
					"cluster":      clusterName,
					"status":       svc.Status,
					"runningCount": fmt.Sprintf("%d", svc.RunningCount),
					"desiredCount": fmt.Sprintf("%d", svc.DesiredCount),
				},
			})
		}
	}

	sort.Slice(allItems, func(i, j int) bool {
		if allItems[i].Extra["cluster"] == allItems[j].Extra["cluster"] {
			return allItems[i].Name < allItems[j].Name
		}
		return allItems[i].Extra["cluster"] < allItems[j].Extra["cluster"]
	})

	return allItems, nil
}

type listClustersResponse struct {
	ClusterArns []string `json:"clusterArns"`
}

type listServicesResponse struct {
	ServiceArns []string `json:"serviceArns"`
}

type describeServicesResponse struct {
	Services []struct {
		ServiceArn   string `json:"serviceArn"`
		ServiceName  string `json:"serviceName"`
		Status       string `json:"status"`
		RunningCount int    `json:"runningCount"`
		DesiredCount int    `json:"desiredCount"`
	} `json:"services"`
}

