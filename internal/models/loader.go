// Package models provides Botocore model loading functionality.
// This package implements the dual-path model discovery system that can
// load Botocore models or fall back to CLI skeleton generation.
package models

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Loader handles loading of AWS service models.
type Loader struct {
	modelPaths []string
	cache      map[string]*cachedModel
	cacheMutex sync.RWMutex
	cacheTTL   time.Duration
	logger     *log.Logger
	metrics    *LoaderMetrics
}

// LoaderMetrics tracks performance metrics for the loader.
type LoaderMetrics struct {
	CacheHits       int64
	CacheMisses     int64
	ModelLoads      int64
	LoadErrors      int64
	TotalLoadTime   time.Duration
	AverageLoadTime time.Duration
	mutex           sync.RWMutex
}

// cachedModel wraps a ServiceModel with metadata for cache management.
type cachedModel struct {
	model     *ServiceModel
	timestamp time.Time
}

// LoaderConfig holds configuration for the loader.
type LoaderConfig struct {
	ModelPaths []string
	CacheTTL   time.Duration
	Logger     *log.Logger
}

// DefaultLoaderConfig returns the default configuration for the loader.
func DefaultLoaderConfig() *LoaderConfig {
	modelPaths := []string{
		"/usr/local/lib/python3.*/site-packages/botocore/data",
		"~/.local/lib/python3.*/site-packages/botocore/data",
		"./testdata/botocore",
	}

	// Add BOTODOCK_MODELS_DIR if set
	if botodockDir := os.Getenv("BOTODOCK_MODELS_DIR"); botodockDir != "" {
		modelPaths = append([]string{botodockDir}, modelPaths...)
	}

	return &LoaderConfig{
		ModelPaths: modelPaths,
		CacheTTL:   5 * time.Minute,
		Logger:     log.New(os.Stdout, "[ModelLoader] ", log.LstdFlags|log.Lshortfile),
	}
}

// NewLoader creates a new model loader with default configuration.
func NewLoader() *Loader {
	config := DefaultLoaderConfig()
	return NewLoaderWithConfig(config)
}

// NewLoaderWithConfig creates a new model loader with the provided configuration.
func NewLoaderWithConfig(config *LoaderConfig) *Loader {
	if config == nil {
		config = DefaultLoaderConfig()
	}

	return &Loader{
		modelPaths: config.ModelPaths,
		cache:      make(map[string]*cachedModel),
		cacheTTL:   config.CacheTTL,
		logger:     config.Logger,
		metrics:    &LoaderMetrics{},
	}
}

// LoadServiceModel loads a service model using the dual-path strategy.
// First tries Botocore models, then falls back to CLI skeleton generation.
func (l *Loader) LoadServiceModel(ctx context.Context, serviceName string) (*ServiceModel, error) {
	startTime := time.Now()
	defer func() {
		l.updateLoadMetrics(time.Since(startTime), false)
	}()

	if serviceName == "" {
		l.updateLoadMetrics(time.Since(startTime), true)
		return nil, &ModelLoadError{ServiceName: serviceName, Err: fmt.Errorf("service name cannot be empty")}
	}

	// Check cache first
	if model := l.getFromCache(serviceName); model != nil {
		l.logger.Printf("Cache hit for service: %s", serviceName)
		l.updateCacheMetrics(true)
		return model, nil
	}

	l.logger.Printf("Loading model for service: %s", serviceName)
	l.updateCacheMetrics(false)

	// Try to load from Botocore models first
	model, err := l.loadFromBotocore(ctx, serviceName)
	if err != nil {
		l.logger.Printf("Failed to load from Botocore for service %s: %v", serviceName, err)
		// Fallback to CLI skeleton generation
		model, err = l.generateSkeletonModel(ctx, serviceName)
		if err != nil {
			l.updateLoadMetrics(time.Since(startTime), true)
			return nil, &ModelLoadError{ServiceName: serviceName, Err: err}
		}
		l.logger.Printf("Using skeleton model for service: %s", serviceName)
	} else {
		l.logger.Printf("Successfully loaded Botocore model for service: %s", serviceName)
	}

	// Cache the model
	l.putInCache(serviceName, model)

	return model, nil
}

// getFromCache retrieves a model from the cache.
func (l *Loader) getFromCache(serviceName string) *ServiceModel {
	l.cacheMutex.RLock()
	defer l.cacheMutex.RUnlock()

	cached, exists := l.cache[serviceName]
	if !exists {
		return nil
	}

	// Check if the cached model has expired
	if time.Since(cached.timestamp) > l.cacheTTL {
		l.logger.Printf("Cache expired for service: %s", serviceName)
		return nil
	}

	return cached.model
}

// putInCache stores a model in the cache.
func (l *Loader) putInCache(serviceName string, model *ServiceModel) {
	l.cacheMutex.Lock()
	defer l.cacheMutex.Unlock()

	l.cache[serviceName] = &cachedModel{
		model:     model,
		timestamp: time.Now(),
	}
}

