// Package runtime provides dynamic operation discovery functionality.
// This package handles parsing AWS CLI help output to discover operations
// and filter them to read-only operations.
package runtime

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

	"github.com/cheddarwhizzy/aws-fzf-tool/internal/awscli"
	"github.com/cheddarwhizzy/aws-fzf-tool/internal/models"
)

// OperationDiscovery handles dynamic discovery of AWS service operations.
type OperationDiscovery struct {
	executor         *awscli.Executor
	cache            map[string]*ServiceOperationCache
	cacheMutex       sync.RWMutex
	cacheTTL         time.Duration
	logger           *log.Logger
	metrics          *DiscoveryMetrics
	readOnlyPatterns []*regexp.Regexp
}

// ServiceOperationCache holds cached operation discovery results for a service.
type ServiceOperationCache struct {
	Operations []*DiscoveredOperation
	Timestamp  time.Time
	Error      error
}

// DiscoveredOperation represents an operation discovered from AWS CLI help.
type DiscoveredOperation struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	IsReadOnly  bool              `json:"is_read_only"`
	IsPaginated bool              `json:"is_paginated"`
	Parameters  []string          `json:"parameters"`
	Examples    []string          `json:"examples"`
	ServiceName string            `json:"service_name"`
	Metadata    map[string]string `json:"metadata"`
}

// DiscoveryMetrics tracks performance metrics for operation discovery.
type DiscoveryMetrics struct {
	CacheHits       int64
	CacheMisses     int64
	Discoveries     int64
	DiscoveryErrors int64
	TotalTime       time.Duration
	AverageTime     time.Duration
	mutex           sync.RWMutex
}

// DiscoveryConfig holds configuration for operation discovery.
type DiscoveryConfig struct {
	CacheTTL         time.Duration
	Logger           *log.Logger
	ReadOnlyPatterns []string
}

// DefaultDiscoveryConfig returns the default configuration for operation discovery.
func DefaultDiscoveryConfig() *DiscoveryConfig {
	return &DiscoveryConfig{
		CacheTTL: 10 * time.Minute,
		Logger:   log.New(os.Stdout, "[OperationDiscovery] ", log.LstdFlags|log.Lshortfile),
		ReadOnlyPatterns: []string{
			`^list[A-Z]`,
			`^describe[A-Z]`,
			`^get[A-Z]`,
			`^show[A-Z]`,
			`^search[A-Z]`,
			`^query[A-Z]`,
			`^scan[A-Z]`,
			`^fetch[A-Z]`,
			// Also handle lowercase with hyphens
			`^list-`,
			`^describe-`,
			`^get-`,
			`^show-`,
			`^search-`,
			`^query-`,
			`^scan-`,
			`^fetch-`,
		},
	}
}

// NewOperationDiscovery creates a new operation discovery instance.
func NewOperationDiscovery() *OperationDiscovery {
	config := DefaultDiscoveryConfig()
	return NewOperationDiscoveryWithConfig(config)
}

// NewOperationDiscoveryWithConfig creates a new operation discovery instance with the provided configuration.
func NewOperationDiscoveryWithConfig(config *DiscoveryConfig) *OperationDiscovery {
	if config == nil {
		config = DefaultDiscoveryConfig()
	}

	// Compile read-only patterns
	patterns := make([]*regexp.Regexp, 0, len(config.ReadOnlyPatterns))
	for _, pattern := range config.ReadOnlyPatterns {
		if regex, err := regexp.Compile(pattern); err == nil {
			patterns = append(patterns, regex)
		}
	}

	return &OperationDiscovery{
		executor:         awscli.NewExecutor(30 * time.Second),
		cache:            make(map[string]*ServiceOperationCache),
		cacheTTL:         config.CacheTTL,
		logger:           config.Logger,
		metrics:          &DiscoveryMetrics{},
		readOnlyPatterns: patterns,
	}
}

