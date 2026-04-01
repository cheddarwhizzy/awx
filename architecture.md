# Architecture Documentation

## Project Overview

**aws-fzf-tool** is an interactive TUI wrapper around the AWS CLI that dynamically discovers services and operations without hard-coding resource schemas. Think "k9s for AWS" but read-only for MVP.

## Technology Stack

- **Language:** Go 1.22+
- **TUI Framework:** Bubble Tea (`github.com/charmbracelet/bubbletea`)
- **UI Components:** Bubbles (`github.com/charmbracelet/bubbles`)
- **Styling:** Lip Gloss (`github.com/charmbracelet/lipgloss`)
- **JSON Processing:** GJSON (`github.com/tidwall/gjson`)
- **Fuzzy Search:** Go Fuzzy Finder (`github.com/ktr0731/go-fuzzyfinder`)
- **AWS Integration:** AWS CLI (shell out)

## System Architecture

### High-Level Components

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   TUI Layer     │    │   Runtime Layer  │    │   AWS CLI       │
│                 │    │                  │    │                 │
│ • App State     │◄──►│ • Service Reg    │◄──►│ • Shell Exec    │
│ • Views/UI      │    │ • Query Builder  │    │ • Profile/Region│
│ • Navigation    │    │ • Pagination     │    │ • JSON Output   │
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                       │
         ▼                       ▼
