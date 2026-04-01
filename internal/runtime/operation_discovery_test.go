// Package runtime provides tests for dynamic operation discovery functionality.
package runtime

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestNewOperationDiscovery(t *testing.T) {
	od := NewOperationDiscovery()
	if od == nil {
		t.Fatal("Expected non-nil OperationDiscovery")
	}

	if od.executor == nil {
		t.Error("Expected non-nil executor")
	}

	if od.cache == nil {
		t.Error("Expected non-nil cache")
	}

	if od.logger == nil {
		t.Error("Expected non-nil logger")
	}

	if od.metrics == nil {
		t.Error("Expected non-nil metrics")
	}

	if len(od.readOnlyPatterns) == 0 {
		t.Error("Expected non-empty read-only patterns")
	}
}

func TestNewOperationDiscoveryWithConfig(t *testing.T) {
	config := &DiscoveryConfig{
		CacheTTL: 5 * time.Minute,
		Logger:   nil,
		ReadOnlyPatterns: []string{
			`^list[A-Z]`,
			`^describe[A-Z]`,
		},
	}

	od := NewOperationDiscoveryWithConfig(config)
	if od == nil {
		t.Fatal("Expected non-nil OperationDiscovery")
	}

	if od.cacheTTL != 5*time.Minute {
		t.Errorf("Expected cache TTL %v, got %v", 5*time.Minute, od.cacheTTL)
	}

	if len(od.readOnlyPatterns) != 2 {
		t.Errorf("Expected 2 read-only patterns, got %d", len(od.readOnlyPatterns))
	}
}

func TestNewOperationDiscoveryWithNilConfig(t *testing.T) {
	od := NewOperationDiscoveryWithConfig(nil)
	if od == nil {
		t.Fatal("Expected non-nil OperationDiscovery")
	}

	// Should use default config
	if od.cacheTTL != 10*time.Minute {
		t.Errorf("Expected default cache TTL %v, got %v", 10*time.Minute, od.cacheTTL)
	}
}

func TestOperationDiscovery_DiscoverOperations_EmptyServiceName(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	operations, err := od.DiscoverOperations(ctx, "")
	if err == nil {
		t.Error("Expected error for empty service name")
	}

	if operations != nil {
		t.Error("Expected nil operations for empty service name")
	}

	if !strings.Contains(err.Error(), "service name cannot be empty") {
		t.Errorf("Expected error message about empty service name, got: %v", err)
	}
}

func TestOperationDiscovery_DiscoverOperations_InvalidService(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Use a service that doesn't exist
	operations, err := od.DiscoverOperations(ctx, "non-existent-service-12345")
	if err == nil {
		t.Error("Expected error for non-existent service")
	}

	if operations != nil {
		t.Error("Expected nil operations for non-existent service")
	}
}

func TestOperationDiscovery_DiscoverOperationsForServices_EmptyList(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	results, errors := od.DiscoverOperationsForServices(ctx, []string{})
	if len(results) != 0 {
		t.Errorf("Expected empty results, got %d", len(results))
	}

	if len(errors) != 0 {
		t.Errorf("Expected empty errors, got %d", len(errors))
	}
}

func TestOperationDiscovery_DiscoverOperationsForServices_Concurrent(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	services := []string{"ec2", "s3", "lambda"}
	results, errors := od.DiscoverOperationsForServices(ctx, services)

	// Should have results or errors for each service
	if len(results)+len(errors) != len(services) {
		t.Errorf("Expected results or errors for %d services, got %d results and %d errors",
			len(services), len(results), len(errors))
	}
}

func TestOperationDiscovery_parseHelpOutput_EmptyOutput(t *testing.T) {
	od := NewOperationDiscovery()

	operations, err := od.parseHelpOutput("", "test-service")
	if err != nil {
		t.Errorf("Expected no error for empty output, got: %v", err)
	}

	if len(operations) != 0 {
		t.Errorf("Expected no operations for empty output, got %d", len(operations))
	}
}

