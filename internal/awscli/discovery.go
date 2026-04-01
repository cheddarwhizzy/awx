// Package awscli provides AWS CLI service discovery functionality.
// This package implements comprehensive service discovery using AWS CLI commands
// to intelligently include all available resource types.
package awscli

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ServiceDiscovery handles AWS CLI service discovery with caching and error handling.
type ServiceDiscovery struct {
	executor      *Executor
	cache         map[string]*cachedServiceInfo
	cacheMutex    sync.RWMutex
	cacheTTL      time.Duration
	logger        *log.Logger
	metrics       *DiscoveryMetrics
	awsCLIVersion string
}

// DiscoveryMetrics tracks performance metrics for service discovery.
type DiscoveryMetrics struct {
	ServiceDiscoveries   int64
	CacheHits            int64
	CacheMisses          int64
	DiscoveryErrors      int64
	TotalDiscoveryTime   time.Duration
	AverageDiscoveryTime time.Duration
	mutex                sync.RWMutex
}

// cachedServiceInfo wraps service information with metadata for cache management.
type cachedServiceInfo struct {
	services    []string
	timestamp   time.Time
	hasReadOnly bool
}

// ServiceInfo contains detailed information about a discovered service.
type ServiceInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Operations  []string `json:"operations,omitempty"`
	ReadOnlyOps []string `json:"read_only_operations,omitempty"`
	HasReadOnly bool     `json:"has_read_only"`
	Version     string   `json:"version,omitempty"`
}

// DiscoveryConfig holds configuration for service discovery.
type DiscoveryConfig struct {
	CacheTTL time.Duration
	Logger   *log.Logger
	Executor *Executor
}

// DefaultDiscoveryConfig returns the default configuration for service discovery.
func DefaultDiscoveryConfig() *DiscoveryConfig {
	return &DiscoveryConfig{
		CacheTTL: 10 * time.Minute,
		Logger:   log.New(os.Stdout, "[ServiceDiscovery] ", log.LstdFlags|log.Lshortfile),
		Executor: NewExecutor(30 * time.Second),
	}
}

// NewServiceDiscovery creates a new service discovery instance.
func NewServiceDiscovery() *ServiceDiscovery {
	config := DefaultDiscoveryConfig()
	return NewServiceDiscoveryWithConfig(config)
}

// NewServiceDiscoveryWithConfig creates a new service discovery instance with the provided configuration.
func NewServiceDiscoveryWithConfig(config *DiscoveryConfig) *ServiceDiscovery {
	if config == nil {
		config = DefaultDiscoveryConfig()
	}

	return &ServiceDiscovery{
		executor:      config.Executor,
		cache:         make(map[string]*cachedServiceInfo),
		cacheTTL:      config.CacheTTL,
		logger:        config.Logger,
		metrics:       &DiscoveryMetrics{},
		awsCLIVersion: "",
	}
}

// DiscoverServices discovers all available AWS services using AWS CLI commands.
func (sd *ServiceDiscovery) DiscoverServices(ctx context.Context) ([]string, error) {
	startTime := time.Now()
	defer func() {
		sd.updateDiscoveryMetrics(time.Since(startTime), false)
	}()

	// Check cache first
	if services := sd.getFromCache("all_services"); services != nil {
		sd.logger.Printf("Cache hit for all services: %d services found", len(services))
		sd.updateCacheMetrics(true)
		return services, nil
	}

	sd.logger.Printf("Discovering AWS services...")
	sd.updateCacheMetrics(false)

	// Get AWS CLI version first
	version, err := sd.getAWSCLIVersion(ctx)
	if err != nil {
		sd.logger.Printf("Failed to get AWS CLI version: %v", err)
	} else {
		sd.awsCLIVersion = version
		sd.logger.Printf("AWS CLI version: %s", version)
	}

	// Discover services using multiple methods
	services, err := sd.discoverServicesFromCLI(ctx)
	if err != nil {
		sd.logger.Printf("Failed to discover services from CLI: %v", err)
		// Fallback to hardcoded list
		services = sd.getFallbackServices()
		sd.logger.Printf("Using fallback services: %d services", len(services))
	} else {
		sd.logger.Printf("Successfully discovered %d services from AWS CLI", len(services))
	}

	// Cache the results
	sd.putInCache("all_services", services, true)

	return services, nil
}

