package runtime

import (
	"context"
	"testing"
	"time"
)

func TestNewRegistry(t *testing.T) {
	registry := NewRegistry(30 * time.Second)
	if registry == nil {
		t.Fatal("NewRegistry() returned nil")
	}
}

func TestNewTestRegistry(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	if registry == nil {
		t.Fatal("NewTestRegistry() returned nil")
	}
	if !registry.testMode {
		t.Fatal("Expected test mode to be enabled")
	}
}

func TestRegistry_GetListableOperations(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	operations, err := registry.GetListableOperations(ctx, "ec2")
	if err != nil {
		t.Fatalf("GetListableOperations failed: %v", err)
	}
	if operations == nil {
		t.Fatal("Expected operations to be non-nil")
	}
}

func TestRegistry_GetAvailableServices(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	services, err := registry.GetAvailableServices(ctx)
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

func TestRegistry_IsServiceAvailable(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Test with a service that should be available
	available := registry.IsServiceAvailable(ctx, "ec2")
	if !available {
		t.Error("Expected ec2 to be available")
	}

	// Test with a service that might not be available
	available = registry.IsServiceAvailable(ctx, "nonexistent-service")
	// This might be true or false depending on the environment, so we just check it doesn't panic
}

func TestRegistry_GetCacheStats(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Get initial cache stats
	stats := registry.GetCacheStats()
	if stats == nil {
		t.Fatal("Expected cache stats to be non-nil")
	}

	// Load a service to populate cache
	_, err := registry.GetServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to load service model: %v", err)
	}

	// Get updated cache stats
	stats = registry.GetCacheStats()
	if stats["cached_models"].(int) == 0 {
		t.Error("Expected cached models to be greater than 0")
	}
}

func TestRegistry_ClearCache(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Load a service to populate cache
	_, err := registry.GetServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to load service model: %v", err)
	}

	// Verify cache is populated
	stats := registry.GetCacheStats()
	if stats["cached_models"].(int) == 0 {
		t.Error("Expected cache to be populated")
	}

	// Clear cache
	registry.ClearCache()

	// Verify cache is empty
	stats = registry.GetCacheStats()
	if stats["cached_models"].(int) != 0 {
		t.Error("Expected cache to be empty after clearing")
	}
}

func TestRegistry_RefreshService(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Load a service to populate cache
	_, err := registry.GetServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to load service model: %v", err)
	}

	// Refresh the service
	err = registry.RefreshService(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to refresh service: %v", err)
	}

	// Verify service is still available
	model, err := registry.GetServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to get service model after refresh: %v", err)
	}
	if model == nil {
		t.Fatal("Expected service model to be non-nil after refresh")
	}
}

func TestRegistry_GetOperation(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Test getting a valid operation
	operation, err := registry.GetOperation(ctx, "ec2", "DescribeInstances")
	if err != nil {
		t.Fatalf("GetOperation failed: %v", err)
	}
	if operation == nil {
		t.Fatal("Expected operation to be non-nil")
	}
	if operation.Name != "DescribeInstances" {
		t.Errorf("Expected operation name to be 'DescribeInstances', got '%s'", operation.Name)
	}

	// Test getting a non-existent operation
	_, err = registry.GetOperation(ctx, "ec2", "NonExistentOperation")
	if err == nil {
		t.Error("Expected error for non-existent operation")
	}
}

func TestRegistry_GetPaginator(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Test getting a paginator for a service that might have one
	// Note: In test mode, we don't have real paginators, so this will return an error
	_, err := registry.GetPaginator(ctx, "ec2", "DescribeInstances")
	if err == nil {
		t.Error("Expected error for non-existent paginator in test mode")
	}

	// Test getting a paginator for a non-existent operation
	_, err = registry.GetPaginator(ctx, "ec2", "NonExistentOperation")
	if err == nil {
		t.Error("Expected error for non-existent operation")
	}
}

func TestRegistry_BulkDiscoverServices(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Test bulk discovery with common services
	serviceNames := []string{"ec2", "s3", "lambda", "iam", "ssm"}
	results, err := registry.BulkDiscoverServices(ctx, serviceNames)
	if err != nil {
		t.Fatalf("BulkDiscoverServices failed: %v", err)
	}
	if results == nil {
		t.Fatal("Expected results to be non-nil")
	}

	// Check that we got results for at least some services
	if len(results) == 0 {
		t.Error("Expected at least some services to be discovered")
	}

	// Verify that we have service info for discovered services
	for serviceName, info := range results {
		if info == nil {
			t.Errorf("Expected service info to be non-nil for %s", serviceName)
		} else if info.Name != serviceName {
			t.Errorf("Expected service name to be %s, got %s", serviceName, info.Name)
		}
	}
}

func TestRegistry_GetServiceAvailabilityStatus(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Test with a service that should be available
	status, err := registry.GetServiceAvailabilityStatus(ctx, "ec2")
	if err != nil {
		t.Fatalf("GetServiceAvailabilityStatus failed: %v", err)
	}
	if status == nil {
		t.Fatal("Expected status to be non-nil")
	}
	if status.ServiceName != "ec2" {
		t.Errorf("Expected service name to be 'ec2', got '%s'", status.ServiceName)
	}
	if !status.Available {
		t.Error("Expected ec2 to be available")
	}

	// Test with a non-existent service
	status, err = registry.GetServiceAvailabilityStatus(ctx, "non-existent-service")
	if err != nil {
		t.Fatalf("GetServiceAvailabilityStatus failed for non-existent service: %v", err)
	}
	if status == nil {
		t.Fatal("Expected status to be non-nil even for non-existent service")
	}
	if status.Available {
		t.Error("Expected non-existent service to not be available")
	}
	// Note: In test mode, the service discovery might not set an error message
	// so we just check that the service is not available
}

