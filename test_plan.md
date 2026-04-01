# Test Plan

## Overview

This document outlines the comprehensive testing strategy for the **aws-fzf-tool** Go project.

## Testing Philosophy

- **Test-Driven Development:** Write tests before implementation
- **Comprehensive Coverage:** Aim for >80% code coverage
- **Fast Feedback:** Tests should run quickly (<30 seconds)
- **Reliable:** Tests should be deterministic and stable
- **Maintainable:** Tests should be easy to understand and modify

## Test Categories

### 1. Unit Tests

**Scope:** Individual functions and methods
**Framework:** Go's built-in `testing` package
**Coverage Target:** >90%

#### Components to Test

**Model Layer:**
- `internal/models/loader.go`
  - Botocore model loading
  - Skeleton generation fallback
  - Model parsing and validation
- `internal/models/types.go`
  - Data structure serialization/deserialization
  - Type validation

**Runtime Layer:**
- `internal/runtime/registry.go`
  - Service discovery
  - Operation filtering
  - Read-only operation detection
- `internal/runtime/query.go`
  - JMESPath generation
  - Parameter validation
  - Query building

**AWS CLI Layer:**
- `internal/awscli/exec.go`
  - Command execution
  - Error handling
  - Output parsing

**Utility Layer:**
- `internal/util/jsonutil.go`
  - JSON pretty printing
  - Field extraction
  - Array path detection

**TUI Layer:**
- `internal/ui/*.go`
  - State transitions
  - Input validation
  - View rendering

### 2. Integration Tests

**Scope:** Component interactions
**Framework:** Go's built-in `testing` package
**Coverage Target:** >70%

#### Test Scenarios

**AWS CLI Integration:**
- Profile and region selection
- Command execution with various parameters
- Error handling for invalid commands
- Output parsing and validation

**Model Loading:**
- Botocore model loading from various sources
- Fallback to skeleton generation
- Service and operation discovery

**TUI Navigation:**
- Screen transitions
- User input handling
- State persistence

### 3. End-to-End Tests

**Scope:** Complete user workflows
**Framework:** Custom test harness
**Coverage Target:** >50%

#### Test Scenarios

**Complete Workflows:**
1. Profile selection → Service selection → Operation execution
2. Parameter form filling → Results display → Detail view
3. Filtering and searching → Column selection → Export

**Error Scenarios:**
1. Invalid AWS credentials
2. Network connectivity issues
3. Invalid service/operation combinations
4. Malformed AWS CLI output

### 4. Performance Tests

**Scope:** Performance and scalability
**Framework:** Go's built-in `testing` package with benchmarks
**Targets:** Response time, memory usage, CPU usage

#### Benchmarks

**JSON Processing:**
- Large JSON response parsing
- JMESPath query execution
- Field extraction performance

**Fuzzy Search:**
- Search performance with large datasets
- Memory usage during filtering
- Real-time search responsiveness

**TUI Rendering:**
- Screen update performance
- Large table rendering
- Input response time

## Test Data Management

### Mock AWS CLI

Create a fake AWS CLI binary for testing:

```go
// cmd/fake-aws/main.go
// Simulates AWS CLI responses based on service/operation
```

**Mock Responses:**
- EC2 DescribeInstances
- SSM DescribeParameters  
- Lambda ListFunctions
- Error responses for invalid operations

### Test Fixtures

**JSON Fixtures:**
- `testdata/ec2-describe-instances.json`
- `testdata/ssm-describe-parameters.json`
- `testdata/lambda-list-functions.json`

**Botocore Models:**
- `testdata/botocore/service-2.json`
- `testdata/botocore/paginators-1.json`

## Test Execution

### Local Development

```bash
# Run all tests
go test ./...

# Run with coverage
go test -race -cover ./...

# Run specific package
go test ./internal/models/...

# Run benchmarks
go test -bench=. ./...

# Run with verbose output
go test -v ./...
```

### CI/CD Pipeline

```yaml
# .github/workflows/test.yml
name: Test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v3
        with:
          go-version: '1.22'
      - name: Run tests
        run: go test -race -cover ./...
      - name: Run benchmarks
        run: go test -bench=. ./...
```

## Coverage Requirements

### Minimum Coverage Targets

- **Overall:** >80%
- **Unit Tests:** >90%
- **Integration Tests:** >70%
- **Critical Paths:** >95%

### Coverage Reporting

```bash
# Generate coverage report
go test -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Coverage by function
go tool cover -func=coverage.out
```

## Test Quality Guidelines

### Test Naming

```go
func TestLoadServiceModel_WithValidBotocoreModel_ReturnsServiceModel(t *testing.T) {
    // Test implementation
}

func TestLoadServiceModel_WithMissingModel_FallsBackToSkeleton(t *testing.T) {
    // Test implementation
}
```

### Test Structure

```go
func TestFunction(t *testing.T) {
    // Arrange
    input := "test input"
    expected := "expected output"
    
    // Act
    result := Function(input)
    
    // Assert
    assert.Equal(t, expected, result)
}
```

### Test Data

- Use table-driven tests for multiple scenarios
- Create helper functions for common setup
- Use test fixtures for complex data
- Mock external dependencies

## Continuous Integration

### Pre-commit Hooks

```bash
#!/bin/bash
# .git/hooks/pre-commit
go test ./...
go vet ./...
gofmt -l .
go mod tidy
```

### Automated Testing

- Run tests on every commit
- Run tests on pull requests
- Run performance tests nightly
- Generate coverage reports

## Test Maintenance

### Regular Tasks

- Review and update test coverage
- Refactor tests for maintainability
- Update test data as needed
- Monitor test performance