// DiscoverServiceInfo discovers detailed information about a specific service.
func (sd *ServiceDiscovery) DiscoverServiceInfo(ctx context.Context, serviceName string) (*ServiceInfo, error) {
	startTime := time.Now()
	defer func() {
		sd.updateDiscoveryMetrics(time.Since(startTime), false)
	}()

	// Check cache first
	if cached := sd.getServiceInfoFromCache(serviceName); cached != nil {
		sd.logger.Printf("Cache hit for service info: %s", serviceName)
		sd.updateCacheMetrics(true)
		return cached, nil
	}

	sd.logger.Printf("Discovering detailed info for service: %s", serviceName)
	sd.updateCacheMetrics(false)

	// Get service description
	description, err := sd.getServiceDescription(ctx, serviceName)
	if err != nil {
		sd.logger.Printf("Failed to get description for service %s: %v", serviceName, err)
		description = ""
	}

	// Get service operations
	operations, err := sd.getServiceOperations(ctx, serviceName)
	if err != nil {
		sd.logger.Printf("Failed to get operations for service %s: %v", serviceName, err)
		operations = []string{}
	}

	// Filter to read-only operations
	readOnlyOps := sd.filterReadOnlyOperations(operations)
	hasReadOnly := len(readOnlyOps) > 0

	serviceInfo := &ServiceInfo{
		Name:        serviceName,
		Description: description,
		Operations:  operations,
		ReadOnlyOps: readOnlyOps,
		HasReadOnly: hasReadOnly,
		Version:     sd.awsCLIVersion,
	}

	// Cache the service info
	sd.putServiceInfoInCache(serviceName, serviceInfo)

	sd.logger.Printf("Discovered service %s: %d total operations, %d read-only operations",
		serviceName, len(operations), len(readOnlyOps))

	return serviceInfo, nil
}

// DiscoverServicesWithReadOnly discovers all services that have read-only operations.
func (sd *ServiceDiscovery) DiscoverServicesWithReadOnly(ctx context.Context) ([]string, error) {
	allServices, err := sd.DiscoverServices(ctx)
	if err != nil {
		return nil, err
	}

	var readOnlyServices []string
	for _, service := range allServices {
		info, err := sd.DiscoverServiceInfo(ctx, service)
		if err != nil {
			sd.logger.Printf("Failed to get info for service %s: %v", service, err)
			continue
		}
		if info.HasReadOnly {
			readOnlyServices = append(readOnlyServices, service)
		}
	}

	sd.logger.Printf("Found %d services with read-only operations out of %d total services",
		len(readOnlyServices), len(allServices))

	return readOnlyServices, nil
}

// discoverServicesFromCLI discovers services by querying AWS CLI help output.
func (sd *ServiceDiscovery) discoverServicesFromCLI(ctx context.Context) ([]string, error) {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Execute 'aws help' command to get service list
	cmd := exec.CommandContext(ctx, sd.executor.awsCLI, "help")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to execute 'aws help': %w", err)
	}

	// Parse the output to extract service names
	services := sd.parseServicesFromHelp(string(output))
	if len(services) == 0 {
		return nil, fmt.Errorf("no services found in AWS CLI help output")
	}

	// Sort services for consistent output
	sort.Strings(services)

	return services, nil
}