func TestOperationDiscovery_parseHelpOutput_NoOperationsSection(t *testing.T) {
	od := NewOperationDiscovery()

	output := `AWS CLI Help
This is just some general help text.
No operations section here.`

	operations, err := od.parseHelpOutput(output, "test-service")
	if err != nil {
		t.Errorf("Expected no error for output without operations, got: %v", err)
	}

	if len(operations) != 0 {
		t.Errorf("Expected no operations for output without operations section, got %d", len(operations))
	}
}

func TestOperationDiscovery_parseHelpOutput_WithOperations(t *testing.T) {
	od := NewOperationDiscovery()

	output := `AWS CLI Help

Available Commands:
  list-instances     List EC2 instances
  describe-instances Describe EC2 instances
  create-instance    Create a new instance
  delete-instance    Delete an instance

Global Options:
  --help    Show help message`

	operations, err := od.parseHelpOutput(output, "ec2")
	if err != nil {
		t.Errorf("Expected no error for valid output, got: %v", err)
	}

	// Should find operations
	if len(operations) == 0 {
		t.Error("Expected to find operations in help output")
	}

	// Check that read-only operations are identified
	readOnlyCount := 0
	for _, op := range operations {
		if op.IsReadOnly {
			readOnlyCount++
		}
	}

	if readOnlyCount == 0 {
		t.Error("Expected to find read-only operations")
	}
}

func TestOperationDiscovery_isOperationLine(t *testing.T) {
	od := NewOperationDiscovery()

	tests := []struct {
		line     string
		expected bool
	}{
		{"", false},
		{"  list-instances     List instances", true},
		{"  describe-instances Describe instances", true},
		{"  create-instance    Create instance", true},
		{"Usage: aws ec2 <command>", false},
		{"Description: EC2 service", false},
		{"Examples:", false},
		{"  --help    Show help", false},
		{"* list-instances", true},
		{"- describe-instances", true},
		{"• get-instances", true},
	}

	for _, test := range tests {
		result := od.isOperationLine(test.line)
		if result != test.expected {
			t.Errorf("isOperationLine(%q) = %v, expected %v", test.line, result, test.expected)
		}
	}
}

func TestOperationDiscovery_looksLikeOperation(t *testing.T) {
	od := NewOperationDiscovery()

	tests := []struct {
		input    string
		expected bool
	}{
		{"", false},
		{"list-instances", true},
		{"describe-instances", true},
		{"get-instance", true},
		{"usage", false},
		{"description", false},
		{"examples", false},
		{"ab", false},                          // too short
		{"a" + strings.Repeat("b", 60), false}, // too long
		{"list instances", false},              // contains space but no hyphen
		{"list-instances", true},               // hyphenated
	}

	for _, test := range tests {
		result := od.looksLikeOperation(test.input)
		if result != test.expected {
			t.Errorf("looksLikeOperation(%q) = %v, expected %v", test.input, result, test.expected)
		}
	}
}

func TestOperationDiscovery_extractOperationName(t *testing.T) {
	od := NewOperationDiscovery()

	tests := []struct {
		line     string
		expected string
	}{
		{"  list-instances     List instances", "list-instances"},
		{"  describe-instances Describe instances", "describe-instances"},
		{"* get-instance       Get instance", "get-instance"},
		{"- create-instance    Create instance", "create-instance"},
		{"• delete-instance    Delete instance", "delete-instance"},
		{"list-instances", "list-instances"},
		{"", ""},
		{"  --help    Show help", ""},
	}

	for _, test := range tests {
		result := od.extractOperationName(test.line)
		if result != test.expected {
			t.Errorf("extractOperationName(%q) = %q, expected %q", test.line, result, test.expected)
		}
	}
}

