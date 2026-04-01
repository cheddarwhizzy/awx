package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// DescribeECSService shows full service details.
func DescribeECSService(ctx context.Context, executor *awscli.Executor, profile, region, serviceID string) error {
	parts := strings.Split(serviceID, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid service ID format: expected cluster/service, got %q", serviceID)
	}
	cluster, service := parts[0], parts[1]

	output, err := executor.Execute(ctx, profile, region, "ecs", "describe-services", map[string]interface{}{
		"cluster":  cluster,
		"services": []string{service},
	})
	if err != nil {
		return fmt.Errorf("describe-services failed: %w", err)
	}

	var resp struct {
		Services []json.RawMessage `json:"services"`
	}
	if err := json.Unmarshal(output, &resp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if len(resp.Services) == 0 {
		return fmt.Errorf("service not found")
	}

	// Pretty print the service JSON
	var prettyJSON interface{}
	if err := json.Unmarshal(resp.Services[0], &prettyJSON); err != nil {
		return fmt.Errorf("failed to unmarshal service: %w", err)
	}

	pretty, err := json.MarshalIndent(prettyJSON, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal service: %w", err)
	}

	fmt.Println(string(pretty))
	return nil
}

// TailECSServiceLogs tails CloudWatch logs for an ECS service.
func TailECSServiceLogs(ctx context.Context, executor *awscli.Executor, profile, region, serviceID string) error {
	parts := strings.Split(serviceID, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid service ID format: expected cluster/service, got %q", serviceID)
	}
	cluster, service := parts[0], parts[1]

	// Get service details to find task definition
	output, err := executor.Execute(ctx, profile, region, "ecs", "describe-services", map[string]interface{}{
		"cluster":  cluster,
		"services": []string{service},
	})
	if err != nil {
		return fmt.Errorf("describe-services failed: %w", err)
	}

	var resp struct {
		Services []struct {
			TaskDefinition string `json:"taskDefinition"`
		} `json:"services"`
	}
	if err := json.Unmarshal(output, &resp); err != nil || len(resp.Services) == 0 {
		return fmt.Errorf("failed to get service task definition")
	}

	taskDefArn := resp.Services[0].TaskDefinition
	taskDefParts := strings.Split(taskDefArn, "/")
	taskDefName := taskDefParts[len(taskDefParts)-1]

	// Get task definition to find log group
	tdOutput, err := executor.Execute(ctx, profile, region, "ecs", "describe-task-definition", map[string]interface{}{
		"task-definition": taskDefName,
	})
	if err != nil {
		return fmt.Errorf("describe-task-definition failed: %w", err)
	}

	var tdResp struct {
		TaskDefinition struct {
			ContainerDefinitions []struct {
				LogConfiguration struct {
					Options map[string]string `json:"options"`
				} `json:"logConfiguration"`
				Name string `json:"name"`
			} `json:"containerDefinitions"`
		} `json:"taskDefinition"`
	}
	if err := json.Unmarshal(tdOutput, &tdResp); err != nil {
		return fmt.Errorf("failed to parse task definition: %w", err)
	}

	if len(tdResp.TaskDefinition.ContainerDefinitions) == 0 {
		return fmt.Errorf("no container definitions found")
	}

	container := tdResp.TaskDefinition.ContainerDefinitions[0]
	logGroup, ok := container.LogConfiguration.Options["awslogs-group"]
	if !ok {
		return fmt.Errorf("no CloudWatch log group configured for service")
	}

	logPrefix := container.LogConfiguration.Options["awslogs-stream-prefix"]
	if logPrefix == "" {
		logPrefix = container.Name
	}

	// Tail logs
	args := []string{}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args, "logs", "tail", logGroup, "--follow", "--since", "10m")
	if logPrefix != "" {
		args = append(args, "--log-stream-name-prefix", fmt.Sprintf("%s/%s/", logPrefix, service))
	}

	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}

// StartECSExecSession starts an ECS exec session for a task.
func StartECSExecSession(ctx context.Context, executor *awscli.Executor, profile, region, taskArn string) error {
	// Extract cluster from task ARN
	parts := strings.Split(taskArn, "/")
	if len(parts) < 2 {
		return fmt.Errorf("invalid task ARN format")
	}
	cluster := parts[1]

	args := []string{}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args, "ecs", "execute-command", "--cluster", cluster, "--task", taskArn, "--interactive", "--command", "/bin/sh")

	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}

// DescribeECSTask shows full task details.
func DescribeECSTask(ctx context.Context, executor *awscli.Executor, profile, region, taskArn string) error {
	parts := strings.Split(taskArn, "/")
	if len(parts) < 2 {
		return fmt.Errorf("invalid task ARN format")
	}
	cluster := parts[1]

	output, err := executor.Execute(ctx, profile, region, "ecs", "describe-tasks", map[string]interface{}{
		"cluster": cluster,
		"tasks":   []string{taskArn},
	})
	if err != nil {
		return fmt.Errorf("describe-tasks failed: %w", err)
	}

	var resp struct {
		Tasks []json.RawMessage `json:"tasks"`
	}
	if err := json.Unmarshal(output, &resp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if len(resp.Tasks) == 0 {
		return fmt.Errorf("task not found")
	}

	var prettyJSON interface{}
	if err := json.Unmarshal(resp.Tasks[0], &prettyJSON); err != nil {
		return fmt.Errorf("failed to unmarshal task: %w", err)
	}

	pretty, err := json.MarshalIndent(prettyJSON, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	fmt.Println(string(pretty))
	return nil
}