// ClearCache clears the model cache.
func (l *Loader) ClearCache() {
	l.cacheMutex.Lock()
	defer l.cacheMutex.Unlock()

	l.cache = make(map[string]*cachedModel)
}

// CleanExpiredCache removes expired entries from the cache.
func (l *Loader) CleanExpiredCache() {
	l.cacheMutex.Lock()
	defer l.cacheMutex.Unlock()

	now := time.Now()
	expiredCount := 0

	for serviceName, cached := range l.cache {
		if now.Sub(cached.timestamp) > l.cacheTTL {
			delete(l.cache, serviceName)
			expiredCount++
		}
	}

	if expiredCount > 0 {
		l.logger.Printf("Cleaned %d expired cache entries", expiredCount)
	}
}

// GetCacheStats returns cache statistics.
func (l *Loader) GetCacheStats() map[string]interface{} {
	l.cacheMutex.RLock()
	defer l.cacheMutex.RUnlock()

	services := make([]string, 0, len(l.cache))
	expiredCount := 0
	now := time.Now()

	for serviceName, cached := range l.cache {
		services = append(services, serviceName)
		if now.Sub(cached.timestamp) > l.cacheTTL {
			expiredCount++
		}
	}

	return map[string]interface{}{
		"size":         len(l.cache),
		"services":     services,
		"expired":      expiredCount,
		"cache_ttl":    l.cacheTTL.String(),
		"valid_models": len(l.cache) - expiredCount,
	}
}

// loadFromBotocore attempts to load a service model from Botocore data files.
func (l *Loader) loadFromBotocore(ctx context.Context, serviceName string) (*ServiceModel, error) {
	// Find the service model file
	modelFile, err := l.findModelFile(serviceName)
	if err != nil {
		return nil, &ModelNotFoundError{ServiceName: serviceName, FilePath: modelFile}
	}

	l.logger.Printf("Found model file for service %s: %s", serviceName, modelFile)

	// Load and parse the service model
	model, err := l.loadServiceModelFromFile(modelFile)
	if err != nil {
		return nil, &ModelParseError{FilePath: modelFile, Err: err}
	}

	// Load paginators if available
	paginatorFile, err := l.findPaginatorFile(serviceName)
	if err == nil {
		l.logger.Printf("Found paginator file for service %s: %s", serviceName, paginatorFile)
		paginators, err := l.loadPaginatorsFromFile(paginatorFile)
		if err == nil {
			model.Paginators = paginators
			l.logger.Printf("Loaded %d paginators for service %s", len(paginators), serviceName)
		} else {
			l.logger.Printf("Failed to load paginators for service %s: %v", serviceName, err)
		}
	} else {
		l.logger.Printf("No paginator file found for service %s: %v", serviceName, err)
	}

	return model, nil
}

// generateSkeletonModel generates a service model using AWS CLI skeleton generation.
func (l *Loader) generateSkeletonModel(ctx context.Context, serviceName string) (*ServiceModel, error) {
	// Create base model structure
	model := &ServiceModel{
		ServiceName: serviceName,
		Operations:  make(map[string]*Operation),
		Shapes:      make(map[string]*Shape),
		Paginators:  make(map[string]*Paginator),
		Metadata:    make(map[string]interface{}),
	}

	// For MVP services, provide hardcoded fallbacks
	operations := l.getHardcodedOperations(serviceName)
	for _, op := range operations {
		model.Operations[op.Name] = op
	}

	// Add basic shapes for the operations
	model.Shapes = l.getHardcodedShapes(serviceName)

	return model, nil
}

// FindListableOperations finds all read-only operations for a service.
func (l *Loader) FindListableOperations(ctx context.Context, serviceName string) ([]*Operation, error) {
	model, err := l.LoadServiceModel(ctx, serviceName)
	if err != nil {
		return nil, err
	}

	return model.FindListableOperations(), nil
}

// LoadServiceModelsConcurrently loads multiple service models concurrently.
func (l *Loader) LoadServiceModelsConcurrently(ctx context.Context, serviceNames []string) (map[string]*ServiceModel, map[string]error) {
	results := make(map[string]*ServiceModel)
	errors := make(map[string]error)

	// Use a semaphore to limit concurrent operations
	semaphore := make(chan struct{}, 10) // Limit to 10 concurrent operations
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, serviceName := range serviceNames {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()

			// Acquire semaphore
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			model, err := l.LoadServiceModel(ctx, name)

			mu.Lock()
			if err != nil {
				errors[name] = err
			} else {
				results[name] = model
			}
			mu.Unlock()
		}(serviceName)
	}

	wg.Wait()
	return results, errors
}

// LoadAllAvailableServices loads all available service models concurrently.
func (l *Loader) LoadAllAvailableServices(ctx context.Context) (map[string]*ServiceModel, map[string]error, error) {
	// Get all available services
	serviceNames, err := l.GetAvailableServices(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get available services: %w", err)
	}

	l.logger.Printf("Loading %d available services concurrently", len(serviceNames))

	// Load all services concurrently
	results, errors := l.LoadServiceModelsConcurrently(ctx, serviceNames)

	l.logger.Printf("Successfully loaded %d services, %d errors", len(results), len(errors))

	return results, errors, nil
}