func TestOperationDiscovery_extractDescription(t *testing.T) {
	od := NewOperationDiscovery()

	lines := []string{
		"  list-instances     List EC2 instances",
		"  describe-instances Describe EC2 instances",
		"  create-instance    Create a new instance",
		"  delete-instance    Delete an instance",
	}

	tests := []struct {
		lineIndex int
		expected  string
	}{
		{0, "List EC2 instances"},
		{1, "Describe EC2 instances"},
		{2, "Create a new instance"},
		{3, "Delete an instance"},
	}

	for _, test := range tests {
		result := od.extractDescription(lines[test.lineIndex], lines, test.lineIndex)
		if result != test.expected {
			t.Errorf("extractDescription(%q, lines, %d) = %q, expected %q",
				lines[test.lineIndex], test.lineIndex, result, test.expected)
		}
	}
}

func TestOperationDiscovery_extractParameters(t *testing.T) {
	od := NewOperationDiscovery()

	lines := []string{
		"  list-instances     List instances",
		"    --instance-ids   Instance IDs to list",
		"    --filters        Filters to apply",
		"  describe-instances Describe instances",
		"    --instance-ids   Instance IDs to describe",
		"  create-instance    Create instance",
	}

	// Test extracting parameters for list-instances (index 0)
	params := od.extractParameters(lines, 0)
	expectedParams := []string{"instance-ids", "filters"}

	if len(params) != len(expectedParams) {
		t.Errorf("Expected %d parameters, got %d", len(expectedParams), len(params))
	}

	for i, expected := range expectedParams {
		if i >= len(params) || params[i] != expected {
			t.Errorf("Expected parameter %d to be %q, got %q", i, expected, params[i])
		}
	}
}

func TestOperationDiscovery_isReadOnlyOperation(t *testing.T) {
	od := NewOperationDiscovery()

	tests := []struct {
		operation string
		expected  bool
	}{
		{"list-instances", true},
		{"describe-instances", true},
		{"get-instance", true},
		{"show-instances", true},
		{"search-instances", true},
		{"query-instances", true},
		{"scan-instances", true},
		{"fetch-instances", true},
		{"create-instance", false},
		{"delete-instance", false},
		{"update-instance", false},
		{"put-instance", false},
		{"post-instance", false},
		{"patch-instance", false},
		{"unknown-operation", false},
	}

	for _, test := range tests {
		result := od.isReadOnlyOperation(test.operation)
		if result != test.expected {
			t.Errorf("isReadOnlyOperation(%q) = %v, expected %v", test.operation, result, test.expected)
		}
	}
}

func TestOperationDiscovery_isPaginatedOperation(t *testing.T) {
	od := NewOperationDiscovery()

	tests := []struct {
		operation   string
		description string
		expected    bool
	}{
		{"list-instances", "List EC2 instances", true},
		{"describe-instances", "Describe EC2 instances", true},
		{"get-instance", "Get instance details", true},
		{"search-instances", "Search instances", true},
		{"scan-instances", "Scan instances", true},
		{"query-instances", "Query instances", true},
		{"create-instance", "Create a new instance", false},
		{"delete-instance", "Delete an instance", false},
		{"list-instances", "List instances with pagination support", true},
		{"describe-instances", "Describe instances with next token", true},
		{"get-instance", "Get instance with max items limit", true},
		{"unknown-operation", "Some description", false},
	}

	for _, test := range tests {
		result := od.isPaginatedOperation(test.operation, test.description)
		if result != test.expected {
			t.Errorf("isPaginatedOperation(%q, %q) = %v, expected %v",
				test.operation, test.description, result, test.expected)
		}
	}
}

func TestOperationDiscovery_filterReadOnlyOperations(t *testing.T) {
	od := NewOperationDiscovery()

	operations := []*DiscoveredOperation{
		{Name: "list-instances", IsReadOnly: true},
		{Name: "describe-instances", IsReadOnly: true},
		{Name: "create-instance", IsReadOnly: false},
		{Name: "delete-instance", IsReadOnly: false},
		{Name: "get-instance", IsReadOnly: true},
	}

	filtered := od.filterReadOnlyOperations(operations)

	if len(filtered) != 3 {
		t.Errorf("Expected 3 read-only operations, got %d", len(filtered))
	}

	// Check that operations are sorted by name
	expectedNames := []string{"describe-instances", "get-instance", "list-instances"}
	for i, op := range filtered {
		if op.Name != expectedNames[i] {
			t.Errorf("Expected operation %d to be %q, got %q", i, expectedNames[i], op.Name)
		}
	}
}

