// Package runtime provides service discovery and registry functionality.
// This package handles finding available AWS services and their listable operations
// with comprehensive service support, intelligent discovery, and enhanced caching.
package runtime

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

// Registry manages AWS service discovery and caching with comprehensive service support.
type Registry struct {
	loader           *models.Loader
	executor         *awscli.Executor
	serviceDiscovery *awscli.ServiceDiscovery
	cache            map[string]*models.ServiceModel
	cacheTime        map[string]time.Time
	serviceCache     map[string]*awscli.ServiceInfo
	serviceCacheTime map[string]time.Time
	mutex            sync.RWMutex
	ttl              time.Duration
	logger           *log.Logger
	metrics          *RegistryMetrics
	testMode         bool
}

// RegistryMetrics tracks performance metrics for the registry.
type RegistryMetrics struct {
	ServiceLookups     int64
	CacheHits          int64
	CacheMisses        int64
	ServiceDiscoveries int64
	BulkDiscoveries    int64
	AvailabilityChecks int64
	TotalLookupTime    time.Duration
	AverageLookupTime  time.Duration
	mutex              sync.RWMutex
}

// NewRegistry creates a new service registry with the specified TTL.
func NewRegistry(ttl time.Duration) *Registry {
	return &Registry{
		loader:           models.NewLoader(),
		executor:         awscli.NewExecutor(30 * time.Second),
		serviceDiscovery: awscli.NewServiceDiscovery(),
		cache:            make(map[string]*models.ServiceModel),
		cacheTime:        make(map[string]time.Time),
		serviceCache:     make(map[string]*awscli.ServiceInfo),
		serviceCacheTime: make(map[string]time.Time),
		ttl:              ttl,
		logger:           log.New(log.Writer(), "[Registry] ", log.LstdFlags|log.Lshortfile),
		metrics:          &RegistryMetrics{},
		testMode:         false,
	}
}

// NewTestRegistry creates a new service registry optimized for testing.
func NewTestRegistry(ttl time.Duration) *Registry {
	registry := NewRegistry(ttl)
	registry.testMode = true
	// Use a shorter timeout for testing
	registry.executor = awscli.NewExecutor(5 * time.Second)
	return registry
}

// GetAvailableServices returns a list of available AWS services with comprehensive discovery.
func (r *Registry) GetAvailableServices(ctx context.Context) ([]string, error) {
	startTime := time.Now()
	defer func() {
		r.updateMetrics(time.Since(startTime), false, false)
	}()

	r.logger.Printf("Discovering available AWS services...")

	// In test mode, use a more efficient approach
	if r.testMode {
		// For testing, use a smaller set of common services
		commonServices := []string{"ec2", "s3", "lambda", "iam", "ssm", "rds", "dynamodb", "cloudwatch"}
		r.logger.Printf("Test mode: using %d common services", len(commonServices))
		return commonServices, nil
	}

	// Use comprehensive service discovery
	services, err := r.serviceDiscovery.DiscoverServicesWithReadOnly(ctx)
	if err != nil {
		r.logger.Printf("Failed to discover services with read-only operations: %v", err)
		// Fallback to basic discovery
		services, err = r.executor.GetAvailableServices(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to discover services: %w", err)
		}
	}

	r.logger.Printf("Discovered %d services with read-only operations", len(services))
	return services, nil
}

