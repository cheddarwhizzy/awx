// Package runtime provides query building and JMESPath generation functionality.
// This package constructs AWS CLI commands and JMESPath projections for result filtering.
package runtime

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

// QueryBuilder handles building AWS CLI commands and JMESPath queries.
type QueryBuilder struct {
	columnDetector *ColumnDetector
}

// NewQueryBuilder creates a new query builder.
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		columnDetector: NewColumnDetector(),
	}
}

// BuildArgs builds AWS CLI command arguments for an operation.
func (qb *QueryBuilder) BuildArgs(service, operation string, params map[string]interface{}) ([]string, error) {
	// Validate service and operation names
	if service == "" {
		return nil, fmt.Errorf("service name cannot be empty")
	}
	if operation == "" {
		return nil, fmt.Errorf("operation name cannot be empty")
	}

	// Start with service and operation
	args := []string{service, operation}

	// Add parameters as CLI arguments
	for key, value := range params {
		if value == nil {
			continue
		}

		// Convert parameter name to CLI format (kebab-case)
		cliKey := qb.convertToCLIFormat(key)

		// Handle different parameter types
		switch v := value.(type) {
		case string:
			if v != "" {
				args = append(args, "--"+cliKey, v)
			}
		case int, int32, int64:
			args = append(args, "--"+cliKey, fmt.Sprintf("%d", v))
		case float32, float64:
			args = append(args, "--"+cliKey, fmt.Sprintf("%g", v))
		case bool:
			if v {
				args = append(args, "--"+cliKey)
			}
		case []string:
			// Handle list parameters
			for _, item := range v {
				args = append(args, "--"+cliKey, item)
			}
		case []interface{}:
			// Handle generic list parameters
			for _, item := range v {
				args = append(args, "--"+cliKey, fmt.Sprintf("%v", item))
			}
		default:
			// Convert other types to string
			args = append(args, "--"+cliKey, fmt.Sprintf("%v", v))
		}
	}

	return args, nil
}

// convertToCLIFormat converts a parameter name to CLI format (kebab-case).
func (qb *QueryBuilder) convertToCLIFormat(name string) string {
	// Convert camelCase to kebab-case
	result := ""
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result += "-"
		}
		result += string(r)
	}
	return strings.ToLower(result)
}

// DefaultColumnsFromOutputShape extracts default columns from an output shape using intelligent detection.
func (qb *QueryBuilder) DefaultColumnsFromOutputShape(shape *models.Shape) []string {
	if shape == nil {
		return []string{"Name", "Id", "Status"}
	}

	// Use the intelligent column detector
	result := qb.columnDetector.DetectColumns("", "", shape)

	// Convert ColumnInfo to string slice
	columns := make([]string, len(result.Columns))
	for i, column := range result.Columns {
		columns[i] = column.Name
	}

	// If no columns detected, use hardcoded fallbacks
	if len(columns) == 0 {
		return []string{"Name", "Id", "Status", "Created"}
	}

	return columns
}

// DetectColumnsIntelligently uses the intelligent column detector for a specific service and operation.
func (qb *QueryBuilder) DetectColumnsIntelligently(serviceName, operationName string, outputShape *models.Shape) *DetectionResult {
	if qb.columnDetector == nil {
		qb.columnDetector = NewColumnDetector()
	}
	return qb.columnDetector.DetectColumns(serviceName, operationName, outputShape)
}

// extractCommonFields extracts common field names from a shape.
func (qb *QueryBuilder) extractCommonFields(shape *models.Shape) []string {
	var columns []string

	if shape == nil {
		return columns
	}

	// Look for array/list types and extract their member fields
	if shape.Type == "list" && shape.Member != nil {
		return qb.extractFieldsFromShape(shape.Member)
	}

	// Look for structure types with members
	if shape.Type == "structure" && shape.Members != nil {
		// Find the most likely array member
		for memberName, memberShape := range shape.Members {
			if memberShape.Type == "list" && memberShape.Member != nil {
				// This is likely the array we want
				fields := qb.extractFieldsFromShape(memberShape.Member)
				if len(fields) > 0 {
					return fields
				}
			}
			// Also check for common array patterns
			if strings.Contains(strings.ToLower(memberName), "list") ||
				strings.Contains(strings.ToLower(memberName), "items") ||
				strings.Contains(strings.ToLower(memberName), "results") {
				if memberShape.Type == "list" && memberShape.Member != nil {
					fields := qb.extractFieldsFromShape(memberShape.Member)
					if len(fields) > 0 {
						return fields
					}
				}
			}
		}
	}

	return columns
}