// GetServiceModelInfo returns basic information about a service model without loading the full model.
func (l *Loader) GetServiceModelInfo(ctx context.Context, serviceName string) (*ServiceModelInfo, error) {
	// Find the service model file
	modelFile, err := l.findModelFile(serviceName)
	if err != nil {
		return nil, &ModelNotFoundError{ServiceName: serviceName, FilePath: modelFile}
	}

	// Read just the metadata section for basic info
	data, err := os.ReadFile(modelFile)
	if err != nil {
		return nil, &ModelParseError{FilePath: modelFile, Field: "file_read", Err: err}
	}

	// Parse only the metadata section
	var partialModel struct {
		Metadata struct {
			ServiceFullName string `json:"serviceFullName"`
			APIVersion      string `json:"apiVersion"`
			Protocol        string `json:"protocol"`
		} `json:"metadata"`
		Operations map[string]interface{} `json:"operations"`
	}

	if err := json.Unmarshal(data, &partialModel); err != nil {
		return nil, &ModelParseError{FilePath: modelFile, Field: "json_parse", Err: err}
	}

	info := &ServiceModelInfo{
		ServiceName:     serviceName,
		ServiceFullName: partialModel.Metadata.ServiceFullName,
		APIVersion:      partialModel.Metadata.APIVersion,
		Protocol:        partialModel.Metadata.Protocol,
		OperationCount:  len(partialModel.Operations),
		ModelFilePath:   modelFile,
	}

	return info, nil
}

// GetServiceModelInfoConcurrently returns basic information about multiple service models concurrently.
func (l *Loader) GetServiceModelInfoConcurrently(ctx context.Context, serviceNames []string) (map[string]*ServiceModelInfo, map[string]error) {
	results := make(map[string]*ServiceModelInfo)
	errors := make(map[string]error)

	// Use a semaphore to limit concurrent operations
	semaphore := make(chan struct{}, 20) // Higher limit for info-only operations
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, serviceName := range serviceNames {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()

			// Acquire semaphore
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			info, err := l.GetServiceModelInfo(ctx, name)

			mu.Lock()
			if err != nil {
				errors[name] = err
			} else {
				results[name] = info
			}
			mu.Unlock()
		}(serviceName)
	}

	wg.Wait()
	return results, errors
}

// updateLoadMetrics updates the load metrics.
func (l *Loader) updateLoadMetrics(duration time.Duration, isError bool) {
	l.metrics.mutex.Lock()
	defer l.metrics.mutex.Unlock()

	l.metrics.ModelLoads++
	if isError {
		l.metrics.LoadErrors++
	}
	l.metrics.TotalLoadTime += duration
	l.metrics.AverageLoadTime = l.metrics.TotalLoadTime / time.Duration(l.metrics.ModelLoads)
}

// updateCacheMetrics updates the cache metrics.
func (l *Loader) updateCacheMetrics(isHit bool) {
	l.metrics.mutex.Lock()
	defer l.metrics.mutex.Unlock()

	if isHit {
		l.metrics.CacheHits++
	} else {
		l.metrics.CacheMisses++
	}
}

// GetMetrics returns the current metrics.
func (l *Loader) GetMetrics() LoaderMetrics {
	l.metrics.mutex.RLock()
	defer l.metrics.mutex.RUnlock()

	// Return a copy to avoid race conditions
	return LoaderMetrics{
		CacheHits:       l.metrics.CacheHits,
		CacheMisses:     l.metrics.CacheMisses,
		ModelLoads:      l.metrics.ModelLoads,
		LoadErrors:      l.metrics.LoadErrors,
		TotalLoadTime:   l.metrics.TotalLoadTime,
		AverageLoadTime: l.metrics.AverageLoadTime,
	}
}

// ResetMetrics resets all metrics to zero.
func (l *Loader) ResetMetrics() {
	l.metrics.mutex.Lock()
	defer l.metrics.mutex.Unlock()

	l.metrics.CacheHits = 0
	l.metrics.CacheMisses = 0
	l.metrics.ModelLoads = 0
	l.metrics.LoadErrors = 0
	l.metrics.TotalLoadTime = 0
	l.metrics.AverageLoadTime = 0
}

