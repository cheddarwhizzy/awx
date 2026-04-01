// Package runtime provides service categorization and grouping functionality.
// This package categorizes AWS services by type to improve UX when browsing
// through all available services.
package runtime

import (
	"sort"
	"strings"
)

// ServiceCategory represents a category of AWS services.
type ServiceCategory struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Services    []string `json:"services"`
	Icon        string   `json:"icon,omitempty"`
}

// ServiceMetadata contains detailed information about an AWS service.
type ServiceMetadata struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Icon        string `json:"icon,omitempty"`
	Popular     bool   `json:"popular"`
	New         bool   `json:"new"`
}

// ServiceCategorizer handles categorization and grouping of AWS services.
type ServiceCategorizer struct {
	categories map[string]*ServiceCategory
	metadata   map[string]*ServiceMetadata
}

// NewServiceCategorizer creates a new service categorizer with predefined categories.
func NewServiceCategorizer() *ServiceCategorizer {
	sc := &ServiceCategorizer{
		categories: make(map[string]*ServiceCategory),
		metadata:   make(map[string]*ServiceMetadata),
	}
	sc.initializeCategories()
	sc.initializeServiceMetadata()
	return sc
}

// initializeCategories sets up the predefined service categories.
func (sc *ServiceCategorizer) initializeCategories() {
	categories := []*ServiceCategory{
		{
			Name:        "Compute",
			Description: "Compute and serverless services",
			Icon:        "🖥️",
			Services:    []string{},
		},
		{
			Name:        "Storage",
			Description: "Data storage and backup services",
			Icon:        "💾",
			Services:    []string{},
		},
		{
			Name:        "Database",
			Description: "Database and data management services",
			Icon:        "🗄️",
			Services:    []string{},
		},
		{
			Name:        "Networking",
			Description: "Networking and content delivery services",
			Icon:        "🌐",
			Services:    []string{},
		},
		{
			Name:        "Security",
			Description: "Security and identity management services",
			Icon:        "🔒",
			Services:    []string{},
		},
		{
			Name:        "Management",
			Description: "Monitoring, logging, and management services",
			Icon:        "📊",
			Services:    []string{},
		},
		{
			Name:        "Analytics",
			Description: "Data analytics and processing services",
			Icon:        "📈",
			Services:    []string{},
		},
		{
			Name:        "AI/ML",
			Description: "Artificial intelligence and machine learning services",
			Icon:        "🤖",
			Services:    []string{},
		},
		{
			Name:        "Developer Tools",
			Description: "Development and deployment tools",
			Icon:        "🛠️",
			Services:    []string{},
		},
		{
			Name:        "Migration",
			Description: "Migration and transfer services",
			Icon:        "🚀",
			Services:    []string{},
		},
		{
			Name:        "IoT",
			Description: "Internet of Things services",
			Icon:        "📡",
			Services:    []string{},
		},
		{
			Name:        "Other",
			Description: "Other AWS services",
			Icon:        "📦",
			Services:    []string{},
		},
	}

	for _, category := range categories {
		sc.categories[category.Name] = category
	}
}