### Test Documentation

- Document test scenarios
- Maintain test data documentation
- Update test plan as features change
- Document test environment setup

## AWS TUI Wrapper Specific Tests

### MVP Service Testing

**EC2 DescribeInstances:**
- Test instance listing with proper column detection
- Verify fuzzy filtering across instance properties
- Test detail view with instance metadata
- Validate JMESPath projection for table view
- Test pagination with large instance sets

**SSM DescribeParameters:**
- Test parameter listing with secret redaction
- Verify parameter type filtering
- Test detail view with decrypted values toggle
- Validate parameter name fuzzy search
- Test pagination with parameter limits

**Lambda ListFunctions:**
- Test function listing with runtime information
- Verify function name and last modified filtering
- Test detail view with function configuration
- Validate function ARN and metadata display
- Test pagination with function limits

### Comprehensive AWS Service Testing

**Service Discovery Testing:**
- Test AWS CLI service discovery for all available services
- Verify service filtering to read-only operations
- Test service categorization and grouping
- Validate service metadata extraction
- Test error handling for unavailable services

**Compute Services:**
- EC2: Instances, Images, Snapshots, Volumes, Security Groups
- Lambda: Functions, Layers, Event Sources
- ECS: Clusters, Services, Tasks, Task Definitions
- EKS: Clusters, Node Groups, Add-ons
- Batch: Job Queues, Job Definitions, Jobs
- Lightsail: Instances, Databases, Load Balancers

**Storage Services:**
- S3: Buckets, Objects, Bucket Policies
- EBS: Volumes, Snapshots, Volume Types
- EFS: File Systems, Mount Targets, Access Points
- FSx: File Systems, Backups, Data Repositories
- Storage Gateway: Gateways, Volumes, Tapes

**Database Services:**
- RDS: Instances, Clusters, Snapshots, Parameter Groups
- DynamoDB: Tables, Items, Indexes, Streams
- ElastiCache: Clusters, Nodes, Parameter Groups
- Redshift: Clusters, Snapshots, Parameter Groups
- Neptune: Clusters, Instances, Snapshots

**Networking Services:**
- VPC: VPCs, Subnets, Route Tables, Internet Gateways
- CloudFront: Distributions, Origins, Cache Policies
- Route53: Hosted Zones, Records, Health Checks
- API Gateway: APIs, Resources, Methods, Stages
- ELB: Load Balancers, Target Groups, Listeners

**Security Services:**
- IAM: Users, Groups, Roles, Policies
- KMS: Keys, Aliases, Grants
- Secrets Manager: Secrets, Versions, Rotations
- SSM: Parameters, Documents, Maintenance Windows
- GuardDuty: Detectors, Findings, IPSets

**Management Services:**
- CloudWatch: Metrics, Alarms, Dashboards, Logs
- CloudTrail: Trails, Events, Insights
- Config: Rules, Compliance, Configuration Items
- Systems Manager: Documents, Patches, Associations

**Analytics Services:**
- Kinesis: Streams, Firehose, Analytics
- EMR: Clusters, Steps, Applications
- Athena: Workgroups, Data Catalogs, Queries
- QuickSight: Dashboards, Datasets, Analyses
- Glue: Jobs, Crawlers, Databases, Tables

**AI/ML Services:**
- SageMaker: Endpoints, Models, Training Jobs
- Comprehend: Entities, Sentiment, Topics
- Rekognition: Collections, Faces, Labels
- Textract: Documents, Tables, Forms

**Developer Tools:**
- CodeCommit: Repositories, Branches, Commits
- CodeBuild: Projects, Builds, Reports
- CodeDeploy: Applications, Deployments, Groups
- CodePipeline: Pipelines, Actions, Executions

**Migration Services:**
- DMS: Replication Instances, Tasks, Endpoints
- SMS: Servers, Connectors, Applications
- Server Migration Service: Servers, Replication Jobs

### Botocore Model Testing

**Model Loading:**
- Test Botocore model discovery from various paths
- Verify fallback to CLI skeleton generation
- Test model caching and performance
- Validate operation filtering for read-only ops
- Test error handling for corrupted models

**Skeleton Generation:**
- Test CLI skeleton generation for missing models
- Verify input/output shape parsing
- Test parameter validation from skeletons
- Validate operation discovery fallback
- Test error handling for invalid operations

### TUI Interaction Testing

**Navigation Flow:**
- Test profile selection → region selection flow
- Verify service selection → operation selection flow
- Test parameter form → results display flow
- Validate back navigation functionality
- Test error recovery and state management

**User Input:**
- Test fuzzy search across all picker views
- Verify keyboard shortcuts and hotkeys
- Test form validation and error display
- Validate column selection and customization
- Test filtering and search performance

### Performance Testing

**Large Dataset Handling:**
- Test with 5k+ EC2 instances
- Verify fuzzy search performance
- Test pagination with large result sets
- Validate memory usage during filtering
- Test UI responsiveness with large datasets

**AWS CLI Integration:**
- Test command execution performance
- Verify timeout handling for slow operations
- Test error handling for network issues
- Validate output parsing performance
- Test concurrent operation handling

## Success Criteria

A test is successful when:
1. ✅ All tests pass consistently
2. ✅ Coverage targets are met
3. ✅ Tests run in <30 seconds
4. ✅ Tests are deterministic
5. ✅ Tests are maintainable
6. ✅ Performance benchmarks are met
7. ✅ MVP services (EC2, SSM, Lambda) work end-to-end
8. ✅ Botocore model loading and fallback work correctly
9. ✅ TUI navigation and interaction are smooth
10. ✅ Performance meets requirements for large datasets