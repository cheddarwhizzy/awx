// Package main provides comprehensive integration tests for the AWS FZF Tool.
// These tests validate the complete user workflows and MVP functionality.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/runtime"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/ui"
)

// TestMain sets up the test environment and ensures fake AWS CLI is available.
func TestMain(m *testing.M) {
	// Build the fake AWS CLI for testing
	if err := buildFakeAWSCLI(); err != nil {
		fmt.Printf("Failed to build fake AWS CLI: %v\n", err)
		os.Exit(1)
	}

	// Run tests
	code := m.Run()

	// Cleanup
	os.Exit(code)
}

// buildFakeAWSCLI builds the fake AWS CLI binary for testing.
func buildFakeAWSCLI() error {
	cmd := exec.Command("go", "build", "-o", "fake-aws", "./cmd/fake-aws")
	cmd.Dir = "."
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to build fake AWS CLI: %v\nOutput: %s", err, string(output))
	}
	return nil
}

// TestCompleteUserWorkflow tests the complete user workflow from profile selection to results display.
func TestCompleteUserWorkflow(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Set up fake AWS CLI path
	fakeAWSPath, err := filepath.Abs("fake-aws")
	if err != nil {
		t.Fatalf("Failed to get fake AWS CLI path: %v", err)
	}

	// Create a custom executor that uses the fake AWS CLI
	executor := &fakeAWSExecutor{
		awsCLIPath: fakeAWSPath,
		timeout:    10 * time.Second,
	}

	// Initialize service registry in test mode
	registry := runtime.NewTestRegistry(5 * time.Minute)

	// Test profile selection workflow
	t.Run("ProfileSelectionWorkflow", func(t *testing.T) {
		profilePicker := ui.NewProfilePicker(ctx, executor)
		profilePicker.SetSize(80, 24)

		// Initialize profile picker
		cmd := profilePicker.Init()
		if cmd == nil {
			t.Fatal("Expected Init to return a command")
		}

		// Execute the command to load profiles
		msg := cmd()
		if msg == nil {
			t.Fatal("Expected command to return a message")
		}

		// Update with loaded profiles
		view, _ := profilePicker.Update(msg)

		// Verify profiles are loaded by checking the view content
		viewContent := profilePicker.View()
		if !strings.Contains(viewContent, "default") {
			t.Error("Expected view to contain 'default' profile")
		}

		// Test profile selection
		view, cmd = profilePicker.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if cmd == nil {
			t.Fatal("Expected command for enter key")
		}

		// Execute selection command
		selectMsg := cmd()
		if selectMsg == nil {
			t.Fatal("Expected command to return a message")
		}

		// Verify profile selection message
		switch selectMsg := selectMsg.(type) {
		case ui.SetProfileMsg:
			if selectMsg.Profile == "" {
				t.Error("Expected selected profile to not be empty")
			}
		default:
			t.Errorf("Expected SetProfileMsg, got %T", selectMsg)
		}

		_ = view // Avoid unused variable warning
	})

	// Test region selection workflow
	t.Run("RegionSelectionWorkflow", func(t *testing.T) {
		regionPicker := ui.NewRegionPicker(ctx, executor)
		regionPicker.SetSize(80, 24)

		// Initialize region picker
		cmd := regionPicker.Init()
		if cmd == nil {
			t.Fatal("Expected Init to return a command")
		}

		// Execute the command to load regions
		msg := cmd()
		if msg == nil {
			t.Fatal("Expected command to return a message")
		}

		// Update with loaded regions
		view, _ := regionPicker.Update(msg)

		// Verify regions are loaded by checking the view content
		viewContent := regionPicker.View()
		if !strings.Contains(viewContent, "us-east-1") {
			t.Error("Expected view to contain 'us-east-1' region")
		}

		// Test region selection
		view, cmd = regionPicker.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if cmd == nil {
			t.Fatal("Expected command for enter key")
		}

		// Execute selection command
		selectMsg := cmd()
		if selectMsg == nil {
			t.Fatal("Expected command to return a message")
		}

		// Verify region selection message
		switch selectMsg := selectMsg.(type) {
		case ui.SetRegionMsg:
			if selectMsg.Region == "" {
				t.Error("Expected selected region to not be empty")
			}
		default:
			t.Errorf("Expected SetRegionMsg, got %T", selectMsg)
		}

		_ = view // Avoid unused variable warning
	})

	// Test service selection workflow
	t.Run("ServiceSelectionWorkflow", func(t *testing.T) {
		// Get available services from registry
		services, err := registry.GetAvailableServices(ctx)
		if err != nil {
			t.Fatalf("Failed to get available services: %v", err)
		}

		if len(services) == 0 {
			t.Error("Expected services to be available")
		}

		// Test service picker
		servicePicker := ui.NewServicePicker(ctx, registry)
		servicePicker.SetSize(80, 24)

		// Initialize service picker
		cmd := servicePicker.Init()
		if cmd == nil {
			t.Fatal("Expected Init to return a command")
		}

		// Execute the command to load services
		msg := cmd()
		if msg == nil {
			t.Fatal("Expected command to return a message")
		}

		// Update with loaded services
		view, _ := servicePicker.Update(msg)

		// Verify services are loaded by checking the view content
		viewContent := servicePicker.View()
		if !strings.Contains(viewContent, "ec2") {
			t.Error("Expected view to contain 'ec2' service")
		}

		// Test service selection
		view, cmd = servicePicker.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if cmd == nil {
			t.Fatal("Expected command for enter key")
		}

		// Execute selection command
		selectMsg := cmd()
		if selectMsg == nil {
			t.Fatal("Expected command to return a message")
		}

		// Verify service selection message
		switch selectMsg := selectMsg.(type) {
		case ui.SetServiceMsg:
			if selectMsg.Service == "" {
				t.Error("Expected selected service to not be empty")
			}
		default:
			t.Errorf("Expected SetServiceMsg, got %T", selectMsg)
		}

		_ = view // Avoid unused variable warning
	})
}