┌─────────────────┐    ┌──────────────────┐
│   Model Layer   │    │   Utility Layer  │
│                 │    │                  │
│ • Botocore Load │    │ • JSON Utils     │
│ • Type Defs     │    │ • Path Detection │
│ • Shape Parsing │    │ • Pretty Print   │
└─────────────────┘    └──────────────────┘
```

### Directory Structure

```
.
├─ cmd/awx/main.go                  # Entry point
├─ internal/awscli/exec.go          # AWS CLI execution wrapper
├─ internal/models/loader.go        # Botocore model loading
├─ internal/models/types.go         # Data structures
├─ internal/runtime/registry.go     # Service discovery
├─ internal/runtime/query.go        # Query building & JMESPath
├─ internal/ui/                     # TUI components
│  ├─ app.go                        # Main app state machine
│  ├─ profile_picker.go             # Profile selection
│  ├─ region_picker.go              # Region selection
│  ├─ service_picker.go             # Service selection
│  ├─ operation_picker.go           # Operation selection
│  ├─ param_form.go                 # Dynamic parameter forms
│  ├─ results_list.go               # Results table with filtering
│  ├─ detail_view.go                # JSON detail view
│  └─ styles.go                     # UI styling
├─ internal/util/jsonutil.go        # JSON utilities
├─ go.mod / go.sum                  # Go modules
├─ Makefile                         # Build automation
└─ README.md                        # Documentation
```

## Data Flow

### 1. Initialization
1. Load available AWS profiles
2. Load available regions
3. Initialize Botocore model loader
4. Start TUI application

### 2. Service Discovery
1. User selects profile/region
2. Load Botocore models for available services
3. Filter to read-only operations (List*, Describe*)
4. Present service picker

### 3. Operation Execution
1. User selects service and operation
2. Build dynamic form from operation input shape
3. User fills parameters
4. Execute AWS CLI command with JMESPath projection
5. Display results in filtered table

### 4. Result Navigation
1. Fuzzy filter across result columns
2. Select item for detail view
3. Pretty-print JSON with field selection
4. Handle pagination automatically

## Key Design Decisions

### AWS CLI Integration
- **Shell out approach:** Reuse existing AWS CLI configuration, profiles, and authentication
- **No direct AWS SDK:** Avoid credential management complexity
- **JSON output:** Use `--output json` for structured data

### Model Discovery Strategy
1. **Primary:** Botocore model files (`service-2.json`, `paginators-1.json`)
2. **Fallback:** CLI skeleton generation (`--generate-cli-skeleton`)

### TUI Architecture
- **Bubble Tea:** State machine-based TUI framework
- **View-based:** Separate views for each screen
- **Navigation:** Stack-based navigation with back functionality

### Data Processing
- **GJSON:** Fast JSON field access and path queries
- **JMESPath:** AWS-native query language for projections
- **Pagination:** Automatic handling based on service paginators

## Security Considerations

- **Read-only operations:** Only allow List*/Describe* operations
- **Secret redaction:** Hide sensitive values in list view
- **Profile isolation:** Respect AWS profile boundaries
- **No credential storage:** Use existing AWS CLI authentication

## Performance Requirements

- **Fast filtering:** Support ~5k rows with real-time fuzzy search
- **Efficient pagination:** Load data incrementally
- **Model caching:** Cache loaded Botocore models
- **Responsive UI:** Maintain 60fps during interactions

## Error Handling

- **AWS CLI failures:** Graceful error display
- **Missing models:** Fallback to skeleton generation
- **Network issues:** Clear error messages
- **Invalid parameters:** Form validation

## Testing Strategy

- **Unit tests:** Individual component testing
- **Integration tests:** AWS CLI interaction testing
- **Mock AWS CLI:** Fake binary for CI testing
- **TUI testing:** Automated UI interaction testing

## AWS TUI Wrapper Implementation Details

### Core Workflow

1. **Initialization:**
   - Load AWS profiles from `~/.aws/config` and `~/.aws/credentials`
   - Discover available regions from AWS CLI
   - Initialize Botocore model loader with fallback strategy
   - Start TUI application with profile/region picker

2. **Service Discovery:**
   - Load Botocore models for available services
   - Filter operations to read-only (List*, Describe*)
   - Cache service models for performance
   - Present service picker with fuzzy search

3. **Operation Execution:**
   - Build dynamic parameter form from operation input shape
   - Validate required parameters
   - Execute AWS CLI command with JMESPath projection
   - Parse JSON output and detect array paths

4. **Result Display:**
   - Display results in filtered table with fuzzy search
   - Support column selection and customization
   - Handle pagination automatically
   - Provide detail view with pretty-printed JSON

### Key Implementation Patterns

**Model Loading Strategy:**
```go
// Try Botocore models first
if model, err := loadBotocoreModel(service); err == nil {
    return model, nil
}
// Fallback to CLI skeleton generation
return generateSkeletonModel(service, operation)
```

**JMESPath Generation:**
```go
// Auto-detect array path from output shape
arrayPath := detectArrayPath(outputShape)
// Generate projection for selected columns
projection := buildJMESPathProjection(arrayPath, columns)
```

**TUI State Management:**
```go
// Navigation stack for back functionality
type AppState struct {
    currentView View
    navigationStack []View
    selectedProfile string
    selectedRegion string
    selectedService string
    selectedOperation string
}
```

### Performance Optimizations

**Caching Strategy:**
- Cache loaded Botocore models in memory
- Cache service discovery results
- Cache JMESPath projections for common operations
- Implement LRU cache for large datasets

**Fuzzy Search Optimization:**
- Pre-index searchable fields
- Use efficient string matching algorithms
- Limit search scope to visible items
- Implement debouncing for real-time search

**Memory Management:**
- Stream large JSON responses
- Implement pagination for large result sets
- Use object pooling for frequent allocations
- Garbage collect unused data structures

## Comprehensive Resource Type Support

### Intelligent Service Discovery

The system intelligently discovers and includes all AWS resource types through multiple discovery mechanisms:

1. **AWS CLI Service Discovery:**
   - Query `aws help` for available services
   - Use `aws configure list-profiles` for profile discovery
   - Execute `aws <service> help` for operation discovery
   - Filter to read-only operations (List*, Describe*, Get*)

2. **Botocore Model Integration:**
   - Scan all Botocore service-2.json files
   - Load paginators-1.json for pagination support
   - Cache models for performance
   - Fallback to CLI skeleton generation

3. **Dynamic Operation Detection:**
   - Parse AWS CLI help output for operations
   - Filter operations by read-only patterns
   - Extract input/output shapes dynamically
   - Support for all AWS service patterns

### Service Categories

Services are intelligently categorized for better UX:

- **Compute:** EC2, Lambda, ECS, EKS, Batch, Lightsail
- **Storage:** S3, EBS, EFS, FSx, Storage Gateway
- **Database:** RDS, DynamoDB, ElastiCache, Redshift, Neptune
- **Networking:** VPC, CloudFront, Route53, API Gateway, ELB
- **Security:** IAM, KMS, Secrets Manager, SSM, GuardDuty
- **Management:** CloudWatch, CloudTrail, Config, Systems Manager
- **Analytics:** Kinesis, EMR, Athena, QuickSight, Glue
- **AI/ML:** SageMaker, Comprehend, Rekognition, Textract
- **Developer Tools:** CodeCommit, CodeBuild, CodeDeploy, CodePipeline
- **Migration:** DMS, SMS, Server Migration Service

### Intelligent Column Detection

The system automatically detects optimal columns for each resource type:

1. **Common Patterns:**
   - ID fields (InstanceId, FunctionName, BucketName)
   - Status fields (State, Status, StateReason)
   - Timestamp fields (CreatedTime, LastModified, LaunchTime)
   - Type fields (InstanceType, Runtime, Engine)

2. **Service-Specific Intelligence:**
   - EC2: InstanceId, InstanceType, State, LaunchTime, PublicIpAddress
   - S3: Name, CreationDate, Size, StorageClass
   - RDS: DBInstanceIdentifier, Engine, DBInstanceStatus, AllocatedStorage
   - Lambda: FunctionName, Runtime, LastModified, State

3. **Dynamic Detection:**
   - Analyze output shapes for array paths
   - Extract common field patterns
   - Prioritize fields by importance
   - Support nested field access

## Future Extensibility

- **Plugin system:** Support for custom service handlers
- **Export functionality:** CSV/JSON export capabilities
- **Session persistence:** Remember last selections
- **Custom columns:** User-defined result columns
- **Multi-account support:** Switch between AWS accounts
- **Custom themes:** User-defined color schemes
- **Keyboard shortcuts:** Customizable hotkeys
- **Scripting support:** Automation and batch operations