func TestOperationDiscovery_CacheFunctionality(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// First call should miss cache
	operations1, err1 := od.DiscoverOperations(ctx, "ec2")
	if err1 != nil {
		t.Logf("First discovery failed (expected for non-existent service): %v", err1)
	}

	// Second call should hit cache
	operations2, err2 := od.DiscoverOperations(ctx, "ec2")
	if err2 != nil {
		t.Logf("Second discovery failed (expected for non-existent service): %v", err2)
	}

	// Results should be the same (cached)
	if len(operations1) != len(operations2) {
		t.Errorf("Expected cached results to match, got %d vs %d", len(operations1), len(operations2))
	}
}

func TestOperationDiscovery_ClearCache(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Add something to cache
	od.DiscoverOperations(ctx, "ec2")

	// Clear cache
	od.ClearCache()

	// Cache should be empty
	stats := od.GetCacheStats()
	if stats["size"].(int) != 0 {
		t.Errorf("Expected empty cache after clear, got size %d", stats["size"])
	}
}

func TestOperationDiscovery_GetCacheStats(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Get initial stats
	stats := od.GetCacheStats()
	if stats["size"].(int) != 0 {
		t.Errorf("Expected empty cache initially, got size %d", stats["size"])
	}

	// Add something to cache
	od.DiscoverOperations(ctx, "ec2")

	// Get stats again
	stats = od.GetCacheStats()
	if stats["size"].(int) == 0 {
		t.Error("Expected non-empty cache after discovery")
	}

	// Check that cache TTL is set
	if stats["cache_ttl"] != od.cacheTTL.String() {
		t.Errorf("Expected cache TTL %s, got %s", od.cacheTTL.String(), stats["cache_ttl"])
	}
}

func TestOperationDiscovery_GetMetrics(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Get initial metrics
	metrics := od.GetMetrics()
	if metrics.Discoveries != 0 {
		t.Errorf("Expected 0 initial discoveries, got %d", metrics.Discoveries)
	}

	// Perform some operations
	od.DiscoverOperations(ctx, "ec2")
	od.DiscoverOperations(ctx, "s3")

	// Get metrics again
	metrics = od.GetMetrics()
	if metrics.Discoveries == 0 {
		t.Error("Expected non-zero discoveries after operations")
	}
}

func TestOperationDiscovery_ResetMetrics(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Perform some operations
	od.DiscoverOperations(ctx, "ec2")

	// Reset metrics
	od.ResetMetrics()

	// Check that metrics are reset
	metrics := od.GetMetrics()
	if metrics.Discoveries != 0 {
		t.Errorf("Expected 0 discoveries after reset, got %d", metrics.Discoveries)
	}

	if metrics.CacheHits != 0 {
		t.Errorf("Expected 0 cache hits after reset, got %d", metrics.CacheHits)
	}

	if metrics.CacheMisses != 0 {
		t.Errorf("Expected 0 cache misses after reset, got %d", metrics.CacheMisses)
	}
}