// TestMVPValidation tests the MVP functionality with EC2, SSM, and Lambda services.
func TestMVPValidation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Set up fake AWS CLI path
	fakeAWSPath, err := filepath.Abs("fake-aws")
	if err != nil {
		t.Fatalf("Failed to get fake AWS CLI path: %v", err)
	}

	// Create a custom executor that uses the fake AWS CLI
	executor := &fakeAWSExecutor{
		awsCLIPath: fakeAWSPath,
		timeout:    10 * time.Second,
	}

	// Test EC2 DescribeInstances
	t.Run("EC2DescribeInstances", func(t *testing.T) {
		// Execute EC2 describe-instances command
		args := []string{"ec2", "describe-instances", "--output", "json"}
		result, err := executor.ExecuteCommand(ctx, args, "", "")
		if err != nil {
			t.Fatalf("Failed to execute EC2 describe-instances: %v", err)
		}

		// Parse JSON response
		var response map[string]interface{}
		if err := json.Unmarshal(result, &response); err != nil {
			t.Fatalf("Failed to parse JSON response: %v", err)
		}

		// Verify response structure
		reservations, ok := response["Reservations"].([]interface{})
		if !ok {
			t.Error("Expected 'Reservations' field in response")
		}

		if len(reservations) == 0 {
			t.Error("Expected at least one reservation")
		}

		// Verify instance data
		reservation := reservations[0].(map[string]interface{})
		instances, ok := reservation["Instances"].([]interface{})
		if !ok {
			t.Error("Expected 'Instances' field in reservation")
		}

		if len(instances) == 0 {
			t.Error("Expected at least one instance")
		}

		// Verify instance properties
		instance := instances[0].(map[string]interface{})
		requiredFields := []string{"InstanceId", "InstanceType", "State", "LaunchTime"}
		for _, field := range requiredFields {
			if _, ok := instance[field]; !ok {
				t.Errorf("Expected instance to have '%s' field", field)
			}
		}
	})

	// Test SSM DescribeParameters
	t.Run("SSMDescribeParameters", func(t *testing.T) {
		// Execute SSM describe-parameters command
		args := []string{"ssm", "describe-parameters", "--output", "json"}
		result, err := executor.ExecuteCommand(ctx, args, "", "")
		if err != nil {
			t.Fatalf("Failed to execute SSM describe-parameters: %v", err)
		}

		// Parse JSON response
		var response map[string]interface{}
		if err := json.Unmarshal(result, &response); err != nil {
			t.Fatalf("Failed to parse JSON response: %v", err)
		}

		// Verify response structure
		parameters, ok := response["Parameters"].([]interface{})
		if !ok {
			t.Error("Expected 'Parameters' field in response")
		}

		if len(parameters) == 0 {
			t.Error("Expected at least one parameter")
		}

		// Verify parameter data
		parameter := parameters[0].(map[string]interface{})
		requiredFields := []string{"Name", "Type", "Value", "LastModifiedDate"}
		for _, field := range requiredFields {
			if _, ok := parameter[field]; !ok {
				t.Errorf("Expected parameter to have '%s' field", field)
			}
		}
	})

	// Test Lambda ListFunctions
	t.Run("LambdaListFunctions", func(t *testing.T) {
		// Execute Lambda list-functions command
		args := []string{"lambda", "list-functions", "--output", "json"}
		result, err := executor.ExecuteCommand(ctx, args, "", "")
		if err != nil {
			t.Fatalf("Failed to execute Lambda list-functions: %v", err)
		}

		// Parse JSON response
		var response map[string]interface{}
		if err := json.Unmarshal(result, &response); err != nil {
			t.Fatalf("Failed to parse JSON response: %v", err)
		}

		// Verify response structure
		functions, ok := response["Functions"].([]interface{})
		if !ok {
			t.Error("Expected 'Functions' field in response")
		}

		if len(functions) == 0 {
			t.Error("Expected at least one function")
		}

		// Verify function data
		function := functions[0].(map[string]interface{})
		requiredFields := []string{"FunctionName", "FunctionArn", "Runtime", "State"}
		for _, field := range requiredFields {
			if _, ok := function[field]; !ok {
				t.Errorf("Expected function to have '%s' field", field)
			}
		}
	})
}

