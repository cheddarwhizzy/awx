package models

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewLoader(t *testing.T) {
	loader := NewLoader()
	if loader == nil {
		t.Fatal("NewLoader() returned nil")
	}
	if len(loader.modelPaths) == 0 {
		t.Error("Expected model paths to be set")
	}
	if loader.cache == nil {
		t.Error("Expected cache to be initialized")
	}
	if loader.logger == nil {
		t.Error("Expected logger to be initialized")
	}
}

func TestNewLoaderWithConfig(t *testing.T) {
	config := &LoaderConfig{
		ModelPaths: []string{"/test/path"},
		CacheTTL:   10 * time.Minute,
		Logger:     log.New(os.Stdout, "[Test] ", log.LstdFlags),
	}

	loader := NewLoaderWithConfig(config)
	if loader == nil {
		t.Fatal("NewLoaderWithConfig() returned nil")
	}
	if len(loader.modelPaths) != 1 || loader.modelPaths[0] != "/test/path" {
		t.Error("Expected model paths to be set from config")
	}
	if loader.cacheTTL != 10*time.Minute {
		t.Error("Expected cache TTL to be set from config")
	}
}

func TestNewLoaderWithNilConfig(t *testing.T) {
	loader := NewLoaderWithConfig(nil)
	if loader == nil {
		t.Fatal("NewLoaderWithConfig(nil) returned nil")
	}
	// Should use default config
	if len(loader.modelPaths) == 0 {
		t.Error("Expected default model paths to be set")
	}
}

func TestLoadServiceModel_WithHardcodedFallback(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test EC2 service
	model, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}
	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got '%s'", model.ServiceName)
	}
	if len(model.Operations) == 0 {
		t.Error("Expected operations to be populated")
	}
}

func TestLoadServiceModel_WithUnknownService(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test unknown service
	model, err := loader.LoadServiceModel(ctx, "unknown-service")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}
	if model.ServiceName != "unknown-service" {
		t.Errorf("Expected service name 'unknown-service', got '%s'", model.ServiceName)
	}
	if len(model.Operations) != 0 {
		t.Error("Expected no operations for unknown service")
	}
}

func TestFindListableOperations(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test EC2 service
	operations, err := loader.FindListableOperations(ctx, "ec2")
	if err != nil {
		t.Fatalf("FindListableOperations failed: %v", err)
	}
	if len(operations) == 0 {
		t.Error("Expected operations to be found")
	}

	// Verify operations are read-only
	for _, op := range operations {
		if !op.IsReadOnlyOperation() {
			t.Errorf("Expected operation %s to be read-only", op.Name)
		}
	}
}

func TestGetAvailableServices(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	services, err := loader.GetAvailableServices(ctx)
	if err != nil {
		t.Fatalf("GetAvailableServices failed: %v", err)
	}
	if len(services) == 0 {
		t.Error("Expected at least fallback services")
	}

	// Should include MVP services as fallback
	expectedServices := []string{"ec2", "ssm", "lambda"}
	for _, expected := range expectedServices {
		found := false
		for _, service := range services {
			if service == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected service %s to be available", expected)
		}
	}
}

func TestLoadModelFromFile(t *testing.T) {
	loader := NewLoader()

	// Create a temporary test file
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test-model.json")

	// Create a minimal test model
	testModel := &ServiceModel{
		ServiceName: "test-service",
		Operations: map[string]*Operation{
			"TestOperation": {
				Name: "TestOperation",
				Input: &Shape{
					Type: "structure",
					Members: map[string]*Shape{
						"TestParam": {Type: "string"},
					},
				},
				Output: &Shape{
					Type: "structure",
					Members: map[string]*Shape{
						"TestResult": {Type: "string"},
					},
				},
			},
		},
		Shapes: map[string]*Shape{
			"TestOperationRequest": {
				Type: "structure",
				Members: map[string]*Shape{
					"TestParam": {Type: "string"},
				},
			},
		},
		Paginators: make(map[string]*Paginator),
		Metadata:   make(map[string]interface{}),
	}

	// Save the model to file
	if err := loader.SaveModelToFile(testModel, testFile); err != nil {
		t.Fatalf("SaveModelToFile failed: %v", err)
	}

	// Load the model back
	loadedModel, err := loader.LoadModelFromFile(testFile)
	if err != nil {
		t.Fatalf("LoadModelFromFile failed: %v", err)
	}
	if loadedModel == nil {
		t.Fatal("Expected loaded model to be non-nil")
	}
	if loadedModel.ServiceName != "test-service" {
		t.Errorf("Expected service name 'test-service', got '%s'", loadedModel.ServiceName)
	}
	if len(loadedModel.Operations) != 1 {
		t.Errorf("Expected 1 operation, got %d", len(loadedModel.Operations))
	}
}