// DiscoverOperations discovers all read-only operations for a given service.
func (od *OperationDiscovery) DiscoverOperations(ctx context.Context, serviceName string) ([]*DiscoveredOperation, error) {
	startTime := time.Now()
	defer func() {
		od.updateMetrics(time.Since(startTime), false)
	}()

	if serviceName == "" {
		od.updateMetrics(time.Since(startTime), true)
		return nil, fmt.Errorf("service name cannot be empty")
	}

	// Check cache first
	if cached := od.getFromCache(serviceName); cached != nil {
		od.logger.Printf("Cache hit for service: %s", serviceName)
		od.updateCacheMetrics(true)
		return cached.Operations, cached.Error
	}

	od.logger.Printf("Discovering operations for service: %s", serviceName)
	od.updateCacheMetrics(false)

	// Discover operations from AWS CLI help
	operations, err := od.discoverFromAWSHelp(ctx, serviceName)
	if err != nil {
		od.logger.Printf("Failed to discover operations for service %s: %v", serviceName, err)
		od.updateMetrics(time.Since(startTime), true)
		od.putInCache(serviceName, nil, err)
		return nil, fmt.Errorf("failed to discover operations for service %s: %w", serviceName, err)
	}

	// Filter to read-only operations
	readOnlyOps := od.filterReadOnlyOperations(operations)

	od.logger.Printf("Discovered %d operations (%d read-only) for service %s",
		len(operations), len(readOnlyOps), serviceName)

	od.putInCache(serviceName, readOnlyOps, nil)
	return readOnlyOps, nil
}

// DiscoverOperationsForServices discovers operations for multiple services concurrently.
func (od *OperationDiscovery) DiscoverOperationsForServices(ctx context.Context, serviceNames []string) (map[string][]*DiscoveredOperation, map[string]error) {
	results := make(map[string][]*DiscoveredOperation)
	errors := make(map[string]error)

	// Use a semaphore to limit concurrent operations
	semaphore := make(chan struct{}, 5) // Limit to 5 concurrent operations
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, serviceName := range serviceNames {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()

			// Acquire semaphore
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			operations, err := od.DiscoverOperations(ctx, name)

			mu.Lock()
			if err != nil {
				errors[name] = err
			} else {
				results[name] = operations
			}
			mu.Unlock()
		}(serviceName)
	}

	wg.Wait()
	return results, errors
}

// discoverFromAWSHelp discovers operations by parsing AWS CLI help output.
func (od *OperationDiscovery) discoverFromAWSHelp(ctx context.Context, serviceName string) ([]*DiscoveredOperation, error) {
	// Execute `aws <service> help` command
	// We need to use a different approach since ExecuteCommand doesn't exist
	// We'll use the standard exec package to run the command directly
	output, err := od.executeAWSHelpCommand(ctx, serviceName)
	if err != nil {
		return nil, fmt.Errorf("failed to execute AWS CLI help command: %w", err)
	}

	// Parse the help output
	operations, err := od.parseHelpOutput(output, serviceName)
	if err != nil {
		return nil, fmt.Errorf("failed to parse help output: %w", err)
	}

	return operations, nil
}

// parseHelpOutput parses AWS CLI help output to extract operations.
func (od *OperationDiscovery) parseHelpOutput(output string, serviceName string) ([]*DiscoveredOperation, error) {
	var operations []*DiscoveredOperation
	lines := strings.Split(output, "\n")

	// Look for operations section
	inOperationsSection := false

	for i, line := range lines {
		line = strings.TrimSpace(line)

		// Check if we're entering the operations section
		if strings.Contains(strings.ToLower(line), "available commands") ||
			strings.Contains(strings.ToLower(line), "commands:") ||
			strings.Contains(strings.ToLower(line), "operations:") {
			inOperationsSection = true
			continue
		}

		// Check if we're leaving the operations section
		if inOperationsSection && (strings.Contains(strings.ToLower(line), "options") ||
			strings.Contains(strings.ToLower(line), "global options") ||
			strings.Contains(strings.ToLower(line), "see also")) {
			break
		}

		if !inOperationsSection {
			continue
		}

		// Look for operation names (typically indented or bulleted)
		if od.isOperationLine(line) {
			operationName := od.extractOperationName(line)
			if operationName != "" {
				// Check if this is a read-only operation
				isReadOnly := od.isReadOnlyOperation(operationName)

				// Extract description from the same line or next lines
				description := od.extractDescription(line, lines, i)

				// Check if operation is paginated
				isPaginated := od.isPaginatedOperation(operationName, description)

				operation := &DiscoveredOperation{
					Name:        operationName,
					Description: description,
					IsReadOnly:  isReadOnly,
					IsPaginated: isPaginated,
					ServiceName: serviceName,
					Metadata:    make(map[string]string),
				}

				// Extract parameters if available
				operation.Parameters = od.extractParameters(lines, i)

				operations = append(operations, operation)
			}
		}
	}

	return operations, nil
}