// GetServiceModel loads a service model with enhanced caching and metrics.
func (r *Registry) GetServiceModel(ctx context.Context, serviceName string) (*models.ServiceModel, error) {
	startTime := time.Now()
	defer func() {
		r.updateMetrics(time.Since(startTime), false, false)
	}()

	r.mutex.RLock()
	if model, exists := r.cache[serviceName]; exists {
		if time.Since(r.cacheTime[serviceName]) < r.ttl {
			r.mutex.RUnlock()
			r.updateCacheMetrics(true)
			r.logger.Printf("Cache hit for service model: %s", serviceName)
			return model, nil
		}
	}
	r.mutex.RUnlock()

	r.updateCacheMetrics(false)
	r.logger.Printf("Loading service model: %s", serviceName)

	// In test mode, return a mock model for common services
	if r.testMode {
		model := r.getMockServiceModel(serviceName)
		if model != nil {
			// Cache the mock model
			r.mutex.Lock()
			r.cache[serviceName] = model
			r.cacheTime[serviceName] = time.Now()
			r.mutex.Unlock()
			r.logger.Printf("Test mode: returning mock service model for: %s", serviceName)
			return model, nil
		}
	}

	// Load model from loader
	model, err := r.loader.LoadServiceModel(ctx, serviceName)
	if err != nil {
		r.logger.Printf("Failed to load service model %s: %v", serviceName, err)
		return nil, fmt.Errorf("failed to load service model: %w", err)
	}

	// Cache the model
	r.mutex.Lock()
	r.cache[serviceName] = model
	r.cacheTime[serviceName] = time.Now()
	r.mutex.Unlock()

	r.logger.Printf("Successfully loaded and cached service model: %s", serviceName)
	return model, nil
}

// getMockServiceModel returns a mock service model for testing.
func (r *Registry) getMockServiceModel(serviceName string) *models.ServiceModel {
	// Return mock models for common services in test mode
	switch serviceName {
	case "ec2", "s3", "lambda", "iam", "ssm", "rds", "dynamodb", "cloudwatch":
		operations := make(map[string]*models.Operation)
		for _, op := range r.getMockOperations(serviceName) {
			operations[op.Name] = op
		}
		return &models.ServiceModel{
			ServiceName: serviceName,
			Operations:  operations,
			Shapes:      make(map[string]*models.Shape),
			Paginators:  make(map[string]*models.Paginator),
			Metadata:    make(map[string]interface{}),
		}
	default:
		return nil
	}
}

// getMockServiceInfo returns a mock service info for testing.
func (r *Registry) getMockServiceInfo(serviceName string) *awscli.ServiceInfo {
	// Return mock service info for common services in test mode
	switch serviceName {
	case "ec2", "s3", "lambda", "iam", "ssm", "rds", "dynamodb", "cloudwatch":
		return &awscli.ServiceInfo{
			Name:        serviceName,
			HasReadOnly: true,
			Description: fmt.Sprintf("Mock %s service for testing", serviceName),
		}
	default:
		return nil
	}
}

// GetListableOperations returns all read-only operations for a service with enhanced metrics.
func (r *Registry) GetListableOperations(ctx context.Context, serviceName string) ([]*models.Operation, error) {
	startTime := time.Now()
	defer func() {
		r.updateMetrics(time.Since(startTime), false, false)
	}()

	r.logger.Printf("Getting listable operations for service: %s", serviceName)

	// In test mode, return mock operations for common services
	if r.testMode {
		mockOps := r.getMockOperations(serviceName)
		r.logger.Printf("Test mode: returning %d mock operations for service: %s", len(mockOps), serviceName)
		return mockOps, nil
	}

	model, err := r.GetServiceModel(ctx, serviceName)
	if err != nil {
		r.logger.Printf("Failed to get service model for %s: %v", serviceName, err)
		return nil, err
	}

	operations := model.FindListableOperations()
	r.logger.Printf("Found %d listable operations for service: %s", len(operations), serviceName)

	return operations, nil
}