// parseServicesFromHelp parses the AWS CLI help output to extract service names.
func (sd *ServiceDiscovery) parseServicesFromHelp(output string) []string {
	var services []string
	lines := strings.Split(output, "\n")

	// Look for the services section in the help output
	inServicesSection := false
	servicePattern := regexp.MustCompile(`^[a-z][a-z0-9-]*[a-z0-9]$`)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Check if we're in the services section - look for various patterns
		if strings.Contains(strings.ToLower(line), "available services") ||
			strings.Contains(strings.ToLower(line), "service commands") ||
			strings.Contains(strings.ToLower(line), "aws service commands") ||
			strings.Contains(strings.ToLower(line), "commands:") ||
			strings.Contains(strings.ToLower(line), "available commands:") {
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
				// Validate that it looks like a service name using regex
				if servicePattern.MatchString(serviceName) && sd.isValidServiceName(serviceName) {
					services = append(services, serviceName)
				}
			}
		}

		// Stop if we hit another major section
		if inServicesSection && (strings.Contains(strings.ToLower(line), "global options") ||
			strings.Contains(strings.ToLower(line), "environment variables") ||
			strings.Contains(strings.ToLower(line), "configuration") ||
			strings.Contains(strings.ToLower(line), "sdk") ||
			strings.Contains(strings.ToLower(line), "cli") ||
			strings.Contains(strings.ToLower(line), "see also") ||
			strings.Contains(strings.ToLower(line), "more information")) {
			break
		}
	}

	// If we didn't find services in the expected format, try a more aggressive approach
	if len(services) == 0 {
		services = sd.parseServicesFromHelpAggressive(output)
	}

	// Remove duplicates
	serviceMap := make(map[string]bool)
	var uniqueServices []string
	for _, service := range services {
		if !serviceMap[service] {
			serviceMap[service] = true
			uniqueServices = append(uniqueServices, service)
		}
	}

	return uniqueServices
}

// parseServicesFromHelpAggressive tries a more aggressive approach to find services.
func (sd *ServiceDiscovery) parseServicesFromHelpAggressive(output string) []string {
	var services []string
	lines := strings.Split(output, "\n")
	servicePattern := regexp.MustCompile(`^[a-z][a-z0-9-]*[a-z0-9]$`)

	// Common words to exclude from service names
	excludeWords := map[string]bool{
		"are": true, "aws": true, "base64": true, "blob": true, "compatibility": true,
		"configured": true, "contents": true, "each": true, "is": true, "option": true,
		"socket": true, "the": true, "using": true, "and": true, "or": true, "for": true,
		"with": true, "in": true, "on": true, "at": true, "to": true, "from": true,
		"by": true, "of": true, "a": true, "an": true, "this": true, "that": true,
		"these": true, "those": true, "all": true, "some": true, "any": true,
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and headers
		if line == "" || strings.HasPrefix(line, "===") || strings.HasPrefix(line, "---") {
			continue
		}

		// Look for lines that might contain service names
		parts := strings.Fields(line)
		if len(parts) > 0 {
			serviceName := parts[0]
			// Validate that it looks like a service name using regex and exclude common words
			if servicePattern.MatchString(serviceName) &&
				sd.isValidServiceName(serviceName) &&
				!excludeWords[serviceName] {
				services = append(services, serviceName)
			}
		}
	}

	return services
}

// getServiceDescription gets the description of a service from AWS CLI help.
func (sd *ServiceDiscovery) getServiceDescription(ctx context.Context, serviceName string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, sd.executor.awsCLI, serviceName, "help")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get help for service %s: %w", serviceName, err)
	}

	// Parse the first few lines to extract description
	lines := strings.Split(string(output), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		// Look for description lines (usually after the service name)
		if i > 0 && line != "" && !strings.HasPrefix(line, "usage:") && !strings.HasPrefix(line, "synopsis:") {
			// Clean up the description
			description := strings.TrimSpace(line)
			if len(description) > 10 { // Reasonable description length
				return description, nil
			}
		}
	}

	return "", nil
}

// getServiceOperations gets the operations for a service from AWS CLI help.
func (sd *ServiceDiscovery) getServiceOperations(ctx context.Context, serviceName string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, sd.executor.awsCLI, serviceName, "help")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get help for service %s: %w", serviceName, err)
	}

	// Parse the output to extract operation names
	operations := sd.parseOperationsFromHelp(string(output))
	return operations, nil
}