// executeAWSHelpCommand executes the AWS CLI help command for a service.
func (od *OperationDiscovery) executeAWSHelpCommand(ctx context.Context, serviceName string) (string, error) {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Execute `aws <service> help` command
	cmd := exec.CommandContext(ctx, "aws", serviceName, "help")
	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("AWS CLI command failed (exit code %d): %s", exitError.ExitCode(), string(exitError.Stderr))
		}
		return "", fmt.Errorf("failed to execute AWS CLI help command: %w", err)
	}

	return string(output), nil
}

// isOperationLine checks if a line contains an operation name.
func (od *OperationDiscovery) isOperationLine(line string) bool {
	// Skip empty lines
	if line == "" {
		return false
	}

	// Skip lines that are clearly not operations
	if strings.Contains(strings.ToLower(line), "usage:") ||
		strings.Contains(strings.ToLower(line), "description:") ||
		strings.Contains(strings.ToLower(line), "examples:") {
		return false
	}

	// Look for patterns that indicate an operation
	// Operations are typically:
	// - Single words or hyphenated words
	// - Not indented too much (usually 2-4 spaces)
	// - Don't contain certain keywords

	// Check if line starts with common operation prefixes
	operationPrefixes := []string{
		"  ", "   ", "    ", // Common indentation
		"* ", "- ", "• ", // Bullet points
	}

	for _, prefix := range operationPrefixes {
		if strings.HasPrefix(line, prefix) {
			// Remove prefix and check if it looks like an operation
			content := strings.TrimSpace(strings.TrimPrefix(line, prefix))
			if od.looksLikeOperation(content) {
				return true
			}
		}
	}

	// Also check if the line itself looks like an operation (no prefix needed)
	if od.looksLikeOperation(line) {
		return true
	}

	return false
}

// looksLikeOperation checks if a string looks like an operation name.
func (od *OperationDiscovery) looksLikeOperation(s string) bool {
	// Must not be empty
	if s == "" {
		return false
	}

	// Must not contain certain keywords that indicate it's not an operation
	excludeKeywords := []string{
		"usage", "description", "examples", "options", "parameters",
		"arguments", "flags", "help", "version", "configure",
	}

	lower := strings.ToLower(s)
	for _, keyword := range excludeKeywords {
		if strings.Contains(lower, keyword) {
			return false
		}
	}

	// Must not start with -- (parameters)
	if strings.HasPrefix(s, "--") {
		return false
	}

	// Should be a reasonable length (not too short, not too long)
	if len(s) < 3 || len(s) > 50 {
		return false
	}

	// Should not contain spaces (operations are typically single words or hyphenated)
	if strings.Contains(s, " ") && !strings.Contains(s, "-") {
		return false
	}

	return true
}

// extractOperationName extracts the operation name from a line.
func (od *OperationDiscovery) extractOperationName(line string) string {
	// Remove common prefixes
	prefixes := []string{"  ", "   ", "    ", "* ", "- ", "• "}

	for _, prefix := range prefixes {
		if strings.HasPrefix(line, prefix) {
			line = strings.TrimSpace(strings.TrimPrefix(line, prefix))
			break
		}
	}

	// Extract the first word (operation name)
	parts := strings.Fields(line)
	if len(parts) > 0 {
		operationName := parts[0]

		// Filter out options that start with --
		if strings.HasPrefix(operationName, "--") {
			return ""
		}

		return operationName
	}

	return ""
}