// getMockOperations returns mock operations for testing.
func (r *Registry) getMockOperations(serviceName string) []*models.Operation {
	// Return mock operations for common services in test mode
	switch serviceName {
	case "ec2":
		return []*models.Operation{
			{Name: "DescribeInstances", Input: &models.Shape{Type: "structure"}, Output: &models.Shape{Type: "structure"}},
			{Name: "DescribeVolumes", Input: &models.Shape{Type: "structure"}, Output: &models.Shape{Type: "structure"}},
		}
	case "s3":
		return []*models.Operation{
			{Name: "ListBuckets", Input: &models.Shape{Type: "structure"}, Output: &models.Shape{Type: "structure"}},
			{Name: "ListObjects", Input: &models.Shape{Type: "structure"}, Output: &models.Shape{Type: "structure"}},
		}
	case "lambda":
		return []*models.Operation{
			{Name: "ListFunctions", Input: &models.Shape{Type: "structure"}, Output: &models.Shape{Type: "structure"}},
		}
	case "iam":
		return []*models.Operation{
			{Name: "ListUsers", Input: &models.Shape{Type: "structure"}, Output: &models.Shape{Type: "structure"}},
			{Name: "ListRoles", Input: &models.Shape{Type: "structure"}, Output: &models.Shape{Type: "structure"}},
		}
	case "ssm":
		return []*models.Operation{
			{Name: "DescribeParameters", Input: &models.Shape{Type: "structure"}, Output: &models.Shape{Type: "structure"}},
		}
	default:
		return []*models.Operation{}
	}
}

// GetOperation returns a specific operation for a service.
func (r *Registry) GetOperation(ctx context.Context, serviceName, operationName string) (*models.Operation, error) {
	model, err := r.GetServiceModel(ctx, serviceName)
	if err != nil {
		return nil, err
	}

	operation := model.GetOperation(operationName)
	if operation == nil {
		return nil, fmt.Errorf("operation not found: %s.%s", serviceName, operationName)
	}

	return operation, nil
}

// GetPaginator returns pagination information for an operation.
func (r *Registry) GetPaginator(ctx context.Context, serviceName, operationName string) (*models.Paginator, error) {
	model, err := r.GetServiceModel(ctx, serviceName)
	if err != nil {
		return nil, err
	}

	paginator := model.GetPaginator(operationName)
	if paginator == nil {
		return nil, fmt.Errorf("paginator not found: %s.%s", serviceName, operationName)
	}

	return paginator, nil
}

// ClearCache clears the service model cache (legacy method for backward compatibility).
func (r *Registry) ClearCache() {
	r.ClearAllCaches()
}

// GetCacheStats returns cache statistics (legacy method for backward compatibility).
func (r *Registry) GetCacheStats() map[string]interface{} {
	return r.GetEnhancedCacheStats()
}

// getCachedServiceNames returns a list of cached service names.
func (r *Registry) getCachedServiceNames() []string {
	services := make([]string, 0, len(r.cache))
	for serviceName := range r.cache {
		services = append(services, serviceName)
	}
	return services
}

// IsServiceAvailable checks if a service is available (legacy method for backward compatibility).
func (r *Registry) IsServiceAvailable(ctx context.Context, serviceName string) bool {
	// Use the enhanced version
	return r.IsServiceAvailableEnhanced(ctx, serviceName)
}

// RefreshService refreshes a service model in the cache.
func (r *Registry) RefreshService(ctx context.Context, serviceName string) error {
	r.mutex.Lock()
	delete(r.cache, serviceName)
	delete(r.cacheTime, serviceName)
	delete(r.serviceCache, serviceName)
	delete(r.serviceCacheTime, serviceName)
	r.mutex.Unlock()

	_, err := r.GetServiceModel(ctx, serviceName)
	return err
}

// GetServiceInfo returns detailed information about a service.
func (r *Registry) GetServiceInfo(ctx context.Context, serviceName string) (*awscli.ServiceInfo, error) {
	startTime := time.Now()
	defer func() {
		r.updateMetrics(time.Since(startTime), false, false)
	}()

	// Check cache first
	r.mutex.RLock()
	if info, exists := r.serviceCache[serviceName]; exists {
		if time.Since(r.serviceCacheTime[serviceName]) < r.ttl {
			r.mutex.RUnlock()
			r.updateCacheMetrics(true)
			return info, nil
		}
	}
	r.mutex.RUnlock()

	r.updateCacheMetrics(false)

	// In test mode, return a mock service info for common services
	if r.testMode {
		info := r.getMockServiceInfo(serviceName)
		if info != nil {
			// Cache the mock service info
			r.mutex.Lock()
			r.serviceCache[serviceName] = info
			r.serviceCacheTime[serviceName] = time.Now()
			r.mutex.Unlock()
			return info, nil
		}
	}

	// Get service info from discovery
	info, err := r.serviceDiscovery.DiscoverServiceInfo(ctx, serviceName)
	if err != nil {
		return nil, fmt.Errorf("failed to discover service info: %w", err)
	}

	// Cache the service info
	r.mutex.Lock()
	r.serviceCache[serviceName] = info
	r.serviceCacheTime[serviceName] = time.Now()
	r.mutex.Unlock()

	return info, nil
}

