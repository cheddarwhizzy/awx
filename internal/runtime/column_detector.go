// Package runtime provides intelligent column detection functionality.
// This package automatically determines optimal columns for all AWS resource types.
package runtime

import (
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

// ColumnDetector handles intelligent column detection for AWS resource types.
type ColumnDetector struct {
	servicePatterns map[string]*ServicePattern
	logger          *log.Logger
}

// ServicePattern defines column patterns for specific AWS services.
type ServicePattern struct {
	ServiceName    string
	CommonColumns  []string
	PriorityFields []string
	ArrayPathHints []string
	FieldMappings  map[string]string
	ExcludeFields  []string
	Description    string
}

// ColumnInfo represents information about a detected column.
type ColumnInfo struct {
	Name        string
	DisplayName string
	Type        string
	Priority    int
	Description string
	Path        string
	IsNested    bool
}

// DetectionResult contains the results of column detection.
type DetectionResult struct {
	Columns     []*ColumnInfo
	ArrayPath   string
	ServiceName string
	Operation   string
	Confidence  float64
}

// NewColumnDetector creates a new column detector with default patterns.
func NewColumnDetector() *ColumnDetector {
	detector := &ColumnDetector{
		servicePatterns: make(map[string]*ServicePattern),
		logger:          log.New(log.Writer(), "[ColumnDetector] ", log.LstdFlags|log.Lshortfile),
	}
	detector.initializeServicePatterns()
	return detector
}

// DetectColumns analyzes output shapes to detect optimal columns for display.
func (cd *ColumnDetector) DetectColumns(serviceName, operationName string, outputShape *models.Shape) *DetectionResult {
	if outputShape == nil {
		return cd.getDefaultResult(serviceName, operationName)
	}

	cd.logger.Printf("Detecting columns for service: %s, operation: %s", serviceName, operationName)

	// Detect array path
	arrayPath := cd.detectArrayPath(outputShape)

	// Get service-specific pattern
	pattern := cd.getServicePattern(serviceName)

	// Extract columns from the shape
	columns := cd.extractColumnsFromShape(outputShape, pattern, arrayPath)

	// Apply service-specific intelligence
	columns = cd.applyServiceIntelligence(columns, pattern, serviceName, operationName)

	// Sort by priority
	sort.Slice(columns, func(i, j int) bool {
		return columns[i].Priority < columns[j].Priority
	})

	// Calculate confidence based on how many expected fields we found
	confidence := cd.calculateConfidence(columns, pattern)

	return &DetectionResult{
		Columns:     columns,
		ArrayPath:   arrayPath,
		ServiceName: serviceName,
		Operation:   operationName,
		Confidence:  confidence,
	}
}

// detectArrayPath detects the array path in an output shape.
func (cd *ColumnDetector) detectArrayPath(shape *models.Shape) string {
	if shape == nil {
		return "[]"
	}

	// If the shape itself is a list, return empty path
	if shape.Type == "list" {
		return "[]"
	}

	// Look for array/list types in structure members
	if shape.Type == "structure" && shape.Members != nil {
		// Check for common array patterns first
		for memberName, memberShape := range shape.Members {
			if memberShape.Type == "list" {
				// This is likely the array we want
				return memberName + "[]"
			}
		}

		// Look for nested structures that might contain arrays
		for memberName, memberShape := range shape.Members {
			if memberShape.Type == "structure" && memberShape.Members != nil {
				// Recursively check nested structure
				nestedPath := cd.detectArrayPathInShape(memberShape, memberName)
				if nestedPath != "" {
					return nestedPath
				}
			}
		}
	}

	return "[]"
}

// detectArrayPathInShape recursively detects array paths in nested shapes.
func (cd *ColumnDetector) detectArrayPathInShape(shape *models.Shape, pathPrefix string) string {
	if shape == nil {
		return ""
	}

	// Check direct members for arrays
	if shape.Members != nil {
		for memberName, memberShape := range shape.Members {
			if memberShape.Type == "list" {
				return pathPrefix + "." + memberName + "[]"
			}
		}
	}

	// Recursively check nested structures
	if shape.Members != nil {
		for memberName, memberShape := range shape.Members {
			if memberShape.Type == "structure" && memberShape.Members != nil {
				nestedPath := cd.detectArrayPathInShape(memberShape, pathPrefix+"."+memberName)
				if nestedPath != "" {
					return nestedPath
				}
			}
		}
	}

	return ""
}

// extractColumnsFromShape extracts column information from a shape.
func (cd *ColumnDetector) extractColumnsFromShape(shape *models.Shape, pattern *ServicePattern, arrayPath string) []*ColumnInfo {
	var columns []*ColumnInfo

	if shape == nil {
		return columns
	}

	// Find the array element shape
	arrayElementShape := cd.findArrayElementShape(shape, arrayPath)
	if arrayElementShape == nil {
		return columns
	}

	// Extract fields from the array element shape
	fields := cd.extractFieldsFromShape(arrayElementShape, pattern)

	// Convert fields to ColumnInfo
	for _, field := range fields {
		column := &ColumnInfo{
			Name:        field.Name,
			DisplayName: field.DisplayName,
			Type:        field.Type,
			Priority:    field.Priority,
			Description: field.Description,
			Path:        field.Path,
			IsNested:    field.IsNested,
		}
		columns = append(columns, column)
	}

	return columns
}

// findArrayElementShape finds the shape that represents array elements.
func (cd *ColumnDetector) findArrayElementShape(shape *models.Shape, arrayPath string) *models.Shape {
	if shape == nil {
		return nil
	}

	// If arrayPath is empty, the shape itself might be a list
	if arrayPath == "[]" && shape.Type == "list" {
		return shape.Member
	}

	// Parse array path to find the correct shape
	pathParts := strings.Split(strings.TrimSuffix(arrayPath, "[]"), ".")
	currentShape := shape

	for _, part := range pathParts {
		if part == "" {
			continue
		}
		if currentShape == nil || currentShape.Members == nil {
			return nil
		}
		currentShape = currentShape.Members[part]
	}

	// If we found a list shape, return its member
	if currentShape != nil && currentShape.Type == "list" {
		return currentShape.Member
	}

	return currentShape
}

// FieldInfo represents information about a field in a shape.
type FieldInfo struct {
	Name        string
	DisplayName string
	Type        string
	Priority    int
	Description string
	Path        string
	IsNested    bool
}

// extractFieldsFromShape extracts field information from a shape.
func (cd *ColumnDetector) extractFieldsFromShape(shape *models.Shape, pattern *ServicePattern) []*FieldInfo {
	var fields []*FieldInfo

	if shape == nil || shape.Type != "structure" || shape.Members == nil {
		return fields
	}

	// Create a map of existing fields to avoid duplicates
	fieldMap := make(map[string]*FieldInfo)

	// First, add priority fields if they exist
	if pattern != nil {
		for i, priorityField := range pattern.PriorityFields {
			if memberShape, exists := shape.Members[priorityField]; exists {
				fieldMap[priorityField] = &FieldInfo{
					Name:        priorityField,
					DisplayName: cd.getDisplayName(priorityField, pattern),
					Type:        memberShape.Type,
					Priority:    i + 1, // Higher priority = lower number
					Description: memberShape.Documentation,
					Path:        priorityField,
					IsNested:    false,
				}
			}
		}
	}

	// Then add other fields
	for fieldName, memberShape := range shape.Members {
		// Skip if already added or excluded
		if _, exists := fieldMap[fieldName]; exists {
			continue
		}
		if pattern != nil && cd.isExcludedField(fieldName, pattern) {
			continue
		}

		// Determine priority based on field type and name
		priority := cd.calculateFieldPriority(fieldName, memberShape, pattern)

		fieldMap[fieldName] = &FieldInfo{
			Name:        fieldName,
			DisplayName: cd.getDisplayName(fieldName, pattern),
			Type:        memberShape.Type,
			Priority:    priority,
			Description: memberShape.Documentation,
			Path:        fieldName,
			IsNested:    false,
		}
	}

	// Convert map to slice
	for _, field := range fieldMap {
		fields = append(fields, field)
	}

	return fields
}

// calculateFieldPriority calculates the priority of a field based on its characteristics.
func (cd *ColumnDetector) calculateFieldPriority(fieldName string, shape *models.Shape, pattern *ServicePattern) int {
	// Start with a base priority
	priority := 100

	// Check for common high-priority field patterns
	fieldLower := strings.ToLower(fieldName)

	// ID fields are usually high priority
	if strings.Contains(fieldLower, "id") || strings.Contains(fieldLower, "name") {
		priority -= 20
	}

	// Status fields are important
	if strings.Contains(fieldLower, "status") || strings.Contains(fieldLower, "state") {
		priority -= 15
	}

	// Timestamp fields are useful
	if strings.Contains(fieldLower, "time") || strings.Contains(fieldLower, "date") || strings.Contains(fieldLower, "created") {
		priority -= 10
	}

	// Type fields are informative
	if strings.Contains(fieldLower, "type") || strings.Contains(fieldLower, "class") {
		priority -= 5
	}

	// Description fields are useful
	if strings.Contains(fieldLower, "description") || strings.Contains(fieldLower, "desc") {
		priority -= 3
	}

	// Adjust based on shape type
	switch shape.Type {
	case "string":
		priority -= 2
	case "integer", "long":
		priority -= 1
	case "boolean":
		priority += 5
	case "list", "map":
		priority += 10
	}

	return priority
}

// getDisplayName returns a display name for a field.
func (cd *ColumnDetector) getDisplayName(fieldName string, pattern *ServicePattern) string {
	if pattern != nil && pattern.FieldMappings != nil {
		if displayName, exists := pattern.FieldMappings[fieldName]; exists {
			return displayName
		}
	}

	// Convert camelCase to Title Case
	result := ""
	for i, r := range fieldName {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result += " "
		}
		result += string(r)
	}
	return strings.Title(result)
}