// extractDescription extracts the description from a line and potentially following lines.
func (od *OperationDiscovery) extractDescription(line string, lines []string, currentIndex int) string {
	// Remove operation name to get description
	operationName := od.extractOperationName(line)
	if operationName == "" {
		return ""
	}

	// Find the operation name in the line and get everything after it
	operationIndex := strings.Index(line, operationName)
	if operationIndex == -1 {
		return ""
	}

	// Get the rest of the line after the operation name
	description := strings.TrimSpace(line[operationIndex+len(operationName):])

	// If description is empty, try to get it from the next line
	if description == "" && currentIndex+1 < len(lines) {
		nextLine := strings.TrimSpace(lines[currentIndex+1])
		if nextLine != "" && !od.isOperationLine(nextLine) {
			description = nextLine
		}
	}

	return description
}

// extractParameters extracts parameters from help output (simplified version).
func (od *OperationDiscovery) extractParameters(lines []string, operationIndex int) []string {
	var parameters []string

	// Look for parameters in the next few lines after the operation
	for i := operationIndex + 1; i < len(lines) && i < operationIndex+10; i++ {
		line := strings.TrimSpace(lines[i])

		// Stop if we hit another operation
		if od.isOperationLine(line) {
			break
		}

		// Look for parameter patterns
		if strings.Contains(line, "--") {
			// Extract parameter names
			parts := strings.Fields(line)
			for _, part := range parts {
				if strings.HasPrefix(part, "--") {
					param := strings.TrimPrefix(part, "--")
					if param != "" {
						parameters = append(parameters, param)
					}
				}
			}
		}
	}

	return parameters
}

// isReadOnlyOperation checks if an operation is read-only based on its name.
func (od *OperationDiscovery) isReadOnlyOperation(operationName string) bool {
	for _, pattern := range od.readOnlyPatterns {
		if pattern.MatchString(operationName) {
			return true
		}
	}
	return false
}

// isPaginatedOperation checks if an operation is likely to be paginated.
func (od *OperationDiscovery) isPaginatedOperation(operationName, description string) bool {
	// Check operation name patterns
	paginatedPatterns := []string{
		"list", "describe", "get", "search", "scan", "query",
	}

	lowerName := strings.ToLower(operationName)
	for _, pattern := range paginatedPatterns {
		if strings.HasPrefix(lowerName, pattern) {
			return true
		}
	}

	// Check description for pagination keywords
	lowerDesc := strings.ToLower(description)
	paginationKeywords := []string{
		"paginated", "pagination", "next token", "max items", "limit",
		"page", "batch", "chunk",
	}

	for _, keyword := range paginationKeywords {
		if strings.Contains(lowerDesc, keyword) {
			return true
		}
	}

	return false
}

// filterReadOnlyOperations filters operations to only include read-only ones.
func (od *OperationDiscovery) filterReadOnlyOperations(operations []*DiscoveredOperation) []*DiscoveredOperation {
	var readOnlyOps []*DiscoveredOperation

	for _, op := range operations {
		if op.IsReadOnly {
			readOnlyOps = append(readOnlyOps, op)
		}
	}

	// Sort by name for consistent ordering
	sort.Slice(readOnlyOps, func(i, j int) bool {
		return readOnlyOps[i].Name < readOnlyOps[j].Name
	})

	return readOnlyOps
}

// getFromCache retrieves cached operations for a service.
func (od *OperationDiscovery) getFromCache(serviceName string) *ServiceOperationCache {
	od.cacheMutex.RLock()
	defer od.cacheMutex.RUnlock()

	cached, exists := od.cache[serviceName]
	if !exists {
		return nil
	}

	// Check if the cached data has expired
	if time.Since(cached.Timestamp) > od.cacheTTL {
		od.logger.Printf("Cache expired for service: %s", serviceName)
		return nil
	}

	return cached
}

// putInCache stores operations in the cache.
func (od *OperationDiscovery) putInCache(serviceName string, operations []*DiscoveredOperation, err error) {
	od.cacheMutex.Lock()
	defer od.cacheMutex.Unlock()

	od.cache[serviceName] = &ServiceOperationCache{
		Operations: operations,
		Timestamp:  time.Now(),
		Error:      err,
	}
}

// ClearCache clears the operation discovery cache.
func (od *OperationDiscovery) ClearCache() {
	od.cacheMutex.Lock()
	defer od.cacheMutex.Unlock()

	od.cache = make(map[string]*ServiceOperationCache)
}