// BulkDiscoverServices discovers multiple services in parallel for better performance.
func (r *Registry) BulkDiscoverServices(ctx context.Context, serviceNames []string) (map[string]*awscli.ServiceInfo, error) {
	startTime := time.Now()
	defer func() {
		r.updateMetrics(time.Since(startTime), true, false)
	}()

	r.logger.Printf("Bulk discovering %d services...", len(serviceNames))

	results := make(map[string]*awscli.ServiceInfo)
	var wg sync.WaitGroup
	var mutex sync.Mutex
	var errors []error

	// Limit concurrent discoveries to avoid overwhelming the system
	semaphore := make(chan struct{}, 10)
	defer close(semaphore)

	for _, serviceName := range serviceNames {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			info, err := r.GetServiceInfo(ctx, name)
			if err != nil {
				mutex.Lock()
				errors = append(errors, fmt.Errorf("failed to discover %s: %w", name, err))
				mutex.Unlock()
				return
			}

			mutex.Lock()
			results[name] = info
			mutex.Unlock()
		}(serviceName)
	}

	wg.Wait()

	if len(errors) > 0 {
		r.logger.Printf("Encountered %d errors during bulk discovery", len(errors))
		// Return partial results even if some services failed
	}

	r.logger.Printf("Bulk discovery completed: %d successful, %d failed", len(results), len(errors))
	return results, nil
}

// IsServiceAvailableEnhanced checks if a service is available with enhanced checking.
func (r *Registry) IsServiceAvailableEnhanced(ctx context.Context, serviceName string) bool {
	startTime := time.Now()
	defer func() {
		r.updateAvailabilityMetrics(time.Since(startTime))
	}()

	// First check if we have it in our service cache
	r.mutex.RLock()
	if info, exists := r.serviceCache[serviceName]; exists {
		if time.Since(r.serviceCacheTime[serviceName]) < r.ttl {
			r.mutex.RUnlock()
			return info.HasReadOnly
		}
	}
	r.mutex.RUnlock()

	// Try to get service info
	info, err := r.GetServiceInfo(ctx, serviceName)
	if err != nil {
		return false
	}

	return info.HasReadOnly
}

// GetServiceAvailabilityStatus returns detailed availability information for a service.
func (r *Registry) GetServiceAvailabilityStatus(ctx context.Context, serviceName string) (*ServiceAvailabilityStatus, error) {
	info, err := r.GetServiceInfo(ctx, serviceName)
	if err != nil {
		return &ServiceAvailabilityStatus{
			ServiceName: serviceName,
			Available:   false,
			Error:       err.Error(),
		}, nil
	}

	return &ServiceAvailabilityStatus{
		ServiceName: serviceName,
		Available:   info.HasReadOnly,
		ReadOnlyOps: len(info.ReadOnlyOps),
		TotalOps:    len(info.Operations),
		Description: info.Description,
		LastChecked: time.Now(),
	}, nil
}

// ServiceAvailabilityStatus contains detailed availability information for a service.
type ServiceAvailabilityStatus struct {
	ServiceName string    `json:"service_name"`
	Available   bool      `json:"available"`
	ReadOnlyOps int       `json:"read_only_operations"`
	TotalOps    int       `json:"total_operations"`
	Description string    `json:"description,omitempty"`
	Error       string    `json:"error,omitempty"`
	LastChecked time.Time `json:"last_checked"`
}