// isExcludedField checks if a field should be excluded.
func (cd *ColumnDetector) isExcludedField(fieldName string, pattern *ServicePattern) bool {
	if pattern == nil || pattern.ExcludeFields == nil {
		return false
	}

	for _, excluded := range pattern.ExcludeFields {
		if fieldName == excluded {
			return true
		}
	}
	return false
}

// applyServiceIntelligence applies service-specific intelligence to column detection.
func (cd *ColumnDetector) applyServiceIntelligence(columns []*ColumnInfo, pattern *ServicePattern, serviceName, operationName string) []*ColumnInfo {
	if pattern == nil {
		return columns
	}

	// Apply service-specific column adjustments
	adjustedColumns := make([]*ColumnInfo, 0, len(columns))

	for _, column := range columns {
		// Check if this column should be included based on service-specific rules
		if cd.shouldIncludeColumn(column, pattern, serviceName, operationName) {
			adjustedColumns = append(adjustedColumns, column)
		}
	}

	// If we have service-specific common columns, ensure they're included
	if len(pattern.CommonColumns) > 0 {
		adjustedColumns = cd.ensureCommonColumns(adjustedColumns, pattern)
	}

	return adjustedColumns
}

// shouldIncludeColumn determines if a column should be included based on service-specific rules.
func (cd *ColumnDetector) shouldIncludeColumn(column *ColumnInfo, pattern *ServicePattern, serviceName, operationName string) bool {
	// For now, include all columns unless explicitly excluded
	// This can be enhanced with more sophisticated logic
	return true
}