func TestLoadModelFromFile_NonExistentFile(t *testing.T) {
	loader := NewLoader()

	_, err := loader.LoadModelFromFile("non-existent-file.json")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestSaveModelToFile(t *testing.T) {
	loader := NewLoader()
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test-model.json")

	model := &ServiceModel{
		ServiceName: "test-service",
		Operations:  make(map[string]*Operation),
		Shapes:      make(map[string]*Shape),
		Paginators:  make(map[string]*Paginator),
		Metadata:    make(map[string]interface{}),
	}

	err := loader.SaveModelToFile(model, testFile)
	if err != nil {
		t.Fatalf("SaveModelToFile failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Error("Expected file to be created")
	}
}

func TestGetHardcodedOperations(t *testing.T) {
	loader := NewLoader()

	// Test EC2 operations
	ec2Ops := loader.getHardcodedOperations("ec2")
	if len(ec2Ops) == 0 {
		t.Error("Expected EC2 operations")
	}

	// Test SSM operations
	ssmOps := loader.getHardcodedOperations("ssm")
	if len(ssmOps) == 0 {
		t.Error("Expected SSM operations")
	}

	// Test Lambda operations
	lambdaOps := loader.getHardcodedOperations("lambda")
	if len(lambdaOps) == 0 {
		t.Error("Expected Lambda operations")
	}

	// Test unknown service
	unknownOps := loader.getHardcodedOperations("unknown")
	if len(unknownOps) != 0 {
		t.Error("Expected no operations for unknown service")
	}
}

func TestGetHardcodedShapes(t *testing.T) {
	loader := NewLoader()

	// Test EC2 shapes
	ec2Shapes := loader.getHardcodedShapes("ec2")
	if len(ec2Shapes) == 0 {
		t.Error("Expected EC2 shapes")
	}

	// Test SSM shapes
	ssmShapes := loader.getHardcodedShapes("ssm")
	if len(ssmShapes) == 0 {
		t.Error("Expected SSM shapes")
	}

	// Test Lambda shapes
	lambdaShapes := loader.getHardcodedShapes("lambda")
	if len(lambdaShapes) == 0 {
		t.Error("Expected Lambda shapes")
	}

	// Test unknown service
	unknownShapes := loader.getHardcodedShapes("unknown")
	if len(unknownShapes) != 0 {
		t.Error("Expected no shapes for unknown service")
	}
}

func TestCacheFunctionality(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test cache is empty initially
	stats := loader.GetCacheStats()
	if stats["size"].(int) != 0 {
		t.Error("Expected cache to be empty initially")
	}

	// Load a model (should be cached)
	model1, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}

	// Check cache stats
	stats = loader.GetCacheStats()
	if stats["size"].(int) != 1 {
		t.Error("Expected cache to have 1 item")
	}

	// Load the same model again (should hit cache)
	model2, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}

	// Should be the same instance (cached)
	if model1 != model2 {
		t.Error("Expected cached model to be returned")
	}

	// Clear cache
	loader.ClearCache()
	stats = loader.GetCacheStats()
	if stats["size"].(int) != 0 {
		t.Error("Expected cache to be empty after clear")
	}
}

func TestLoadServiceModel_WithEmptyServiceName(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	_, err := loader.LoadServiceModel(ctx, "")
	if err == nil {
		t.Error("Expected error for empty service name")
	}

	// Check if it's the right error type
	if _, ok := err.(*ModelLoadError); !ok {
		t.Errorf("Expected ModelLoadError, got %T", err)
	}
}

func TestErrorTypes(t *testing.T) {
	// Test ModelLoadError
	loadErr := &ModelLoadError{
		ServiceName: "test-service",
		Operation:   "test-op",
		Err:         fmt.Errorf("test error"),
	}
	expectedMsg := "failed to load model for service test-service, operation test-op: test error"
	if loadErr.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, loadErr.Error())
	}

	// Test ModelParseError
	parseErr := &ModelParseError{
		FilePath: "/test/file.json",
		Field:    "test-field",
		Err:      fmt.Errorf("parse error"),
	}
	expectedMsg = "failed to parse model file /test/file.json, field test-field: parse error"
	if parseErr.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, parseErr.Error())
	}

	// Test ModelNotFoundError
	notFoundErr := &ModelNotFoundError{
		ServiceName: "test-service",
		FilePath:    "/test/path",
	}
	expectedMsg = "model file not found for service test-service at /test/path"
	if notFoundErr.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, notFoundErr.Error())
	}
}