// parseOperationsFromHelp parses AWS CLI help output to extract operation names.
func (sd *ServiceDiscovery) parseOperationsFromHelp(output string) []string {
	var operations []string
	lines := strings.Split(output, "\n")

	// Look for the commands section in the help output
	inCommandsSection := false
	operationPattern := regexp.MustCompile(`^[a-z][a-z0-9-]*[a-z0-9]$`)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Check if we're in the commands section
		if strings.Contains(strings.ToLower(line), "available commands") ||
			strings.Contains(strings.ToLower(line), "commands") ||
			strings.Contains(strings.ToLower(line), "subcommands") {
			inCommandsSection = true
			continue
		}

		// Skip empty lines and headers
		if line == "" || strings.HasPrefix(line, "===") || strings.HasPrefix(line, "---") {
			continue
		}

		// If we're in the commands section, look for operation names
		if inCommandsSection {
			// Operation names are typically at the beginning of lines
			parts := strings.Fields(line)
			if len(parts) > 0 {
				operationName := parts[0]
				// Validate that it looks like an operation name
				if operationPattern.MatchString(operationName) && sd.isValidOperationName(operationName) {
					operations = append(operations, operationName)
				}
			}
		}

		// Stop if we hit another major section
		if inCommandsSection && (strings.Contains(strings.ToLower(line), "global options") ||
			strings.Contains(strings.ToLower(line), "environment variables") ||
			strings.Contains(strings.ToLower(line), "configuration")) {
			break
		}
	}

	// Remove duplicates
	operationMap := make(map[string]bool)
	var uniqueOperations []string
	for _, operation := range operations {
		if !operationMap[operation] {
			operationMap[operation] = true
			uniqueOperations = append(uniqueOperations, operation)
		}
	}

	return uniqueOperations
}

// filterReadOnlyOperations filters operations to only include read-only ones.
func (sd *ServiceDiscovery) filterReadOnlyOperations(operations []string) []string {
	var readOnlyOps []string
	readOnlyPatterns := []string{
		"describe", "list", "get", "show", "view", "search", "query",
		"scan", "read", "fetch", "retrieve", "check", "status",
	}

	for _, operation := range operations {
		operationLower := strings.ToLower(operation)
		for _, pattern := range readOnlyPatterns {
			if strings.HasPrefix(operationLower, pattern) {
				readOnlyOps = append(readOnlyOps, operation)
				break
			}
		}
	}

	return readOnlyOps
}

// getAWSCLIVersion gets the AWS CLI version.
func (sd *ServiceDiscovery) getAWSCLIVersion(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, sd.executor.awsCLI, "--version")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get AWS CLI version: %w", err)
	}

	// Parse version from output (format: "aws-cli/2.x.x Python/3.x.x ...")
	versionLine := strings.TrimSpace(string(output))
	if strings.HasPrefix(versionLine, "aws-cli/") {
		parts := strings.Fields(versionLine)
		if len(parts) > 0 {
			version := strings.TrimPrefix(parts[0], "aws-cli/")
			return version, nil
		}
	}

	return "unknown", nil
}

// isValidServiceName checks if a string looks like a valid AWS service name.
func (sd *ServiceDiscovery) isValidServiceName(name string) bool {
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

// isValidOperationName checks if a string looks like a valid AWS operation name.
func (sd *ServiceDiscovery) isValidOperationName(name string) bool {
	// AWS operation names are typically PascalCase or camelCase
	if name == "" {
		return false
	}

	// Check for valid characters (letters, numbers, hyphens)
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-') {
			return false
		}
	}

	// Must be at least 3 characters long
	if len(name) < 3 {
		return false
	}

	// Must not start or end with hyphen
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return false
	}

	return true
}

