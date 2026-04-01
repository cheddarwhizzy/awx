package awscli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewExecutor(t *testing.T) {
	executor := NewExecutor(30 * time.Second)
	if executor == nil {
		t.Fatal("NewExecutor() returned nil")
	}
	if executor.timeout != 30*time.Second {
		t.Errorf("Expected timeout 30s, got %v", executor.timeout)
	}
	if executor.awsCLI != "aws" {
		t.Errorf("Expected awsCLI 'aws', got %s", executor.awsCLI)
	}
}

func TestNewExecutor_WithCustomPath(t *testing.T) {
	// Set custom AWS CLI path
	os.Setenv("AWS_CLI_PATH", "/custom/path/aws")
	defer os.Unsetenv("AWS_CLI_PATH")

	executor := NewExecutor(30 * time.Second)
	if executor.awsCLI != "/custom/path/aws" {
		t.Errorf("Expected awsCLI '/custom/path/aws', got %s", executor.awsCLI)
	}
}

func TestExecutor_ValidateCommand(t *testing.T) {
	executor := NewExecutor(30 * time.Second)

	tests := []struct {
		name      string
		service   string
		operation string
		params    map[string]interface{}
		wantError bool
	}{
		{
			name:      "valid command",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"instance-ids": []string{"i-1234567890abcdef0"}},
			wantError: false,
		},
		{
			name:      "empty service",
			service:   "",
			operation: "describe-instances",
			params:    map[string]interface{}{},
			wantError: true,
		},
		{
			name:      "empty operation",
			service:   "ec2",
			operation: "",
			params:    map[string]interface{}{},
			wantError: true,
		},
		{
			name:      "invalid service name",
			service:   "ec2@invalid",
			operation: "describe-instances",
			params:    map[string]interface{}{},
			wantError: true,
		},
		{
			name:      "invalid operation name",
			service:   "ec2",
			operation: "describe_instances@invalid",
			params:    map[string]interface{}{},
			wantError: true,
		},
		{
			name:      "invalid parameter name",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"invalid@param": "value"},
			wantError: true,
		},
		{
			name:      "valid with underscores in params",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"instance_ids": []string{"i-1234567890abcdef0"}},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := executor.ValidateCommand(tt.service, tt.operation, tt.params)
			if tt.wantError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.wantError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestIsValidIdentifier(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"ec2", true},
		{"describe-instances", true},
		{"EC2", true},
		{"DescribeInstances", true},
		{"ec2-instance", true},
		{"ec2@invalid", false},
		{"ec2 invalid", false},
		{"", false},
		{"ec2_instances", false}, // underscores not allowed in identifiers
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := isValidIdentifier(tt.input); got != tt.want {
				t.Errorf("isValidIdentifier(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsValidParameterName(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"instance-ids", true},
		{"instance_ids", true},
		{"InstanceIds", true},
		{"instance-ids-123", true},
		{"instance_ids_123", true},
		{"instance@ids", false},
		{"instance ids", false},
		{"", false},
		{"instance-ids@invalid", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := isValidParameterName(tt.input); got != tt.want {
				t.Errorf("isValidParameterName(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestExecutor_BuildCommandArgs(t *testing.T) {
	executor := NewExecutor(30 * time.Second)

	tests := []struct {
		name      string
		profile   string
		region    string
		service   string
		operation string
		params    map[string]interface{}
		want      []string
	}{
		{
			name:      "basic command",
			profile:   "",
			region:    "",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{},
			want:      []string{"--output", "json", "ec2", "describe-instances"},
		},
		{
			name:      "with profile and region",
			profile:   "test-profile",
			region:    "us-west-2",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{},
			want:      []string{"--profile", "test-profile", "--region", "us-west-2", "--output", "json", "ec2", "describe-instances"},
		},
		{
			name:      "with parameters",
			profile:   "",
			region:    "",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"instance-ids": []string{"i-1234567890abcdef0"}, "dry-run": true},
			want:      []string{"--output", "json", "ec2", "describe-instances", "--instance-ids", "[i-1234567890abcdef0]", "--dry-run", "true"},
		},
		{
			name:      "with nil parameter",
			profile:   "",
			region:    "",
			service:   "ec2",
			operation: "describe-instances",
			params:    map[string]interface{}{"instance-ids": []string{"i-1234567890abcdef0"}, "optional-param": nil},
			want:      []string{"--output", "json", "ec2", "describe-instances", "--instance-ids", "[i-1234567890abcdef0]"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := executor.buildCommandArgs(tt.profile, tt.region, tt.service, tt.operation, tt.params)

			// For tests with parameters, check that all expected arguments are present
			// since map iteration order is not guaranteed in Go
			if len(tt.params) > 0 {
				// Check that all expected arguments are present
				for _, wantArg := range tt.want {
					found := false
					for _, gotArg := range got {
						if gotArg == wantArg {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("buildCommandArgs() missing expected argument: %v", wantArg)
						t.Errorf("got: %v", got)
						t.Errorf("want: %v", tt.want)
					}
				}
				// Check that we have the right number of arguments
				if len(got) != len(tt.want) {
					t.Errorf("buildCommandArgs() length = %d, want %d", len(got), len(tt.want))
					t.Errorf("got: %v", got)
					t.Errorf("want: %v", tt.want)
				}
			} else {
				// For tests without parameters, check exact order
				if len(got) != len(tt.want) {
					t.Errorf("buildCommandArgs() length = %d, want %d", len(got), len(tt.want))
					t.Errorf("got: %v", got)
					t.Errorf("want: %v", tt.want)
					return
				}
				for i, v := range got {
					if v != tt.want[i] {
						t.Errorf("buildCommandArgs()[%d] = %v, want %v", i, v, tt.want[i])
					}
				}
			}
		})
	}
}

func TestExecutor_GetAvailableProfiles(t *testing.T) {
	executor := NewExecutor(30 * time.Second)
	ctx := context.Background()

	// Test that it returns at least the default profile
	profiles, err := executor.GetAvailableProfiles(ctx)
	if err != nil {
		t.Fatalf("GetAvailableProfiles failed: %v", err)
	}
	if len(profiles) == 0 {
		t.Error("Expected at least one profile")
	}

	// Check that default profile is included
	foundDefault := false
	for _, profile := range profiles {
		if profile == "default" {
			foundDefault = true
			break
		}
	}
	if !foundDefault {
		t.Error("Expected 'default' profile to be included")
	}
}

func TestExecutor_GetAvailableRegions(t *testing.T) {
	executor := NewExecutor(30 * time.Second)
	ctx := context.Background()

	regions, err := executor.GetAvailableRegions(ctx)
	if err != nil {
		t.Fatalf("GetAvailableRegions failed: %v", err)
	}
	if len(regions) == 0 {
		t.Error("Expected at least one region")
	}

	// Check that common regions are included
	commonRegions := []string{"us-east-1", "us-west-2", "eu-west-1"}
	for _, region := range commonRegions {
		found := false
		for _, r := range regions {
			if r == region {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected region %s to be included", region)
		}
	}
}

func TestExecutor_ParseConfigFile(t *testing.T) {
	executor := NewExecutor(30 * time.Second)

	// Create a temporary config file
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config")

	configContent := `[default]
region = us-east-1

[profile test-profile]
region = us-west-2

[profile another-profile]
region = eu-west-1
`

	err := os.WriteFile(configFile, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}

	// Test parsing with "profile " prefix
	profiles, err := executor.parseConfigFile(configFile, "profile ")
	if err != nil {
		t.Fatalf("parseConfigFile failed: %v", err)
	}

	expectedProfiles := []string{"test-profile", "another-profile"}
	if len(profiles) != len(expectedProfiles) {
		t.Errorf("Expected %d profiles, got %d", len(expectedProfiles), len(profiles))
	}

	for _, expected := range expectedProfiles {
		found := false
		for _, profile := range profiles {
			if profile == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected profile %s not found", expected)
		}
	}
}

func TestExecutor_GetCommonRegions(t *testing.T) {
	executor := NewExecutor(30 * time.Second)
	regions := executor.getCommonRegions()

	if len(regions) == 0 {
		t.Error("Expected at least one common region")
	}

	// Check that specific regions are included
	expectedRegions := []string{"us-east-1", "us-west-2", "eu-west-1"}
	for _, expected := range expectedRegions {
		found := false
		for _, region := range regions {
			if region == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected region %s not found in common regions", expected)
		}
	}
}

func TestExecutor_Execute_ContextTimeout(t *testing.T) {
	executor := NewExecutor(100 * time.Millisecond) // Very short timeout
	ctx := context.Background()

	// This should timeout quickly or fail due to missing AWS CLI
	_, err := executor.Execute(ctx, "", "", "ec2", "describe-instances", map[string]interface{}{})
	if err == nil {
		t.Error("Expected error but got none")
	}
	// The error could be either a timeout or AWS CLI command failure
	if !strings.Contains(err.Error(), "context deadline exceeded") &&
		!strings.Contains(err.Error(), "timeout") &&
		!strings.Contains(err.Error(), "AWS CLI") {
		t.Errorf("Expected timeout or AWS CLI error, got: %v", err)
	}
}

func TestExecutor_ExecuteWithJMESPath(t *testing.T) {
	executor := NewExecutor(30 * time.Second)
	ctx := context.Background()

	// Test JMESPath execution (this will likely fail without real AWS CLI, but we can test the structure)
	_, err := executor.ExecuteWithJMESPath(ctx, "", "", "ec2", "describe-instances", map[string]interface{}{}, "Reservations[].Instances[].InstanceId")
	if err != nil {
		// Expected to fail without real AWS CLI, but should not panic
		if !strings.Contains(err.Error(), "AWS CLI") {
			t.Errorf("Unexpected error type: %v", err)
		}
	}
}

func TestExecutor_Execute_InvalidJSON(t *testing.T) {
	// This test would require mocking the AWS CLI command execution
	// For now, we'll test the validation logic
	executor := NewExecutor(30 * time.Second)
	ctx := context.Background()

	// Test with invalid service name
	_, err := executor.Execute(ctx, "", "", "invalid@service", "describe-instances", map[string]interface{}{})
	if err == nil {
		t.Error("Expected validation error but got none")
	}
	if !strings.Contains(err.Error(), "invalid service name") {
		t.Errorf("Expected validation error for service name, got: %v", err)
	}
}

func TestExecutor_GetAvailableServices(t *testing.T) {
	executor := NewExecutor(5 * time.Second)
	ctx := context.Background()

	services, err := executor.GetAvailableServices(ctx)
	if err != nil {
		t.Fatalf("GetAvailableServices failed: %v", err)
	}
	if services == nil {
		t.Fatal("Expected services to be non-nil")
	}
	if len(services) == 0 {
		t.Fatal("Expected at least some services")
	}

	// Check that we have some common services
	commonServices := []string{"ec2", "s3", "lambda", "iam", "ssm"}
	foundCommon := 0
	for _, common := range commonServices {
		for _, service := range services {
			if service == common {
				foundCommon++
				break
			}
		}
	}
	if foundCommon == 0 {
		t.Error("Expected to find at least some common services")
	}
}

func TestExecutor_parseServicesFromHelp(t *testing.T) {
	executor := NewExecutor(5 * time.Second)

	// Test with sample AWS CLI help output
	helpOutput := `
AWS CLI version 2.0.0

Available Services
=================

ec2              Amazon Elastic Compute Cloud
s3               Amazon Simple Storage Service
lambda           AWS Lambda
iam              AWS Identity and Access Management
ssm              AWS Systems Manager

Global Options
==============
--profile        Use a specific profile
--region         Use a specific region
`

	services := executor.parseServicesFromHelp(helpOutput)
	if len(services) == 0 {
		t.Fatal("Expected to parse some services from help output")
	}

	expectedServices := []string{"ec2", "s3", "lambda", "iam", "ssm"}
	for _, expected := range expectedServices {
		found := false
		for _, service := range services {
			if service == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find service %s in parsed services", expected)
		}
	}
}

func TestExecutor_parseServicesFromHelp_EmptyOutput(t *testing.T) {
	executor := NewExecutor(5 * time.Second)

	services := executor.parseServicesFromHelp("")
	if len(services) != 0 {
		t.Errorf("Expected no services from empty output, got %d", len(services))
	}
}

func TestExecutor_parseServicesFromHelp_NoServicesSection(t *testing.T) {
	executor := NewExecutor(5 * time.Second)

	helpOutput := `
AWS CLI version 2.0.0

Global Options
==============
--profile        Use a specific profile
--region         Use a specific region
`

	services := executor.parseServicesFromHelp(helpOutput)
	if len(services) != 0 {
		t.Errorf("Expected no services from output without services section, got %d", len(services))
	}
}

func TestExecutor_isValidServiceName(t *testing.T) {
	executor := NewExecutor(5 * time.Second)

	validNames := []string{
		"ec2",
		"s3",
		"lambda",
		"iam",
		"ssm",
		"cloudformation",
		"route53",
		"api-gateway",
		"elastic-load-balancing",
		"ec2-instance-connect",
	}

	invalidNames := []string{
		"",
		"a",
		"-ec2",
		"ec2-",
		"ec2_",
		"ec2 ",
		"EC2",
		"ec2.service",
		"ec2@aws",
		"ec2#service",
	}

	for _, name := range validNames {
		if !executor.isValidServiceName(name) {
			t.Errorf("Expected %s to be valid service name", name)
		}
	}

	for _, name := range invalidNames {
		if executor.isValidServiceName(name) {
			t.Errorf("Expected %s to be invalid service name", name)
		}
	}
}

func TestExecutor_getCommonServices(t *testing.T) {
	executor := NewExecutor(5 * time.Second)

	services := executor.getCommonServices()
	if len(services) == 0 {
		t.Fatal("Expected common services to be non-empty")
	}

	// Check that we have some expected services
	expectedServices := []string{"ec2", "s3", "lambda", "iam", "ssm", "rds", "dynamodb"}
	for _, expected := range expectedServices {
		found := false
		for _, service := range services {
			if service == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find service %s in common services", expected)
		}
	}
}