// extractFieldsFromShape extracts field names from a shape, prioritizing common fields.
func (qb *QueryBuilder) extractFieldsFromShape(shape *models.Shape) []string {
	var fields []string

	if shape == nil || shape.Type != "structure" || shape.Members == nil {
		return fields
	}

	// Priority order for common fields
	priorityFields := []string{
		"Id", "InstanceId", "FunctionName", "Name", "ParameterName",
		"Status", "State", "StateReason",
		"Type", "InstanceType", "Runtime", "ParameterType",
		"Created", "CreatedTime", "LaunchTime", "LastModified", "LastModifiedDate",
		"Description", "Arn", "Arn", "FunctionArn",
		"Value", "DefaultValue",
		"Version", "VersionId",
	}

	// First, add priority fields if they exist
	for _, priorityField := range priorityFields {
		if _, exists := shape.Members[priorityField]; exists {
			fields = append(fields, priorityField)
		}
	}

	// Then add other fields (up to a reasonable limit)
	fieldCount := 0
	for fieldName := range shape.Members {
		// Skip if already added
		alreadyAdded := false
		for _, existing := range fields {
			if existing == fieldName {
				alreadyAdded = true
				break
			}
		}
		if alreadyAdded {
			continue
		}

		fields = append(fields, fieldName)
		fieldCount++

		// Limit to reasonable number of columns
		if fieldCount >= 8 {
			break
		}
	}

	return fields
}

// JMESPathForColumns generates JMESPath projection for selected columns.
func (qb *QueryBuilder) JMESPathForColumns(arrayPath string, columns []string) string {
	if arrayPath == "" {
		arrayPath = "[]"
	}

	if len(columns) == 0 {
		return arrayPath
	}

	// Build projection expression for selected columns
	var projections []string
	for _, column := range columns {
		// Handle nested field access (e.g., "State.Name" -> "State.Name")
		projections = append(projections, column)
	}

	// Create the JMESPath projection
	projection := "[" + strings.Join(projections, ", ") + "]"

	// Combine array path with projection
	if arrayPath == "[]" {
		return projection
	}

	return arrayPath + " | " + projection
}

// DetectArrayPath detects the array path in an output shape.
func (qb *QueryBuilder) DetectArrayPath(shape *models.Shape) string {
	if shape == nil {
		return "[]"
	}

	// If the shape itself is a list, return empty path
	if shape.Type == "list" {
		return "[]"
	}

	// Look for array/list types in structure members
	if shape.Type == "structure" && shape.Members != nil {
		// Check for common array patterns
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
				nestedPath := qb.detectArrayPathInShape(memberShape, memberName)
				if nestedPath != "" {
					return nestedPath
				}
			}
		}
	}

	return "[]"
}

// detectArrayPathInShape recursively detects array paths in nested shapes.
func (qb *QueryBuilder) detectArrayPathInShape(shape *models.Shape, pathPrefix string) string {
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
				nestedPath := qb.detectArrayPathInShape(memberShape, pathPrefix+"."+memberName)
				if nestedPath != "" {
					return nestedPath
				}
			}
		}
	}

	return ""
}

// ValidateParameters validates operation parameters.
func (qb *QueryBuilder) ValidateParameters(operation *models.Operation, params map[string]interface{}) error {
	// TODO: Implement parameter validation
	// 1. Check required parameters
	// 2. Validate parameter types
	// 3. Check parameter constraints (min, max, pattern)
	// 4. Return validation errors

	if operation == nil {
		return fmt.Errorf("operation is nil")
	}

	inputShape := operation.GetInputShape()
	if inputShape == nil {
		return nil // No input shape means no parameters
	}

	// Check required parameters
	required := inputShape.GetRequiredFields()
	for _, field := range required {
		if _, exists := params[field]; !exists {
			return fmt.Errorf("required parameter missing: %s", field)
		}
	}

	return nil
}

// ConvertParameter converts a parameter value to the correct type.
func (qb *QueryBuilder) ConvertParameter(value interface{}, shape *models.Shape) (interface{}, error) {
	if shape == nil {
		return value, nil
	}

	switch shape.Type {
	case "string":
		// Convert to string
		result := fmt.Sprintf("%v", value)

		// Validate enum values if specified
		if len(shape.Enum) > 0 {
			valid := false
			for _, enumValue := range shape.Enum {
				if result == enumValue {
					valid = true
					break
				}
			}
			if !valid {
				return nil, fmt.Errorf("invalid enum value '%s', must be one of: %v", result, shape.Enum)
			}
		}

		return result, nil

	case "integer":
		// Convert to integer
		if str, ok := value.(string); ok {
			result, err := strconv.Atoi(str)
			if err != nil {
				return nil, fmt.Errorf("invalid integer value: %s", str)
			}

			// Validate min/max constraints
			if shape.Min != nil && result < *shape.Min {
				return nil, fmt.Errorf("integer value %d is less than minimum %d", result, *shape.Min)
			}
			if shape.Max != nil && result > *shape.Max {
				return nil, fmt.Errorf("integer value %d is greater than maximum %d", result, *shape.Max)
			}

			return result, nil
		}

		// If already an integer, validate constraints
		if intVal, ok := value.(int); ok {
			if shape.Min != nil && intVal < *shape.Min {
				return nil, fmt.Errorf("integer value %d is less than minimum %d", intVal, *shape.Min)
			}
			if shape.Max != nil && intVal > *shape.Max {
				return nil, fmt.Errorf("integer value %d is greater than maximum %d", intVal, *shape.Max)
			}
		}

		return value, nil

	case "boolean":
		// Convert to boolean
		if str, ok := value.(string); ok {
			result, err := strconv.ParseBool(str)
			if err != nil {
				return nil, fmt.Errorf("invalid boolean value: %s", str)
			}
			return result, nil
		}
		return value, nil

	case "list":
		// Handle list conversion
		if str, ok := value.(string); ok {
			// Split comma-separated string into list
			items := strings.Split(str, ",")
			var result []string
			for _, item := range items {
				trimmed := strings.TrimSpace(item)
				if trimmed != "" {
					result = append(result, trimmed)
				}
			}
			return result, nil
		}

		// If already a slice, return as-is
		return value, nil

	case "structure":
		// For structures, return as-is (handled by higher-level logic)
		return value, nil

	default:
		// For unknown types, return as-is
		return value, nil
	}
}