// GetEnhancedCacheStats returns comprehensive cache statistics.
func (r *Registry) GetEnhancedCacheStats() map[string]interface{} {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	now := time.Now()
	expiredModels := 0
	expiredServices := 0

	for _, cacheTime := range r.cacheTime {
		if now.Sub(cacheTime) > r.ttl {
			expiredModels++
		}
	}

	for _, cacheTime := range r.serviceCacheTime {
		if now.Sub(cacheTime) > r.ttl {
			expiredServices++
		}
	}

	return map[string]interface{}{
		"cached_models":    len(r.cache),
		"cached_services":  len(r.serviceCache),
		"expired_models":   expiredModels,
		"expired_services": expiredServices,
		"cache_ttl":        r.ttl.String(),
		"valid_models":     len(r.cache) - expiredModels,
		"valid_services":   len(r.serviceCache) - expiredServices,
		"service_names":    r.getCachedServiceNames(),
		"model_names":      r.getCachedModelNames(),
	}
}

// getCachedModelNames returns a list of cached model names.
func (r *Registry) getCachedModelNames() []string {
	models := make([]string, 0, len(r.cache))
	for modelName := range r.cache {
		models = append(models, modelName)
	}
	return models
}

// ClearAllCaches clears both model and service caches.
func (r *Registry) ClearAllCaches() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.cache = make(map[string]*models.ServiceModel)
	r.cacheTime = make(map[string]time.Time)
	r.serviceCache = make(map[string]*awscli.ServiceInfo)
	r.serviceCacheTime = make(map[string]time.Time)
}

// GetRegistryMetrics returns the current registry metrics.
func (r *Registry) GetRegistryMetrics() RegistryMetrics {
	r.metrics.mutex.RLock()
	defer r.metrics.mutex.RUnlock()

	// Return a copy to avoid race conditions
	return RegistryMetrics{
		ServiceLookups:     r.metrics.ServiceLookups,
		CacheHits:          r.metrics.CacheHits,
		CacheMisses:        r.metrics.CacheMisses,
		ServiceDiscoveries: r.metrics.ServiceDiscoveries,
		BulkDiscoveries:    r.metrics.BulkDiscoveries,
		AvailabilityChecks: r.metrics.AvailabilityChecks,
		TotalLookupTime:    r.metrics.TotalLookupTime,
		AverageLookupTime:  r.metrics.AverageLookupTime,
	}
}

// ResetMetrics resets all registry metrics.
func (r *Registry) ResetMetrics() {
	r.metrics.mutex.Lock()
	defer r.metrics.mutex.Unlock()

	r.metrics.ServiceLookups = 0
	r.metrics.CacheHits = 0
	r.metrics.CacheMisses = 0
	r.metrics.ServiceDiscoveries = 0
	r.metrics.BulkDiscoveries = 0
	r.metrics.AvailabilityChecks = 0
	r.metrics.TotalLookupTime = 0
	r.metrics.AverageLookupTime = 0
}

// updateMetrics updates the registry metrics.
func (r *Registry) updateMetrics(duration time.Duration, isBulk bool, isError bool) {
	r.metrics.mutex.Lock()
	defer r.metrics.mutex.Unlock()

	r.metrics.ServiceLookups++
	if isBulk {
		r.metrics.BulkDiscoveries++
	}
	r.metrics.TotalLookupTime += duration
	r.metrics.AverageLookupTime = r.metrics.TotalLookupTime / time.Duration(r.metrics.ServiceLookups)
}

// updateCacheMetrics updates the cache metrics.
func (r *Registry) updateCacheMetrics(isHit bool) {
	r.metrics.mutex.Lock()
	defer r.metrics.mutex.Unlock()

	if isHit {
		r.metrics.CacheHits++
	} else {
		r.metrics.CacheMisses++
	}
}

// updateAvailabilityMetrics updates the availability check metrics.
func (r *Registry) updateAvailabilityMetrics(duration time.Duration) {
	r.metrics.mutex.Lock()
	defer r.metrics.mutex.Unlock()

	r.metrics.AvailabilityChecks++
}
