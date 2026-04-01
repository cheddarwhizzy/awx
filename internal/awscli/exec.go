// Package awscli provides AWS CLI execution wrapper functionality.
// This package handles command building, execution, and output parsing
// with proper error handling and timeout management.
package awscli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Executor handles AWS CLI command execution.
type Executor struct {
	timeout time.Duration
	awsCLI  string
}

// NewExecutor creates a new AWS CLI executor with the specified timeout.
func NewExecutor(timeout time.Duration) *Executor {
	awsCLI := "aws"
	if path := os.Getenv("AWS_CLI_PATH"); path != "" {
		awsCLI = path
	}
	return &Executor{
		timeout: timeout,
		awsCLI:  awsCLI,
	}
}

// Binary returns the AWS CLI binary path used by the executor.
func (e *Executor) Binary() string {
	return e.awsCLI
}

// Execute runs an AWS CLI command and returns the JSON output.
func (e *Executor) Execute(ctx context.Context, profile, region, service, operation string, params map[string]interface{}) ([]byte, error) {
	// Validate command before execution
	if err := e.ValidateCommand(service, operation, params); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}

	// Build AWS CLI command
	args := e.buildCommandArgs(profile, region, service, operation, params)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	// Execute command
	cmd := exec.CommandContext(ctx, e.awsCLI, args...)
	output, err := cmd.Output()

	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("AWS CLI command failed (exit code %d): %s", exitError.ExitCode(), string(exitError.Stderr))
		}
		return nil, fmt.Errorf("failed to execute AWS CLI command: %w", err)
	}

	// Validate JSON output
	if !json.Valid(output) {
		return nil, fmt.Errorf("AWS CLI returned invalid JSON: %s", string(output))
	}

	return output, nil
}

// ExecuteWithJMESPath runs an AWS CLI command with JMESPath projection.
func (e *Executor) ExecuteWithJMESPath(ctx context.Context, profile, region, service, operation string, params map[string]interface{}, jmesPath string) ([]byte, error) {
	// Validate command before execution
	if err := e.ValidateCommand(service, operation, params); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}

	// Build AWS CLI command with JMESPath
	args := e.buildCommandArgs(profile, region, service, operation, params)
	args = append(args, "--query", jmesPath)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	// Execute command
	cmd := exec.CommandContext(ctx, e.awsCLI, args...)
	output, err := cmd.Output()

	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("AWS CLI command failed (exit code %d): %s", exitError.ExitCode(), string(exitError.Stderr))
		}
		return nil, fmt.Errorf("failed to execute AWS CLI command: %w", err)
	}

	// Validate JSON output
	if !json.Valid(output) {
		return nil, fmt.Errorf("AWS CLI returned invalid JSON: %s", string(output))
	}

	return output, nil
}

// buildCommandArgs constructs the AWS CLI command arguments.
func (e *Executor) buildCommandArgs(profile, region, service, operation string, params map[string]interface{}) []string {
	args := []string{}

	// Add profile if specified
	if profile != "" {
		args = append(args, "--profile", profile)
	}

	// Add region if specified
	if region != "" {
		args = append(args, "--region", region)
	}

	// Add output format
	args = append(args, "--output", "json")

	// Add service and operation
	args = append(args, service, operation)

	// Add parameters
	for key, value := range params {
		if value != nil {
			args = append(args, "--"+key, fmt.Sprintf("%v", value))
		}
	}

	return args
}

// ValidateCommand checks if the AWS CLI command is valid.
func (e *Executor) ValidateCommand(service, operation string, params map[string]interface{}) error {
	// Validate service name
	if service == "" {
		return fmt.Errorf("service name cannot be empty")
	}

	// Validate operation name
	if operation == "" {
		return fmt.Errorf("operation name cannot be empty")
	}

	// Basic validation for service and operation names (alphanumeric and hyphens)
	if !isValidIdentifier(service) {
		return fmt.Errorf("invalid service name: %s", service)
	}

	if !isValidIdentifier(operation) {
		return fmt.Errorf("invalid operation name: %s", operation)
	}

	// Validate parameter keys
	for key := range params {
		if !isValidParameterName(key) {
			return fmt.Errorf("invalid parameter name: %s", key)
		}
	}

	return nil
}