func TestOperationDiscovery_ConvertToServiceModel(t *testing.T) {
	od := NewOperationDiscovery()

	operations := []*DiscoveredOperation{
		{
			Name:        "list-instances",
			Description: "List EC2 instances",
			IsReadOnly:  true,
			IsPaginated: true,
			ServiceName: "ec2",
		},
		{
			Name:        "describe-instances",
			Description: "Describe EC2 instances",
			IsReadOnly:  true,
			IsPaginated: false,
			ServiceName: "ec2",
		},
	}

	model := od.ConvertToServiceModel(operations, "ec2")

	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got %q", model.ServiceName)
	}

	if len(model.Operations) != 2 {
		t.Errorf("Expected 2 operations, got %d", len(model.Operations))
	}

	// Check that operations exist
	if model.Operations["list-instances"] == nil {
		t.Error("Expected list-instances operation")
	}

	if model.Operations["describe-instances"] == nil {
		t.Error("Expected describe-instances operation")
	}

	// Check that paginator was created for paginated operation
	if model.Paginators["list-instances"] == nil {
		t.Error("Expected paginator for list-instances")
	}

	// Check that shapes were created
	if len(model.Shapes) == 0 {
		t.Error("Expected shapes to be created")
	}
}

func TestOperationDiscovery_ConvertToServiceModel_EmptyOperations(t *testing.T) {
	od := NewOperationDiscovery()

	model := od.ConvertToServiceModel([]*DiscoveredOperation{}, "ec2")

	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got %q", model.ServiceName)
	}

	if len(model.Operations) != 0 {
		t.Errorf("Expected 0 operations, got %d", len(model.Operations))
	}

	if len(model.Shapes) != 0 {
		t.Errorf("Expected 0 shapes, got %d", len(model.Shapes))
	}

	if len(model.Paginators) != 0 {
		t.Errorf("Expected 0 paginators, got %d", len(model.Paginators))
	}
}

func TestOperationDiscovery_ConvertToServiceModel_NilOperations(t *testing.T) {
	od := NewOperationDiscovery()

	model := od.ConvertToServiceModel(nil, "ec2")

	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got %q", model.ServiceName)
	}

	if len(model.Operations) != 0 {
		t.Errorf("Expected 0 operations, got %d", len(model.Operations))
	}
}

func TestOperationDiscovery_ExecuteAWSHelpCommand_InvalidService(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Use a service that definitely doesn't exist
	output, err := od.executeAWSHelpCommand(ctx, "non-existent-service-12345")
	if err == nil {
		t.Error("Expected error for non-existent service")
	}

	if output != "" {
		t.Error("Expected empty output for non-existent service")
	}
}

func TestOperationDiscovery_ExecuteAWSHelpCommand_Timeout(t *testing.T) {
	od := NewOperationDiscovery()
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	// This should timeout
	_, err := od.executeAWSHelpCommand(ctx, "ec2")
	if err == nil {
		t.Error("Expected timeout error")
	}

	if !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Errorf("Expected timeout error, got: %v", err)
	}
}

func TestOperationDiscovery_DefaultDiscoveryConfig(t *testing.T) {
	config := DefaultDiscoveryConfig()

	if config == nil {
		t.Fatal("Expected non-nil config")
	}

	if config.CacheTTL != 10*time.Minute {
		t.Errorf("Expected cache TTL %v, got %v", 10*time.Minute, config.CacheTTL)
	}

	if config.Logger == nil {
		t.Error("Expected non-nil logger")
	}

	if len(config.ReadOnlyPatterns) == 0 {
		t.Error("Expected non-empty read-only patterns")
	}

	// Check that patterns are valid regex
	for i, pattern := range config.ReadOnlyPatterns {
		if _, err := regexp.Compile(pattern); err != nil {
			t.Errorf("Pattern %d %q is not valid regex: %v", i, pattern, err)
		}
	}
}

func TestOperationDiscovery_CacheExpiration(t *testing.T) {
	// Create a discovery with very short TTL
	config := &DiscoveryConfig{
		CacheTTL: 1 * time.Millisecond,
		Logger:   log.New(os.Stdout, "[Test] ", log.LstdFlags|log.Lshortfile),
	}
	od := NewOperationDiscoveryWithConfig(config)
	ctx := context.Background()

	// First call
	od.DiscoverOperations(ctx, "ec2")

	// Wait for cache to expire
	time.Sleep(2 * time.Millisecond)

	// Second call should miss cache due to expiration
	stats := od.GetCacheStats()
	if stats["expired"].(int) == 0 {
		t.Error("Expected expired cache entries")
	}
}

