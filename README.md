# AWS FZF Tool

An interactive Terminal User Interface (TUI) wrapper around the AWS CLI that provides a "k9s for AWS" experience. The tool dynamically discovers AWS services and operations without hard-coding resource schemas, enabling users to explore and interact with AWS resources through an intuitive interface.

## Features

- 🔍 **Dynamic Service Discovery**: Automatically discovers available AWS services and operations
- 🎯 **Read-Only Safety**: Only allows List*/Describe* operations to prevent accidental modifications
- 🔎 **Fuzzy Search**: Fast filtering and searching across all resources
- 📊 **Pretty Display**: Clean, readable presentation of AWS resource data
- 🚀 **Fast Performance**: Optimized for large datasets with real-time filtering
- 🔒 **Secure**: Uses existing AWS CLI configuration and authentication

## Technology Stack

- **Language**: Go 1.24+
- **TUI Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **UI Components**: [Bubbles](https://github.com/charmbracelet/bubbles)
- **Styling**: [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **JSON Processing**: [GJSON](https://github.com/tidwall/gjson)
- **Fuzzy Search**: [Go Fuzzy Finder](https://github.com/ktr0731/go-fuzzyfinder)

## Prerequisites

- Go 1.24+ installed
- AWS CLI installed and configured
- Terminal with TUI support

## Installation

### From Source

1. Clone the repository:
```bash
git clone https://github.com/cheddarwhizzy/aws-fzf-tool.git
cd aws-fzf-tool
```

2. Build the application:
```bash
make build
```

3. Run the application:
```bash
make run
```

### Using Make

The project includes a comprehensive Makefile with the following targets:

```bash
make help          # Show available targets
make build         # Build the main application
make run           # Run the application
make test          # Run tests with coverage
make test-race     # Run tests with race detection
make test-bench    # Run benchmarks
make lint          # Run linting checks
make format        # Check code formatting
make format-fix    # Fix formatting issues
make deps          # Tidy dependencies
make fake-aws      # Build fake AWS CLI for testing
make clean         # Clean build artifacts
make install       # Install the application
make quality       # Run all quality gates
make build-all     # Build for multiple platforms
```

## Usage

### Resource-Centric FZF Commands

The tool provides resource-centric commands that use `fzf` for interactive selection:

#### EC2 Instances
```bash
awx ec2 ssm              # Select EC2 instance and start SSM session
```

#### RDS Instances
```bash
awx rds describe         # Select RDS instance and show full details
awx rds connect          # Select RDS instance and show connection string
awx rds logs             # Select RDS instance, then log file, and tail logs
```

#### Lambda Functions
```bash
awx lambda describe      # Select Lambda function and show configuration
awx lambda invoke        # Select Lambda function and invoke with payload
awx lambda logs          # Select Lambda function and tail CloudWatch logs
```

#### S3 Buckets
```bash
awx s3 describe          # Select S3 bucket and show details
awx s3 ls                # Select S3 bucket, then object, and show path
awx s3 sync              # Select S3 bucket and generate sync command
```

#### ECS Services & Tasks
```bash
awx ecs service describe # Select ECS service and show details
awx ecs service logs     # Select ECS service and tail CloudWatch logs
awx ecs task describe    # Select ECS task and show details
awx ecs task exec        # Select ECS task and start exec session
```

#### CloudWatch Log Groups
```bash
awx logs tail            # Select log group and tail log streams
awx logs search [pattern]# Select log group and search with filter pattern
awx logs describe        # Select log group and show details
```

### Basic TUI Usage

1. Start the application:
```bash
./bin/awx
```

2. Select your AWS profile and region
3. Choose a service (EC2, SSM, Lambda, etc.)
4. Select an operation (List*, Describe*)
5. Fill in any required parameters
6. Browse and filter the results

### Keyboard Shortcuts

- **Arrow Keys**: Navigate through options
- **Enter**: Select an option
- **Esc**: Go back or cancel
- **/** : Start fuzzy search
- **c**: Column selection
- **p**: Toggle pagination
- **r**: Refresh data

## Architecture

The application follows a layered architecture:

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   TUI Layer     │    │   Runtime Layer  │    │   AWS CLI       │
│                 │    │                  │    │                 │
│ • App State     │◄──►│ • Service Reg    │◄──►│ • Shell Exec    │
│ • Views/UI      │    │ • Query Builder  │    │ • Profile/Region│
│ • Navigation    │    │ • Pagination     │    │ • JSON Output   │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

### Key Components

- **Model Layer**: Botocore model loading and data structures
- **Runtime Layer**: Service discovery and query building
- **AWS CLI Layer**: Command execution and output parsing
- **TUI Layer**: User interface and interaction management
- **Utility Layer**: JSON processing and field detection

## Development

### Project Structure

```
.
├─ cmd/awx/main.go                  # Entry point
├─ cmd/fake-aws/main.go            # Fake AWS CLI for testing
├─ internal/awscli/exec.go         # AWS CLI execution wrapper
├─ internal/models/loader.go       # Botocore model loading
├─ internal/models/types.go        # Data structures
├─ internal/runtime/registry.go    # Service discovery
├─ internal/runtime/query.go       # Query building & JMESPath
├─ internal/ui/                    # TUI components
│  ├─ app.go                       # Main app state machine
│  ├─ profile_picker.go            # Profile selection
│  ├─ region_picker.go             # Region selection
│  ├─ service_picker.go            # Service selection
│  ├─ operation_picker.go          # Operation selection
│  ├─ param_form.go                # Dynamic parameter forms
│  ├─ results_list.go              # Results table with filtering
│  ├─ detail_view.go               # JSON detail view
│  ├─ fzf_select.go                # FZF-based resource selection
│  └─ styles.go                    # UI styling
├─ internal/resources/             # Resource-centric providers
│  ├─ resources.go                 # ResourceItem and interfaces
│  ├─ formatters.go                # Column formatters for fzf
│  ├─ ec2_instances.go             # EC2 instance provider
│  ├─ rds_instances.go             # RDS instance provider
│  ├─ lambda_functions.go          # Lambda function provider
│  ├─ s3_buckets.go                # S3 bucket provider
│  ├─ ecs_services.go              # ECS service provider
│  ├─ ecs_tasks.go                 # ECS task provider
│  ├─ log_groups.go                # CloudWatch log group provider
│  ├─ ssm.go                       # SSM actions
│  ├─ rds.go                       # RDS actions
│  ├─ lambda.go                    # Lambda actions
│  ├─ s3.go                        # S3 actions
│  ├─ ecs.go                       # ECS actions
│  ├─ logs.go                      # CloudWatch logs actions
│  └─ errors.go                    # Error types
├─ internal/util/jsonutil.go       # JSON utilities
├─ testdata/                       # Test fixtures
└─ Makefile                        # Build automation
```

### Quality Gates

The project enforces strict quality standards:

- **Build**: `go build ./...`
- **Test**: `go test -race -cover ./...`
- **Lint**: `go vet ./...`
- **Format**: `gofmt -l .`
- **Dependencies**: `go mod tidy`

### Testing

Run the test suite:

```bash
# Run all tests with coverage
make test

# Run tests with race detection
make test-race

# Run benchmarks
make test-bench
```

### Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run quality gates: `make quality`
5. Submit a pull request

## Supported Services

The tool supports the following AWS services with resource-centric fzf selection:

- **EC2**: Instance selection and SSM connection
- **RDS**: Database instance management, connection strings, and log tailing
- **Lambda**: Function invocation, configuration viewing, and log tailing
- **S3**: Bucket browsing, object listing, and sync command generation
- **ECS**: Service and task management, log tailing, and exec sessions
- **CloudWatch Logs**: Log group browsing, tailing, and searching

### Resource Provider Architecture

The tool uses a resource-centric architecture where each AWS service has:
- A `ResourceProvider` that lists resources (e.g., `EC2InstancesProvider`)
- A `ColumnFormatter` that defines how resources are displayed in `fzf`
- Action functions that perform operations on selected resources (e.g., `StartSSMSession`)

This architecture makes it easy to add new services and actions.

## Security

- **Read-Only Operations**: Only allows List*/Describe* operations
- **No Credential Storage**: Uses existing AWS CLI authentication
- **Profile Isolation**: Respects AWS profile boundaries
- **Secret Redaction**: Hides sensitive values in list view

## Performance

- **Fast Filtering**: Supports ~5k rows with real-time fuzzy search
- **Efficient Pagination**: Loads data incrementally
- **Model Caching**: Caches loaded Botocore models
- **Responsive UI**: Maintains 60fps during interactions

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) for the excellent TUI framework
- [AWS CLI](https://aws.amazon.com/cli/) for the underlying AWS integration
- [k9s](https://k9scli.io/) for inspiration on the TUI approach

## Roadmap

- [ ] Additional AWS services support
- [ ] Export functionality (CSV/JSON)
- [ ] Session persistence
- [ ] Plugin system
- [ ] Advanced filtering capabilities
- [ ] Multi-account support
- [ ] Custom themes
- [ ] Scripting support

## Support

For issues, questions, or contributions, please:

1. Check the [Issues](https://github.com/cheddarwhizzy/aws-fzf-tool/issues) page
2. Create a new issue if needed
3. Follow the contributing guidelines

---

**Note**: This tool is designed for read-only operations to ensure safety when exploring AWS resources. Always verify your AWS permissions and use appropriate profiles for your environment.