// initializeServiceMetadata sets up detailed metadata for AWS services.
func (sc *ServiceCategorizer) initializeServiceMetadata() {
	serviceMetadata := map[string]*ServiceMetadata{
		// Compute Services
		"ec2": {
			Name:        "EC2",
			Description: "Elastic Compute Cloud - Virtual servers in the cloud",
			Category:    "Compute",
			Icon:        "🖥️",
			Popular:     true,
		},
		"lambda": {
			Name:        "Lambda",
			Description: "Serverless compute service for running code",
			Category:    "Compute",
			Icon:        "⚡",
			Popular:     true,
		},
		"ecs": {
			Name:        "ECS",
			Description: "Elastic Container Service - Container orchestration",
			Category:    "Compute",
			Icon:        "🐳",
		},
		"eks": {
			Name:        "EKS",
			Description: "Elastic Kubernetes Service - Managed Kubernetes",
			Category:    "Compute",
			Icon:        "☸️",
			Popular:     true,
		},
		"batch": {
			Name:        "Batch",
			Description: "Batch computing service for large-scale jobs",
			Category:    "Compute",
			Icon:        "📊",
		},
		"lightsail": {
			Name:        "Lightsail",
			Description: "Simple virtual private servers",
			Category:    "Compute",
			Icon:        "💡",
		},

		// Storage Services
		"s3": {
			Name:        "S3",
			Description: "Simple Storage Service - Object storage",
			Category:    "Storage",
			Icon:        "🪣",
			Popular:     true,
		},
		"ebs": {
			Name:        "EBS",
			Description: "Elastic Block Store - Block storage volumes",
			Category:    "Storage",
			Icon:        "💿",
		},
		"efs": {
			Name:        "EFS",
			Description: "Elastic File System - Managed file storage",
			Category:    "Storage",
			Icon:        "📁",
		},
		"fsx": {
			Name:        "FSx",
			Description: "Fully managed file systems",
			Category:    "Storage",
			Icon:        "🗂️",
		},
		"storagegateway": {
			Name:        "Storage Gateway",
			Description: "Hybrid cloud storage service",
			Category:    "Storage",
			Icon:        "🌉",
		},
		"backup": {
			Name:        "Backup",
			Description: "Centralized backup service",
			Category:    "Storage",
			Icon:        "💾",
		},

		// Database Services
		"rds": {
			Name:        "RDS",
			Description: "Relational Database Service - Managed databases",
			Category:    "Database",
			Icon:        "🗄️",
			Popular:     true,
		},
		"dynamodb": {
			Name:        "DynamoDB",
			Description: "NoSQL database service",
			Category:    "Database",
			Icon:        "⚡",
			Popular:     true,
		},
		"elasticache": {
			Name:        "ElastiCache",
			Description: "In-memory caching service",
			Category:    "Database",
			Icon:        "⚡",
		},
		"redshift": {
			Name:        "Redshift",
			Description: "Data warehouse service",
			Category:    "Database",
			Icon:        "🔴",
		},
		"neptune": {
			Name:        "Neptune",
			Description: "Graph database service",
			Category:    "Database",
			Icon:        "🕸️",
		},
		"timestream": {
			Name:        "Timestream",
			Description: "Time series database service",
			Category:    "Database",
			Icon:        "⏰",
		},
		"qldb": {
			Name:        "QLDB",
			Description: "Quantum Ledger Database",
			Category:    "Database",
			Icon:        "📋",
		},
		"docdb": {
			Name:        "DocumentDB",
			Description: "Document database service",
			Category:    "Database",
			Icon:        "📄",
		},
		"memorydb": {
			Name:        "MemoryDB",
			Description: "Redis-compatible in-memory database",
			Category:    "Database",
			Icon:        "🧠",
		},
		"opensearch": {
			Name:        "OpenSearch",
			Description: "Search and analytics engine",
			Category:    "Database",
			Icon:        "🔍",
		},

		// Networking Services
		"vpc": {
			Name:        "VPC",
			Description: "Virtual Private Cloud - Isolated cloud resources",
			Category:    "Networking",
			Icon:        "🏠",
			Popular:     true,
		},
		"cloudfront": {
			Name:        "CloudFront",
			Description: "Content delivery network",
			Category:    "Networking",
			Icon:        "🌍",
		},
		"route53": {
			Name:        "Route 53",
			Description: "DNS web service",
			Category:    "Networking",
			Icon:        "🌐",
			Popular:     true,
		},
		"apigateway": {
			Name:        "API Gateway",
			Description: "API management service",
			Category:    "Networking",
			Icon:        "🚪",
		},
		"elb": {
			Name:        "ELB",
			Description: "Elastic Load Balancing",
			Category:    "Networking",
			Icon:        "⚖️",
		},
		"directconnect": {
			Name:        "Direct Connect",
			Description: "Dedicated network connection",
			Category:    "Networking",
			Icon:        "🔗",
		},
		"globalaccelerator": {
			Name:        "Global Accelerator",
			Description: "Network performance improvement",
			Category:    "Networking",
			Icon:        "🚀",
		},

		// Security Services
		"iam": {
			Name:        "IAM",
			Description: "Identity and Access Management",
			Category:    "Security",
			Icon:        "👤",
			Popular:     true,
		},
		"kms": {
			Name:        "KMS",
			Description: "Key Management Service",
			Category:    "Security",
			Icon:        "🔑",
		},
		"secretsmanager": {
			Name:        "Secrets Manager",
			Description: "Secrets management service",
			Category:    "Security",
			Icon:        "🔐",
		},
		"ssm": {
			Name:        "SSM",
			Description: "Systems Manager - Configuration management",
			Category:    "Security",
			Icon:        "⚙️",
			Popular:     true,
		},
		"guardduty": {
			Name:        "GuardDuty",
			Description: "Threat detection service",
			Category:    "Security",
			Icon:        "🛡️",
		},
		"inspector": {
			Name:        "Inspector",
			Description: "Security assessment service",
			Category:    "Security",
			Icon:        "🔍",
		},
		"macie": {
			Name:        "Macie",
			Description: "Data security and privacy service",
			Category:    "Security",
			Icon:        "🔒",
		},
		"waf": {
			Name:        "WAF",
			Description: "Web Application Firewall",
			Category:    "Security",
			Icon:        "🔥",
		},
		"shield": {
			Name:        "Shield",
			Description: "DDoS protection service",
			Category:    "Security",
			Icon:        "🛡️",
		},

		// Management Services
		"cloudwatch": {
			Name:        "CloudWatch",
			Description: "Monitoring and observability service",
			Category:    "Management",
			Icon:        "📊",
			Popular:     true,
		},
		"logs": {
			Name:        "CloudWatch Logs",
			Description: "Log management and analysis",
			Category:    "Management",
			Icon:        "📝",
		},
		"cloudtrail": {
			Name:        "CloudTrail",
			Description: "API activity logging",
			Category:    "Management",
			Icon:        "🛤️",
		},
		"config": {
			Name:        "Config",
			Description: "Resource configuration tracking",
			Category:    "Management",
			Icon:        "📋",
		},
		"trustedadvisor": {
			Name:        "Trusted Advisor",
			Description: "Best practices recommendations",
			Category:    "Management",
			Icon:        "💡",
		},
		"support": {
			Name:        "Support",
			Description: "AWS Support Center",
			Category:    "Management",
			Icon:        "🎧",
		},
		"budgets": {
			Name:        "Budgets",
			Description: "Cost and usage budgets",
			Category:    "Management",
			Icon:        "💰",
		},
		"costexplorer": {
			Name:        "Cost Explorer",
			Description: "Cost analysis and reporting",
			Category:    "Management",
			Icon:        "📊",
		},

		// Analytics Services
		"kinesis": {
			Name:        "Kinesis",
			Description: "Real-time data streaming",
			Category:    "Analytics",
			Icon:        "🌊",
		},
		"firehose": {
			Name:        "Kinesis Data Firehose",
			Description: "Data delivery service",
			Category:    "Analytics",
			Icon:        "🔥",
		},
		"analytics": {
			Name:        "Kinesis Analytics",
			Description: "Real-time analytics",
			Category:    "Analytics",
			Icon:        "📈",
		},
		"emr": {
			Name:        "EMR",
			Description: "Elastic MapReduce - Big data processing",
			Category:    "Analytics",
			Icon:        "🗺️",
		},
		"athena": {
			Name:        "Athena",
			Description: "Interactive query service",
			Category:    "Analytics",
			Icon:        "🏛️",
		},
		"quicksight": {
			Name:        "QuickSight",
			Description: "Business intelligence service",
			Category:    "Analytics",
			Icon:        "👁️",
		},
		"glue": {
			Name:        "Glue",
			Description: "ETL service for data preparation",
			Category:    "Analytics",
			Icon:        "🔗",
		},

		// AI/ML Services
		"sagemaker": {
			Name:        "SageMaker",
			Description: "Machine learning platform",
			Category:    "AI/ML",
			Icon:        "🧠",
			Popular:     true,
		},
		"comprehend": {
			Name:        "Comprehend",
			Description: "Natural language processing",
			Category:    "AI/ML",
			Icon:        "📖",
		},
		"rekognition": {
			Name:        "Rekognition",
			Description: "Image and video analysis",
			Category:    "AI/ML",
			Icon:        "👁️",
		},
		"textract": {
			Name:        "Textract",
			Description: "Document text extraction",
			Category:    "AI/ML",
			Icon:        "📄",
		},
		"forecast": {
			Name:        "Forecast",
			Description: "Time series forecasting",
			Category:    "AI/ML",
			Icon:        "🔮",
		},
		"personalize": {
			Name:        "Personalize",
			Description: "Real-time personalization",
			Category:    "AI/ML",
			Icon:        "🎯",
		},
		"kendra": {
			Name:        "Kendra",
			Description: "Intelligent search service",
			Category:    "AI/ML",
			Icon:        "🔍",
		},
		"polly": {
			Name:        "Polly",
			Description: "Text-to-speech service",
			Category:    "AI/ML",
			Icon:        "🗣️",
		},
		"lex": {
			Name:        "Lex",
			Description: "Conversational AI service",
			Category:    "AI/ML",
			Icon:        "💬",
		},
		"transcribe": {
			Name:        "Transcribe",
			Description: "Speech-to-text service",
			Category:    "AI/ML",
			Icon:        "🎤",
		},
		"translate": {
			Name:        "Translate",
			Description: "Language translation service",
			Category:    "AI/ML",
			Icon:        "🌍",
		},

		// Developer Tools
		"codecommit": {
			Name:        "CodeCommit",
			Description: "Git-based source control",
			Category:    "Developer Tools",
			Icon:        "📚",
		},
		"codebuild": {
			Name:        "CodeBuild",
			Description: "Build and test service",
			Category:    "Developer Tools",
			Icon:        "🔨",
		},
		"codedeploy": {
			Name:        "CodeDeploy",
			Description: "Application deployment service",
			Category:    "Developer Tools",
			Icon:        "🚀",
		},
		"codepipeline": {
			Name:        "CodePipeline",
			Description: "Continuous delivery service",
			Category:    "Developer Tools",
			Icon:        "🔄",
		},
		"xray": {
			Name:        "X-Ray",
			Description: "Distributed tracing service",
			Category:    "Developer Tools",
			Icon:        "🔍",
		},
		"cloudformation": {
			Name:        "CloudFormation",
			Description: "Infrastructure as code",
			Category:    "Developer Tools",
			Icon:        "☁️",
			Popular:     true,
		},
		"cdk": {
			Name:        "CDK",
			Description: "Cloud Development Kit",
			Category:    "Developer Tools",
			Icon:        "🛠️",
		},
		"stepfunctions": {
			Name:        "Step Functions",
			Description: "Serverless workflow orchestration",
			Category:    "Developer Tools",
			Icon:        "🔄",
		},

		// Migration Services
		"dms": {
			Name:        "DMS",
			Description: "Database Migration Service",
			Category:    "Migration",
			Icon:        "🔄",
		},
		"sms": {
			Name:        "SMS",
			Description: "Server Migration Service",
			Category:    "Migration",
			Icon:        "📱",
		},
		"datasync": {
			Name:        "DataSync",
			Description: "Data transfer service",
			Category:    "Migration",
			Icon:        "📡",
		},
		"transfer": {
			Name:        "Transfer Family",
			Description: "Fully managed file transfer",
			Category:    "Migration",
			Icon:        "📁",
		},
		"migration-hub": {
			Name:        "Migration Hub",
			Description: "Migration tracking and management",
			Category:    "Migration",
			Icon:        "🏠",
		},

		// IoT Services
		"iot": {
			Name:        "IoT Core",
			Description: "Internet of Things platform",
			Category:    "IoT",
			Icon:        "📡",
		},
		"iotanalytics": {
			Name:        "IoT Analytics",
			Description: "IoT data analytics",
			Category:    "IoT",
			Icon:        "📊",
		},
		"iotcore": {
			Name:        "IoT Core",
			Description: "IoT device connectivity",
			Category:    "IoT",
			Icon:        "🔌",
		},
		"iotdeviceadvisor": {
			Name:        "IoT Device Advisor",
			Description: "IoT device testing service",
			Category:    "IoT",
			Icon:        "🧪",
		},
		"iotdevicedefender": {
			Name:        "IoT Device Defender",
			Description: "IoT security service",
			Category:    "IoT",
			Icon:        "🛡️",
		},
		"iotdevicemanagement": {
			Name:        "IoT Device Management",
			Description: "IoT device lifecycle management",
			Category:    "IoT",
			Icon:        "⚙️",
		},
		"iotgreengrass": {
			Name:        "IoT Greengrass",
			Description: "Edge computing for IoT",
			Category:    "IoT",
			Icon:        "🌱",
		},
		"iotsitewise": {
			Name:        "IoT SiteWise",
			Description: "Industrial IoT data platform",
			Category:    "IoT",
			Icon:        "🏭",
		},
	}

	for serviceName, metadata := range serviceMetadata {
		sc.metadata[serviceName] = metadata
		// Add service to its category
		if category, exists := sc.categories[metadata.Category]; exists {
			category.Services = append(category.Services, serviceName)
		}
	}
}