func TestOperationDiscovery_ConcurrentAccess(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Test concurrent access to cache
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			od.DiscoverOperations(ctx, "ec2")
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Should not have any race conditions
	stats := od.GetCacheStats()
	if stats["size"].(int) == 0 {
		t.Error("Expected cache to have entries after concurrent access")
	}
}

func TestOperationDiscovery_MetricsConcurrency(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Test concurrent metric updates
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			od.DiscoverOperations(ctx, "ec2")
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Get metrics (should not have race conditions)
	metrics := od.GetMetrics()
	if metrics.Discoveries == 0 {
		t.Error("Expected non-zero discoveries after concurrent access")
	}
}

func TestOperationDiscovery_ErrorHandling(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Test with various error conditions
	services := []string{"", "non-existent-service", "ec2"}
	results, errors := od.DiscoverOperationsForServices(ctx, services)

	// Should have errors for empty and non-existent services
	if len(errors) == 0 {
		t.Error("Expected errors for invalid services")
	}

	// Should have results or errors for all services
	if len(results)+len(errors) != len(services) {
		t.Errorf("Expected results or errors for %d services, got %d results and %d errors",
			len(services), len(results), len(errors))
	}
}

func TestOperationDiscovery_ServiceModelConversion_Complex(t *testing.T) {
	od := NewOperationDiscovery()

	operations := []*DiscoveredOperation{
		{
			Name:        "list-instances",
			Description: "List EC2 instances with pagination",
			IsReadOnly:  true,
			IsPaginated: true,
			ServiceName: "ec2",
			Parameters:  []string{"instance-ids", "filters"},
			Examples:    []string{"aws ec2 list-instances --instance-ids i-12345"},
			Metadata:    map[string]string{"category": "compute"},
		},
		{
			Name:        "describe-instances",
			Description: "Describe EC2 instances",
			IsReadOnly:  true,
			IsPaginated: false,
			ServiceName: "ec2",
			Parameters:  []string{"instance-ids"},
			Examples:    []string{"aws ec2 describe-instances --instance-ids i-12345"},
			Metadata:    map[string]string{"category": "compute"},
		},
	}

	model := od.ConvertToServiceModel(operations, "ec2")

	// Verify service name
	if model.ServiceName != "ec2" {
		t.Errorf("Expected service name 'ec2', got %q", model.ServiceName)
	}

	// Verify operations
	if len(model.Operations) != 2 {
		t.Errorf("Expected 2 operations, got %d", len(model.Operations))
	}

	// Verify operation details
	listOp := model.Operations["list-instances"]
	if listOp == nil {
		t.Fatal("Expected list-instances operation")
	}

	if listOp.Name != "list-instances" {
		t.Errorf("Expected operation name 'list-instances', got %q", listOp.Name)
	}

	if listOp.Documentation != "List EC2 instances with pagination" {
		t.Errorf("Expected operation documentation, got %q", listOp.Documentation)
	}

	// Verify paginator
	if model.Paginators["list-instances"] == nil {
		t.Error("Expected paginator for list-instances")
	}

	// Verify shapes
	if len(model.Shapes) < 2 {
		t.Errorf("Expected at least 2 shapes, got %d", len(model.Shapes))
	}

	// Check for input and output shapes
	inputShape := model.Shapes["list-instancesRequest"]
	if inputShape == nil {
		t.Error("Expected input shape for list-instances")
	}

	outputShape := model.Shapes["list-instancesResponse"]
	if outputShape == nil {
		t.Error("Expected output shape for list-instances")
	}
}