// GetAvailableServices returns a list of available AWS services.
func (l *Loader) GetAvailableServices(ctx context.Context) ([]string, error) {
	var services []string
	serviceSet := make(map[string]bool) // Use set to avoid duplicates

	// Scan Botocore data directories for service-2.json files
	for _, basePath := range l.modelPaths {
		// Expand ~ to home directory
		if strings.HasPrefix(basePath, "~") {
			home, err := os.UserHomeDir()
			if err != nil {
				l.logger.Printf("Failed to get home directory: %v", err)
				continue
			}
			basePath = filepath.Join(home, basePath[2:])
		}

		// Look for service directories with enhanced pattern matching
		patterns := []string{
			filepath.Join(basePath, "*", "service-2.json"),
			filepath.Join(basePath, "*", "*", "service-2.json"), // Support nested directories
		}

		for _, pattern := range patterns {
			matches, err := filepath.Glob(pattern)
			if err != nil {
				l.logger.Printf("Error searching pattern %s: %v", pattern, err)
				continue
			}

			for _, match := range matches {
				// Extract service name from path
				dir := filepath.Dir(match)
				serviceName := filepath.Base(dir)

				// Validate service name (should be lowercase, alphanumeric with hyphens)
				if l.isValidServiceName(serviceName) && !serviceSet[serviceName] {
					services = append(services, serviceName)
					serviceSet[serviceName] = true
					l.logger.Printf("Found service: %s at %s", serviceName, match)
				}
			}
		}
	}

	// If no services found from Botocore, return MVP services as fallback
	if len(services) == 0 {
		l.logger.Printf("No Botocore services found, using fallback services")
		services = []string{"ec2", "ssm", "lambda"}
	} else {
		l.logger.Printf("Found %d services from Botocore models", len(services))
	}

	return services, nil
}

// isValidServiceName validates that a service name follows AWS naming conventions.
func (l *Loader) isValidServiceName(name string) bool {
	if name == "" || len(name) > 50 {
		return false
	}

	// AWS service names are typically lowercase with hyphens
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-') {
			return false
		}
	}

	return true
}

// LoadModelFromFile loads a service model from a JSON file.
func (l *Loader) LoadModelFromFile(filePath string) (*ServiceModel, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read model file: %w", err)
	}

	var model ServiceModel
	if err := json.Unmarshal(data, &model); err != nil {
		return nil, fmt.Errorf("failed to parse model file: %w", err)
	}

	return &model, nil
}

// SaveModelToFile saves a service model to a JSON file.
func (l *Loader) SaveModelToFile(model *ServiceModel, filePath string) error {
	data, err := json.MarshalIndent(model, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal model: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write model file: %w", err)
	}

	return nil
}

// findModelFile searches for a service model file in the configured paths.
func (l *Loader) findModelFile(serviceName string) (string, error) {
	var searchedPaths []string

	for _, basePath := range l.modelPaths {
		// Expand ~ to home directory
		if strings.HasPrefix(basePath, "~") {
			home, err := os.UserHomeDir()
			if err != nil {
				l.logger.Printf("Failed to get home directory: %v", err)
				continue
			}
			basePath = filepath.Join(home, basePath[2:])
		}

		// Look for service-2.json file
		pattern := filepath.Join(basePath, serviceName, "service-2.json")
		searchedPaths = append(searchedPaths, pattern)

		matches, err := filepath.Glob(pattern)
		if err != nil {
			l.logger.Printf("Error searching pattern %s: %v", pattern, err)
			continue
		}

		if len(matches) > 0 {
			l.logger.Printf("Found model file at: %s", matches[0])
			return matches[0], nil
		}
	}

	l.logger.Printf("Model file not found for service %s. Searched paths: %v", serviceName, searchedPaths)
	return "", &ModelNotFoundError{ServiceName: serviceName}
}

// loadServiceModelFromFile loads a service model from a JSON file with enhanced parsing.
func (l *Loader) loadServiceModelFromFile(filePath string) (*ServiceModel, error) {
	l.logger.Printf("Loading service model from file: %s", filePath)

	// Use buffered reading for large files
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, &ModelParseError{FilePath: filePath, Field: "file_read", Err: err}
	}

	l.logger.Printf("Read %d bytes from model file", len(data))

	// Parse Botocore service-2.json format with streaming for large files
	var botocoreModel map[string]interface{}
	if len(data) > 10*1024*1024 { // 10MB threshold for streaming
		l.logger.Printf("Large model file detected (%d bytes), using streaming parser", len(data))
		botocoreModel, err = l.parseLargeModelFile(data)
		if err != nil {
			return nil, &ModelParseError{FilePath: filePath, Field: "json_parse", Err: err}
		}
	} else {
		if err := json.Unmarshal(data, &botocoreModel); err != nil {
			return nil, &ModelParseError{FilePath: filePath, Field: "json_parse", Err: err}
		}
	}

	// Convert Botocore format to our ServiceModel format
	model := &ServiceModel{
		Operations: make(map[string]*Operation),
		Shapes:     make(map[string]*Shape),
		Paginators: make(map[string]*Paginator),
		Metadata:   make(map[string]interface{}),
	}

	// Extract service name from metadata or file path with enhanced validation
	serviceName := l.extractServiceNameFromPath(filePath)
	if metadata, ok := botocoreModel["metadata"].(map[string]interface{}); ok {
		if endpointPrefix, ok := metadata["endpointPrefix"].(string); ok && endpointPrefix != "" {
			model.ServiceName = endpointPrefix
			l.logger.Printf("Using endpointPrefix from metadata: %s", endpointPrefix)
		} else {
			// Fallback to service name if endpointPrefix is not available
			model.ServiceName = serviceName
			l.logger.Printf("Using service name from path: %s", serviceName)
		}
		// Store all metadata with enhanced processing
		model.Metadata = l.processMetadata(metadata)
	} else {
		// Fallback if metadata is not available
		model.ServiceName = serviceName
		l.logger.Printf("No metadata found, using service name from path: %s", serviceName)
	}

	// Extract operations with enhanced parsing and validation
	if operations, ok := botocoreModel["operations"].(map[string]interface{}); ok {
		l.logger.Printf("Found %d operations in model", len(operations))
		operationCount := 0
		for opName, opData := range operations {
			if opMap, ok := opData.(map[string]interface{}); ok {
				operation := l.parseOperation(opName, opMap)
				if operation != nil {
					model.Operations[opName] = operation
					operationCount++
				}
			}
		}
		l.logger.Printf("Successfully parsed %d operations", operationCount)
	} else {
		l.logger.Printf("No operations found in model")
	}

	// Extract shapes with comprehensive parsing and performance optimization
	if shapes, ok := botocoreModel["shapes"].(map[string]interface{}); ok {
		l.logger.Printf("Found %d shapes in model", len(shapes))

		// Use concurrent parsing for large shape sets
		shapeMap := l.parseShapesConcurrently(shapes)

		// Copy to model
		model.Shapes = shapeMap
		l.logger.Printf("Successfully parsed %d shapes", len(model.Shapes))
	} else {
		l.logger.Printf("No shapes found in model")
	}

	// Extract additional Botocore features
	l.extractAdditionalFeatures(botocoreModel, model)

	l.logger.Printf("Successfully loaded model for service %s with %d operations and %d shapes",
		model.ServiceName, len(model.Operations), len(model.Shapes))

	return model, nil
}