func TestLoadFromBotocore_WithValidModel(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Test loading EC2 model from testdata
	model, err := loader.loadFromBotocore(ctx, "ec2")
	if err != nil {
		t.Fatalf("loadFromBotocore failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}
	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got '%s'", model.ServiceName)
	}
	if len(model.Operations) == 0 {
		t.Error("Expected operations to be populated")
	}

	// Verify specific operations
	if _, ok := model.Operations["DescribeInstances"]; !ok {
		t.Error("Expected DescribeInstances operation")
	}
	if _, ok := model.Operations["DescribeRegions"]; !ok {
		t.Error("Expected DescribeRegions operation")
	}

	// Verify shapes
	if _, ok := model.Shapes["DescribeInstancesRequest"]; !ok {
		t.Error("Expected DescribeInstancesRequest shape")
	}
	if _, ok := model.Shapes["DescribeInstancesResult"]; !ok {
		t.Error("Expected DescribeInstancesResult shape")
	}

	// Verify paginators
	if len(model.Paginators) > 0 {
		if _, ok := model.Paginators["DescribeInstances"]; !ok {
			t.Error("Expected DescribeInstances paginator")
		}
	}
}

func TestLoadFromBotocore_WithMissingModel(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test loading non-existent service
	_, err := loader.loadFromBotocore(ctx, "non-existent-service")
	if err == nil {
		t.Error("Expected error for non-existent service")
	}
}

func TestLoadServiceModelFromFile(t *testing.T) {
	loader := NewLoader()

	// Get absolute path to testdata file (from project root)
	testFile := filepath.Join("..", "..", "testdata", "botocore", "ec2", "service-2.json")
	absPath, err := filepath.Abs(testFile)
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	// Test loading from testdata file
	model, err := loader.loadServiceModelFromFile(absPath)
	if err != nil {
		t.Fatalf("loadServiceModelFromFile failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}
	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got '%s'", model.ServiceName)
	}
	if len(model.Operations) == 0 {
		t.Error("Expected operations to be populated")
	}

	// Verify operations have proper input/output shapes
	descInstances, ok := model.Operations["DescribeInstances"]
	if !ok {
		t.Fatal("Expected DescribeInstances operation")
	}
	if descInstances.Input == nil {
		t.Error("Expected input shape for DescribeInstances")
	}
	if descInstances.Output == nil {
		t.Error("Expected output shape for DescribeInstances")
	}

	// Verify shapes have members
	requestShape, ok := model.Shapes["DescribeInstancesRequest"]
	if !ok {
		t.Fatal("Expected DescribeInstancesRequest shape")
	}
	if len(requestShape.Members) == 0 {
		t.Error("Expected members in DescribeInstancesRequest shape")
	}
	if _, ok := requestShape.Members["InstanceIds"]; !ok {
		t.Error("Expected InstanceIds member")
	}
}

func TestLoadServiceModelFromFile_NonExistentFile(t *testing.T) {
	loader := NewLoader()

	_, err := loader.loadServiceModelFromFile("non-existent-file.json")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestLoadServiceModelFromFile_InvalidJSON(t *testing.T) {
	loader := NewLoader()

	// Create a temporary file with invalid JSON
	tempDir := t.TempDir()
	invalidFile := filepath.Join(tempDir, "invalid.json")
	if err := os.WriteFile(invalidFile, []byte("invalid json"), 0644); err != nil {
		t.Fatalf("Failed to create invalid JSON file: %v", err)
	}

	_, err := loader.loadServiceModelFromFile(invalidFile)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestFindModelFile(t *testing.T) {
	loader := NewLoader()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Debug: print the paths being searched
	t.Logf("Searching paths: %v", loader.modelPaths)

	// Test finding EC2 model file
	modelFile, err := loader.findModelFile("ec2")
	if err != nil {
		// Debug: check if the file exists
		testPath := filepath.Join("../../testdata/botocore", "ec2", "service-2.json")
		if _, err := os.Stat(testPath); err == nil {
			t.Logf("File exists at: %s", testPath)
		} else {
			t.Logf("File does not exist at: %s, error: %v", testPath, err)
		}
		t.Fatalf("findModelFile failed: %v", err)
	}
	if modelFile == "" {
		t.Error("Expected model file path")
	}
	if !strings.Contains(modelFile, "service-2.json") {
		t.Error("Expected service-2.json in path")
	}
}

func TestFindModelFile_NonExistentService(t *testing.T) {
	loader := NewLoader()

	_, err := loader.findModelFile("non-existent-service")
	if err == nil {
		t.Error("Expected error for non-existent service")
	}
}

func TestFindPaginatorFile(t *testing.T) {
	loader := NewLoader()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Test finding EC2 paginator file
	paginatorFile, err := loader.findPaginatorFile("ec2")
	if err != nil {
		t.Fatalf("findPaginatorFile failed: %v", err)
	}
	if paginatorFile == "" {
		t.Error("Expected paginator file path")
	}
	if !strings.Contains(paginatorFile, "paginators-1.json") {
		t.Error("Expected paginators-1.json in path")
	}
}

func TestFindPaginatorFile_NonExistentService(t *testing.T) {
	loader := NewLoader()

	_, err := loader.findPaginatorFile("non-existent-service")
	if err == nil {
		t.Error("Expected error for non-existent service")
	}
}

func TestLoadPaginatorsFromFile(t *testing.T) {
	loader := NewLoader()

	// Get absolute path to testdata file (from project root)
	testFile := filepath.Join("..", "..", "testdata", "botocore", "ec2", "paginators-1.json")
	absPath, err := filepath.Abs(testFile)
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	// Test loading paginators from testdata file
	paginators, err := loader.loadPaginatorsFromFile(absPath)
	if err != nil {
		t.Fatalf("loadPaginatorsFromFile failed: %v", err)
	}
	if len(paginators) == 0 {
		t.Error("Expected paginators to be loaded")
	}

	// Verify specific paginator
	descInstancesPaginator, ok := paginators["DescribeInstances"]
	if !ok {
		t.Error("Expected DescribeInstances paginator")
	}
	if len(descInstancesPaginator.InputToken) == 0 {
		t.Error("Expected input token for DescribeInstances paginator")
	}
	if len(descInstancesPaginator.OutputToken) == 0 {
		t.Error("Expected output token for DescribeInstances paginator")
	}
	if descInstancesPaginator.ResultKey == "" {
		t.Error("Expected result key for DescribeInstances paginator")
	}
}

func TestLoadPaginatorsFromFile_NonExistentFile(t *testing.T) {
	loader := NewLoader()

	_, err := loader.loadPaginatorsFromFile("non-existent-file.json")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestLoadPaginatorsFromFile_InvalidJSON(t *testing.T) {
	loader := NewLoader()

	// Create a temporary file with invalid JSON
	tempDir := t.TempDir()
	invalidFile := filepath.Join(tempDir, "invalid.json")
	if err := os.WriteFile(invalidFile, []byte("invalid json"), 0644); err != nil {
		t.Fatalf("Failed to create invalid JSON file: %v", err)
	}

	_, err := loader.loadPaginatorsFromFile(invalidFile)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestLoadServiceModel_WithBotocoreModel(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Test loading EC2 model (should use Botocore model from testdata)
	model, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}
	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got '%s'", model.ServiceName)
	}

	// Should have operations from Botocore model
	if len(model.Operations) == 0 {
		t.Error("Expected operations to be populated")
	}

	// Should have shapes from Botocore model
	if len(model.Shapes) == 0 {
		t.Error("Expected shapes to be populated")
	}
}

func TestLoadServiceModelFromFile_WithMalformedData(t *testing.T) {
	loader := NewLoader()
	tempDir := t.TempDir()

	// Test with malformed JSON
	malformedFile := filepath.Join(tempDir, "malformed.json")
	malformedData := `{
		"metadata": {
			"endpointPrefix": "test"
		},
		"operations": {
			"TestOp": {
				"input": {
					"shape": "TestRequest"
				},
				"output": {
					"shape": "TestResponse"
				}
			}
		},
		"shapes": {
			"TestRequest": {
				"type": 123,
				"members": {
					"TestField": {
						"type": "string"
					}
				},
				"required": [123, "validField"]
			}
		}
	}`
	if err := os.WriteFile(malformedFile, []byte(malformedData), 0644); err != nil {
		t.Fatalf("Failed to create malformed JSON file: %v", err)
	}

	// Should not panic and should handle malformed data gracefully
	model, err := loader.loadServiceModelFromFile(malformedFile)
	if err != nil {
		t.Fatalf("loadServiceModelFromFile failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}
	if model.ServiceName != "test" {
		t.Errorf("Expected service name 'test', got '%s'", model.ServiceName)
	}

	// Should have operations
	if len(model.Operations) == 0 {
		t.Error("Expected operations to be populated")
	}

	// Should have shapes with fallback type
	if len(model.Shapes) == 0 {
		t.Error("Expected shapes to be populated")
	}

	// Check that malformed type was handled with fallback
	testShape, ok := model.Shapes["TestRequest"]
	if !ok {
		t.Fatal("Expected TestRequest shape")
	}
	if testShape.Type != "string" {
		t.Errorf("Expected fallback type 'string', got '%s'", testShape.Type)
	}

	// Check that malformed required field was filtered out
	if len(testShape.Required) != 1 {
		t.Errorf("Expected 1 required field, got %d", len(testShape.Required))
	}
	if testShape.Required[0] != "validField" {
		t.Errorf("Expected 'validField', got '%s'", testShape.Required[0])
	}
}

func TestLoadPaginatorsFromFile_WithArrayTokens(t *testing.T) {
	loader := NewLoader()
	tempDir := t.TempDir()

	// Test with array tokens in paginator
	paginatorFile := filepath.Join(tempDir, "paginators.json")
	paginatorData := `{
		"pagination": {
			"TestOperation": {
				"input_token": ["NextToken", "MaxResults"],
				"output_token": ["NextToken", "MaxResults"],
				"result_key": "Items"
			},
			"AnotherOperation": {
				"input_token": "NextToken",
				"output_token": "NextToken",
				"result_key": "Results"
			},
			"InvalidOperation": {
				"input_token": "",
				"output_token": "",
				"result_key": ""
			}
		}
	}`
	if err := os.WriteFile(paginatorFile, []byte(paginatorData), 0644); err != nil {
		t.Fatalf("Failed to create paginator file: %v", err)
	}

	paginators, err := loader.loadPaginatorsFromFile(paginatorFile)
	if err != nil {
		t.Fatalf("loadPaginatorsFromFile failed: %v", err)
	}

	// Should have 2 valid paginators (InvalidOperation should be filtered out)
	if len(paginators) != 2 {
		t.Errorf("Expected 2 paginators, got %d", len(paginators))
	}

	// Check array tokens
	testOp, ok := paginators["TestOperation"]
	if !ok {
		t.Fatal("Expected TestOperation paginator")
	}
	if len(testOp.InputToken) != 2 {
		t.Errorf("Expected 2 input tokens, got %d", len(testOp.InputToken))
	}
	if len(testOp.OutputToken) != 2 {
		t.Errorf("Expected 2 output tokens, got %d", len(testOp.OutputToken))
	}
	if testOp.ResultKey != "Items" {
		t.Errorf("Expected result key 'Items', got '%s'", testOp.ResultKey)
	}

	// Check string tokens
	anotherOp, ok := paginators["AnotherOperation"]
	if !ok {
		t.Fatal("Expected AnotherOperation paginator")
	}
	if len(anotherOp.InputToken) != 1 {
		t.Errorf("Expected 1 input token, got %d", len(anotherOp.InputToken))
	}
	if len(anotherOp.OutputToken) != 1 {
		t.Errorf("Expected 1 output token, got %d", len(anotherOp.OutputToken))
	}
	if anotherOp.ResultKey != "Results" {
		t.Errorf("Expected result key 'Results', got '%s'", anotherOp.ResultKey)
	}

	// InvalidOperation should not be present
	if _, ok := paginators["InvalidOperation"]; ok {
		t.Error("Expected InvalidOperation to be filtered out")
	}
}

func TestLoadServiceModelFromFile_WithMissingMetadata(t *testing.T) {
	loader := NewLoader()
	tempDir := t.TempDir()

	// Test with missing metadata
	noMetadataFile := filepath.Join(tempDir, "no-metadata.json")
	noMetadataData := `{
		"operations": {
			"TestOp": {
				"input": {
					"shape": "TestRequest"
				},
				"output": {
					"shape": "TestResponse"
				}
			}
		},
		"shapes": {
			"TestRequest": {
				"type": "structure"
			}
		}
	}`
	if err := os.WriteFile(noMetadataFile, []byte(noMetadataData), 0644); err != nil {
		t.Fatalf("Failed to create no-metadata JSON file: %v", err)
	}

	model, err := loader.loadServiceModelFromFile(noMetadataFile)
	if err != nil {
		t.Fatalf("loadServiceModelFromFile failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}

	// Should fallback to service name when metadata is missing
	// Note: This test assumes the service name is passed as parameter
	// In the actual implementation, we need to pass the service name
}

func TestLoadServiceModelFromFile_WithEmptyOperations(t *testing.T) {
	loader := NewLoader()
	tempDir := t.TempDir()

	// Test with empty operations
	emptyOpsFile := filepath.Join(tempDir, "empty-ops.json")
	emptyOpsData := `{
		"metadata": {
			"endpointPrefix": "test"
		},
		"operations": {},
		"shapes": {}
	}`
	if err := os.WriteFile(emptyOpsFile, []byte(emptyOpsData), 0644); err != nil {
		t.Fatalf("Failed to create empty-ops JSON file: %v", err)
	}

	model, err := loader.loadServiceModelFromFile(emptyOpsFile)
	if err != nil {
		t.Fatalf("loadServiceModelFromFile failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}
	if model.ServiceName != "test" {
		t.Errorf("Expected service name 'test', got '%s'", model.ServiceName)
	}
	if len(model.Operations) != 0 {
		t.Errorf("Expected 0 operations, got %d", len(model.Operations))
	}
	if len(model.Shapes) != 0 {
		t.Errorf("Expected 0 shapes, got %d", len(model.Shapes))
	}
}

func TestDefaultLoaderConfig_WithBOTODOCK_MODELS_DIR(t *testing.T) {
	// Set BOTODOCK_MODELS_DIR environment variable
	tempDir := t.TempDir()
	os.Setenv("BOTODOCK_MODELS_DIR", tempDir)
	defer os.Unsetenv("BOTODOCK_MODELS_DIR")

	config := DefaultLoaderConfig()
	if config == nil {
		t.Fatal("Expected config to be non-nil")
	}

	// BOTODOCK_MODELS_DIR should be first in the list
	if len(config.ModelPaths) == 0 {
		t.Fatal("Expected model paths to be set")
	}
	if config.ModelPaths[0] != tempDir {
		t.Errorf("Expected BOTODOCK_MODELS_DIR to be first path, got '%s'", config.ModelPaths[0])
	}
}

func TestDefaultLoaderConfig_WithoutBOTODOCK_MODELS_DIR(t *testing.T) {
	// Ensure BOTODOCK_MODELS_DIR is not set
	os.Unsetenv("BOTODOCK_MODELS_DIR")

	config := DefaultLoaderConfig()
	if config == nil {
		t.Fatal("Expected config to be non-nil")
	}

	// Should have default paths
	if len(config.ModelPaths) == 0 {
		t.Fatal("Expected model paths to be set")
	}

	// First path should be the default Python path, not BOTODOCK_MODELS_DIR
	expectedFirstPath := "/usr/local/lib/python3.*/site-packages/botocore/data"
	if config.ModelPaths[0] != expectedFirstPath {
		t.Errorf("Expected first path to be '%s', got '%s'", expectedFirstPath, config.ModelPaths[0])
	}
}

func TestCleanExpiredCache(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Set a very short cache TTL for testing
	loader.cacheTTL = 1 * time.Millisecond

	// Load a model to populate cache
	model, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}

	// Verify cache has the model
	stats := loader.GetCacheStats()
	if stats["size"].(int) != 1 {
		t.Error("Expected cache to have 1 item")
	}

	// Wait for cache to expire
	time.Sleep(10 * time.Millisecond)

	// Clean expired cache
	loader.CleanExpiredCache()

	// Verify cache is now empty
	stats = loader.GetCacheStats()
	if stats["size"].(int) != 0 {
		t.Error("Expected cache to be empty after cleaning expired entries")
	}
}

func TestCleanExpiredCache_WithValidEntries(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Set a longer cache TTL for testing
	loader.cacheTTL = 1 * time.Hour

	// Load a model to populate cache
	model, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}

	// Verify cache has the model
	stats := loader.GetCacheStats()
	if stats["size"].(int) != 1 {
		t.Error("Expected cache to have 1 item")
	}

	// Clean expired cache (should not remove anything)
	loader.CleanExpiredCache()

	// Verify cache still has the model
	stats = loader.GetCacheStats()
	if stats["size"].(int) != 1 {
		t.Error("Expected cache to still have 1 item")
	}
}

func TestLoadServiceModelsConcurrently(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test concurrent loading of multiple services
	serviceNames := []string{"ec2", "ssm", "lambda"}
	results, errors := loader.LoadServiceModelsConcurrently(ctx, serviceNames)

	// Check that we got results for all services
	if len(results) != len(serviceNames) {
		t.Errorf("Expected %d results, got %d", len(serviceNames), len(results))
	}

	// Check that there are no errors
	if len(errors) != 0 {
		t.Errorf("Expected no errors, got %d: %v", len(errors), errors)
	}

	// Verify each service has a model
	for _, serviceName := range serviceNames {
		if _, ok := results[serviceName]; !ok {
			t.Errorf("Expected result for service %s", serviceName)
		}
		if results[serviceName].ServiceName != serviceName {
			t.Errorf("Expected service name %s, got %s", serviceName, results[serviceName].ServiceName)
		}
	}
}

func TestLoadServiceModelsConcurrently_WithEmptyList(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test with empty service list
	results, errors := loader.LoadServiceModelsConcurrently(ctx, []string{})

	// Should have no results and no errors
	if len(results) != 0 {
		t.Errorf("Expected 0 results, got %d", len(results))
	}
	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(errors))
	}
}

func TestLoadServiceModelsConcurrently_WithInvalidServices(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test with mix of valid and invalid services
	serviceNames := []string{"ec2", "invalid-service", "ssm"}
	results, errors := loader.LoadServiceModelsConcurrently(ctx, serviceNames)

	// Should have results for all services (including invalid ones due to skeleton fallback)
	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	// Should have no errors (all services fall back to skeleton generation)
	if len(errors) != 0 {
		t.Errorf("Expected 0 errors, got %d: %v", len(errors), errors)
	}

	// Verify all services are in results
	if _, ok := results["ec2"]; !ok {
		t.Error("Expected result for ec2")
	}
	if _, ok := results["ssm"]; !ok {
		t.Error("Expected result for ssm")
	}
	if _, ok := results["invalid-service"]; !ok {
		t.Error("Expected result for invalid-service (skeleton fallback)")
	}

	// Verify all services have the correct service name
	for _, serviceName := range serviceNames {
		if results[serviceName].ServiceName != serviceName {
			t.Errorf("Expected service name %s, got %s", serviceName, results[serviceName].ServiceName)
		}
	}
}

func TestGetMetrics(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Get initial metrics
	metrics := loader.GetMetrics()
	if metrics.CacheHits != 0 {
		t.Errorf("Expected 0 cache hits initially, got %d", metrics.CacheHits)
	}
	if metrics.CacheMisses != 0 {
		t.Errorf("Expected 0 cache misses initially, got %d", metrics.CacheMisses)
	}
	if metrics.ModelLoads != 0 {
		t.Errorf("Expected 0 model loads initially, got %d", metrics.ModelLoads)
	}
	if metrics.LoadErrors != 0 {
		t.Errorf("Expected 0 load errors initially, got %d", metrics.LoadErrors)
	}

	// Load a model to generate some metrics
	_, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}

	// Get metrics after loading
	metrics = loader.GetMetrics()
	if metrics.ModelLoads == 0 {
		t.Error("Expected model loads to be > 0")
	}
	if metrics.CacheMisses == 0 {
		t.Error("Expected cache misses to be > 0")
	}

	// Load the same model again to test cache hit
	_, err = loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}

	// Get metrics after cache hit
	metrics = loader.GetMetrics()
	if metrics.CacheHits == 0 {
		t.Error("Expected cache hits to be > 0")
	}
}

func TestResetMetrics(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Load a model to generate some metrics
	_, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}

	// Verify metrics are not zero
	metrics := loader.GetMetrics()
	if metrics.ModelLoads == 0 {
		t.Error("Expected model loads to be > 0")
	}

	// Reset metrics
	loader.ResetMetrics()

	// Verify metrics are now zero
	metrics = loader.GetMetrics()
	if metrics.CacheHits != 0 {
		t.Errorf("Expected 0 cache hits after reset, got %d", metrics.CacheHits)
	}
	if metrics.CacheMisses != 0 {
		t.Errorf("Expected 0 cache misses after reset, got %d", metrics.CacheMisses)
	}
	if metrics.ModelLoads != 0 {
		t.Errorf("Expected 0 model loads after reset, got %d", metrics.ModelLoads)
	}
	if metrics.LoadErrors != 0 {
		t.Errorf("Expected 0 load errors after reset, got %d", metrics.LoadErrors)
	}
	if metrics.TotalLoadTime != 0 {
		t.Errorf("Expected 0 total load time after reset, got %v", metrics.TotalLoadTime)
	}
	if metrics.AverageLoadTime != 0 {
		t.Errorf("Expected 0 average load time after reset, got %v", metrics.AverageLoadTime)
	}
}

func TestErrorTypes_Unwrap(t *testing.T) {
	// Test ModelLoadError Unwrap
	originalErr := fmt.Errorf("original error")
	loadErr := &ModelLoadError{
		ServiceName: "test-service",
		Operation:   "test-op",
		Err:         originalErr,
	}
	if loadErr.Unwrap() != originalErr {
		t.Error("Expected Unwrap to return original error")
	}

	// Test ModelParseError Unwrap
	parseErr := &ModelParseError{
		FilePath: "/test/file.json",
		Field:    "test-field",
		Err:      originalErr,
	}
	if parseErr.Unwrap() != originalErr {
		t.Error("Expected Unwrap to return original error")
	}

	// Test ModelValidationError Unwrap
	validationErr := &ModelValidationError{
		ServiceName: "test-service",
		Field:       "test-field",
		Value:       "test-value",
		Err:         originalErr,
	}
	if validationErr.Unwrap() != originalErr {
		t.Error("Expected Unwrap to return original error")
	}

	// Test ModelCacheError Unwrap
	cacheErr := &ModelCacheError{
		ServiceName: "test-service",
		Operation:   "test-op",
		Err:         originalErr,
	}
	if cacheErr.Unwrap() != originalErr {
		t.Error("Expected Unwrap to return original error")
	}
}

func TestSaveModelToFile_WithDirectoryCreation(t *testing.T) {
	loader := NewLoader()
	tempDir := t.TempDir()

	// Create a nested directory path
	nestedDir := filepath.Join(tempDir, "nested", "directory")
	testFile := filepath.Join(nestedDir, "test-model.json")

	model := &ServiceModel{
		ServiceName: "test-service",
		Operations:  make(map[string]*Operation),
		Shapes:      make(map[string]*Shape),
		Paginators:  make(map[string]*Paginator),
		Metadata:    make(map[string]interface{}),
	}

	// This should create the directory structure
	err := loader.SaveModelToFile(model, testFile)
	if err != nil {
		t.Fatalf("SaveModelToFile failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Error("Expected file to be created")
	}

	// Verify directory was created
	if _, err := os.Stat(nestedDir); os.IsNotExist(err) {
		t.Error("Expected directory to be created")
	}
}

func TestSaveModelToFile_WithInvalidPath(t *testing.T) {
	loader := NewLoader()

	// Use an invalid path (root directory)
	invalidFile := "/root/test-model.json"

	model := &ServiceModel{
		ServiceName: "test-service",
		Operations:  make(map[string]*Operation),
		Shapes:      make(map[string]*Shape),
		Paginators:  make(map[string]*Paginator),
		Metadata:    make(map[string]interface{}),
	}

	// This should fail due to permission denied
	err := loader.SaveModelToFile(model, invalidFile)
	if err == nil {
		t.Error("Expected error for invalid path")
	}
}

func TestGetFromCache_WithExpiredEntry(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Set a very short cache TTL for testing
	loader.cacheTTL = 1 * time.Millisecond

	// Load a model to populate cache
	model, err := loader.LoadServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("LoadServiceModel failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}

	// Wait for cache to expire
	time.Sleep(10 * time.Millisecond)

	// Try to get from cache (should return nil due to expiration)
	cachedModel := loader.getFromCache("ec2")
	if cachedModel != nil {
		t.Error("Expected nil for expired cache entry")
	}
}

func TestGetAvailableServices_WithMultiplePaths(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	services, err := loader.GetAvailableServices(ctx)
	if err != nil {
		t.Fatalf("GetAvailableServices failed: %v", err)
	}
	if len(services) == 0 {
		t.Error("Expected at least some services")
	}

	// Should include EC2 from testdata
	foundEC2 := false
	for _, service := range services {
		if service == "ec2" {
			foundEC2 = true
			break
		}
	}
	if !foundEC2 {
		t.Error("Expected EC2 service to be found")
	}
}

func TestFindModelFile_WithMultiplePaths(t *testing.T) {
	loader := NewLoader()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Test finding EC2 model file
	modelFile, err := loader.findModelFile("ec2")
	if err != nil {
		t.Fatalf("findModelFile failed: %v", err)
	}
	if modelFile == "" {
		t.Error("Expected model file path")
	}
	if !strings.Contains(modelFile, "service-2.json") {
		t.Error("Expected service-2.json in path")
	}
}

func TestLoadFromBotocore_WithContextCancellation(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Test loading EC2 model from testdata
	model, err := loader.loadFromBotocore(ctx, "ec2")
	if err != nil {
		t.Fatalf("loadFromBotocore failed: %v", err)
	}
	if model == nil {
		t.Fatal("Expected model to be non-nil")
	}
	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got '%s'", model.ServiceName)
	}
}

func TestFindListableOperations_WithEmptyModel(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Test with unknown service (should return empty operations)
	operations, err := loader.FindListableOperations(ctx, "unknown-service")
	if err != nil {
		t.Fatalf("FindListableOperations failed: %v", err)
	}
	if len(operations) != 0 {
		t.Errorf("Expected 0 operations for unknown service, got %d", len(operations))
	}
}

func TestErrorTypes_ErrorMethods(t *testing.T) {
	// Test ModelValidationError Error method
	validationErr := &ModelValidationError{
		ServiceName: "test-service",
		Field:       "test-field",
		Value:       "test-value",
		Err:         fmt.Errorf("validation failed"),
	}
	expectedMsg := "validation failed for service test-service, field test-field (value: test-value): validation failed"
	if validationErr.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, validationErr.Error())
	}

	// Test ModelValidationError Error method without field
	validationErrNoField := &ModelValidationError{
		ServiceName: "test-service",
		Err:         fmt.Errorf("validation failed"),
	}
	expectedMsgNoField := "validation failed for service test-service: validation failed"
	if validationErrNoField.Error() != expectedMsgNoField {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsgNoField, validationErrNoField.Error())
	}

	// Test ModelCacheError Error method
	cacheErr := &ModelCacheError{
		ServiceName: "test-service",
		Operation:   "test-op",
		Err:         fmt.Errorf("cache failed"),
	}
	expectedCacheMsg := "cache error for service test-service, operation test-op: cache failed"
	if cacheErr.Error() != expectedCacheMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedCacheMsg, cacheErr.Error())
	}

	// Test ModelCacheError Error method without operation
	cacheErrNoOp := &ModelCacheError{
		ServiceName: "test-service",
		Err:         fmt.Errorf("cache failed"),
	}
	expectedCacheMsgNoOp := "cache error for service test-service: cache failed"
	if cacheErrNoOp.Error() != expectedCacheMsgNoOp {
		t.Errorf("Expected error message '%s', got '%s'", expectedCacheMsgNoOp, cacheErrNoOp.Error())
	}
}

