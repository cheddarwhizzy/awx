# Resource-Centric FZF Selector - Extension Plan

## Current Status ✅

**Completed:**
- ✅ `internal/resources` package with `ResourceItem` and `ResourceProvider` interface
- ✅ `EC2InstancesProvider` implementation
- ✅ `ui.SelectResourceWithFZF` helper for fzf-based selection
- ✅ `resources.StartSSMSession` action for EC2 SSM connections
- ✅ CLI subcommand `awx ec2 ssm` wired up
- ✅ Phase 1.1 - Flexible FZF Column Formatting (completed)
- ✅ Phase 2.1 - RDS Instances (completed)
- ✅ Phase 2.2 - S3 Buckets (completed)
- ✅ Phase 2.3 - Lambda Functions (completed)
- ✅ Phase 2.4 - ECS Services/Tasks (completed)
- ✅ Phase 2.5 - CloudWatch Log Groups (completed)
- ✅ Phase 1.3 - Enhanced Error Handling (error types created)
- ✅ Phase 4.3 - Documentation (README updated)

## Phase 1: Core Infrastructure Enhancements

### 1.1 Flexible FZF Column Formatting
**Goal:** Make `SelectResourceWithFZF` accept custom column definitions per resource type.

**Tasks:**
- [x] Add `ColumnFormatter` interface to `internal/resources`:
  ```go
  type ColumnFormatter interface {
      FormatHeader() string
      FormatItem(item ResourceItem) string
      ParseSelection(selected string) (string, error) // Extract ID from fzf output
  }
  ```
- [x] Create default formatter for EC2 instances (current behavior)
- [x] Update `ui.SelectResourceWithFZF` to accept optional `ColumnFormatter`
- [ ] Add tests for custom formatters

**Files to modify:**
- `internal/resources/resources.go` - Add interface
- `internal/ui/fzf_select.go` - Accept formatter parameter
- `internal/resources/ec2_instances.go` - Implement formatter

### 1.2 Resource Action Framework
**Goal:** Standardize how actions are attached to resources.

**Tasks:**
- [ ] Define `ResourceAction` interface:
  ```go
  type ResourceAction interface {
      Name() string
      Description() string
      Execute(ctx context.Context, executor *awscli.Executor, item ResourceItem, profile, region string) error
  }
  ```
- [ ] Create `ActionRegistry` to map service+resource+action combinations
- [ ] Refactor `StartSSMSession` to implement `ResourceAction`
- [ ] Add action discovery/listing helpers

**Files to create:**
- `internal/resources/actions.go` - Action interfaces and registry
- `internal/resources/actions_ssm.go` - SSM action implementation

**Files to modify:**
- `internal/resources/ssm.go` - Refactor to use action interface

### 1.3 Enhanced Error Handling & User Feedback
**Goal:** Improve UX for empty results, errors, and cancellations.

**Tasks:**
- [x] Add structured error types for common scenarios:
  - [x] `ErrNoResourcesFound`
  - [x] `ErrResourceNotFound`
  - [x] `ErrActionFailed`
- [ ] Add progress indicators for long-running list operations
- [ ] Add retry logic for transient AWS API failures
- [ ] Improve error messages with actionable suggestions

**Files to create:**
- [x] `internal/resources/errors.go`

## Phase 2: Additional AWS Services

### 2.1 RDS Instances
**Goal:** `awx rds <action>` for RDS database instances.

**Tasks:**
- [x] Create `RDSInstancesProvider`:
  - List RDS instances via `aws rds describe-db-instances`
  - Extract: DBInstanceIdentifier, Engine, Status, Endpoint, Tags
  - Filter by status (available, stopped, etc.)
- [x] Create RDS-specific column formatter
- [x] Add actions:
  - [x] `connect` - Generate connection string / psql command
  - [x] `logs` - Tail CloudWatch logs for the instance
  - [x] `describe` - Show full instance details
- [x] Wire up `awx rds connect`, `awx rds logs`, `awx rds describe`

**Files to create:**
- `internal/resources/rds_instances.go`
- `internal/resources/actions_rds.go`

**CLI commands:**
```bash
awx rds connect    # Select instance, show connection string
awx rds logs       # Select instance, tail logs
awx rds describe   # Select instance, show full details
```

