package runtime

import (
	"testing"
)

func TestNewServiceCategorizer(t *testing.T) {
	sc := NewServiceCategorizer()
	if sc == nil {
		t.Fatal("NewServiceCategorizer() returned nil")
	}
	if sc.categories == nil {
		t.Fatal("categories map is nil")
	}
	if sc.metadata == nil {
		t.Fatal("metadata map is nil")
	}
}

func TestServiceCategorizer_InitializeCategories(t *testing.T) {
	sc := NewServiceCategorizer()

	// Check that all expected categories exist
	expectedCategories := []string{
		"Compute", "Storage", "Database", "Networking", "Security",
		"Management", "Analytics", "AI/ML", "Developer Tools",
		"Migration", "IoT", "Other",
	}

	for _, categoryName := range expectedCategories {
		if category, exists := sc.categories[categoryName]; !exists {
			t.Errorf("Expected category %s to exist", categoryName)
		} else if category.Name != categoryName {
			t.Errorf("Expected category name %s, got %s", categoryName, category.Name)
		}
	}

	// Check that we have the expected number of categories
	if len(sc.categories) != len(expectedCategories) {
		t.Errorf("Expected %d categories, got %d", len(expectedCategories), len(sc.categories))
	}
}

func TestServiceCategorizer_InitializeServiceMetadata(t *testing.T) {
	sc := NewServiceCategorizer()

	// Check that we have metadata for some common services
	commonServices := []string{"ec2", "s3", "lambda", "rds", "iam", "cloudwatch"}
	for _, service := range commonServices {
		if metadata, exists := sc.metadata[service]; !exists {
			t.Errorf("Expected metadata for service %s to exist", service)
		} else if metadata.Name == "" {
			t.Errorf("Expected service %s to have a name", service)
		} else if metadata.Category == "" {
			t.Errorf("Expected service %s to have a category", service)
		}
	}

	// Check that services are properly categorized
	if ec2Metadata, exists := sc.metadata["ec2"]; exists {
		if ec2Metadata.Category != "Compute" {
			t.Errorf("Expected EC2 to be in Compute category, got %s", ec2Metadata.Category)
		}
	}

	if s3Metadata, exists := sc.metadata["s3"]; exists {
		if s3Metadata.Category != "Storage" {
			t.Errorf("Expected S3 to be in Storage category, got %s", s3Metadata.Category)
		}
	}
}

func TestServiceCategorizer_CategorizeServices(t *testing.T) {
	sc := NewServiceCategorizer()

	// Test with a mix of known and unknown services
	services := []string{"ec2", "s3", "lambda", "unknown-service", "rds", "iam"}
	result := sc.CategorizeServices(services)

	// Check that all categories exist in result
	expectedCategories := []string{"Compute", "Storage", "Database", "Security", "Other"}
	for _, categoryName := range expectedCategories {
		if category, exists := result[categoryName]; !exists {
			t.Errorf("Expected category %s to exist in result", categoryName)
		} else if category.Name != categoryName {
			t.Errorf("Expected category name %s, got %s", categoryName, category.Name)
		}
	}

	// Check that services are properly categorized
	if computeCategory, exists := result["Compute"]; exists {
		if !contains(computeCategory.Services, "ec2") {
			t.Error("Expected EC2 to be in Compute category")
		}
		if !contains(computeCategory.Services, "lambda") {
			t.Error("Expected Lambda to be in Compute category")
		}
	}

	if storageCategory, exists := result["Storage"]; exists {
		if !contains(storageCategory.Services, "s3") {
			t.Error("Expected S3 to be in Storage category")
		}
	}

	if otherCategory, exists := result["Other"]; exists {
		if !contains(otherCategory.Services, "unknown-service") {
			t.Error("Expected unknown-service to be in Other category")
		}
	}
}

func TestServiceCategorizer_GetServiceMetadata(t *testing.T) {
	sc := NewServiceCategorizer()

	// Test with existing service
	metadata, exists := sc.GetServiceMetadata("ec2")
	if !exists {
		t.Fatal("Expected EC2 metadata to exist")
	}
	if metadata.Name != "EC2" {
		t.Errorf("Expected EC2 name, got %s", metadata.Name)
	}
	if metadata.Category != "Compute" {
		t.Errorf("Expected Compute category, got %s", metadata.Category)
	}

	// Test with non-existing service
	_, exists = sc.GetServiceMetadata("non-existing-service")
	if exists {
		t.Error("Expected non-existing service to not exist")
	}
}