// getFallbackServices returns a comprehensive list of AWS services as fallback.
func (sd *ServiceDiscovery) getFallbackServices() []string {
	return []string{
		"acm", "acm-pca", "alexaforbusiness", "amp", "amplify", "amplifybackend",
		"amplifyuibuilder", "apigateway", "apigatewaymanagementapi", "apigatewayv2",
		"appconfig", "appconfigdata", "appflow", "appintegrations", "application-autoscaling",
		"application-insights", "applicationcostprofiler", "appmesh", "apprunner",
		"appstream", "appsync", "arc-zonal-shift", "athena", "auditmanager",
		"autoscaling", "autoscaling-plans", "backup", "backup-gateway", "backupstorage",
		"batch", "billingconductor", "braket", "budgets", "ce", "chime",
		"chime-sdk-identity", "chime-sdk-media-pipelines", "chime-sdk-meetings",
		"chime-sdk-messaging", "chime-sdk-voice", "cleanrooms", "cloud9", "cloudcontrol",
		"clouddirectory", "cloudformation", "cloudfront", "cloudhsm", "cloudhsmv2",
		"cloudsearch", "cloudsearchdomain", "cloudtrail", "cloudtrail-data",
		"cloudwatch", "cloudwatch-logs", "codeartifact", "codebuild", "codecatalyst",
		"codecommit", "codedeploy", "codeguru-reviewer", "codeguru-security",
		"codeguruprofiler", "codepipeline", "codestar", "codestar-connections",
		"codestar-notifications", "cognito-identity", "cognito-idp", "cognito-sync",
		"comprehend", "comprehendmedical", "compute-optimizer", "config", "connect",
		"connect-contact-lens", "connectcampaigns", "connectcases", "connectparticipant",
		"controltower", "cur", "customer-profiles", "databrew", "dataexchange",
		"datapipeline", "datasync", "dax", "detective", "devicefarm", "devops-guru",
		"directconnect", "discovery", "dlm", "dms", "docdb", "docdb-elastic",
		"drs", "ds", "dynamodb", "dynamodbstreams", "ebs", "ec2", "ec2-instance-connect",
		"ecr", "ecr-public", "ecs", "efs", "eks", "elastic-inference", "elasticache",
		"elasticbeanstalk", "elasticloadbalancing", "elasticloadbalancingv2",
		"elasticsearch", "elastictranscoder", "emr", "emr-containers", "emr-serverless",
		"es", "events", "evidently", "finspace", "finspace-data", "firehose",
		"fis", "fms", "forecast", "forecastquery", "frauddetector", "fsx",
		"gamelift", "gamesparks", "glacier", "globalaccelerator", "glue",
		"glue-databrew", "grafana", "greengrass", "greengrassv2", "groundstation",
		"guardduty", "health", "healthlake", "honeycode", "iam", "identitystore",
		"imagebuilder", "importexport", "inspector", "inspector2", "iot",
		"iot-data", "iot-device-tester", "iot-jobs-data", "iot1click-devices",
		"iot1click-projects", "iotanalytics", "iotdeviceadvisor", "iotfleethub",
		"iotfleetwise", "iotsecuretunneling", "iotsitewise", "iotthingsgraph",
		"iottwinmaker", "iotwireless", "ivs", "ivschat", "kafka", "kafkaconnect",
		"kendra", "kendra-ranking", "keyspaces", "kinesis", "kinesis-video-archived-media",
		"kinesis-video-media", "kinesis-video-signaling", "kinesisanalytics",
		"kinesisanalyticsv2", "kinesisvideo", "kms", "lakeformation", "lambda",
		"lex-models", "lex-runtime", "lexv2-models", "lexv2-runtime", "license-manager",
		"license-manager-linux-subscriptions", "license-manager-user-subscriptions",
		"lightsail", "location", "logs", "lookoutmetrics", "lookoutvision",
		"m2", "machinelearning", "macie", "macie2", "managedblockchain",
		"marketplace-catalog", "marketplace-entitlement", "marketplacecommerceanalytics",
		"mediaconnect", "mediaconvert", "medialive", "mediapackage", "mediapackage-vod",
		"mediastore", "mediastore-data", "mediatailor", "memorydb", "mgh",
		"mgn", "migration-hub-refactor-spaces", "migrationhub-config", "migrationhubstrategy",
		"mobile", "mq", "mturk", "mwaa", "neptune", "network-firewall", "networkmanager",
		"nimble", "oam", "omics", "opensearch", "opensearchserverless", "opsworks",
		"opsworkscm", "organizations", "osis", "outposts", "panorama", "personalize",
		"personalize-events", "personalize-runtime", "pi", "pinpoint", "pinpoint-email",
		"pinpoint-sms-voice", "pinpoint-sms-voice-v2", "pipes", "polly", "pricing",
		"privatenetworks", "proton", "qldb", "qldb-session", "quicksight", "ram",
		"rbin", "rds", "rds-data", "redshift", "redshift-data", "redshift-serverless",
		"rekognition", "resiliencehub", "resource-explorer-2", "resource-groups",
		"resourcegroupstaggingapi", "robomaker", "rolesanywhere", "route53",
		"route53-recovery-cluster", "route53-recovery-control-config",
		"route53-recovery-readiness", "route53domains", "route53resolver", "rum",
		"s3", "s3control", "s3outposts", "sagemaker", "sagemaker-a2i-runtime",
		"sagemaker-edge", "sagemaker-featurestore-runtime", "sagemaker-geospatial",
		"sagemaker-metrics", "sagemaker-runtime", "savingsplans", "schemas",
		"sdb", "secretsmanager", "securityhub", "securitylake", "serverlessrepo",
		"service-quotas", "servicecatalog", "servicecatalog-appregistry",
		"servicediscovery", "ses", "sesv2", "shield", "signer", "simspaceweaver",
		"sms", "snow-device-management", "snowball", "sns", "sqs", "ssm",
		"ssm-contacts", "ssm-incidents", "ssm-sap", "ssm-contacts", "sso",
		"sso-admin", "sso-oidc", "stepfunctions", "storagegateway", "sts",
		"support", "support-app", "swf", "synthetics", "textract", "timestream-query",
		"timestream-write", "tnb", "transcribe", "transfer", "translate",
		"voice-id", "vpc-lattice", "waf", "waf-regional", "wafv2", "wellarchitected",
		"wisdom", "workdocs", "worklink", "workmail", "workmailmessageflow",
		"workspaces", "workspaces-web", "xray",
	}
}