### 2.2 S3 Buckets
**Goal:** `awx s3 <action>` for S3 buckets.

**Tasks:**
- [x] Create `S3BucketsProvider`:
  - List buckets via `aws s3api list-buckets`
  - Extract: Name, CreationDate, Region
  - Optionally fetch bucket metadata (size, object count) via `aws s3api list-objects-v2`
- [x] Create S3-specific column formatter
- [x] Add actions:
  - [x] `ls` - List objects in bucket (with fzf selection)
  - [x] `sync` - Generate sync command
  - [x] `describe` - Show bucket details (location/versioning/encryption)
- [x] Wire up `awx s3 ls`, `awx s3 sync`, `awx s3 describe`

**Files to create:**
- `internal/resources/s3_buckets.go`
- `internal/resources/actions_s3.go`

**CLI commands:**
```bash
awx s3 ls          # Select bucket, list objects
awx s3 sync        # Select bucket, generate sync command
awx s3 describe    # Select bucket, show details
```

### 2.3 Lambda Functions
**Goal:** `awx lambda <action>` for Lambda functions.

**Tasks:**
- [x] Create `LambdaFunctionsProvider`:
  - List functions via `aws lambda list-functions`
  - Extract: FunctionName, Runtime, LastModified, CodeSize
- [x] Create Lambda-specific column formatter
- [x] Add actions:
  - [x] `invoke` - Invoke function with payload (interactive default)
  - [x] `logs` - Tail CloudWatch logs
  - [x] `describe` - Show function configuration
- [x] Wire up `awx lambda invoke`, `awx lambda logs`, `awx lambda describe`

**Files to create:**
- `internal/resources/lambda_functions.go`
- `internal/resources/actions_lambda.go`

**CLI commands:**
```bash
awx lambda invoke   # Select function, invoke with payload
awx lambda logs     # Select function, tail logs
awx lambda describe # Select function, show config
```

### 2.4 ECS Services / Tasks
**Goal:** `awx ecs <action>` for ECS services and tasks.

**Tasks:**
- [x] Create `ECSServicesProvider`:
  - List services via `aws ecs list-services` + `describe-services`
  - Extract: ServiceName, ClusterName, Status, RunningCount, DesiredCount
- [x] Create `ECSTasksProvider`:
  - List tasks via `aws ecs list-tasks` + `describe-tasks`
  - Extract: TaskArn, TaskDefinition, Status, StartedAt
- [x] Create ECS-specific column formatters
- [x] Add actions:
  - [x] `logs` - Tail CloudWatch logs for service/task
  - [x] `exec` - Start ECS exec session (if supported)
  - [x] `describe` - Show full service/task details
- [x] Wire up `awx ecs service logs`, `awx ecs task exec`, etc.

**Files to create:**
- `internal/resources/ecs_services.go`
- `internal/resources/ecs_tasks.go`
- `internal/resources/actions_ecs.go`

**CLI commands:**
```bash
awx ecs service logs  # Select service, tail logs
awx ecs task exec     # Select task, start exec session
awx ecs service describe
```

### 2.5 CloudWatch Log Groups
**Goal:** `awx logs <action>` for CloudWatch log groups.

**Tasks:**
- [x] Create `LogGroupsProvider`:
  - List log groups via `aws logs describe-log-groups`
  - Extract: LogGroupName, CreationTime, StoredBytes
- [x] Create LogGroups-specific column formatter
- [x] Add actions:
  - [x] `tail` - Tail log streams (with stream selection)
  - [x] `search` - Search logs with filter pattern
  - [x] `describe` - Show log group details
- [x] Wire up `awx logs tail`, `awx logs search`

**Files to create:**
- `internal/resources/log_groups.go`
- `internal/resources/actions_logs.go`

**CLI commands:**
```bash
awx logs tail    # Select log group, tail streams
awx logs search  # Select log group, search with filter
```

## Phase 3: Advanced Features

### 3.1 Multi-Resource Selection
**Goal:** Allow selecting multiple resources for batch operations.

**Tasks:**
- [ ] Add `--multi` flag to fzf selection
- [ ] Update `SelectResourceWithFZF` to return `[]ResourceItem` when multi-selection enabled
- [ ] Add batch action support (e.g., `awx ec2 stop --multi`)