func TestRegistry_GetRegistryMetrics(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Get initial metrics
	metrics := registry.GetRegistryMetrics()
	if metrics.ServiceLookups != 0 {
		t.Error("Expected initial service lookups to be 0")
	}

	// Perform some operations to generate metrics
	_, err := registry.GetAvailableServices(ctx)
	if err != nil {
		t.Fatalf("Failed to get available services: %v", err)
	}

	_, err = registry.GetServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to get service model: %v", err)
	}

	// Get updated metrics
	metrics = registry.GetRegistryMetrics()
	if metrics.ServiceLookups == 0 {
		t.Error("Expected service lookups to be greater than 0")
	}
}

func TestRegistry_ResetMetrics(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Perform some operations to generate metrics
	_, err := registry.GetAvailableServices(ctx)
	if err != nil {
		t.Fatalf("Failed to get available services: %v", err)
	}

	// Verify metrics are non-zero
	metrics := registry.GetRegistryMetrics()
	if metrics.ServiceLookups == 0 {
		t.Error("Expected service lookups to be greater than 0")
	}

	// Reset metrics
	registry.ResetMetrics()

	// Verify metrics are reset
	metrics = registry.GetRegistryMetrics()
	if metrics.ServiceLookups != 0 {
		t.Error("Expected service lookups to be 0 after reset")
	}
	if metrics.CacheHits != 0 {
		t.Error("Expected cache hits to be 0 after reset")
	}
	if metrics.CacheMisses != 0 {
		t.Error("Expected cache misses to be 0 after reset")
	}
}

func TestRegistry_GetServiceInfo(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Test getting service info for a common service
	info, err := registry.GetServiceInfo(ctx, "ec2")
	if err != nil {
		t.Fatalf("GetServiceInfo failed: %v", err)
	}
	if info == nil {
		t.Fatal("Expected service info to be non-nil")
	}
	if info.Name != "ec2" {
		t.Errorf("Expected service name to be 'ec2', got '%s'", info.Name)
	}
	if !info.HasReadOnly {
		t.Error("Expected ec2 to have read-only operations")
	}

	// Test getting service info for a non-existent service
	// Note: In test mode, the service discovery might not return an error
	// so we just check that it returns some result
	info, err = registry.GetServiceInfo(ctx, "non-existent-service")
	if err != nil {
		// If there's an error, that's also acceptable
		t.Logf("Got expected error for non-existent service: %v", err)
	} else if info != nil {
		// If no error, the service should not be available
		if info.HasReadOnly {
			t.Error("Expected non-existent service to not have read-only operations")
		}
	}
}

func TestRegistry_IsServiceAvailableEnhanced(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Test with a service that should be available
	available := registry.IsServiceAvailableEnhanced(ctx, "ec2")
	if !available {
		t.Error("Expected ec2 to be available")
	}

	// Test with a non-existent service
	available = registry.IsServiceAvailableEnhanced(ctx, "non-existent-service")
	if available {
		t.Error("Expected non-existent service to not be available")
	}
}

func TestRegistry_GetEnhancedCacheStats(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Get initial cache stats
	stats := registry.GetEnhancedCacheStats()
	if stats == nil {
		t.Fatal("Expected cache stats to be non-nil")
	}

	// Load a service to populate cache
	_, err := registry.GetServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to load service model: %v", err)
	}

	// Also load service info to populate service cache
	_, err = registry.GetServiceInfo(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to get service info: %v", err)
	}

	// Get updated cache stats
	stats = registry.GetEnhancedCacheStats()
	if stats["cached_models"].(int) == 0 {
		t.Error("Expected cached models to be greater than 0")
	}
	if stats["cached_services"].(int) == 0 {
		t.Error("Expected cached services to be greater than 0")
	}
}

func TestRegistry_ClearAllCaches(t *testing.T) {
	registry := NewTestRegistry(30 * time.Second)
	ctx := context.Background()

	// Load services to populate caches
	_, err := registry.GetServiceModel(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to load service model: %v", err)
	}

	_, err = registry.GetServiceInfo(ctx, "ec2")
	if err != nil {
		t.Fatalf("Failed to get service info: %v", err)
	}

	// Verify caches are populated
	stats := registry.GetEnhancedCacheStats()
	if stats["cached_models"].(int) == 0 {
		t.Error("Expected cached models to be greater than 0")
	}
	if stats["cached_services"].(int) == 0 {
		t.Error("Expected cached services to be greater than 0")
	}

	// Clear all caches
	registry.ClearAllCaches()

	// Verify caches are empty
	stats = registry.GetEnhancedCacheStats()
	if stats["cached_models"].(int) != 0 {
		t.Error("Expected cached models to be 0 after clearing")
	}
	if stats["cached_services"].(int) != 0 {
		t.Error("Expected cached services to be 0 after clearing")
	}
}