func TestServiceCategorizer_GetCategories(t *testing.T) {
	sc := NewServiceCategorizer()
	categories := sc.GetCategories()

	if len(categories) == 0 {
		t.Fatal("Expected at least one category")
	}

	// Check that categories are sorted by name
	for i := 1; i < len(categories); i++ {
		if categories[i-1].Name >= categories[i].Name {
			t.Errorf("Categories are not sorted: %s >= %s", categories[i-1].Name, categories[i].Name)
		}
	}

	// Check that we have expected categories
	categoryNames := make([]string, len(categories))
	for i, cat := range categories {
		categoryNames[i] = cat.Name
	}

	expectedCategories := []string{"AI/ML", "Analytics", "Compute", "Database", "Developer Tools", "IoT", "Management", "Migration", "Networking", "Other", "Security", "Storage"}
	if !stringSlicesEqual(categoryNames, expectedCategories) {
		t.Errorf("Expected categories %v, got %v", expectedCategories, categoryNames)
	}
}

func TestServiceCategorizer_GetCategory(t *testing.T) {
	sc := NewServiceCategorizer()

	// Test with existing category
	category, exists := sc.GetCategory("Compute")
	if !exists {
		t.Fatal("Expected Compute category to exist")
	}
	if category.Name != "Compute" {
		t.Errorf("Expected Compute category name, got %s", category.Name)
	}

	// Test with non-existing category
	_, exists = sc.GetCategory("NonExistingCategory")
	if exists {
		t.Error("Expected non-existing category to not exist")
	}
}

func TestServiceCategorizer_SearchServices(t *testing.T) {
	sc := NewServiceCategorizer()

	// Test search by service name
	results := sc.SearchServices("EC2")
	if len(results) == 0 {
		t.Fatal("Expected to find EC2 in search results")
	}

	foundEC2 := false
	for _, result := range results {
		if result.Name == "EC2" {
			foundEC2 = true
			break
		}
	}
	if !foundEC2 {
		t.Error("Expected to find EC2 in search results")
	}

	// Test search by description
	results = sc.SearchServices("virtual servers")
	if len(results) == 0 {
		t.Fatal("Expected to find services with 'virtual servers' in description")
	}

	// Test search by category
	results = sc.SearchServices("compute")
	if len(results) == 0 {
		t.Fatal("Expected to find services in compute category")
	}

	// Test case insensitive search
	results = sc.SearchServices("ec2")
	if len(results) == 0 {
		t.Fatal("Expected case insensitive search to work")
	}

	// Test search with no results
	results = sc.SearchServices("nonexistent")
	if len(results) != 0 {
		t.Errorf("Expected no results for 'nonexistent', got %d", len(results))
	}
}

func TestServiceCategorizer_FilterByCategory(t *testing.T) {
	sc := NewServiceCategorizer()

	// Test filtering by Compute category
	results := sc.FilterByCategory("Compute")
	if len(results) == 0 {
		t.Fatal("Expected to find services in Compute category")
	}

	// Check that all results are in Compute category
	for _, result := range results {
		if result.Category != "Compute" {
			t.Errorf("Expected all results to be in Compute category, got %s", result.Category)
		}
	}

	// Test filtering by non-existing category
	results = sc.FilterByCategory("NonExistingCategory")
	if len(results) != 0 {
		t.Errorf("Expected no results for non-existing category, got %d", len(results))
	}
}

func TestServiceCategorizer_GetPopularServices(t *testing.T) {
	sc := NewServiceCategorizer()

	results := sc.GetPopularServices()
	if len(results) == 0 {
		t.Fatal("Expected to find popular services")
	}

	// Check that all results are marked as popular
	for _, result := range results {
		if !result.Popular {
			t.Errorf("Expected all results to be popular, got %s", result.Name)
		}
	}

	// Check that results are sorted by name
	for i := 1; i < len(results); i++ {
		if results[i-1].Name >= results[i].Name {
			t.Errorf("Popular services are not sorted: %s >= %s", results[i-1].Name, results[i].Name)
		}
	}
}

