package resources

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
)

// StartSSMSession launches an interactive AWS SSM session for the provided instance.
func StartSSMSession(ctx context.Context, executor *awscli.Executor, profile, region string, instance ResourceItem) error {
	if instance.ID == "" {
		return fmt.Errorf("instance ID cannot be empty")
	}

	args := buildSessionArgs(profile, region, instance.ID)
	cmd := exec.CommandContext(ctx, executor.Binary(), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to start SSM session for %s: %w", instance.ID, err)
	}

	return nil
}

func buildSessionArgs(profile, region, instanceID string) []string {
	args := []string{}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	if region != "" {
		args = append(args, "--region", region)
	}
	args = append(args, "ssm", "start-session", "--target", instanceID)
	return args
}