// CategorizeServices categorizes a list of services by their categories.
func (sc *ServiceCategorizer) CategorizeServices(services []string) map[string]*ServiceCategory {
	result := make(map[string]*ServiceCategory)

	// Initialize result with empty categories
	for name, category := range sc.categories {
		result[name] = &ServiceCategory{
			Name:        category.Name,
			Description: category.Description,
			Icon:        category.Icon,
			Services:    []string{},
		}
	}

	// Categorize each service
	for _, service := range services {
		if metadata, exists := sc.metadata[service]; exists {
			if category, exists := result[metadata.Category]; exists {
				category.Services = append(category.Services, service)
			}
		} else {
			// Unknown service goes to "Other" category
			result["Other"].Services = append(result["Other"].Services, service)
		}
	}

	// Sort services within each category
	for _, category := range result {
		sort.Strings(category.Services)
	}

	return result
}

// GetServiceMetadata returns metadata for a specific service.
func (sc *ServiceCategorizer) GetServiceMetadata(serviceName string) (*ServiceMetadata, bool) {
	metadata, exists := sc.metadata[serviceName]
	return metadata, exists
}

// GetCategories returns all available categories.
func (sc *ServiceCategorizer) GetCategories() []*ServiceCategory {
	var categories []*ServiceCategory
	for _, category := range sc.categories {
		categories = append(categories, category)
	}
	sort.Slice(categories, func(i, j int) bool {
		return categories[i].Name < categories[j].Name
	})
	return categories
}