// isValidIdentifier checks if a string is a valid AWS service or operation identifier.
func isValidIdentifier(s string) bool {
	if s == "" {
		return false
	}
	// Allow alphanumeric characters and hyphens
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-') {
			return false
		}
	}
	return true
}

// isValidParameterName checks if a string is a valid AWS CLI parameter name.
func isValidParameterName(s string) bool {
	if s == "" {
		return false
	}
	// Allow alphanumeric characters, hyphens, and underscores
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// GetAvailableProfiles returns a list of available AWS profiles.
func (e *Executor) GetAvailableProfiles(ctx context.Context) ([]string, error) {
	// Try to get profiles from AWS CLI first
	profiles, err := e.getProfilesFromCLI(ctx)
	if err == nil && len(profiles) > 0 {
		return profiles, nil
	}

	// Fallback to parsing config files
	return e.getProfilesFromConfig()
}

// getProfilesFromCLI gets profiles using AWS CLI command.
func (e *Executor) getProfilesFromCLI(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, e.awsCLI, "configure", "list-profiles")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var profiles []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			profiles = append(profiles, line)
		}
	}

	return profiles, nil
}

// getProfilesFromConfig parses AWS config files to get available profiles.
func (e *Executor) getProfilesFromConfig() ([]string, error) {
	// Check ~/.aws/config
	configPath := filepath.Join(os.Getenv("HOME"), ".aws", "config")
	if profiles, err := e.parseConfigFile(configPath, "profile "); err == nil && len(profiles) > 0 {
		return profiles, nil
	}

	// Check ~/.aws/credentials
	credsPath := filepath.Join(os.Getenv("HOME"), ".aws", "credentials")
	if profiles, err := e.parseConfigFile(credsPath, ""); err == nil && len(profiles) > 0 {
		return profiles, nil
	}

	// Default profile if nothing else is found
	return []string{"default"}, nil
}

// parseConfigFile parses an AWS config file and extracts profile names.
func (e *Executor) parseConfigFile(filePath, prefix string) ([]string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var profiles []string
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			profile := strings.TrimSpace(line[1 : len(line)-1])
			if strings.HasPrefix(profile, prefix) {
				profile = strings.TrimSpace(profile[len(prefix):])
				if profile != "" {
					profiles = append(profiles, profile)
				}
			}
		}
	}

	return profiles, nil
}

// GetAvailableRegions returns a list of available AWS regions.
func (e *Executor) GetAvailableRegions(ctx context.Context) ([]string, error) {
	// Try to get regions from AWS CLI first
	regions, err := e.getRegionsFromCLI(ctx)
	if err == nil && len(regions) > 0 {
		return regions, nil
	}

	// Fallback to hardcoded list of common regions
	return e.getCommonRegions(), nil
}

// getRegionsFromCLI gets regions using AWS CLI command.
func (e *Executor) getRegionsFromCLI(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, e.awsCLI, "ec2", "describe-regions", "--output", "json")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var result struct {
		Regions []struct {
			RegionName string `json:"RegionName"`
		} `json:"Regions"`
	}

	if err := json.Unmarshal(output, &result); err != nil {
		return nil, err
	}

	var regions []string
	for _, region := range result.Regions {
		regions = append(regions, region.RegionName)
	}

	return regions, nil
}

// getCommonRegions returns a list of common AWS regions.
func (e *Executor) getCommonRegions() []string {
	return []string{
		"us-east-1",      // US East (N. Virginia)
		"us-east-2",      // US East (Ohio)
		"us-west-1",      // US West (N. California)
		"us-west-2",      // US West (Oregon)
		"eu-west-1",      // Europe (Ireland)
		"eu-west-2",      // Europe (London)
		"eu-west-3",      // Europe (Paris)
		"eu-central-1",   // Europe (Frankfurt)
		"ap-southeast-1", // Asia Pacific (Singapore)
		"ap-southeast-2", // Asia Pacific (Sydney)
		"ap-northeast-1", // Asia Pacific (Tokyo)
		"ap-northeast-2", // Asia Pacific (Seoul)
		"ca-central-1",   // Canada (Central)
		"sa-east-1",      // South America (São Paulo)
	}
}

