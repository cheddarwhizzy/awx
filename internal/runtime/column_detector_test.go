package runtime

import (
	"testing"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

func TestNewColumnDetector(t *testing.T) {
	detector := NewColumnDetector()
	if detector == nil {
		t.Fatal("NewColumnDetector() returned nil")
	}
	if detector.servicePatterns == nil {
		t.Error("Expected servicePatterns to be initialized")
	}
	if detector.logger == nil {
		t.Error("Expected logger to be initialized")
	}
}

func TestDetectColumns_WithNilShape(t *testing.T) {
	detector := NewColumnDetector()
	result := detector.DetectColumns("test-service", "test-operation", nil)

	if result == nil {
		t.Fatal("Expected result to be non-nil")
	}
	if result.ServiceName != "test-service" {
		t.Errorf("Expected service name 'test-service', got '%s'", result.ServiceName)
	}
	if result.Operation != "test-operation" {
		t.Errorf("Expected operation 'test-operation', got '%s'", result.Operation)
	}
	if len(result.Columns) == 0 {
		t.Error("Expected default columns to be present")
	}
	if result.ArrayPath != "[]" {
		t.Errorf("Expected array path '[]', got '%s'", result.ArrayPath)
	}
}

func TestDetectColumns_WithEC2Shape(t *testing.T) {
	detector := NewColumnDetector()

	// Create a mock EC2 output shape
	outputShape := &models.Shape{
		Type: "structure",
		Members: map[string]*models.Shape{
			"Reservations": {
				Type: "list",
				Member: &models.Shape{
					Type: "structure",
					Members: map[string]*models.Shape{
						"Instances": {
							Type: "list",
							Member: &models.Shape{
								Type: "structure",
								Members: map[string]*models.Shape{
									"InstanceId": {
										Type:          "string",
										Documentation: "The ID of the instance",
									},
									"InstanceType": {
										Type:          "string",
										Documentation: "The instance type",
									},
									"State": {
										Type: "structure",
										Members: map[string]*models.Shape{
											"Name": {
												Type: "string",
											},
										},
									},
									"LaunchTime": {
										Type:          "string",
										Documentation: "The time the instance was launched",
									},
									"PublicIpAddress": {
										Type:          "string",
										Documentation: "The public IP address",
									},
									"PrivateIpAddress": {
										Type:          "string",
										Documentation: "The private IP address",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	result := detector.DetectColumns("ec2", "DescribeInstances", outputShape)

	if result == nil {
		t.Fatal("Expected result to be non-nil")
	}
	if result.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got '%s'", result.ServiceName)
	}
	if result.Operation != "DescribeInstances" {
		t.Errorf("Expected operation 'DescribeInstances', got '%s'", result.Operation)
	}
	if result.ArrayPath != "Reservations[]" {
		t.Errorf("Expected array path 'Reservations[]', got '%s'", result.ArrayPath)
	}
	if len(result.Columns) == 0 {
		t.Error("Expected columns to be detected")
	}

	// Check that priority fields are present
	columnNames := make(map[string]bool)
	for _, column := range result.Columns {
		columnNames[column.Name] = true
	}

	expectedFields := []string{"InstanceId", "InstanceType", "State", "LaunchTime"}
	for _, field := range expectedFields {
		if !columnNames[field] {
			t.Errorf("Expected field '%s' to be present", field)
		}
	}

	// Check confidence is reasonable
	if result.Confidence < 0.0 || result.Confidence > 1.0 {
		t.Errorf("Expected confidence between 0.0 and 1.0, got %f", result.Confidence)
	}
}

func TestDetectColumns_WithSSMShape(t *testing.T) {
	detector := NewColumnDetector()

	// Create a mock SSM output shape
	outputShape := &models.Shape{
		Type: "structure",
		Members: map[string]*models.Shape{
			"Parameters": {
				Type: "list",
				Member: &models.Shape{
					Type: "structure",
					Members: map[string]*models.Shape{
						"Name": {
							Type:          "string",
							Documentation: "The parameter name",
						},
						"Type": {
							Type:          "string",
							Documentation: "The parameter type",
						},
						"Value": {
							Type:          "string",
							Documentation: "The parameter value",
						},
						"LastModifiedDate": {
							Type:          "string",
							Documentation: "When the parameter was last modified",
						},
						"Version": {
							Type:          "long",
							Documentation: "The parameter version",
						},
					},
				},
			},
		},
	}

	result := detector.DetectColumns("ssm", "DescribeParameters", outputShape)

	if result == nil {
		t.Fatal("Expected result to be non-nil")
	}
	if result.ServiceName != "ssm" {
		t.Errorf("Expected service name 'ssm', got '%s'", result.ServiceName)
	}
	if result.ArrayPath != "Parameters[]" {
		t.Errorf("Expected array path 'Parameters[]', got '%s'", result.ArrayPath)
	}
	if len(result.Columns) == 0 {
		t.Error("Expected columns to be detected")
	}

	// Check that priority fields are present
	columnNames := make(map[string]bool)
	for _, column := range result.Columns {
		columnNames[column.Name] = true
	}

	expectedFields := []string{"Name", "Type", "Value", "LastModifiedDate"}
	for _, field := range expectedFields {
		if !columnNames[field] {
			t.Errorf("Expected field '%s' to be present", field)
		}
	}
}

func TestDetectColumns_WithLambdaShape(t *testing.T) {
	detector := NewColumnDetector()

	// Create a mock Lambda output shape
	outputShape := &models.Shape{
		Type: "structure",
		Members: map[string]*models.Shape{
			"Functions": {
				Type: "list",
				Member: &models.Shape{
					Type: "structure",
					Members: map[string]*models.Shape{
						"FunctionName": {
							Type:          "string",
							Documentation: "The function name",
						},
						"Runtime": {
							Type:          "string",
							Documentation: "The runtime environment",
						},
						"LastModified": {
							Type:          "string",
							Documentation: "When the function was last modified",
						},
						"State": {
							Type:          "string",
							Documentation: "The function state",
						},
						"CodeSize": {
							Type:          "long",
							Documentation: "The size of the function code",
						},
					},
				},
			},
		},
	}

	result := detector.DetectColumns("lambda", "ListFunctions", outputShape)

	if result == nil {
		t.Fatal("Expected result to be non-nil")
	}
	if result.ServiceName != "lambda" {
		t.Errorf("Expected service name 'lambda', got '%s'", result.ServiceName)
	}
	if result.ArrayPath != "Functions[]" {
		t.Errorf("Expected array path 'Functions[]', got '%s'", result.ArrayPath)
	}
	if len(result.Columns) == 0 {
		t.Error("Expected columns to be detected")
	}

	// Check that priority fields are present
	columnNames := make(map[string]bool)
	for _, column := range result.Columns {
		columnNames[column.Name] = true
	}

	expectedFields := []string{"FunctionName", "Runtime", "LastModified", "State"}
	for _, field := range expectedFields {
		if !columnNames[field] {
			t.Errorf("Expected field '%s' to be present", field)
		}
	}
}

func TestDetectArrayPath_WithDirectList(t *testing.T) {
	detector := NewColumnDetector()

	// Test with a direct list shape
	shape := &models.Shape{
		Type: "list",
		Member: &models.Shape{
			Type: "string",
		},
	}

	arrayPath := detector.detectArrayPath(shape)
	if arrayPath != "[]" {
		t.Errorf("Expected array path '[]', got '%s'", arrayPath)
	}
}

func TestDetectArrayPath_WithNestedList(t *testing.T) {
	detector := NewColumnDetector()

	// Test with a nested list shape
	shape := &models.Shape{
		Type: "structure",
		Members: map[string]*models.Shape{
			"Items": {
				Type: "list",
				Member: &models.Shape{
					Type: "string",
				},
			},
		},
	}

	arrayPath := detector.detectArrayPath(shape)
	if arrayPath != "Items[]" {
		t.Errorf("Expected array path 'Items[]', got '%s'", arrayPath)
	}
}

func TestDetectArrayPath_WithDeeplyNestedList(t *testing.T) {
	detector := NewColumnDetector()

	// Test with a deeply nested list shape
	shape := &models.Shape{
		Type: "structure",
		Members: map[string]*models.Shape{
			"Response": {
				Type: "structure",
				Members: map[string]*models.Shape{
					"Items": {
						Type: "list",
						Member: &models.Shape{
							Type: "string",
						},
					},
				},
			},
		},
	}

	arrayPath := detector.detectArrayPath(shape)
	if arrayPath != "Response.Items[]" {
		t.Errorf("Expected array path 'Response.Items[]', got '%s'", arrayPath)
	}
}

func TestDetectArrayPath_WithNoList(t *testing.T) {
	detector := NewColumnDetector()

	// Test with a shape that has no lists
	shape := &models.Shape{
		Type: "structure",
		Members: map[string]*models.Shape{
			"Name": {
				Type: "string",
			},
			"Value": {
				Type: "string",
			},
		},
	}

	arrayPath := detector.detectArrayPath(shape)
	if arrayPath != "[]" {
		t.Errorf("Expected array path '[]', got '%s'", arrayPath)
	}
}

func TestCalculateFieldPriority(t *testing.T) {
	detector := NewColumnDetector()

	tests := []struct {
		fieldName string
		shapeType string
		expected  int
	}{
		{"InstanceId", "string", 78},   // 100 - 20 (id) - 2 (string) = 78
		{"Status", "string", 83},       // 100 - 15 (status) - 2 (string) = 83
		{"CreatedTime", "string", 88},  // 100 - 10 (time) - 2 (string) = 88
		{"InstanceType", "string", 93}, // 100 - 5 (type) - 2 (string) = 93
		{"Description", "string", 95},  // 100 - 3 (description) - 2 (string) = 95
		{"SomeField", "string", 98},    // 100 - 2 (string) = 98
		{"SomeField", "boolean", 105},  // 100 + 5 (boolean) = 105
		{"SomeField", "list", 110},     // 100 + 10 (list) = 110
	}

	for _, test := range tests {
		shape := &models.Shape{Type: test.shapeType}
		priority := detector.calculateFieldPriority(test.fieldName, shape, nil)
		if priority != test.expected {
			t.Errorf("Expected priority %d for field '%s' with type '%s', got %d",
				test.expected, test.fieldName, test.shapeType, priority)
		}
	}
}

func TestGetDisplayName(t *testing.T) {
	detector := NewColumnDetector()

	// Test with pattern
	pattern := &ServicePattern{
		FieldMappings: map[string]string{
			"InstanceId": "Instance ID",
		},
	}

	displayName := detector.getDisplayName("InstanceId", pattern)
	if displayName != "Instance ID" {
		t.Errorf("Expected display name 'Instance ID', got '%s'", displayName)
	}

	// Test without pattern
	displayName = detector.getDisplayName("InstanceId", nil)
	if displayName != "Instance Id" {
		t.Errorf("Expected display name 'Instance Id', got '%s'", displayName)
	}

	// Test camelCase conversion
	displayName = detector.getDisplayName("InstanceType", nil)
	if displayName != "Instance Type" {
		t.Errorf("Expected display name 'Instance Type', got '%s'", displayName)
	}
}

func TestIsExcludedField(t *testing.T) {
	detector := NewColumnDetector()

	pattern := &ServicePattern{
		ExcludeFields: []string{"UserData", "BlockDeviceMappings"},
	}

	// Test excluded field
	if !detector.isExcludedField("UserData", pattern) {
		t.Error("Expected UserData to be excluded")
	}

	// Test non-excluded field
	if detector.isExcludedField("InstanceId", pattern) {
		t.Error("Expected InstanceId to not be excluded")
	}

	// Test with nil pattern
	if detector.isExcludedField("UserData", nil) {
		t.Error("Expected no exclusions with nil pattern")
	}
}

func TestGetSupportedServices(t *testing.T) {
	detector := NewColumnDetector()
	services := detector.GetSupportedServices()

	if len(services) == 0 {
		t.Error("Expected at least some supported services")
	}

	// Check that expected services are present
	expectedServices := []string{"ec2", "ssm", "lambda", "rds", "s3", "iam", "cloudwatch"}
	for _, expected := range expectedServices {
		found := false
		for _, service := range services {
			if service == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected service '%s' to be supported", expected)
		}
	}
}

func TestGetServicePattern(t *testing.T) {
	detector := NewColumnDetector()

	// Test existing service
	pattern := detector.GetServicePattern("ec2")
	if pattern == nil {
		t.Error("Expected EC2 pattern to be found")
	}
	if pattern.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got '%s'", pattern.ServiceName)
	}

	// Test non-existing service
	pattern = detector.GetServicePattern("nonexistent")
	if pattern != nil {
		t.Error("Expected nil pattern for non-existing service")
	}
}

func TestAddServicePattern(t *testing.T) {
	detector := NewColumnDetector()

	// Create a custom pattern
	customPattern := &ServicePattern{
		ServiceName:    "custom",
		CommonColumns:  []string{"Id", "Name"},
		PriorityFields: []string{"Id", "Name", "Status"},
		Description:    "Custom service",
	}

	// Add the pattern
	detector.AddServicePattern(customPattern)

	// Verify it was added
	pattern := detector.GetServicePattern("custom")
	if pattern == nil {
		t.Error("Expected custom pattern to be found")
	}
	if pattern.ServiceName != "custom" {
		t.Errorf("Expected service name 'custom', got '%s'", pattern.ServiceName)
	}
}

func TestCalculateConfidence(t *testing.T) {
	detector := NewColumnDetector()

	// Test with pattern
	pattern := &ServicePattern{
		PriorityFields: []string{"Id", "Name", "Status", "Type"},
	}

	// Test with all priority fields found
	columns := []*ColumnInfo{
		{Name: "Id"},
		{Name: "Name"},
		{Name: "Status"},
		{Name: "Type"},
	}

	confidence := detector.calculateConfidence(columns, pattern)
	if confidence != 1.0 {
		t.Errorf("Expected confidence 1.0, got %f", confidence)
	}

	// Test with some priority fields found
	columns = []*ColumnInfo{
		{Name: "Id"},
		{Name: "Name"},
	}

	confidence = detector.calculateConfidence(columns, pattern)
	expectedConfidence := 0.5 // 2 out of 4 fields found
	if confidence != expectedConfidence {
		t.Errorf("Expected confidence %f, got %f", expectedConfidence, confidence)
	}

	// Test with no pattern
	confidence = detector.calculateConfidence(columns, nil)
	if confidence != 0.5 {
		t.Errorf("Expected confidence 0.5 with no pattern, got %f", confidence)
	}
}

func TestEnsureCommonColumns(t *testing.T) {
	detector := NewColumnDetector()

	pattern := &ServicePattern{
		CommonColumns: []string{"Id", "Name", "Status"},
		FieldMappings: map[string]string{
			"Id": "ID",
		},
	}

	// Test with existing columns
	existingColumns := []*ColumnInfo{
		{Name: "Id", DisplayName: "ID"},
		{Name: "Value", DisplayName: "Value"},
	}

	result := detector.ensureCommonColumns(existingColumns, pattern)

	// Should have 3 columns: Id (existing), Value (existing), Name (added), Status (added)
	if len(result) != 4 {
		t.Errorf("Expected 4 columns, got %d", len(result))
	}

	// Check that all common columns are present
	columnNames := make(map[string]bool)
	for _, column := range result {
		columnNames[column.Name] = true
	}

	expectedColumns := []string{"Id", "Value", "Name", "Status"}
	for _, expected := range expectedColumns {
		if !columnNames[expected] {
			t.Errorf("Expected column '%s' to be present", expected)
		}
	}
}

func TestFindArrayElementShape(t *testing.T) {
	detector := NewColumnDetector()

	// Test with direct list
	shape := &models.Shape{
		Type: "list",
		Member: &models.Shape{
			Type: "string",
		},
	}

	arrayElementShape := detector.findArrayElementShape(shape, "[]")
	if arrayElementShape == nil {
		t.Error("Expected array element shape to be found")
	}
	if arrayElementShape.Type != "string" {
		t.Errorf("Expected string type, got '%s'", arrayElementShape.Type)
	}

	// Test with nested path
	shape = &models.Shape{
		Type: "structure",
		Members: map[string]*models.Shape{
			"Items": {
				Type: "list",
				Member: &models.Shape{
					Type: "string",
				},
			},
		},
	}

	arrayElementShape = detector.findArrayElementShape(shape, "Items[]")
	if arrayElementShape == nil {
		t.Error("Expected array element shape to be found")
	}
	if arrayElementShape.Type != "string" {
		t.Errorf("Expected string type, got '%s'", arrayElementShape.Type)
	}

	// Test with invalid path
	arrayElementShape = detector.findArrayElementShape(shape, "Invalid[]")
	if arrayElementShape != nil {
		t.Error("Expected nil for invalid path")
	}
}

func TestExtractFieldsFromShape(t *testing.T) {
	detector := NewColumnDetector()

	// Create a test shape
	shape := &models.Shape{
		Type: "structure",
		Members: map[string]*models.Shape{
			"Id": {
				Type:          "string",
				Documentation: "The ID",
			},
			"Name": {
				Type:          "string",
				Documentation: "The name",
			},
			"Value": {
				Type:          "integer",
				Documentation: "The value",
			},
		},
	}

	// Test without pattern
	fields := detector.extractFieldsFromShape(shape, nil)
	if len(fields) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(fields))
	}

	// Test with pattern
	pattern := &ServicePattern{
		PriorityFields: []string{"Id", "Name"},
		ExcludeFields:  []string{"Value"},
	}

	fields = detector.extractFieldsFromShape(shape, pattern)
	if len(fields) != 2 {
		t.Errorf("Expected 2 fields, got %d", len(fields))
	}

	// Check that excluded field is not present
	fieldNames := make(map[string]bool)
	for _, field := range fields {
		fieldNames[field.Name] = true
	}

	if fieldNames["Value"] {
		t.Error("Expected Value field to be excluded")
	}
}

func TestGetDefaultResult(t *testing.T) {
	detector := NewColumnDetector()

	result := detector.getDefaultResult("test-service", "test-operation")

	if result == nil {
		t.Fatal("Expected result to be non-nil")
	}
	if result.ServiceName != "test-service" {
		t.Errorf("Expected service name 'test-service', got '%s'", result.ServiceName)
	}
	if result.Operation != "test-operation" {
		t.Errorf("Expected operation 'test-operation', got '%s'", result.Operation)
	}
	if result.ArrayPath != "[]" {
		t.Errorf("Expected array path '[]', got '%s'", result.ArrayPath)
	}
	if len(result.Columns) != 3 {
		t.Errorf("Expected 3 default columns, got %d", len(result.Columns))
	}
	if result.Confidence != 0.1 {
		t.Errorf("Expected confidence 0.1, got %f", result.Confidence)
	}
}