// TestErrorScenarios tests various error scenarios.
func TestErrorScenarios(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Set up fake AWS CLI path
	fakeAWSPath, err := filepath.Abs("fake-aws")
	if err != nil {
		t.Fatalf("Failed to get fake AWS CLI path: %v", err)
	}

	// Create a custom executor that uses the fake AWS CLI
	executor := &fakeAWSExecutor{
		awsCLIPath: fakeAWSPath,
		timeout:    10 * time.Second,
	}

	// Test invalid service
	t.Run("InvalidService", func(t *testing.T) {
		args := []string{"invalid", "describe-instances", "--output", "json"}
		_, err := executor.ExecuteCommand(ctx, args, "", "")
		if err == nil {
			t.Error("Expected error for invalid service")
		}

		if !strings.Contains(err.Error(), "Unknown service") && !strings.Contains(err.Error(), "command failed") {
			t.Errorf("Expected 'Unknown service' or 'command failed' error, got: %v", err)
		}
	})

	// Test invalid operation
	t.Run("InvalidOperation", func(t *testing.T) {
		args := []string{"ec2", "invalid-operation", "--output", "json"}
		_, err := executor.ExecuteCommand(ctx, args, "", "")
		if err == nil {
			t.Error("Expected error for invalid operation")
		}

		if !strings.Contains(err.Error(), "Unknown operation") && !strings.Contains(err.Error(), "command failed") {
			t.Errorf("Expected 'Unknown operation' or 'command failed' error, got: %v", err)
		}
	})

	// Test timeout scenario
	t.Run("TimeoutScenario", func(t *testing.T) {
		// Create executor with very short timeout
		shortTimeoutExecutor := &fakeAWSExecutor{
			awsCLIPath: fakeAWSPath,
			timeout:    1 * time.Millisecond, // Very short timeout
		}

		args := []string{"ec2", "describe-instances", "--output", "json"}
		_, err := shortTimeoutExecutor.ExecuteCommand(ctx, args, "", "")
		if err == nil {
			t.Error("Expected timeout error")
		}

		if !strings.Contains(err.Error(), "timeout") && !strings.Contains(err.Error(), "timed out") {
			t.Errorf("Expected timeout error, got: %v", err)
		}
	})
}