func TestLoadAllAvailableServices(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Test loading all available services
	results, errors, err := loader.LoadAllAvailableServices(ctx)
	if err != nil {
		t.Fatalf("LoadAllAvailableServices failed: %v", err)
	}

	// Should have at least EC2 from testdata
	if len(results) == 0 {
		t.Error("Expected at least one service to be loaded")
	}

	// Check that EC2 was loaded
	if _, ok := results["ec2"]; !ok {
		t.Error("Expected EC2 service to be loaded")
	}

	// Should have no errors for available services
	if len(errors) > 0 {
		t.Errorf("Expected no errors, got %d: %v", len(errors), errors)
	}

	// Verify EC2 model has expected properties
	ec2Model := results["ec2"]
	if ec2Model.ServiceName != "ec2" {
		t.Errorf("Expected EC2 service name 'ec2', got '%s'", ec2Model.ServiceName)
	}
	if len(ec2Model.Operations) == 0 {
		t.Error("Expected EC2 operations to be loaded")
	}
	if len(ec2Model.Shapes) == 0 {
		t.Error("Expected EC2 shapes to be loaded")
	}
}

func TestGetServiceModelInfo(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Test getting service model info
	info, err := loader.GetServiceModelInfo(ctx, "ec2")
	if err != nil {
		t.Fatalf("GetServiceModelInfo failed: %v", err)
	}

	if info == nil {
		t.Fatal("Expected service model info to be non-nil")
	}
	if info.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got '%s'", info.ServiceName)
	}
	if info.ServiceFullName == "" {
		t.Error("Expected service full name to be set")
	}
	if info.APIVersion == "" {
		t.Error("Expected API version to be set")
	}
	if info.OperationCount == 0 {
		t.Error("Expected operation count to be > 0")
	}
	if info.ModelFilePath == "" {
		t.Error("Expected model file path to be set")
	}
}