// GetAvailableServices returns a list of available AWS services by querying the AWS CLI.
func (e *Executor) GetAvailableServices(ctx context.Context) ([]string, error) {
	// Try to get services from AWS CLI help
	services, err := e.getServicesFromCLI(ctx)
	if err != nil {
		// Fallback to hardcoded list of common services
		return e.getCommonServices(), nil
	}
	return services, nil
}

// getServicesFromCLI queries the AWS CLI to get available services.
func (e *Executor) getServicesFromCLI(ctx context.Context) ([]string, error) {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	// Execute 'aws help' command to get service list
	cmd := exec.CommandContext(ctx, e.awsCLI, "help")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to execute 'aws help': %w", err)
	}

	// Parse the output to extract service names
	services := e.parseServicesFromHelp(string(output))
	if len(services) == 0 {
		return nil, fmt.Errorf("no services found in AWS CLI help output")
	}

	return services, nil
}

// parseServicesFromHelp parses the AWS CLI help output to extract service names.
func (e *Executor) parseServicesFromHelp(output string) []string {
	var services []string
	lines := strings.Split(output, "\n")

	// Look for the services section in the help output
	inServicesSection := false
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Check if we're in the services section
		if strings.Contains(strings.ToLower(line), "available services") ||
			strings.Contains(strings.ToLower(line), "service commands") {
			inServicesSection = true
			continue
		}

		// Skip empty lines and headers
		if line == "" || strings.HasPrefix(line, "===") || strings.HasPrefix(line, "---") {
			continue
		}

		// If we're in the services section, look for service names
		if inServicesSection {
			// Service names are typically at the beginning of lines
			// Format is usually "service-name    description"
			parts := strings.Fields(line)
			if len(parts) > 0 {
				serviceName := parts[0]
				// Validate that it looks like a service name (lowercase, hyphens, no spaces)
				if e.isValidServiceName(serviceName) {
					services = append(services, serviceName)
				}
			}
		}

		// Stop if we hit another major section
		if inServicesSection && (strings.Contains(strings.ToLower(line), "global options") ||
			strings.Contains(strings.ToLower(line), "environment variables") ||
			strings.Contains(strings.ToLower(line), "configuration")) {
			break
		}
	}

	return services
}

// isValidServiceName checks if a string looks like a valid AWS service name.
func (e *Executor) isValidServiceName(name string) bool {
	// AWS service names are typically lowercase with hyphens
	// They don't contain spaces, underscores, or special characters
	if name == "" {
		return false
	}

	// Check for valid characters (lowercase letters, numbers, hyphens)
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-') {
			return false
		}
	}

	// Must not start or end with hyphen
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return false
	}

	// Must be at least 2 characters long
	return len(name) >= 2
}