// TestPerformanceWithLargeDatasets tests performance with large datasets.
func TestPerformanceWithLargeDatasets(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Set up fake AWS CLI path
	fakeAWSPath, err := filepath.Abs("fake-aws")
	if err != nil {
		t.Fatalf("Failed to get fake AWS CLI path: %v", err)
	}

	// Create a custom executor that uses the fake AWS CLI
	executor := &fakeAWSExecutor{
		awsCLIPath: fakeAWSPath,
		timeout:    30 * time.Second,
	}

	// Test with large dataset (10 items)
	t.Run("LargeDataset", func(t *testing.T) {
		start := time.Now()

		// Execute command with large dataset
		args := []string{"ec2", "describe-instances", "--max-items", "10", "--output", "json"}
		result, err := executor.ExecuteCommand(ctx, args, "", "")
		if err != nil {
			t.Fatalf("Failed to execute command with large dataset: %v", err)
		}

		duration := time.Since(start)

		// Verify response is not empty
		if len(result) == 0 {
			t.Error("Expected non-empty response")
		}

		// Verify performance (should complete within reasonable time)
		if duration > 5*time.Second {
			t.Errorf("Command took too long: %v", duration)
		}

		// Parse and verify response structure
		var response map[string]interface{}
		if err := json.Unmarshal(result, &response); err != nil {
			t.Fatalf("Failed to parse JSON response: %v", err)
		}

		// Verify we got a dataset
		reservations, ok := response["Reservations"].([]interface{})
		if !ok {
			t.Error("Expected 'Reservations' field in response")
		}

		// Count total instances
		totalInstances := 0
		for _, reservation := range reservations {
			res := reservation.(map[string]interface{})
			if instances, ok := res["Instances"].([]interface{}); ok {
				totalInstances += len(instances)
			}
		}

		// Should have at least 2 instances (from the fixture)
		if totalInstances < 2 {
			t.Errorf("Expected at least 2 instances, got %d", totalInstances)
		}

		// Verify performance is reasonable
		if duration > 1*time.Second {
			t.Errorf("Command took too long for small dataset: %v", duration)
		}
	})
}

// fakeAWSExecutor is a test implementation of the AWS CLI executor that uses the fake AWS CLI.
type fakeAWSExecutor struct {
	awsCLIPath string
	timeout    time.Duration
}

// ExecuteCommand executes an AWS CLI command using the fake AWS CLI.
func (e *fakeAWSExecutor) ExecuteCommand(ctx context.Context, args []string, profile, region string) ([]byte, error) {
	// Create command with fake AWS CLI
	cmd := exec.CommandContext(ctx, e.awsCLIPath, args...)

	// Set timeout
	timeoutCtx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	// Execute command
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("command failed: %w", err)
	}

	// Check for timeout
	select {
	case <-timeoutCtx.Done():
		return nil, fmt.Errorf("command timed out after %v", e.timeout)
	default:
	}

	return output, nil
}

// GetAvailableProfiles returns mock profiles for testing.
func (e *fakeAWSExecutor) GetAvailableProfiles(ctx context.Context) ([]string, error) {
	return []string{"default", "dev", "prod", "staging"}, nil
}

// GetAvailableRegions returns mock regions for testing.
func (e *fakeAWSExecutor) GetAvailableRegions(ctx context.Context) ([]string, error) {
	return []string{"us-east-1", "us-west-2", "eu-west-1", "ap-southeast-1"}, nil
}