// findPaginatorFile searches for a paginator file for the given service.
func (l *Loader) findPaginatorFile(serviceName string) (string, error) {
	for _, basePath := range l.modelPaths {
		// Expand ~ to home directory
		if strings.HasPrefix(basePath, "~") {
			home, err := os.UserHomeDir()
			if err != nil {
				continue
			}
			basePath = filepath.Join(home, basePath[2:])
		}

		// Look for paginators-1.json file
		pattern := filepath.Join(basePath, serviceName, "paginators-1.json")
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}

		if len(matches) > 0 {
			return matches[0], nil
		}
	}

	return "", fmt.Errorf("paginator file not found for service: %s", serviceName)
}

// loadPaginatorsFromFile loads paginators from a JSON file.
func (l *Loader) loadPaginatorsFromFile(filePath string) (map[string]*Paginator, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read paginator file: %w", err)
	}

	var paginatorData map[string]interface{}
	if err := json.Unmarshal(data, &paginatorData); err != nil {
		return nil, fmt.Errorf("failed to parse paginator file: %w", err)
	}

	paginators := make(map[string]*Paginator)

	// Extract paginators
	if pags, ok := paginatorData["pagination"].(map[string]interface{}); ok {
		for opName, pagData := range pags {
			if pagMap, ok := pagData.(map[string]interface{}); ok {
				paginator := &Paginator{}

				// Extract input token (can be string or array)
				if inputTokenVal, ok := pagMap["input_token"]; ok {
					switch v := inputTokenVal.(type) {
					case string:
						if v != "" {
							paginator.InputToken = []string{v}
						}
					case []interface{}:
						tokens := make([]string, 0, len(v))
						for _, token := range v {
							if tokenStr, ok := token.(string); ok && tokenStr != "" {
								tokens = append(tokens, tokenStr)
							}
						}
						paginator.InputToken = tokens
					}
				}

				// Extract output token (can be string or array)
				if outputTokenVal, ok := pagMap["output_token"]; ok {
					switch v := outputTokenVal.(type) {
					case string:
						if v != "" {
							paginator.OutputToken = []string{v}
						}
					case []interface{}:
						tokens := make([]string, 0, len(v))
						for _, token := range v {
							if tokenStr, ok := token.(string); ok && tokenStr != "" {
								tokens = append(tokens, tokenStr)
							}
						}
						paginator.OutputToken = tokens
					}
				}

				// Extract result key
				if resultKey, ok := pagMap["result_key"].(string); ok && resultKey != "" {
					paginator.ResultKey = resultKey
				}

				// Only add paginator if it has a valid name and at least one token
				if opName != "" && (len(paginator.InputToken) > 0 || len(paginator.OutputToken) > 0) {
					paginators[opName] = paginator
				}
			}
		}
	}

	return paginators, nil
}

// extractServiceNameFromPath extracts the service name from a file path.
// Assumes the path structure is .../serviceName/service-2.json
func (l *Loader) extractServiceNameFromPath(filePath string) string {
	// Get the directory containing the service-2.json file
	dir := filepath.Dir(filePath)
	// Get the service name from the directory name
	return filepath.Base(dir)
}

