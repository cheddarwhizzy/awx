# Architecture Decision Records (ADRs)

## ADR-20241219-001: Technology Stack Selection

**Date:** 2024-12-19
**Status:** Accepted
**Context:** Need to select technology stack for AWS CLI TUI wrapper

### Decision

Selected Go 1.22+ as the primary language with the following stack:
- **TUI Framework:** Bubble Tea (`github.com/charmbracelet/bubbletea`)
- **UI Components:** Bubbles (`github.com/charmbracelet/bubbles`)
- **Styling:** Lip Gloss (`github.com/charmbracelet/lipgloss`)
- **JSON Processing:** GJSON (`github.com/tidwall/gjson`)
- **Fuzzy Search:** Go Fuzzy Finder (`github.com/ktr0731/go-fuzzyfinder`)

### Rationale

1. **Go Performance:** Excellent for CLI tools with fast compilation and execution
2. **Bubble Tea Ecosystem:** Mature TUI framework with active community
3. **AWS CLI Integration:** Go's excellent shell execution capabilities
4. **Cross-platform:** Works on macOS, Linux, and Windows
5. **Single Binary:** Easy distribution and installation

### Consequences

**Positive:**
- Fast, efficient CLI tool
- Rich TUI capabilities
- Easy AWS CLI integration
- Single binary distribution

**Negative:**
- Learning curve for TUI development
- Go ecosystem dependency management

## ADR-20241219-002: AWS CLI Integration Strategy

**Date:** 2024-12-19
**Status:** Accepted
**Context:** How to integrate with AWS services

### Decision

Use shell-out approach to AWS CLI rather than direct AWS SDK integration.

### Rationale

1. **Credential Reuse:** Leverage existing AWS CLI configuration and authentication
2. **Profile Management:** Use existing AWS profiles and SSO setup
3. **Simplicity:** Avoid credential management complexity
4. **Consistency:** Same behavior as manual AWS CLI usage
5. **Feature Parity:** Access to all AWS CLI features and flags

### Consequences

**Positive:**
- No credential management needed
- Reuses existing AWS setup
- Access to all AWS CLI features
- Consistent with user expectations

**Negative:**
- Dependency on AWS CLI installation
- Shell execution overhead
- Limited to AWS CLI capabilities

## ADR-20241219-003: Model Discovery Strategy

**Date:** 2024-12-19
**Status:** Accepted
**Context:** How to discover AWS service operations and schemas

### Decision

Implement dual-path model discovery:
1. **Primary:** Botocore model files (`service-2.json`, `paginators-1.json`)
2. **Fallback:** CLI skeleton generation (`--generate-cli-skeleton`)

### Rationale

1. **Completeness:** Botocore models provide complete operation definitions
2. **Reliability:** Fallback ensures functionality even without models
3. **Performance:** Cached models are faster than skeleton generation
4. **Accuracy:** Botocore models are authoritative source

### Consequences

**Positive:**
- Complete operation definitions
- Reliable fallback mechanism
- Better performance with cached models
- Accurate parameter validation

**Negative:**
- Complexity in model loading
- Dependency on Botocore model availability
- Two different data sources to maintain

## ADR-20241219-004: Security Model

**Date:** 2024-12-19
**Status:** Accepted
**Context:** Security considerations for AWS resource access

### Decision

Implement read-only security model with secret redaction.

### Rationale

1. **Safety:** Prevent accidental modifications to AWS resources
2. **Compliance:** Read-only access reduces security risks
3. **User Trust:** Clear indication of tool's capabilities
4. **Audit Trail:** All operations are logged by AWS CLI

### Consequences

**Positive:**
- Safe to use in production
- Clear security boundaries
- Reduced risk of accidental changes
- Better compliance posture

**Negative:**
- Limited to read-only operations
- Cannot perform management tasks
- May require separate tools for modifications

## ADR-20241219-005: Quality Gates

**Date:** 2024-12-19
**Status:** Accepted
**Context:** Define quality standards for the project

### Decision