// Cache management methods

// getFromCache retrieves services from the cache.
func (sd *ServiceDiscovery) getFromCache(key string) []string {
	sd.cacheMutex.RLock()
	defer sd.cacheMutex.RUnlock()

	cached, exists := sd.cache[key]
	if !exists {
		return nil
	}

	// Check if the cached data has expired
	if time.Since(cached.timestamp) > sd.cacheTTL {
		sd.logger.Printf("Cache expired for key: %s", key)
		return nil
	}

	return cached.services
}

// putInCache stores services in the cache.
func (sd *ServiceDiscovery) putInCache(key string, services []string, hasReadOnly bool) {
	sd.cacheMutex.Lock()
	defer sd.cacheMutex.Unlock()

	sd.cache[key] = &cachedServiceInfo{
		services:    services,
		timestamp:   time.Now(),
		hasReadOnly: hasReadOnly,
	}
}

// getServiceInfoFromCache retrieves service info from the cache.
func (sd *ServiceDiscovery) getServiceInfoFromCache(serviceName string) *ServiceInfo {
	sd.cacheMutex.RLock()
	defer sd.cacheMutex.RUnlock()

	cached, exists := sd.cache[serviceName+"_info"]
	if !exists {
		return nil
	}

	// Check if the cached data has expired
	if time.Since(cached.timestamp) > sd.cacheTTL {
		sd.logger.Printf("Cache expired for service info: %s", serviceName)
		return nil
	}

	// Convert cached data back to ServiceInfo
	return &ServiceInfo{
		Name:        serviceName,
		HasReadOnly: cached.hasReadOnly,
	}
}