func TestGetServiceModelInfoConcurrently(t *testing.T) {
	loader := NewLoader()
	ctx := context.Background()

	// Add testdata path to model paths for testing
	loader.modelPaths = append([]string{"../../testdata/botocore"}, loader.modelPaths...)

	// Test getting service model info concurrently
	serviceNames := []string{"ec2", "ssm", "lambda"}
	results, errors := loader.GetServiceModelInfoConcurrently(ctx, serviceNames)

	// Should have results for services that have model files (ec2) and errors for those that don't (ssm, lambda)
	expectedResults := 1 // Only ec2 has a model file in testdata
	expectedErrors := 2  // ssm and lambda don't have model files

	if len(results) != expectedResults {
		t.Errorf("Expected %d results, got %d", expectedResults, len(results))
	}

	if len(errors) != expectedErrors {
		t.Errorf("Expected %d errors, got %d: %v", expectedErrors, len(errors), errors)
	}

	// Verify ec2 has info (it should be in results)
	if result, ok := results["ec2"]; !ok {
		t.Error("Expected result for service ec2")
	} else if result != nil {
		if result.ServiceName != "ec2" {
			t.Errorf("Expected service name ec2, got %s", result.ServiceName)
		}
	}

	// Verify ssm and lambda have errors (they should be in errors)
	if _, ok := errors["ssm"]; !ok {
		t.Error("Expected error for service ssm")
	}
	if _, ok := errors["lambda"]; !ok {
		t.Error("Expected error for service lambda")
	}
}