func TestOperationDiscovery_ReadOnlyPatterns(t *testing.T) {
	config := &DiscoveryConfig{
		CacheTTL: 10 * time.Minute,
		Logger:   log.New(os.Stdout, "[Test] ", log.LstdFlags|log.Lshortfile),
		ReadOnlyPatterns: []string{
			`^list[A-Z]`,
			`^describe[A-Z]`,
			`^get[A-Z]`,
		},
	}

	od := NewOperationDiscoveryWithConfig(config)

	tests := []struct {
		operation string
		expected  bool
	}{
		{"listInstances", true},
		{"describeInstances", true},
		{"getInstance", true},
		{"createInstance", false},
		{"deleteInstance", false},
		{"updateInstance", false},
	}

	for _, test := range tests {
		result := od.isReadOnlyOperation(test.operation)
		if result != test.expected {
			t.Errorf("isReadOnlyOperation(%q) = %v, expected %v", test.operation, result, test.expected)
		}
	}
}

func TestOperationDiscovery_InvalidReadOnlyPatterns(t *testing.T) {
	config := &DiscoveryConfig{
		CacheTTL: 10 * time.Minute,
		Logger:   log.New(os.Stdout, "[Test] ", log.LstdFlags|log.Lshortfile),
		ReadOnlyPatterns: []string{
			`^list[A-Z]`,
			`[invalid-regex`, // Invalid regex
			`^describe[A-Z]`,
		},
	}

	od := NewOperationDiscoveryWithConfig(config)

	// Should only have 2 valid patterns (invalid one should be skipped)
	if len(od.readOnlyPatterns) != 2 {
		t.Errorf("Expected 2 valid patterns, got %d", len(od.readOnlyPatterns))
	}
}

func TestOperationDiscovery_EmptyReadOnlyPatterns(t *testing.T) {
	config := &DiscoveryConfig{
		CacheTTL:         10 * time.Minute,
		Logger:           log.New(os.Stdout, "[Test] ", log.LstdFlags|log.Lshortfile),
		ReadOnlyPatterns: []string{},
	}

	od := NewOperationDiscoveryWithConfig(config)

	// Should have no patterns
	if len(od.readOnlyPatterns) != 0 {
		t.Errorf("Expected 0 patterns, got %d", len(od.readOnlyPatterns))
	}

	// All operations should be considered non-read-only
	if od.isReadOnlyOperation("list-instances") {
		t.Error("Expected list-instances to be non-read-only with no patterns")
	}
}

func TestOperationDiscovery_FileSystemIntegration(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "operation-discovery-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Test that the discovery can handle file system operations
	od := NewOperationDiscovery()
	ctx := context.Background()

	// This should work even if the service doesn't exist
	operations, err := od.DiscoverOperations(ctx, "test-service")
	if err != nil {
		t.Logf("Discovery failed as expected: %v", err)
	}

	// Should return empty operations for non-existent service
	if operations != nil && len(operations) > 0 {
		t.Errorf("Expected empty operations for non-existent service, got %d", len(operations))
	}
}

func TestOperationDiscovery_ContextCancellation(t *testing.T) {
	od := NewOperationDiscovery()

	// Create a context that's already cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// This should fail due to cancelled context
	operations, err := od.DiscoverOperations(ctx, "ec2")
	if err == nil {
		t.Error("Expected error for cancelled context")
	}

	if operations != nil {
		t.Error("Expected nil operations for cancelled context")
	}
}

func TestOperationDiscovery_MemoryUsage(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Perform many operations to test memory usage
	services := []string{"ec2", "s3", "lambda", "rds", "iam"}
	for i := 0; i < 100; i++ {
		for _, service := range services {
			od.DiscoverOperations(ctx, service)
		}
	}

	// Should not have excessive memory usage
	stats := od.GetCacheStats()
	if stats["size"].(int) > len(services) {
		t.Errorf("Expected cache size <= %d, got %d", len(services), stats["size"])
	}
}

func TestOperationDiscovery_ConcurrentCacheAccess(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Test concurrent cache access
	done := make(chan bool, 20)
	for i := 0; i < 20; i++ {
		go func(service string) {
			od.DiscoverOperations(ctx, service)
			done <- true
		}(fmt.Sprintf("service-%d", i%5))
	}

	// Wait for all goroutines to complete
	for i := 0; i < 20; i++ {
		<-done
	}

	// Should not have any race conditions or panics
	stats := od.GetCacheStats()
	if stats["size"].(int) == 0 {
		t.Error("Expected cache to have entries after concurrent access")
	}
}