// putServiceInfoInCache stores service info in the cache.
func (sd *ServiceDiscovery) putServiceInfoInCache(serviceName string, info *ServiceInfo) {
	sd.cacheMutex.Lock()
	defer sd.cacheMutex.Unlock()

	sd.cache[serviceName+"_info"] = &cachedServiceInfo{
		services:    []string{serviceName},
		timestamp:   time.Now(),
		hasReadOnly: info.HasReadOnly,
	}
}

// ClearCache clears the service discovery cache.
func (sd *ServiceDiscovery) ClearCache() {
	sd.cacheMutex.Lock()
	defer sd.cacheMutex.Unlock()

	sd.cache = make(map[string]*cachedServiceInfo)
}

// GetCacheStats returns cache statistics.
func (sd *ServiceDiscovery) GetCacheStats() map[string]interface{} {
	sd.cacheMutex.RLock()
	defer sd.cacheMutex.RUnlock()

	keys := make([]string, 0, len(sd.cache))
	expiredCount := 0
	now := time.Now()

	for key, cached := range sd.cache {
		keys = append(keys, key)
		if now.Sub(cached.timestamp) > sd.cacheTTL {
			expiredCount++
		}
	}

	return map[string]interface{}{
		"size":          len(sd.cache),
		"keys":          keys,
		"expired":       expiredCount,
		"cache_ttl":     sd.cacheTTL.String(),
		"valid_entries": len(sd.cache) - expiredCount,
	}
}

// Metrics methods

// updateDiscoveryMetrics updates the discovery metrics.
func (sd *ServiceDiscovery) updateDiscoveryMetrics(duration time.Duration, isError bool) {
	sd.metrics.mutex.Lock()
	defer sd.metrics.mutex.Unlock()

	sd.metrics.ServiceDiscoveries++
	if isError {
		sd.metrics.DiscoveryErrors++
	}
	sd.metrics.TotalDiscoveryTime += duration
	sd.metrics.AverageDiscoveryTime = sd.metrics.TotalDiscoveryTime / time.Duration(sd.metrics.ServiceDiscoveries)
}

// updateCacheMetrics updates the cache metrics.
func (sd *ServiceDiscovery) updateCacheMetrics(isHit bool) {
	sd.metrics.mutex.Lock()
	defer sd.metrics.mutex.Unlock()

	if isHit {
		sd.metrics.CacheHits++
	} else {
		sd.metrics.CacheMisses++
	}
}

// GetMetrics returns the current metrics.
func (sd *ServiceDiscovery) GetMetrics() DiscoveryMetrics {
	sd.metrics.mutex.RLock()
	defer sd.metrics.mutex.RUnlock()

	// Return a copy to avoid race conditions
	return DiscoveryMetrics{
		ServiceDiscoveries:   sd.metrics.ServiceDiscoveries,
		CacheHits:            sd.metrics.CacheHits,
		CacheMisses:          sd.metrics.CacheMisses,
		DiscoveryErrors:      sd.metrics.DiscoveryErrors,
		TotalDiscoveryTime:   sd.metrics.TotalDiscoveryTime,
		AverageDiscoveryTime: sd.metrics.AverageDiscoveryTime,
	}
}

// ResetMetrics resets all metrics to zero.
func (sd *ServiceDiscovery) ResetMetrics() {
	sd.metrics.mutex.Lock()
	defer sd.metrics.mutex.Unlock()

	sd.metrics.ServiceDiscoveries = 0
	sd.metrics.CacheHits = 0
	sd.metrics.CacheMisses = 0
	sd.metrics.DiscoveryErrors = 0
	sd.metrics.TotalDiscoveryTime = 0
	sd.metrics.AverageDiscoveryTime = 0
}