// GetCategory returns a specific category by name.
func (sc *ServiceCategorizer) GetCategory(categoryName string) (*ServiceCategory, bool) {
	category, exists := sc.categories[categoryName]
	return category, exists
}

// SearchServices searches for services by name or description.
func (sc *ServiceCategorizer) SearchServices(query string) []*ServiceMetadata {
	var results []*ServiceMetadata
	query = strings.ToLower(query)

	for _, metadata := range sc.metadata {
		if strings.Contains(strings.ToLower(metadata.Name), query) ||
			strings.Contains(strings.ToLower(metadata.Description), query) ||
			strings.Contains(strings.ToLower(metadata.Category), query) {
			results = append(results, metadata)
		}
	}

	// Sort by popularity first, then by name
	sort.Slice(results, func(i, j int) bool {
		if results[i].Popular != results[j].Popular {
			return results[i].Popular
		}
		return results[i].Name < results[j].Name
	})

	return results
}

// FilterByCategory returns services filtered by category.
func (sc *ServiceCategorizer) FilterByCategory(categoryName string) []*ServiceMetadata {
	var results []*ServiceMetadata

	for _, metadata := range sc.metadata {
		if metadata.Category == categoryName {
			results = append(results, metadata)
		}
	}

	// Sort by popularity first, then by name
	sort.Slice(results, func(i, j int) bool {
		if results[i].Popular != results[j].Popular {
			return results[i].Popular
		}
		return results[i].Name < results[j].Name
	})

	return results
}

// GetPopularServices returns the most popular services.
func (sc *ServiceCategorizer) GetPopularServices() []*ServiceMetadata {
	var results []*ServiceMetadata

	for _, metadata := range sc.metadata {
		if metadata.Popular {
			results = append(results, metadata)
		}
	}

	// Sort by name
	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})

	return results
}

// GetNewServices returns recently added services.
func (sc *ServiceCategorizer) GetNewServices() []*ServiceMetadata {
	var results []*ServiceMetadata

	for _, metadata := range sc.metadata {
		if metadata.New {
			results = append(results, metadata)
		}
	}

	// Sort by name
	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})

	return results
}

// GetServiceCount returns the total number of services with metadata.
func (sc *ServiceCategorizer) GetServiceCount() int {
	return len(sc.metadata)
}

// GetCategoryCount returns the total number of categories.
func (sc *ServiceCategorizer) GetCategoryCount() int {
	return len(sc.categories)
}

// GetServicesByCategory returns a map of category names to their service lists.
func (sc *ServiceCategorizer) GetServicesByCategory() map[string][]string {
	result := make(map[string][]string)

	for categoryName, category := range sc.categories {
		result[categoryName] = make([]string, len(category.Services))
		copy(result[categoryName], category.Services)
	}

	return result
}