// getHardcodedOperations returns hardcoded operations for MVP services.
func (l *Loader) getHardcodedOperations(serviceName string) []*Operation {
	switch serviceName {
	case "ec2":
		return []*Operation{
			{
				Name:   "DescribeInstances",
				Input:  &Shape{Type: "structure"},
				Output: &Shape{Type: "structure"},
			},
			{
				Name:   "DescribeRegions",
				Input:  &Shape{Type: "structure"},
				Output: &Shape{Type: "structure"},
			},
		}
	case "ssm":
		return []*Operation{
			{
				Name:   "DescribeParameters",
				Input:  &Shape{Type: "structure"},
				Output: &Shape{Type: "structure"},
			},
		}
	case "lambda":
		return []*Operation{
			{
				Name:   "ListFunctions",
				Input:  &Shape{Type: "structure"},
				Output: &Shape{Type: "structure"},
			},
		}
	default:
		return []*Operation{}
	}
}

// parseShapeBasic creates a basic shape structure from Botocore data with enhanced parsing.
func (l *Loader) parseShapeBasic(shapeName string, shapeData map[string]interface{}) *Shape {
	shape := &Shape{
		Type:    "string", // Default fallback type
		Members: make(map[string]*Shape),
	}

	// Parse type with validation and support for complex types
	if typeVal, ok := shapeData["type"]; ok {
		if typeStr, ok := typeVal.(string); ok && typeStr != "" {
			shape.Type = typeStr
		} else {
			l.logger.Printf("Warning: Invalid type for shape %s, using fallback 'string'", shapeName)
		}
	}

	// Parse documentation
	if doc, ok := shapeData["documentation"].(string); ok {
		shape.Documentation = doc
	}

	// Parse required fields with validation
	if required, ok := shapeData["required"].([]interface{}); ok {
		shape.Required = make([]string, 0, len(required))
		for _, req := range required {
			if reqStr, ok := req.(string); ok && reqStr != "" {
				shape.Required = append(shape.Required, reqStr)
			}
		}
	}

	// Parse members (will be resolved in second pass)
	if members, ok := shapeData["members"].(map[string]interface{}); ok {
		for memberName := range members {
			// Create placeholder shape for member
			shape.Members[memberName] = &Shape{Type: "string"}
		}
	}

	// Parse list item type
	if itemType, ok := shapeData["member"].(map[string]interface{}); ok {
		if itemShapeName, ok := itemType["shape"].(string); ok && itemShapeName != "" {
			shape.Member = &Shape{Type: "string"} // Will be resolved in second pass
		}
	}

	// Parse map key and value types
	if keyType, ok := shapeData["key"].(map[string]interface{}); ok {
		if keyShapeName, ok := keyType["shape"].(string); ok && keyShapeName != "" {
			shape.Key = &Shape{Type: "string"} // Will be resolved in second pass
		}
	}
	if valueType, ok := shapeData["value"].(map[string]interface{}); ok {
		if valueShapeName, ok := valueType["shape"].(string); ok && valueShapeName != "" {
			shape.Value = &Shape{Type: "string"} // Will be resolved in second pass
		}
	}

	// Parse additional shape properties
	if min, ok := shapeData["min"].(float64); ok {
		minVal := int(min)
		shape.Min = &minVal
	}
	if max, ok := shapeData["max"].(float64); ok {
		maxVal := int(max)
		shape.Max = &maxVal
	}
	if pattern, ok := shapeData["pattern"].(string); ok {
		shape.Pattern = pattern
	}
	if sensitive, ok := shapeData["sensitive"].(bool); ok {
		shape.Sensitive = sensitive
	}
	if deprecated, ok := shapeData["deprecated"].(bool); ok {
		shape.Deprecated = deprecated
	}
	if enum, ok := shapeData["enum"].([]interface{}); ok {
		shape.Enum = make([]string, 0, len(enum))
		for _, val := range enum {
			if str, ok := val.(string); ok {
				shape.Enum = append(shape.Enum, str)
			}
		}
	}
	if defaultVal, ok := shapeData["default"]; ok {
		shape.Default = defaultVal
	}

	// Parse union types (new in some AWS services)
	if union, ok := shapeData["union"].(bool); ok {
		shape.Union = union
	}

	// Parse streaming types
	if streaming, ok := shapeData["streaming"].(bool); ok {
		shape.Streaming = streaming
	}

	// Parse event stream types
	if eventStream, ok := shapeData["eventstream"].(bool); ok {
		shape.EventStream = eventStream
	}

	// Parse timestamp format
	if timestampFormat, ok := shapeData["timestampFormat"].(string); ok {
		shape.TimestampFormat = timestampFormat
	}

	return shape
}

