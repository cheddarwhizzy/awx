package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// ECSTasksProvider lists ECS tasks.
type ECSTasksProvider struct {
	executor  *awscli.Executor
	profile   string
	region    string
	formatter ColumnFormatter
}

// NewECSTasksProvider creates a provider for ECS tasks.
func NewECSTasksProvider(executor *awscli.Executor, profile, region string) *ECSTasksProvider {
	return &ECSTasksProvider{
		executor:  executor,
		profile:   profile,
		region:    region,
		formatter: NewECSTaskFormatter(),
	}
}

// Service returns service name.
func (p *ECSTasksProvider) Service() string {
	return "ecs"
}

// ResourceKind returns resource kind.
func (p *ECSTasksProvider) ResourceKind() string {
	return "task"
}

// Formatter returns column formatter.
func (p *ECSTasksProvider) Formatter() ColumnFormatter {
	return p.formatter
}

// List returns ECS tasks across all clusters.
func (p *ECSTasksProvider) List(ctx context.Context) ([]ResourceItem, error) {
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

	// List tasks for each cluster
	var allItems []ResourceItem
	for _, clusterName := range clusterNames {
		tasksOutput, err := p.executor.Execute(ctx, p.profile, p.region, "ecs", "list-tasks", map[string]interface{}{
			"cluster": clusterName,
		})
		if err != nil {
			continue
		}

		var tasksResp listTasksResponse
		if err := json.Unmarshal(tasksOutput, &tasksResp); err != nil {
			continue
		}

		if len(tasksResp.TaskArns) == 0 {
			continue
		}

		// Describe tasks to get details
		describeOutput, err := p.executor.Execute(ctx, p.profile, p.region, "ecs", "describe-tasks", map[string]interface{}{
			"cluster": clusterName,
			"tasks":   tasksResp.TaskArns,
		})
		if err != nil {
			continue
		}

		var describeResp describeTasksResponse
		if err := json.Unmarshal(describeOutput, &describeResp); err != nil {
			continue
		}

		for _, task := range describeResp.Tasks {
			taskID := task.TaskArn
			parts := strings.Split(task.TaskArn, "/")
			if len(parts) > 0 {
				taskID = parts[len(parts)-1]
			}

			taskDef := task.TaskDefinitionArn
			tdParts := strings.Split(task.TaskDefinitionArn, "/")
			if len(tdParts) > 0 {
				taskDef = tdParts[len(tdParts)-1]
			}

			startedAt := "-"
			if task.StartedAt > 0 {
				t := time.Unix(task.StartedAt/1000, 0)
				startedAt = t.Format(time.RFC3339)
			}

			allItems = append(allItems, ResourceItem{
				ID:   task.TaskArn,
				Name: taskID,
				Type: "ecs.task",
				Arn:  task.TaskArn,
				Extra: map[string]string{
					"cluster":       clusterName,
					"status":        task.LastStatus,
					"taskDefinition": taskDef,
					"startedAt":     startedAt,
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

type listTasksResponse struct {
	TaskArns []string `json:"taskArns"`
}

type describeTasksResponse struct {
	Tasks []struct {
		TaskArn          string `json:"taskArn"`
		TaskDefinitionArn string `json:"taskDefinitionArn"`
		LastStatus       string `json:"lastStatus"`
		StartedAt        int64  `json:"startedAt"`
	} `json:"tasks"`
}