func TestServiceCategorizer_GetNewServices(t *testing.T) {
	sc := NewServiceCategorizer()

	results := sc.GetNewServices()
	// Note: We don't have any services marked as new in our test data
	// This test verifies the function works correctly even with no results
	if len(results) != 0 {
		t.Errorf("Expected no new services, got %d", len(results))
	}
}

func TestServiceCategorizer_GetServiceCount(t *testing.T) {
	sc := NewServiceCategorizer()

	count := sc.GetServiceCount()
	if count == 0 {
		t.Fatal("Expected at least one service")
	}

	// Count should match the number of services in metadata
	expectedCount := len(sc.metadata)
	if count != expectedCount {
		t.Errorf("Expected service count %d, got %d", expectedCount, count)
	}
}

func TestServiceCategorizer_GetCategoryCount(t *testing.T) {
	sc := NewServiceCategorizer()

	count := sc.GetCategoryCount()
	expectedCount := 12 // We have 12 predefined categories
	if count != expectedCount {
		t.Errorf("Expected category count %d, got %d", expectedCount, count)
	}
}

func TestServiceCategorizer_GetServicesByCategory(t *testing.T) {
	sc := NewServiceCategorizer()

	result := sc.GetServicesByCategory()
	if len(result) == 0 {
		t.Fatal("Expected at least one category")
	}

	// Check that we have the expected categories
	expectedCategories := []string{"Compute", "Storage", "Database", "Networking", "Security", "Management", "Analytics", "AI/ML", "Developer Tools", "Migration", "IoT", "Other"}
	for _, categoryName := range expectedCategories {
		if _, exists := result[categoryName]; !exists {
			t.Errorf("Expected category %s to exist in result", categoryName)
		}
	}

	// Check that services are properly categorized
	if computeServices, exists := result["Compute"]; exists {
		if !contains(computeServices, "ec2") {
			t.Error("Expected EC2 to be in Compute category")
		}
		if !contains(computeServices, "lambda") {
			t.Error("Expected Lambda to be in Compute category")
		}
	}
}

func TestServiceCategorizer_SortServices(t *testing.T) {
	sc := NewServiceCategorizer()

	// Test that services within categories are sorted
	services := []string{"lambda", "ec2", "eks", "ecs"}
	result := sc.CategorizeServices(services)

	if computeCategory, exists := result["Compute"]; exists {
		// Check that services are sorted
		for i := 1; i < len(computeCategory.Services); i++ {
			if computeCategory.Services[i-1] >= computeCategory.Services[i] {
				t.Errorf("Services are not sorted: %s >= %s", computeCategory.Services[i-1], computeCategory.Services[i])
			}
		}
	}
}

func TestServiceCategorizer_EdgeCases(t *testing.T) {
	sc := NewServiceCategorizer()

	// Test with empty service list
	result := sc.CategorizeServices([]string{})
	if len(result) == 0 {
		t.Fatal("Expected at least one category even with empty service list")
	}

	// Test with nil service list
	result = sc.CategorizeServices(nil)
	if len(result) == 0 {
		t.Fatal("Expected at least one category even with nil service list")
	}

	// Test with duplicate services
	services := []string{"ec2", "ec2", "s3", "s3"}
	result = sc.CategorizeServices(services)

	// Check that duplicates are handled (should not cause errors)
	if computeCategory, exists := result["Compute"]; exists {
		ec2Count := 0
		for _, service := range computeCategory.Services {
			if service == "ec2" {
				ec2Count++
			}
		}
		if ec2Count != 2 {
			t.Errorf("Expected 2 EC2 services, got %d", ec2Count)
		}
	}
}

// Helper functions for testing
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Benchmark tests
func BenchmarkServiceCategorizer_CategorizeServices(b *testing.B) {
	sc := NewServiceCategorizer()
	services := []string{"ec2", "s3", "lambda", "rds", "iam", "cloudwatch", "dynamodb", "sns", "sqs", "apigateway"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sc.CategorizeServices(services)
	}
}

func BenchmarkServiceCategorizer_SearchServices(b *testing.B) {
	sc := NewServiceCategorizer()
	query := "compute"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sc.SearchServices(query)
	}
}

func BenchmarkServiceCategorizer_FilterByCategory(b *testing.B) {
	sc := NewServiceCategorizer()
	category := "Compute"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sc.FilterByCategory(category)
	}
}