// GetHardcodedFallbacks returns hardcoded fallbacks for MVP operations.
func (qb *QueryBuilder) GetHardcodedFallbacks(service, operation string) ([]string, string) {
	// Normalize service and operation names
	service = strings.ToLower(service)
	operation = strings.ToLower(operation)

	// EC2 operations
	if service == "ec2" {
		switch operation {
		case "describe-instances":
			return []string{"InstanceId", "InstanceType", "State", "LaunchTime", "PublicIpAddress", "PrivateIpAddress"}, "Reservations[].Instances[]"
		case "describe-images":
			return []string{"ImageId", "Name", "State", "CreationDate", "Architecture"}, "Images[]"
		case "describe-volumes":
			return []string{"VolumeId", "Size", "VolumeType", "State", "CreateTime"}, "Volumes[]"
		case "describe-snapshots":
			return []string{"SnapshotId", "VolumeId", "State", "StartTime", "Progress"}, "Snapshots[]"
		case "describe-security-groups":
			return []string{"GroupId", "GroupName", "Description", "VpcId"}, "SecurityGroups[]"
		case "describe-subnets":
			return []string{"SubnetId", "VpcId", "CidrBlock", "AvailabilityZone", "State"}, "Subnets[]"
		case "describe-vpcs":
			return []string{"VpcId", "CidrBlock", "State", "IsDefault"}, "Vpcs[]"
		}
	}

	// SSM operations
	if service == "ssm" {
		switch operation {
		case "describe-parameters":
			return []string{"Name", "Type", "Value", "LastModifiedDate", "Version"}, "Parameters[]"
		case "describe-instance-information":
			return []string{"InstanceId", "PingStatus", "LastPingDateTime", "PlatformType"}, "InstanceInformationList[]"
		case "describe-documents":
			return []string{"Name", "DocumentType", "DocumentVersion", "Status"}, "DocumentIdentifiers[]"
		}
	}

	// Lambda operations
	if service == "lambda" {
		switch operation {
		case "list-functions":
			return []string{"FunctionName", "Runtime", "LastModified", "State", "CodeSize"}, "Functions[]"
		case "list-layers":
			return []string{"LayerName", "LayerArn", "LatestMatchingVersion", "CreatedDate"}, "Layers[]"
		case "list-event-source-mappings":
			return []string{"UUID", "EventSourceArn", "FunctionArn", "State", "LastModified"}, "EventSourceMappings[]"
		}
	}

	// RDS operations
	if service == "rds" {
		switch operation {
		case "describe-db-instances":
			return []string{"DBInstanceIdentifier", "Engine", "DBInstanceStatus", "AllocatedStorage", "InstanceClass"}, "DBInstances[]"
		case "describe-db-clusters":
			return []string{"DBClusterIdentifier", "Engine", "Status", "AllocatedStorage", "DatabaseName"}, "DBClusters[]"
		}
	}

	// S3 operations
	if service == "s3" {
		switch operation {
		case "list-buckets":
			return []string{"Name", "CreationDate"}, "Buckets[]"
		case "list-objects":
			return []string{"Key", "Size", "LastModified", "StorageClass"}, "Contents[]"
		}
	}

	// IAM operations
	if service == "iam" {
		switch operation {
		case "list-users":
			return []string{"UserName", "UserId", "CreateDate", "Path"}, "Users[]"
		case "list-roles":
			return []string{"RoleName", "RoleId", "CreateDate", "Path"}, "Roles[]"
		case "list-groups":
			return []string{"GroupName", "GroupId", "CreateDate", "Path"}, "Groups[]"
		}
	}

	// CloudWatch operations
	if service == "cloudwatch" {
		switch operation {
		case "list-metrics":
			return []string{"MetricName", "Namespace", "Dimensions"}, "Metrics[]"
		case "describe-alarms":
			return []string{"AlarmName", "StateValue", "StateUpdatedTimestamp", "AlarmDescription"}, "MetricAlarms[]"
		}
	}

	// Default fallback
	return []string{"Name", "Id", "Status", "Created"}, "[]"
}