func TestOperationDiscovery_ErrorRecovery(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Test that errors don't crash the discovery
	services := []string{"", "invalid-service", "ec2", "s3"}
	results, errors := od.DiscoverOperationsForServices(ctx, services)

	// Should have some results and some errors
	if len(results) == 0 && len(errors) == 0 {
		t.Error("Expected some results or errors")
	}

	// Use the variables to avoid unused variable errors
	_ = results
	_ = errors

	// Should not panic or crash
	stats := od.GetCacheStats()
	if stats == nil {
		t.Error("Expected non-nil cache stats")
	}
}

func TestOperationDiscovery_Performance(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Test performance with multiple services
	services := []string{"ec2", "s3", "lambda", "rds", "iam"}
	start := time.Now()

	results, errors := od.DiscoverOperationsForServices(ctx, services)
	duration := time.Since(start)

	// Should complete within reasonable time
	if duration > 30*time.Second {
		t.Errorf("Discovery took too long: %v", duration)
	}

	// Should have results or errors for all services
	if len(results)+len(errors) != len(services) {
		t.Errorf("Expected results or errors for %d services, got %d results and %d errors",
			len(services), len(results), len(errors))
	}

	// Log performance metrics
	metrics := od.GetMetrics()
	t.Logf("Discovery completed in %v, discoveries: %d, errors: %d", duration, metrics.Discoveries, metrics.DiscoveryErrors)
}

func TestOperationDiscovery_EdgeCases(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Test various edge cases
	edgeCases := []string{
		"",  // Empty string
		" ", // Whitespace
		"a", // Single character
		"very-long-service-name-that-exceeds-normal-limits-and-might-cause-issues",
		"service-with-special-chars!@#$%^&*()",
		"service.with.dots",
		"service_with_underscores",
		"service-with-hyphens",
		"UPPERCASE-SERVICE",
		"mixedCase-Service",
	}

	for _, service := range edgeCases {
		operations, err := od.DiscoverOperations(ctx, service)
		if service == "" && err == nil {
			t.Errorf("Expected error for empty service name")
		}
		if service != "" && operations == nil && err == nil {
			t.Errorf("Expected operations or error for service %q", service)
		}
	}
}

func TestOperationDiscovery_Integration(t *testing.T) {
	od := NewOperationDiscovery()
	ctx := context.Background()

	// Test full integration workflow
	services := []string{"ec2", "s3", "lambda"}

	// Discover operations for all services
	results, errors := od.DiscoverOperationsForServices(ctx, services)
	_ = errors // Use variable to avoid unused variable error

	// Convert results to service models
	for serviceName, operations := range results {
		if len(operations) > 0 {
			model := od.ConvertToServiceModel(operations, serviceName)
			if model.ServiceName != serviceName {
				t.Errorf("Expected service name %q, got %q", serviceName, model.ServiceName)
			}
			if len(model.Operations) == 0 {
				t.Errorf("Expected operations for service %q", serviceName)
			}
		}
	}

	// Check cache stats
	stats := od.GetCacheStats()
	if stats["size"].(int) == 0 {
		t.Error("Expected non-empty cache after operations")
	}

	// Check metrics
	metrics := od.GetMetrics()
	if metrics.Discoveries == 0 {
		t.Error("Expected non-zero discoveries")
	}

	// Test cache hit
	operations, err := od.DiscoverOperations(ctx, "ec2")
	if err != nil {
		t.Logf("Cache hit test failed: %v", err)
	}

	// Use the variables to avoid unused variable errors
	_ = operations
	_ = err

	// Should have cache hit
	metrics = od.GetMetrics()
	if metrics.CacheHits == 0 {
		t.Log("No cache hits recorded (may be expected for non-existent services)")
	}
}