### 3.2 Resource Filtering
**Goal:** Pre-filter resources before fzf selection.

**Tasks:**
- [ ] Add filter flags (e.g., `--state running`, `--tag Environment=prod`)
- [ ] Update providers to accept filter parameters
- [ ] Apply filters in `List()` methods

**Example:**
```bash
awx ec2 ssm --state running --tag Environment=prod
```

### 3.3 Resource Caching
**Goal:** Cache resource lists for faster repeated access.

**Tasks:**
- [ ] Add in-memory cache with TTL to providers
- [ ] Add `--refresh` flag to bypass cache
- [ ] Implement cache invalidation on errors

### 3.4 Interactive Resource Details
**Goal:** Show detailed resource information in a pager/viewer.

**Tasks:**
- [ ] Add `describe` action that shows full JSON/details
- [ ] Use `less` or similar pager for long output
- [ ] Add field extraction helpers (e.g., show just ARN, just tags)

## Phase 4: Testing & Documentation

### 4.1 Unit Tests
**Tasks:**
- [ ] Test all resource providers with mock AWS CLI responses
- [ ] Test fzf selection with various inputs
- [ ] Test action execution (mocked)
- [ ] Test error handling paths

**Files to create:**
- `internal/resources/ec2_instances_test.go`
- `internal/resources/rds_instances_test.go`
- `internal/resources/s3_buckets_test.go`
- `internal/resources/lambda_functions_test.go`
- `internal/resources/ecs_services_test.go`
- `internal/resources/log_groups_test.go`
- `internal/ui/fzf_select_test.go`
- `internal/resources/actions_test.go`

### 4.2 Integration Tests
**Tasks:**
- [ ] Test end-to-end flows with fake AWS CLI
- [ ] Test subcommand routing
- [ ] Test profile/region resolution

### 4.3 Documentation
**Tasks:**
- [x] Update README.md with resource-centric commands
- [x] Add examples for each service/action combination
- [ ] Document how to add new providers/actions
- [ ] Add architecture diagram showing resource → action flow

**Files to modify:**
- [x] `README.md` - Add resource-centric usage section
- [ ] `ARCHITECTURE.md` - Document resource provider pattern (create if needed)

## Phase 5: CLI Improvements

### 5.1 Better Subcommand Routing
**Goal:** Use a proper CLI library (Cobra) for better UX.

**Tasks:**
- [ ] Add Cobra dependency
- [ ] Refactor subcommand handling to use Cobra
- [ ] Add `awx --help` with service/action discovery
- [ ] Add command completion (bash/zsh)

**Example structure:**
```
awx
  ├── ec2
  │   ├── ssm
  │   ├── describe
  │   └── stop
  ├── rds
  │   ├── connect
  │   └── logs
  └── s3
      ├── ls
      └── sync
```

### 5.2 Global Flags
**Tasks:**
- [ ] Add `--output` flag (json, table, fzf)
- [ ] Add `--quiet` flag for scripting
- [ ] Add `--verbose` flag for debug output

## Implementation Priority

**High Priority (MVP Extension):**
1. Phase 1.1 - Flexible column formatting (needed for other services)
2. Phase 2.1 - RDS instances (common use case)
3. Phase 2.3 - Lambda functions (common use case)
4. Phase 4.1 - Unit tests for new code

**Medium Priority:**
5. Phase 1.2 - Resource action framework (cleaner architecture)
6. Phase 2.2 - S3 buckets
7. Phase 2.4 - ECS services/tasks
8. Phase 2.5 - CloudWatch logs
9. Phase 4.2 - Integration tests

**Low Priority (Nice to Have):**
10. Phase 3 - Advanced features (multi-select, filtering, caching)
11. Phase 5 - CLI improvements (Cobra migration)

## Next Immediate Steps

1. **Start with Phase 1.1** - Make fzf selector flexible
2. **Then Phase 2.1** - Add RDS provider as first extension
3. **Add tests** - Ensure quality as we extend

This plan provides a clear roadmap for extending the resource-centric pattern to cover the most common AWS operations while maintaining code quality and consistency.

