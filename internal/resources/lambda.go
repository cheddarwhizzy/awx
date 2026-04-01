package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// DescribeLambdaFunction prints Lambda configuration details.
func DescribeLambdaFunction(ctx context.Context, executor *awscli.Executor, profile, region, functionName string) error {
	if functionName == "" {
		return fmt.Errorf("function name cannot be empty")
	}

	output, err := executor.Execute(ctx, profile, region, "lambda", "get-function", map[string]interface{}{
		"function-name": functionName,
	})
	if err != nil {
		return fmt.Errorf("get-function failed: %w", err)
	}

	var pretty json.RawMessage
	if err := json.Unmarshal(output, &pretty); err != nil {
		return fmt.Errorf("failed to parse get-function output: %w", err)
	}

	formatted, err := json.MarshalIndent(pretty, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to format get-function output: %w", err)
	}

	if _, err := os.Stdout.Write(formatted); err != nil {
		return fmt.Errorf("failed to write describe output: %w", err)
	}
	fmt.Fprintln(os.Stdout)
	return nil
}

// InvokeLambdaFunction runs the Lambda function with an optional payload.
func InvokeLambdaFunction(ctx context.Context, executor *awscli.Executor, profile, region, functionName string, payload []byte) error {
	if functionName == "" {
		return fmt.Errorf("function name cannot be empty")
	}
	if len(payload) == 0 {
		payload = []byte("{}")
	}

	tmpFile, err := os.CreateTemp("", "lambda-invoke-*.json")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	args := buildAWSArgs(profile, region,
		"lambda", "invoke",
		"--function-name", functionName,
		"--payload", string(payload),
		"--log-type", "Tail",
		tmpFile.Name(),
	)

	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("lambda invoke failed: %w", err)
	}

	response, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return fmt.Errorf("failed to read invoke output: %w", err)
	}

	fmt.Println("\nLambda response payload:")
	fmt.Println(string(response))
	return nil
}

// TailLambdaLogs streams CloudWatch logs for the function.
func TailLambdaLogs(ctx context.Context, executor *awscli.Executor, profile, region, functionName string, since time.Duration) error {
	if functionName == "" {
		return fmt.Errorf("function name cannot be empty")
	}
	if since == 0 {
		since = 10 * time.Minute
	}

	args := buildAWSArgs(profile, region,
		"logs", "tail", fmt.Sprintf("/aws/lambda/%s", functionName),
		"--follow",
		"--since", fmt.Sprintf("%.0fm", since.Minutes()),
	)

	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func buildAWSArgs(profile, region string, tail ...string) []string {
	args := []string{}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args, tail...)
	return args
}