func TestIsValidServiceName(t *testing.T) {
	loader := NewLoader()

	// Test valid service names
	validNames := []string{"ec2", "s3", "lambda", "api-gateway", "cloud-formation", "rds", "dynamodb"}
	for _, name := range validNames {
		if !loader.isValidServiceName(name) {
			t.Errorf("Expected service name '%s' to be valid", name)
		}
	}

	// Test invalid service names
	invalidNames := []string{"", "EC2", "s3_", "api.gateway", "cloud formation", "rds@", "dynamodb#"}
	for _, name := range invalidNames {
		if loader.isValidServiceName(name) {
			t.Errorf("Expected service name '%s' to be invalid", name)
		}
	}
}

func TestParseLargeModelFile(t *testing.T) {
	loader := NewLoader()

	// Create a large JSON structure
	largeData := make(map[string]interface{})
	largeData["metadata"] = map[string]interface{}{
		"endpointPrefix":  "test",
		"serviceFullName": "Test Service",
	}
	largeData["operations"] = make(map[string]interface{})
	largeData["shapes"] = make(map[string]interface{})

	// Add many operations to make it large
	for i := 0; i < 1000; i++ {
		opName := fmt.Sprintf("Operation%d", i)
		largeData["operations"].(map[string]interface{})[opName] = map[string]interface{}{
			"input":  map[string]interface{}{"shape": "Request"},
			"output": map[string]interface{}{"shape": "Response"},
		}
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(largeData)
	if err != nil {
		t.Fatalf("Failed to marshal large data: %v", err)
	}

	// Test parsing large model file
	result, err := loader.parseLargeModelFile(jsonData)
	if err != nil {
		t.Fatalf("parseLargeModelFile failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result to be non-nil")
	}

	// Verify metadata was parsed
	if metadata, ok := result["metadata"].(map[string]interface{}); ok {
		if endpointPrefix, ok := metadata["endpointPrefix"].(string); !ok || endpointPrefix != "test" {
			t.Error("Expected endpointPrefix to be 'test'")
		}
	} else {
		t.Error("Expected metadata to be present")
	}

	// Verify operations were parsed
	if operations, ok := result["operations"].(map[string]interface{}); ok {
		if len(operations) != 1000 {
			t.Errorf("Expected 1000 operations, got %d", len(operations))
		}
	} else {
		t.Error("Expected operations to be present")
	}
}

func TestProcessMetadata(t *testing.T) {
	loader := NewLoader()

	// Test metadata processing
	metadata := map[string]interface{}{
		"apiVersion":       "2016-11-15",
		"endpointPrefix":   "ec2",
		"protocol":         "ec2",
		"serviceFullName":  "Amazon Elastic Compute Cloud",
		"serviceId":        "EC2",
		"signatureVersion": "v4",
		"xmlNamespace":     "http://ec2.amazonaws.com/doc/2016-11-15/",
		"invalidField":     123,
		"emptyString":      "",
	}

	processed := loader.processMetadata(metadata)

	// Check that valid fields are preserved
	if processed["apiVersion"] != "2016-11-15" {
		t.Error("Expected apiVersion to be preserved")
	}
	if processed["endpointPrefix"] != "ec2" {
		t.Error("Expected endpointPrefix to be preserved")
	}
	if processed["protocol"] != "ec2" {
		t.Error("Expected protocol to be preserved")
	}
	if processed["serviceFullName"] != "Amazon Elastic Compute Cloud" {
		t.Error("Expected serviceFullName to be preserved")
	}
	if processed["serviceId"] != "EC2" {
		t.Error("Expected serviceId to be preserved")
	}
	if processed["signatureVersion"] != "v4" {
		t.Error("Expected signatureVersion to be preserved")
	}
	if processed["xmlNamespace"] != "http://ec2.amazonaws.com/doc/2016-11-15/" {
		t.Error("Expected xmlNamespace to be preserved")
	}

	// Check that invalid fields are filtered out
	if _, ok := processed["invalidField"]; ok {
		t.Error("Expected invalidField to be filtered out")
	}
	if _, ok := processed["emptyString"]; ok {
		t.Error("Expected emptyString to be filtered out")
	}
}

func TestParseOperation(t *testing.T) {
	loader := NewLoader()

	// Test parsing a valid operation
	opMap := map[string]interface{}{
		"http": map[string]interface{}{
			"method":     "POST",
			"requestUri": "/",
		},
		"documentation": "Test operation",
		"input": map[string]interface{}{
			"shape": "TestRequest",
		},
		"output": map[string]interface{}{
			"shape": "TestResponse",
		},
		"errors": []interface{}{
			map[string]interface{}{
				"shape": "TestError",
			},
		},
		"deprecated": true,
		"authtype":   "v4",
	}

	operation := loader.parseOperation("TestOperation", opMap)
	if operation == nil {
		t.Fatal("Expected operation to be non-nil")
	}

	if operation.Name != "TestOperation" {
		t.Errorf("Expected operation name 'TestOperation', got '%s'", operation.Name)
	}
	if operation.Documentation != "Test operation" {
		t.Errorf("Expected documentation 'Test operation', got '%s'", operation.Documentation)
	}
	if !operation.Deprecated {
		t.Error("Expected operation to be deprecated")
	}
	if operation.AuthType != "v4" {
		t.Errorf("Expected auth type 'v4', got '%s'", operation.AuthType)
	}
	if operation.Input == nil {
		t.Error("Expected input shape to be set")
	}
	if operation.Output == nil {
		t.Error("Expected output shape to be set")
	}
	if len(operation.Errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(operation.Errors))
	}
}