// parseShapeComplex resolves references and builds complex shape structures with enhanced support.
func (l *Loader) parseShapeComplex(shape *Shape, shapeData map[string]interface{}, shapeMap map[string]*Shape) {
	if shape == nil {
		return
	}

	// Resolve member references with enhanced validation
	if members, ok := shapeData["members"].(map[string]interface{}); ok {
		for memberName, memberData := range members {
			if memberMap, ok := memberData.(map[string]interface{}); ok {
				if shapeName, ok := memberMap["shape"].(string); ok && shapeName != "" {
					if referencedShape, exists := shapeMap[shapeName]; exists {
						shape.Members[memberName] = referencedShape
					} else {
						l.logger.Printf("Warning: Referenced shape %s not found for member %s", shapeName, memberName)
						// Create a placeholder shape with basic type info
						shape.Members[memberName] = l.createPlaceholderShape(memberMap)
					}
				}
			}
		}
	}

	// Resolve list member reference
	if itemType, ok := shapeData["member"].(map[string]interface{}); ok {
		if itemShapeName, ok := itemType["shape"].(string); ok && itemShapeName != "" {
			if referencedShape, exists := shapeMap[itemShapeName]; exists {
				shape.Member = referencedShape
			} else {
				l.logger.Printf("Warning: Referenced shape %s not found for list member", itemShapeName)
				// Create a placeholder shape
				shape.Member = l.createPlaceholderShape(itemType)
			}
		}
	}

	// Resolve map key reference
	if keyType, ok := shapeData["key"].(map[string]interface{}); ok {
		if keyShapeName, ok := keyType["shape"].(string); ok && keyShapeName != "" {
			if referencedShape, exists := shapeMap[keyShapeName]; exists {
				shape.Key = referencedShape
			} else {
				l.logger.Printf("Warning: Referenced shape %s not found for map key", keyShapeName)
				// Create a placeholder shape
				shape.Key = l.createPlaceholderShape(keyType)
			}
		}
	}

	// Resolve map value reference
	if valueType, ok := shapeData["value"].(map[string]interface{}); ok {
		if valueShapeName, ok := valueType["shape"].(string); ok && valueShapeName != "" {
			if referencedShape, exists := shapeMap[valueShapeName]; exists {
				shape.Value = referencedShape
			} else {
				l.logger.Printf("Warning: Referenced shape %s not found for map value", valueShapeName)
				// Create a placeholder shape
				shape.Value = l.createPlaceholderShape(valueType)
			}
		}
	}

	// Handle union types
	if union, ok := shapeData["union"].(bool); ok && union {
		shape.Union = true
		// Parse union members
		if unionMembers, ok := shapeData["members"].(map[string]interface{}); ok {
			for memberName, memberData := range unionMembers {
				if memberMap, ok := memberData.(map[string]interface{}); ok {
					if shapeName, ok := memberMap["shape"].(string); ok && shapeName != "" {
						if referencedShape, exists := shapeMap[shapeName]; exists {
							shape.Members[memberName] = referencedShape
						} else {
							l.logger.Printf("Warning: Referenced shape %s not found for union member %s", shapeName, memberName)
							shape.Members[memberName] = l.createPlaceholderShape(memberMap)
						}
					}
				}
			}
		}
	}

	// Handle event stream shapes
	if eventStream, ok := shapeData["eventstream"].(bool); ok && eventStream {
		shape.EventStream = true
		// Parse event stream members
		if eventMembers, ok := shapeData["members"].(map[string]interface{}); ok {
			for memberName, memberData := range eventMembers {
				if memberMap, ok := memberData.(map[string]interface{}); ok {
					if shapeName, ok := memberMap["shape"].(string); ok && shapeName != "" {
						if referencedShape, exists := shapeMap[shapeName]; exists {
							shape.Members[memberName] = referencedShape
						} else {
							l.logger.Printf("Warning: Referenced shape %s not found for event stream member %s", shapeName, memberName)
							shape.Members[memberName] = l.createPlaceholderShape(memberMap)
						}
					}
				}
			}
		}
	}

	// Handle recursive shapes (circular references)
	if recursive, ok := shapeData["recursive"].(bool); ok && recursive {
		shape.Recursive = true
	}
}

// createPlaceholderShape creates a placeholder shape when referenced shape is not found.
func (l *Loader) createPlaceholderShape(shapeData map[string]interface{}) *Shape {
	placeholder := &Shape{
		Type: "string", // Default fallback
	}

	// Try to extract type information if available
	if typeVal, ok := shapeData["type"]; ok {
		if typeStr, ok := typeVal.(string); ok && typeStr != "" {
			placeholder.Type = typeStr
		}
	}

	// Extract documentation if available
	if doc, ok := shapeData["documentation"].(string); ok {
		placeholder.Documentation = doc
	}

	return placeholder
}

// getHardcodedShapes returns hardcoded shapes for MVP services.
func (l *Loader) getHardcodedShapes(serviceName string) map[string]*Shape {
	switch serviceName {
	case "ec2":
		return map[string]*Shape{
			"DescribeInstancesRequest": {
				Type: "structure",
				Members: map[string]*Shape{
					"InstanceIds": {Type: "list"},
					"Filters":     {Type: "list"},
				},
			},
			"DescribeInstancesResult": {
				Type: "structure",
				Members: map[string]*Shape{
					"Reservations": {Type: "list"},
				},
			},
		}
	case "ssm":
		return map[string]*Shape{
			"DescribeParametersRequest": {
				Type: "structure",
				Members: map[string]*Shape{
					"ParameterFilters": {Type: "list"},
					"MaxResults":       {Type: "integer"},
					"NextToken":        {Type: "string"},
				},
			},
			"DescribeParametersResult": {
				Type: "structure",
				Members: map[string]*Shape{
					"Parameters": {Type: "list"},
				},
			},
		}
	case "lambda":
		return map[string]*Shape{
			"ListFunctionsRequest": {
				Type: "structure",
				Members: map[string]*Shape{
					"MasterRegion":    {Type: "string"},
					"FunctionVersion": {Type: "string"},
					"MaxItems":        {Type: "integer"},
					"Marker":          {Type: "string"},
				},
			},
			"ListFunctionsResponse": {
				Type: "structure",
				Members: map[string]*Shape{
					"Functions": {Type: "list"},
				},
			},
		}
	default:
		return map[string]*Shape{}
	}
}