// getCommonServices returns a list of common AWS services as a fallback.
func (e *Executor) getCommonServices() []string {
	return []string{
		"ec2",                     // Elastic Compute Cloud
		"s3",                      // Simple Storage Service
		"rds",                     // Relational Database Service
		"lambda",                  // AWS Lambda
		"iam",                     // Identity and Access Management
		"ssm",                     // Systems Manager
		"cloudformation",          // CloudFormation
		"cloudwatch",              // CloudWatch
		"logs",                    // CloudWatch Logs
		"sns",                     // Simple Notification Service
		"sqs",                     // Simple Queue Service
		"dynamodb",                // DynamoDB
		"apigateway",              // API Gateway
		"route53",                 // Route 53
		"elb",                     // Elastic Load Balancing
		"autoscaling",             // Auto Scaling
		"ecs",                     // Elastic Container Service
		"eks",                     // Elastic Kubernetes Service
		"efs",                     // Elastic File System
		"kms",                     // Key Management Service
		"secretsmanager",          // Secrets Manager
		"config",                  // Config
		"cloudtrail",              // CloudTrail
		"guardduty",               // GuardDuty
		"inspector",               // Inspector
		"macie",                   // Macie
		"waf",                     // Web Application Firewall
		"shield",                  // Shield
		"trustedadvisor",          // Trusted Advisor
		"support",                 // Support
		"budgets",                 // Budgets
		"costexplorer",            // Cost Explorer
		"pricing",                 // Pricing
		"marketplace",             // Marketplace
		"organizations",           // Organizations
		"resourcegroups",          // Resource Groups
		"tagging",                 // Resource Groups Tagging
		"servicecatalog",          // Service Catalog
		"workmail",                // WorkMail
		"workdocs",                // WorkDocs
		"worklink",                // WorkLink
		"workspaces",              // WorkSpaces
		"appstream",               // AppStream
		"devicefarm",              // Device Farm
		"mobile",                  // AWS Mobile
		"amplify",                 // Amplify
		"cognito",                 // Cognito
		"pinpoint",                // Pinpoint
		"ses",                     // Simple Email Service
		"chime",                   // Chime
		"connect",                 // Connect
		"lex",                     // Lex
		"polly",                   // Polly
		"rekognition",             // Rekognition
		"transcribe",              // Transcribe
		"translate",               // Translate
		"comprehend",              // Comprehend
		"textract",                // Textract
		"forecast",                // Forecast
		"personalize",             // Personalize
		"kendra",                  // Kendra
		"quicksight",              // QuickSight
		"athena",                  // Athena
		"emr",                     // EMR
		"glue",                    // Glue
		"kinesis",                 // Kinesis
		"firehose",                // Kinesis Data Firehose
		"analytics",               // Kinesis Analytics
		"redshift",                // Redshift
		"elasticache",             // ElastiCache
		"neptune",                 // Neptune
		"timestream",              // Timestream
		"qldb",                    // QLDB
		"docdb",                   // DocumentDB
		"memorydb",                // MemoryDB
		"opensearch",              // OpenSearch
		"elasticsearch",           // Elasticsearch
		"fsx",                     // FSx
		"storagegateway",          // Storage Gateway
		"backup",                  // Backup
		"disaster-recovery",       // Disaster Recovery
		"migration-hub",           // Migration Hub
		"dms",                     // Database Migration Service
		"sms",                     // Server Migration Service
		"datasync",                // DataSync
		"transfer",                // Transfer Family
		"directconnect",           // Direct Connect
		"vpc",                     // VPC
		"cloudfront",              // CloudFront
		"globalaccelerator",       // Global Accelerator
		"route53resolver",         // Route 53 Resolver
		"servicediscovery",        // Service Discovery
		"appmesh",                 // App Mesh
		"xray",                    // X-Ray
		"cloudmap",                // Cloud Map
		"appsync",                 // AppSync
		"graphql",                 // GraphQL
		"stepfunctions",           // Step Functions
		"swf",                     // Simple Workflow Service
		"batch",                   // Batch
		"lightsail",               // Lightsail
		"outposts",                // Outposts
		"wavelength",              // Wavelength
		"local-zones",             // Local Zones
		"ground-station",          // Ground Station
		"iot",                     // IoT
		"iotanalytics",            // IoT Analytics
		"iotcore",                 // IoT Core
		"iotdeviceadvisor",        // IoT Device Advisor
		"iotdevicedefender",       // IoT Device Defender
		"iotdevicemanagement",     // IoT Device Management
		"iotdevicesimulator",      // IoT Device Simulator
		"iotfleethub",             // IoT Fleet Hub
		"iotgreengrass",           // IoT Greengrass
		"iotroborunner",           // IoT RoboRunner
		"iotsecuretunneling",      // IoT Secure Tunneling
		"iotsitewise",             // IoT SiteWise
		"iotthingsgraph",          // IoT Things Graph
		"iot1click",               // IoT 1-Click
		"iot1clickdevicesservice", // IoT 1-Click Devices Service
		"iot1clickprojects",       // IoT 1-Click Projects
	}
}