// GetCacheStats returns cache statistics.
func (od *OperationDiscovery) GetCacheStats() map[string]interface{} {
	od.cacheMutex.RLock()
	defer od.cacheMutex.RUnlock()

	services := make([]string, 0, len(od.cache))
	expiredCount := 0
	now := time.Now()

	for serviceName, cached := range od.cache {
		services = append(services, serviceName)
		if now.Sub(cached.Timestamp) > od.cacheTTL {
			expiredCount++
		}
	}

	return map[string]interface{}{
		"size":          len(od.cache),
		"services":      services,
		"expired":       expiredCount,
		"cache_ttl":     od.cacheTTL.String(),
		"valid_entries": len(od.cache) - expiredCount,
	}
}

// updateMetrics updates the discovery metrics.
func (od *OperationDiscovery) updateMetrics(duration time.Duration, isError bool) {
	od.metrics.mutex.Lock()
	defer od.metrics.mutex.Unlock()

	od.metrics.Discoveries++
	if isError {
		od.metrics.DiscoveryErrors++
	}
	od.metrics.TotalTime += duration
	od.metrics.AverageTime = od.metrics.TotalTime / time.Duration(od.metrics.Discoveries)
}

// updateCacheMetrics updates the cache metrics.
func (od *OperationDiscovery) updateCacheMetrics(isHit bool) {
	od.metrics.mutex.Lock()
	defer od.metrics.mutex.Unlock()

	if isHit {
		od.metrics.CacheHits++
	} else {
		od.metrics.CacheMisses++
	}
}

// GetMetrics returns the current discovery metrics.
func (od *OperationDiscovery) GetMetrics() DiscoveryMetrics {
	od.metrics.mutex.RLock()
	defer od.metrics.mutex.RUnlock()

	// Return a copy to avoid race conditions
	return DiscoveryMetrics{
		CacheHits:       od.metrics.CacheHits,
		CacheMisses:     od.metrics.CacheMisses,
		Discoveries:     od.metrics.Discoveries,
		DiscoveryErrors: od.metrics.DiscoveryErrors,
		TotalTime:       od.metrics.TotalTime,
		AverageTime:     od.metrics.AverageTime,
	}
}

// ResetMetrics resets all metrics to zero.
func (od *OperationDiscovery) ResetMetrics() {
	od.metrics.mutex.Lock()
	defer od.metrics.mutex.Unlock()

	od.metrics.CacheHits = 0
	od.metrics.CacheMisses = 0
	od.metrics.Discoveries = 0
	od.metrics.DiscoveryErrors = 0
	od.metrics.TotalTime = 0
	od.metrics.AverageTime = 0
}

// ConvertToServiceModel converts discovered operations to a ServiceModel.
func (od *OperationDiscovery) ConvertToServiceModel(operations []*DiscoveredOperation, serviceName string) *models.ServiceModel {
	model := &models.ServiceModel{
		ServiceName: serviceName,
		Operations:  make(map[string]*models.Operation),
		Shapes:      make(map[string]*models.Shape),
		Paginators:  make(map[string]*models.Paginator),
		Metadata:    make(map[string]interface{}),
	}

	for _, op := range operations {
		// Create operation
		operation := &models.Operation{
			Name:          op.Name,
			Documentation: op.Description,
			Input:         &models.Shape{Type: "structure"},
			Output:        &models.Shape{Type: "structure"},
			Errors:        []*models.Shape{},
		}

		// Add basic input shape
		inputShapeName := op.Name + "Request"
		operation.Input = &models.Shape{
			Type:    "structure",
			Members: make(map[string]*models.Shape),
		}

		// Add basic output shape
		outputShapeName := op.Name + "Response"
		operation.Output = &models.Shape{
			Type:    "structure",
			Members: make(map[string]*models.Shape),
		}

		// Add shapes to model
		model.Shapes[inputShapeName] = operation.Input
		model.Shapes[outputShapeName] = operation.Output

		// Add paginator if operation is paginated
		if op.IsPaginated {
			paginator := &models.Paginator{
				InputToken:  []string{"NextToken"},
				OutputToken: []string{"NextToken"},
				ResultKey:   "Items",
			}
			model.Paginators[op.Name] = paginator
		}

		model.Operations[op.Name] = operation
	}

	return model
}