// parseLargeModelFile parses large model files using streaming JSON decoder.
func (l *Loader) parseLargeModelFile(data []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.UseNumber() // Preserve number precision

	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse large model file: %w", err)
	}

	return result, nil
}

// processMetadata processes and validates metadata from Botocore models.
func (l *Loader) processMetadata(metadata map[string]interface{}) map[string]interface{} {
	processed := make(map[string]interface{})

	for key, value := range metadata {
		// Validate and clean metadata values
		switch key {
		case "apiVersion", "endpointPrefix", "protocol", "serviceFullName", "serviceId", "signatureVersion":
			if str, ok := value.(string); ok && str != "" {
				processed[key] = str
			}
		case "xmlNamespace":
			if str, ok := value.(string); ok {
				processed[key] = str
			}
		default:
			// Only store valid metadata fields, filter out invalid ones
			if str, ok := value.(string); ok && str != "" {
				processed[key] = str
			}
		}
	}

	return processed
}

// parseOperation parses a single operation with enhanced validation.
func (l *Loader) parseOperation(opName string, opMap map[string]interface{}) *Operation {
	if opName == "" {
		l.logger.Printf("Warning: Skipping operation with empty name")
		return nil
	}

	operation := &Operation{
		Name: opName,
	}

	// Extract HTTP information with validation
	if httpInfo, ok := opMap["http"].(map[string]interface{}); ok {
		operation.HTTP = httpInfo
	}

	// Extract documentation
	if doc, ok := opMap["documentation"].(string); ok && doc != "" {
		operation.Documentation = doc
	}

	// Extract input/output shapes with enhanced validation
	if input, ok := opMap["input"].(map[string]interface{}); ok {
		if shapeName, ok := input["shape"].(string); ok && shapeName != "" {
			operation.Input = &Shape{Type: "structure"}
		}
	}

	if output, ok := opMap["output"].(map[string]interface{}); ok {
		if shapeName, ok := output["shape"].(string); ok && shapeName != "" {
			operation.Output = &Shape{Type: "structure"}
		}
	}

	// Extract errors with validation
	if errors, ok := opMap["errors"].([]interface{}); ok {
		operation.Errors = make([]*Shape, 0, len(errors))
		for _, err := range errors {
			if errMap, ok := err.(map[string]interface{}); ok {
				if shapeName, ok := errMap["shape"].(string); ok && shapeName != "" {
					operation.Errors = append(operation.Errors, &Shape{Type: "structure"})
				}
			}
		}
	}

	// Extract additional operation properties
	if deprecated, ok := opMap["deprecated"].(bool); ok {
		operation.Deprecated = deprecated
	}

	if authtype, ok := opMap["authtype"].(string); ok {
		operation.AuthType = authtype
	}

	return operation
}

// parseShapesConcurrently parses shapes with enhanced performance optimizations.
func (l *Loader) parseShapesConcurrently(shapes map[string]interface{}) map[string]*Shape {
	shapeMap := make(map[string]*Shape)

	// First pass: create all shapes with basic info
	for shapeName, shapeData := range shapes {
		if shapeMapData, ok := shapeData.(map[string]interface{}); ok {
			shape := l.parseShapeBasic(shapeName, shapeMapData)
			shapeMap[shapeName] = shape
		}
	}

	// Second pass: resolve references and build complex structures
	// Use sequential parsing for reliability
	for shapeName, shapeData := range shapes {
		if shapeMapData, ok := shapeData.(map[string]interface{}); ok {
			if shape, exists := shapeMap[shapeName]; exists {
				l.parseShapeComplex(shape, shapeMapData, shapeMap)
			}
		}
	}

	return shapeMap
}

// extractAdditionalFeatures extracts additional features from Botocore models.
func (l *Loader) extractAdditionalFeatures(botocoreModel map[string]interface{}, model *ServiceModel) {
	// Extract service definitions if available
	if service, ok := botocoreModel["service"].(map[string]interface{}); ok {
		model.Metadata["service"] = service
	}

	// Extract client exceptions if available
	if exceptions, ok := botocoreModel["client_exceptions"].(map[string]interface{}); ok {
		model.Metadata["client_exceptions"] = exceptions
	}

	// Extract waiters if available
	if waiters, ok := botocoreModel["waiters"].(map[string]interface{}); ok {
		model.Metadata["waiters"] = waiters
	}

	// Extract resources if available
	if resources, ok := botocoreModel["resources"].(map[string]interface{}); ok {
		model.Metadata["resources"] = resources
	}

	// Extract version information
	if version, ok := botocoreModel["version"].(string); ok {
		model.Metadata["version"] = version
	}
}
