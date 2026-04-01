# Iteration Loop Instructions

## Overview

This document defines the iteration loop for the **aws-fzf-tool** Go project. Each iteration follows a strict Plan → Implement → Test → Validate → Document → Commit cycle with mandatory quality gates.

## Repository Context

**Detected Stack:** Go 1.22+ with TUI (Bubble Tea)
**Project Type:** AWS CLI TUI wrapper
**Key Dependencies:** 
- Bubble Tea (`github.com/charmbracelet/bubbletea`)
- Bubbles (`github.com/charmbracelet/bubbles`) 
- Lip Gloss (`github.com/charmbracelet/lipgloss`)
- GJSON (`github.com/tidwall/gjson`)
- Go Fuzzy Finder (`github.com/ktr0731/go-fuzzyfinder`)

## Iteration Process

### 1. Pre-iteration Setup

Read all control files:
- `tasks.md` - Current task list
- `architecture.md` - System design and structure
- `progress.md` - Previous iteration logs
- `decisions.md` - Architecture Decision Records
- `test_plan.md` - Testing strategy
- `qa_checklist.md` - Quality assurance checklist
- `CHANGELOG.md` - Change log
- `context.md` - Project context and constraints

### 2. Task Selection

1. Find the next **unchecked** task in `tasks.md`
2. Mark it as in-progress: `- [ ] 🔄 <Task Title>`
3. Verify task context and acceptance criteria

### 3. Implementation Cycle

#### Plan
- Analyze the selected task
- Identify files to modify
- Plan implementation approach
- Consider test coverage requirements

#### Implement
- Make minimal, focused changes
- Follow Go best practices and idioms
- Add appropriate comments and documentation
- Ensure code compiles without errors

#### Test
- Write unit tests for new functionality
- Update existing tests if needed
- Ensure all tests pass

#### Validate (MANDATORY QUALITY GATES)

**🚨 CRITICAL: ALL VALIDATION GATES MUST PASS BEFORE MARKING TASK COMPLETE 🚨**

##### Build Verification
```bash
# Go build verification
go build ./...
# OR for specific cmd
go build ./cmd/awx
```

##### Test Execution
```bash
# Run all tests with race detection and coverage
go test -race -cover ./...
```

##### Linting & Formatting
```bash
# Go vet for basic checks
go vet ./...

# Format checking
gofmt -l .

# Go mod tidy verification
go mod tidy
# Verify no changes: git diff --exit-code go.mod go.sum
```

##### Type Checking
```bash
# Go build with type checking (implicit in go build)
go build ./...
```

##### Security & Dependencies
```bash
# Check for known vulnerabilities
go list -json -m all | nancy sleuth
# OR if nancy not available, use go mod why
go mod why <dependency>
```

#### Document
- Update `progress.md` with iteration results
- Add ADR to `decisions.md` if architectural decisions made
- Update `test_plan.md` with new test coverage
- Add entry to `CHANGELOG.md`
- Update `architecture.md` if system structure changed

#### Commit
- Mark task as complete: `- [x] ✅ <Task Title>`
- Log completion in `progress.md`
- Prepare for next iteration

## Quality Gates Summary

### Go-Specific Validation Commands

| Gate | Command | Purpose |
|------|---------|---------|
| **Build** | `go build ./...` | Compilation verification |
| **Test** | `go test -race -cover ./...` | Test execution with race detection |
| **Lint** | `go vet ./...` | Static analysis |
| **Format** | `gofmt -l .` | Code formatting check |
| **Deps** | `go mod tidy` | Dependency management |
| **Security** | `go list -json -m all \| nancy sleuth` | Vulnerability scanning |

### Forbidden Commands (Will Hang Agent)

❌ **NEVER RUN:**
- `go run` (unless it completes immediately)
- Any long-running processes
- Development servers
- Interactive applications

✅ **ALWAYS USE:**
- `go build` (compilation)
- `go test` (testing)
- `go vet` (linting)
- Commands that complete and exit

## Output Format

Each iteration must produce:

### Summary
- Current state and selected task
- Brief description of changes made

### Plan
- Implementation approach
- Files to be modified
- Test strategy

### Implementation
**Files Modified:**
- `path/to/file.go` - Description of changes
- `path/to/test_file_test.go` - Added/updated tests

### Build Verification
```
✅ Build: go build ./...
✅ Build: go build ./cmd/awx
```

### Test Execution
```
✅ Tests: go test -race -cover ./...
   PASS: 15 tests, 87.2% coverage
```

### Validation
```
✅ Lint: go vet ./...
✅ Format: gofmt -l . (no changes)
✅ Dependencies: go mod tidy (no changes)
✅ Security: nancy sleuth (no vulnerabilities)
```

### Documentation Updates
**Files Updated:**
- `progress.md` - Logged task completion and test results
- `decisions.md` - Added ADR-YYYYMMDD-<topic> (if applicable)
- `test_plan.md` - Updated test coverage
- `CHANGELOG.md` - Added entry for this change

## Error Handling

If any validation gate fails:
1. **DO NOT** mark task as complete
2. Fix the issue immediately
3. Re-run all validation gates
4. Only mark complete when ALL gates pass
5. Document the fix in `progress.md`

## Project-Specific Notes

### AWS CLI Integration
- Always test with `--dry-run` when possible
- Use `AWS_PROFILE` and `AWS_REGION` environment variables
- Implement proper error handling for AWS CLI failures

### TUI Development
- Test with different terminal sizes
- Ensure graceful handling of SIGINT/SIGTERM
- Validate keyboard input handling

### Botocore Model Loading
- Implement fallback to CLI skeleton generation
- Handle missing model files gracefully
- Cache loaded models for performance

## Success Criteria

A task is only complete when:
1. ✅ Code compiles without errors (`go build ./...`)
2. ✅ All tests pass (`go test -race -cover ./...`)
3. ✅ No linting issues (`go vet ./...`)
4. ✅ Code is properly formatted (`gofmt -l .`)
5. ✅ Dependencies are clean (`go mod tidy`)
6. ✅ No security vulnerabilities detected
7. ✅ Documentation is updated
8. ✅ Task is marked complete in `tasks.md`

**Remember: Quality gates are non-negotiable. Never mark a task complete with failing builds or tests.**