// ensureCommonColumns ensures that service-specific common columns are included.
func (cd *ColumnDetector) ensureCommonColumns(columns []*ColumnInfo, pattern *ServicePattern) []*ColumnInfo {
	// Create a map of existing column names
	existingColumns := make(map[string]bool)
	for _, column := range columns {
		existingColumns[column.Name] = true
	}

	// Add missing common columns
	for i, commonColumn := range pattern.CommonColumns {
		if !existingColumns[commonColumn] {
			column := &ColumnInfo{
				Name:        commonColumn,
				DisplayName: cd.getDisplayName(commonColumn, pattern),
				Type:        "string", // Default type
				Priority:    i + 1,
				Description: fmt.Sprintf("Common field for %s", pattern.ServiceName),
				Path:        commonColumn,
				IsNested:    false,
			}
			columns = append(columns, column)
		}
	}

	return columns
}

// calculateConfidence calculates the confidence level of the column detection.
func (cd *ColumnDetector) calculateConfidence(columns []*ColumnInfo, pattern *ServicePattern) float64 {
	if pattern == nil || len(pattern.PriorityFields) == 0 {
		return 0.5 // Default confidence
	}

	// Count how many priority fields we found
	foundPriorityFields := 0
	columnNames := make(map[string]bool)
	for _, column := range columns {
		columnNames[column.Name] = true
	}

	for _, priorityField := range pattern.PriorityFields {
		if columnNames[priorityField] {
			foundPriorityFields++
		}
	}

	// Calculate confidence as ratio of found priority fields
	confidence := float64(foundPriorityFields) / float64(len(pattern.PriorityFields))

	// Boost confidence if we found a good number of columns
	if len(columns) >= 3 {
		confidence += 0.1
	}
	if len(columns) >= 5 {
		confidence += 0.1
	}

	// Cap at 1.0
	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

// getServicePattern returns the service pattern for a given service.
func (cd *ColumnDetector) getServicePattern(serviceName string) *ServicePattern {
	if pattern, exists := cd.servicePatterns[serviceName]; exists {
		return pattern
	}
	return nil
}

// getDefaultResult returns a default result when detection fails.
func (cd *ColumnDetector) getDefaultResult(serviceName, operationName string) *DetectionResult {
	return &DetectionResult{
		Columns: []*ColumnInfo{
			{Name: "Name", DisplayName: "Name", Type: "string", Priority: 1, Path: "Name"},
			{Name: "Id", DisplayName: "Id", Type: "string", Priority: 2, Path: "Id"},
			{Name: "Status", DisplayName: "Status", Type: "string", Priority: 3, Path: "Status"},
		},
		ArrayPath:   "[]",
		ServiceName: serviceName,
		Operation:   operationName,
		Confidence:  0.1,
	}
}

// initializeServicePatterns initializes service-specific patterns.
func (cd *ColumnDetector) initializeServicePatterns() {
	// EC2 patterns
	cd.servicePatterns["ec2"] = &ServicePattern{
		ServiceName:   "ec2",
		CommonColumns: []string{"InstanceId", "InstanceType", "State", "LaunchTime"},
		PriorityFields: []string{
			"InstanceId", "InstanceType", "State", "StateReason", "LaunchTime",
			"PublicIpAddress", "PrivateIpAddress", "VpcId", "SubnetId", "SecurityGroups",
		},
		ArrayPathHints: []string{"Reservations", "Instances", "Images", "Volumes", "Snapshots"},
		FieldMappings: map[string]string{
			"InstanceId":       "Instance ID",
			"InstanceType":     "Instance Type",
			"State":            "State",
			"LaunchTime":       "Launch Time",
			"PublicIpAddress":  "Public IP",
			"PrivateIpAddress": "Private IP",
		},
		ExcludeFields: []string{"UserData", "BlockDeviceMappings", "NetworkInterfaces"},
		Description:   "Amazon Elastic Compute Cloud",
	}

	// SSM patterns
	cd.servicePatterns["ssm"] = &ServicePattern{
		ServiceName:   "ssm",
		CommonColumns: []string{"Name", "Type", "Value", "LastModifiedDate"},
		PriorityFields: []string{
			"Name", "Type", "Value", "LastModifiedDate", "Version", "Description",
			"ParameterType", "DataType", "KeyId",
		},
		ArrayPathHints: []string{"Parameters", "InstanceInformationList", "DocumentIdentifiers"},
		FieldMappings: map[string]string{
			"Name":             "Parameter Name",
			"Type":             "Parameter Type",
			"Value":            "Value",
			"LastModifiedDate": "Last Modified",
			"Version":          "Version",
			"Description":      "Description",
		},
		ExcludeFields: []string{"Tier", "Policies", "Tags"},
		Description:   "AWS Systems Manager",
	}

	// Lambda patterns
	cd.servicePatterns["lambda"] = &ServicePattern{
		ServiceName:   "lambda",
		CommonColumns: []string{"FunctionName", "Runtime", "LastModified", "State"},
		PriorityFields: []string{
			"FunctionName", "Runtime", "LastModified", "State", "CodeSize",
			"Description", "Handler", "Role", "Timeout", "MemorySize",
		},
		ArrayPathHints: []string{"Functions", "Layers", "EventSourceMappings"},
		FieldMappings: map[string]string{
			"FunctionName": "Function Name",
			"LastModified": "Last Modified",
			"CodeSize":     "Code Size",
			"MemorySize":   "Memory Size",
		},
		ExcludeFields: []string{"Environment", "DeadLetterConfig", "TracingConfig"},
		Description:   "AWS Lambda",
	}

	// RDS patterns
	cd.servicePatterns["rds"] = &ServicePattern{
		ServiceName:   "rds",
		CommonColumns: []string{"DBInstanceIdentifier", "Engine", "DBInstanceStatus", "AllocatedStorage"},
		PriorityFields: []string{
			"DBInstanceIdentifier", "Engine", "DBInstanceStatus", "AllocatedStorage",
			"InstanceClass", "MasterUsername", "DBName", "Endpoint", "Port",
		},
		ArrayPathHints: []string{"DBInstances", "DBClusters", "DBSnapshots"},
		FieldMappings: map[string]string{
			"DBInstanceIdentifier": "DB Instance ID",
			"DBInstanceStatus":     "Status",
			"AllocatedStorage":     "Storage",
			"InstanceClass":        "Instance Class",
			"MasterUsername":       "Master User",
		},
		ExcludeFields: []string{"VpcSecurityGroups", "DBParameterGroups", "OptionGroupMemberships"},
		Description:   "Amazon Relational Database Service",
	}

	// S3 patterns
	cd.servicePatterns["s3"] = &ServicePattern{
		ServiceName:   "s3",
		CommonColumns: []string{"Name", "CreationDate", "Size", "LastModified"},
		PriorityFields: []string{
			"Name", "CreationDate", "Size", "LastModified", "StorageClass",
			"Key", "ETag", "Owner",
		},
		ArrayPathHints: []string{"Buckets", "Contents", "CommonPrefixes"},
		FieldMappings: map[string]string{
			"CreationDate": "Created",
			"LastModified": "Modified",
			"StorageClass": "Storage Class",
		},
		ExcludeFields: []string{"Grant", "Metadata", "WebsiteRedirectLocation"},
		Description:   "Amazon Simple Storage Service",
	}

	// IAM patterns
	cd.servicePatterns["iam"] = &ServicePattern{
		ServiceName:   "iam",
		CommonColumns: []string{"UserName", "UserId", "CreateDate", "Path"},
		PriorityFields: []string{
			"UserName", "UserId", "CreateDate", "Path", "Arn",
			"RoleName", "RoleId", "GroupName", "GroupId",
		},
		ArrayPathHints: []string{"Users", "Roles", "Groups", "Policies"},
		FieldMappings: map[string]string{
			"UserName":   "User Name",
			"UserId":     "User ID",
			"CreateDate": "Created",
			"RoleName":   "Role Name",
			"RoleId":     "Role ID",
			"GroupName":  "Group Name",
			"GroupId":    "Group ID",
		},
		ExcludeFields: []string{"AttachedPolicies", "PolicyDocument", "Tags"},
		Description:   "AWS Identity and Access Management",
	}

	// CloudWatch patterns
	cd.servicePatterns["cloudwatch"] = &ServicePattern{
		ServiceName:   "cloudwatch",
		CommonColumns: []string{"MetricName", "Namespace", "Dimensions"},
		PriorityFields: []string{
			"MetricName", "Namespace", "Dimensions", "AlarmName",
			"StateValue", "StateUpdatedTimestamp", "AlarmDescription",
		},
		ArrayPathHints: []string{"Metrics", "MetricAlarms", "AlarmHistoryItems"},
		FieldMappings: map[string]string{
			"MetricName":            "Metric Name",
			"StateValue":            "State",
			"StateUpdatedTimestamp": "Last Updated",
			"AlarmDescription":      "Description",
		},
		ExcludeFields: []string{"AlarmActions", "OKActions", "InsufficientDataActions"},
		Description:   "Amazon CloudWatch",
	}
}

// GetSupportedServices returns a list of services with predefined patterns.
func (cd *ColumnDetector) GetSupportedServices() []string {
	var services []string
	for serviceName := range cd.servicePatterns {
		services = append(services, serviceName)
	}
	sort.Strings(services)
	return services
}

// AddServicePattern adds a custom service pattern.
func (cd *ColumnDetector) AddServicePattern(pattern *ServicePattern) {
	if pattern != nil {
		cd.servicePatterns[pattern.ServiceName] = pattern
	}
}

// GetServicePattern returns the pattern for a specific service.
func (cd *ColumnDetector) GetServicePattern(serviceName string) *ServicePattern {
	return cd.servicePatterns[serviceName]
}