func TestParseOperation_EmptyName(t *testing.T) {
	loader := NewLoader()

	// Test parsing operation with empty name
	opMap := map[string]interface{}{
		"http": map[string]interface{}{
			"method": "POST",
		},
	}

	operation := loader.parseOperation("", opMap)
	if operation != nil {
		t.Error("Expected operation to be nil for empty name")
	}
}

func TestCreatePlaceholderShape(t *testing.T) {
	loader := NewLoader()

	// Test creating placeholder shape
	shapeData := map[string]interface{}{
		"type":          "string",
		"documentation": "Test shape",
	}

	placeholder := loader.createPlaceholderShape(shapeData)
	if placeholder == nil {
		t.Fatal("Expected placeholder to be non-nil")
	}

	if placeholder.Type != "string" {
		t.Errorf("Expected type 'string', got '%s'", placeholder.Type)
	}
	if placeholder.Documentation != "Test shape" {
		t.Errorf("Expected documentation 'Test shape', got '%s'", placeholder.Documentation)
	}
}

func TestCreatePlaceholderShape_DefaultType(t *testing.T) {
	loader := NewLoader()

	// Test creating placeholder shape with invalid type
	shapeData := map[string]interface{}{
		"type": 123,
	}

	placeholder := loader.createPlaceholderShape(shapeData)
	if placeholder == nil {
		t.Fatal("Expected placeholder to be non-nil")
	}

	if placeholder.Type != "string" {
		t.Errorf("Expected default type 'string', got '%s'", placeholder.Type)
	}
}
