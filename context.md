# Project Context

## Project Overview

**aws-fzf-tool** is an interactive Terminal User Interface (TUI) wrapper around the AWS CLI that provides a "k9s for AWS" experience. The tool dynamically discovers AWS services and operations without hard-coding resource schemas, enabling users to explore and interact with AWS resources through an intuitive interface.

## Business Context

### Problem Statement

AWS CLI users face several challenges:
1. **Complex Command Syntax:** AWS CLI commands are verbose and difficult to remember
2. **Service Discovery:** Hard to discover available services and operations
3. **Parameter Management:** Complex parameter structures for each service
4. **Output Parsing:** JSON output is difficult to read and navigate
5. **Resource Exploration:** No interactive way to explore AWS resources

### Solution Approach

The tool addresses these challenges by:
1. **Interactive Discovery:** Dynamically discover services and operations
2. **Dynamic Forms:** Build parameter forms from AWS service schemas
3. **Fuzzy Search:** Enable fast filtering and searching of resources
4. **Pretty Display:** Present data in readable, navigable formats
5. **Read-Only Safety:** Prevent accidental modifications to AWS resources

## Technical Context

### Technology Stack

- **Language:** Go 1.22+
- **TUI Framework:** Bubble Tea ecosystem
- **AWS Integration:** Shell-out to AWS CLI
- **Data Processing:** GJSON for JSON manipulation
- **Search:** Go Fuzzy Finder for interactive filtering

### Architecture Principles

1. **Simplicity:** Keep the codebase simple and maintainable
2. **Performance:** Fast response times and efficient memory usage
3. **Reliability:** Robust error handling and graceful degradation
4. **Security:** Read-only operations with proper credential handling
5. **Extensibility:** Easy to add new services and features

### Design Constraints

1. **Read-Only Operations:** Only allow List*/Describe* operations for safety
2. **AWS CLI Dependency:** Must work with existing AWS CLI installation
3. **Cross-Platform:** Support macOS, Linux, and Windows
4. **Single Binary:** Easy distribution and installation
5. **No Credential Storage:** Use existing AWS authentication

## User Context

### Target Users

1. **AWS Administrators:** Need to quickly explore and understand AWS resources
2. **Developers:** Want to interact with AWS services without memorizing CLI syntax
3. **DevOps Engineers:** Need efficient tools for AWS resource management
4. **Security Auditors:** Require safe, read-only access to AWS resources

### User Workflows

1. **Resource Exploration:**
   - Select AWS profile and region
   - Browse available services
   - Choose specific operations
   - View and filter results

2. **Data Analysis:**
   - Filter large datasets
   - Select specific columns
   - Export data for analysis
   - Drill down into resource details

3. **Troubleshooting:**
   - Quickly find specific resources
   - Compare resource states
   - Identify configuration issues
   - Generate reports

## Development Context

### Project Goals

1. **MVP Delivery:** Functional TUI for EC2, SSM, and Lambda services
2. **Quality Focus:** High code quality with comprehensive testing
3. **User Experience:** Intuitive and responsive interface
4. **Maintainability:** Clean, well-documented codebase
5. **Extensibility:** Easy to add new services and features

### Success Metrics

1. **Functionality:** All MVP features working correctly
2. **Performance:** <2 second startup, <1 second UI updates
3. **Quality:** >80% test coverage, 0 critical bugs
4. **Usability:** Intuitive navigation and clear feedback
5. **Reliability:** Stable operation with proper error handling

### Risk Factors

1. **AWS CLI Changes:** AWS CLI updates may break integration
2. **Model Availability:** Botocore models may not be available
3. **Performance:** Large datasets may impact responsiveness
4. **Platform Differences:** Cross-platform compatibility challenges
5. **User Adoption:** Learning curve for TUI interface

## Operational Context

### Deployment Strategy

1. **Single Binary:** Compile to single executable
2. **No Dependencies:** Only requires AWS CLI
3. **Configuration:** Use existing AWS CLI configuration
4. **Updates:** Simple binary replacement

### Monitoring and Maintenance

1. **Error Logging:** Comprehensive error tracking
2. **Performance Monitoring:** Track response times and memory usage
3. **User Feedback:** Collect usage patterns and issues
4. **Regular Updates:** Keep dependencies current

### Security Considerations

1. **Credential Handling:** No credential storage or management
2. **Operation Safety:** Only read-only operations allowed
3. **Data Redaction:** Sensitive data hidden by default
4. **Audit Trail:** All operations logged by AWS CLI

## Future Context

### Planned Enhancements

1. **Additional Services:** Support for more AWS services
2. **Export Functionality:** CSV/JSON export capabilities
3. **Session Persistence:** Remember user preferences
4. **Plugin System:** Support for custom service handlers
5. **Advanced Filtering:** More sophisticated search capabilities

### Long-term Vision

1. **Universal AWS Tool:** Comprehensive AWS resource management
2. **Community Ecosystem:** Plugin and extension marketplace
3. **Enterprise Features:** Team collaboration and sharing
4. **Cloud Integration:** Support for multiple cloud providers
5. **AI Assistance:** Intelligent suggestions and automation

## Constraints and Assumptions

### Technical Constraints

- Must work with existing AWS CLI installation
- Limited to read-only operations for safety
- Single binary distribution requirement
- Cross-platform compatibility needed

### Business Constraints

- MVP must be delivered quickly
- Quality standards must be maintained
- User experience is critical
- Security is non-negotiable

### Assumptions

- Users have AWS CLI installed and configured
- Users are familiar with terminal interfaces
- AWS services will remain relatively stable
- Botocore models will be available or fallback will work

## Success Criteria

### Functional Requirements

1. ✅ Profile and region selection
2. ✅ Service discovery and selection
3. ✅ Operation discovery and selection
4. ✅ Dynamic parameter forms
5. ✅ Results display with filtering
6. ✅ Detail view for selected items
7. ✅ Column selection and customization

### Non-Functional Requirements

1. ✅ <2 second startup time
2. ✅ <1 second UI response time
3. ✅ >80% test coverage
4. ✅ Zero critical security vulnerabilities
5. ✅ Cross-platform compatibility
6. ✅ Intuitive user interface
7. ✅ Comprehensive error handling

### Quality Requirements

1. ✅ Clean, maintainable code
2. ✅ Comprehensive documentation
3. ✅ Robust testing strategy
4. ✅ Performance optimization
5. ✅ Security best practices
6. ✅ User experience focus
7. ✅ Continuous improvement process