Implement comprehensive Go quality gates:
- **Build:** `go build ./...`
- **Test:** `go test -race -cover ./...`
- **Lint:** `go vet ./...`
- **Format:** `gofmt -l .`
- **Dependencies:** `go mod tidy`
- **Security:** Vulnerability scanning

### Rationale

1. **Code Quality:** Ensure consistent, maintainable code
2. **Reliability:** Catch issues early in development
3. **Performance:** Race condition detection
4. **Security:** Vulnerability prevention
5. **Standards:** Industry best practices

### Consequences

**Positive:**
- High code quality
- Early bug detection
- Consistent formatting
- Security awareness

**Negative:**
- Development overhead
- Strict quality requirements
- Learning curve for contributors

## ADR-20241219-006: AWS TUI Wrapper Architecture

**Date:** 2024-12-19
**Status:** Accepted
**Context:** Design architecture for interactive TUI wrapper around AWS CLI

### Decision

Implement a layered architecture with clear separation of concerns:
1. **Model Layer:** Botocore model loading and data structures
2. **Runtime Layer:** Service discovery and query building
3. **AWS CLI Layer:** Command execution and output parsing
4. **TUI Layer:** User interface and interaction management
5. **Utility Layer:** JSON processing and field detection

### Rationale

1. **Separation of Concerns:** Each layer has a single responsibility
2. **Testability:** Layers can be tested independently
3. **Maintainability:** Clear boundaries make code easier to maintain
4. **Extensibility:** New features can be added to appropriate layers
5. **Reusability:** Components can be reused across different contexts

### Consequences

**Positive:**
- Clean, maintainable codebase
- Easy to test individual components
- Clear development boundaries
- Extensible architecture
- Reusable components

**Negative:**
- Initial complexity in setup
- Learning curve for new developers
- Potential over-engineering for simple features

## ADR-20241219-007: MVP Service Selection

**Date:** 2024-12-19
**Status:** Accepted
**Context:** Select initial AWS services for MVP implementation

### Decision

Focus on three core AWS services for MVP:
1. **EC2:** DescribeInstances for instance management
2. **SSM:** DescribeParameters for parameter store access
3. **Lambda:** ListFunctions for serverless function management

### Rationale

1. **Common Use Cases:** These services represent common AWS resource types
2. **Diverse Patterns:** Different data structures and pagination patterns
3. **Read-Only Focus:** All operations are inherently read-only
4. **User Value:** High utility for AWS resource exploration
5. **Testing Coverage:** Good representation of different AWS service patterns

### Consequences

**Positive:**
- Focused development effort
- Clear MVP scope
- Good test coverage variety
- High user value
- Manageable complexity

**Negative:**
- Limited initial service coverage
- May not meet all user needs
- Requires future expansion

## ADR-20241219-008: Comprehensive Resource Type Inclusion

**Date:** 2024-12-19
**Status:** Accepted
**Context:** Expand from MVP services to intelligently include all AWS resource types

### Decision

Implement comprehensive resource type inclusion through intelligent service discovery:

1. **AWS CLI Service Discovery:** Query `aws help` to discover all available services
2. **Dynamic Operation Discovery:** Parse `aws <service> help` for read-only operations
3. **Enhanced Botocore Integration:** Support all AWS services with model loading
4. **Intelligent Column Detection:** Automatically detect optimal columns for each resource type
5. **Service Categorization:** Group services by type for better UX

### Rationale

1. **User Value:** Provides comprehensive AWS resource exploration
2. **Future-Proof:** Automatically supports new AWS services
3. **Intelligent UX:** Smart column detection and service categorization
4. **Scalability:** Handles large service catalogs efficiently
5. **Maintainability:** Reduces hardcoded service definitions

### Consequences

**Positive:**
- Comprehensive AWS service coverage
- Automatic support for new services
- Better user experience with intelligent features
- Reduced maintenance overhead
- Future-proof architecture

**Negative:**
- Increased complexity in service discovery
- Performance considerations for large service catalogs
- More complex testing requirements
- Potential for service-specific edge cases