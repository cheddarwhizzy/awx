package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// TailLogGroup tails CloudWatch log streams in a log group.
func TailLogGroup(ctx context.Context, executor *awscli.Executor, profile, region, logGroupName string) error {
	// First, list log streams
	output, err := executor.Execute(ctx, profile, region, "logs", "describe-log-streams", map[string]interface{}{
		"log-group-name":        logGroupName,
		"order-by":              "LastEventTime",
		"descending":            true,
		"max-items":             50,
	})
	if err != nil {
		return fmt.Errorf("describe-log-streams failed: %w", err)
	}

	var resp struct {
		LogStreams []struct {
			LogStreamName string `json:"logStreamName"`
		} `json:"logStreams"`
	}
	if err := json.Unmarshal(output, &resp); err != nil {
		return fmt.Errorf("failed to parse log streams: %w", err)
	}

	if len(resp.LogStreams) == 0 {
		return fmt.Errorf("no log streams found in log group %s", logGroupName)
	}

	// If there's only one stream, tail it directly
	if len(resp.LogStreams) == 1 {
		return tailLogStream(ctx, executor, profile, region, logGroupName, resp.LogStreams[0].LogStreamName)
	}

	// Otherwise, let user select a stream (or tail all)
	// For now, tail all streams
	args := []string{}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args, "logs", "tail", logGroupName, "--follow", "--since", "10m")

	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}

// tailLogStream tails a specific log stream.
func tailLogStream(ctx context.Context, executor *awscli.Executor, profile, region, logGroupName, streamName string) error {
	args := []string{}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args, "logs", "tail", logGroupName, "--follow", "--since", "10m", "--log-stream-name-prefix", streamName)

	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}

// SearchLogGroup searches logs in a log group with a filter pattern.
func SearchLogGroup(ctx context.Context, executor *awscli.Executor, profile, region, logGroupName, filterPattern string) error {
	args := []string{}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args, "logs", "filter-log-events",
		"--log-group-name", logGroupName,
		"--filter-pattern", filterPattern,
		"--start-time", fmt.Sprintf("%d", getStartTimeMinutesAgo(60)),
	)

	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}

// DescribeLogGroup shows log group details.
func DescribeLogGroup(ctx context.Context, executor *awscli.Executor, profile, region, logGroupName string) error {
	output, err := executor.Execute(ctx, profile, region, "logs", "describe-log-groups", map[string]interface{}{
		"log-group-name-prefix": logGroupName,
	})
	if err != nil {
		return fmt.Errorf("describe-log-groups failed: %w", err)
	}

	var resp struct {
		LogGroups []json.RawMessage `json:"logGroups"`
	}
	if err := json.Unmarshal(output, &resp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	// Find the exact match
	for _, lg := range resp.LogGroups {
		var group struct {
			LogGroupName string `json:"logGroupName"`
		}
		if err := json.Unmarshal(lg, &group); err != nil {
			continue
		}
		if group.LogGroupName == logGroupName {
			var prettyJSON interface{}
			if err := json.Unmarshal(lg, &prettyJSON); err != nil {
				return fmt.Errorf("failed to unmarshal log group: %w", err)
			}

			pretty, err := json.MarshalIndent(prettyJSON, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to marshal log group: %w", err)
			}

			fmt.Println(string(pretty))
			return nil
		}
	}

	return fmt.Errorf("log group %s not found", logGroupName)
}

func getStartTimeMinutesAgo(minutes int) int64 {
	// Return milliseconds since epoch
	return (int64(minutes) * 60 * 1000)
}

