You are an expert Go engineer. Build a small but extensible **interactive TUI wrapper around the AWS CLI** that dynamically discovers services/operations from AWS CLI/Botocore models (or CLI skeletons) and lets users list/filter resources without hard-coding each type. Think “k9s for AWS,” but read-only for MVP.

# GOALS (MVP)
- Navigate AWS resources interactively without hard-coding resource schemas:
  - Pick AWS profile and region
  - Discover services and listable operations at runtime
  - Build prompts/filters dynamically from operation input shapes
  - Execute `aws` CLI, parse JSON output, and display in a TUI with fuzzy filtering
  - Paginate automatically based on service paginator models
  - Show details (pretty JSON) for a selected item

# CONSTRAINTS
- **Shell out** to the installed `aws` CLI (reuse profiles, SSO/MFA, JMESPath, creds).
- **Discovery source**: Prefer Botocore model JSONs (service-2.json, paginators-1.json, waiters-2.json) if we can find them; otherwise fall back to `aws <svc> <op> --generate-cli-skeleton input|output`.
- Read-only: allow only "List*/Describe*" operations in MVP.
- Go 1.22+
- Libraries:
  - TUI: Charm’s `bubbletea` + `bubbles` + `lipgloss`
  - Fuzzy list: `go-fuzzyfinder` **or** build fuzzy search inside Bubble Tea (your call; ensure snappy UX)
  - JSON field access: `tidwall/gjson`
- OS: macOS/Linux
- No network calls besides invoking `aws`

# TOP-LEVEL UX
- Screen 1: Profile/Region picker (fuzzy)
- Screen 2: Service picker (e.g., ec2, ssm, lambda, dynamodb, logs, rds)
- Screen 3: Operation picker (auto-derived list of read-only ops: List*, Describe*)
- Screen 4: Dynamic Input Form for operation parameters (derived from input shape; support strings, enums, ints, bools, lists; required fields indicated; allow skipping optional)
- Screen 5: Results table/list with fuzzy filtering across columns; hotkeys:
  - `/` focus filter; `Esc` clear filter
  - `Enter` show detail JSON for selected row
  - `c` choose columns (auto-suggest fields from output shape)
  - `p` switch profile; `r` switch region
  - `←` back to previous view
- Detail view: pretty-printed JSON + quick-copy selected fields
- Pagination handled transparently until a threshold (e.g., first 2k items), with “load more” toggle

# DATA DISCOVERY STRATEGY
1) **Locate Botocore models**:
   - Try env var `BOTODOCK_MODELS_DIR` or common paths (AWS CLI v2 bundle; site-packages/botocore/data).
   - If found, parse `service-2.json` for the service to discover operations and shapes.
   - Parse `paginators-1.json` for token keys/limits.
2) **Fallback**:
   - For a chosen `<service> <operation>`, run:
     - `aws <service> <operation> --generate-cli-skeleton input` → parameter schema
     - `aws <service> <operation> --generate-cli-skeleton output` (if supported) → output example for columns
   - If output skeleton missing, execute with `--no-paginate --max-items 1` (when safe) to sniff output fields.

# JMESPath PROJECTIONS
- Build a default JMESPath projection for list view columns:
  - Detect top-level array in the output shape.
  - Propose sensible columns (Id/Arn/Name/State/Type/CreatedAt/Region/Tags.Name if present).
  - Allow user to customize columns and regenerate the JMESPath.

# SECURITY / SAFETY
- Only surface operations in allowlist: names starting with `List` or `Describe`.
- Display a warning and require confirmation if a mutating op sneaks in (but default: hide them).
- Redact secrets in values (e.g., SSM parameter values) in list; show decrypted only in detail with explicit toggle.

# PROJECT STRUCTURE
.
├─ cmd/awx/main.go                  # entrypoint
├─ internal/awscli/exec.go          # run aws commands, common flags, env (profile/region)
├─ internal/models/loader.go        # load botocore models or fallback to skeletons
├─ internal/models/types.go         # structs: ServiceModel, Operation, Shape, Paginator
├─ internal/runtime/registry.go     # discover services & listable ops; heuristics
├─ internal/runtime/query.go        # build CLI args & JMESPath from user input & shapes
├─ internal/ui/                     # bubbletea models, views, styles
│  ├─ app.go                        # nav + state machine
│  ├─ profile_picker.go
│  ├─ region_picker.go
│  ├─ service_picker.go
│  ├─ operation_picker.go
│  ├─ param_form.go                 # dynamic forms from shapes
│  ├─ results_list.go               # table + fuzzy filter + “load more”
│  ├─ detail_view.go
│  └─ styles.go
├─ internal/util/jsonutil.go        # pretty print, field sniffing, array-path detection
├─ go.mod / go.sum
├─ Makefile
└─ README.md

# KEY IMPLEMENTATION NOTES
- **Detecting list array path**:
  - From shape: find the array field(s) on the top level that contain resource objects.
  - From sample JSON: locate the deepest uniform array with object elements; default to the longest array path.
- **Paginator use**:
  - If paginators file defines an operation, use its tokens and page size.
  - Otherwise, support `--page-size` and loop until `NextToken`/`Marker` absent.
- **Dynamic forms**:
  - Shape types: string (with enum), integer, boolean, list[string], struct (render as sub-form or JSON input).
  - Required fields from shape metadata.
- **CLI invocation**:
  - Always pass `--output json`.
  - If a JMESPath projection is set, pass `--query <expr>`.
  - Respect profile/region via env (`AWS_PROFILE`, `AWS_REGION`).
- **Fuzzy**:
  - Filter string checks concatenated selected columns; must be fast for ~5k rows.

# DELIVERABLES
1) Working CLI `awx` with the flows above for at least these services in MVP:
   - ec2: DescribeInstances (list view with Name/InstanceId/Type/State/AZ)
   - ssm: DescribeParameters (Name/Type/KeyId)
   - lambda: ListFunctions (FunctionName/Runtime/LastModified)
2) Botocore loader supporting discovery if models are present; graceful fallback to skeleton probing otherwise.
3) Tests:
   - Unit tests for model parsing, array path detect, paginator loop, JMESPath build.
   - A fake “aws” binary in PATH to simulate outputs (golden JSON) for CI.
4) README with setup, usage, hotkeys, and notes on where to point `BOTODOCK_MODELS_DIR`.

# ACCEPTANCE CRITERIA
- I can:
  1) launch `awx`, pick a profile & region,
  2) choose `ec2` → `DescribeInstances`,
  3) see an interactive list of instances with fuzzy filtering,
  4) hit Enter to view pretty JSON for the selected instance,
  5) change columns and see list update,
  6) switch profile/region and re-list seamlessly,
  7) repeat the same with SSM/Lambda using auto-discovered parameters and output shapes.

# SCAFFOLDING REQUEST
Generate:
- `go.mod` with required deps (bubbletea/bubbles/lipgloss, gjson). Optional: `go-fuzzyfinder`.
- The full directory structure above with compilable minimal implementations.
- In `internal/models/loader.go`: implement a dual-path loader:
  - `LoadServiceModel(service string) (ServiceModel, error)` that tries botocore first, then skeletons
  - `FindListableOperations(m ServiceModel) []Operation`
- In `internal/runtime/query.go`: implement
  - `BuildArgs(op Operation, userInput map[string]any) []string`
  - `DefaultColumnsFromOutputShape(op Operation) []string`
  - `JMESPathForColumns(arrayPath string, cols []string) string`
- A **hardcoded fallback** for array path per MVP ops if auto-detection fails (e.g., EC2: `Reservations[].Instances[]`; Lambda: `Functions[]`; SSM: `Parameters[]`).
- UI wired together with Bubble Tea:
  - Minimal but usable layouts; no need for fancy styling yet.

# COMMANDS & MAKEFILE
- `make build` → build `./bin/awx`
- `make run` → `go run ./cmd/awx`
- `make test` → run unit tests
- `make fake-aws` → build a small Go program that mimics `aws` CLI for CI tests (reads canned JSON by service/op)

# MANUAL TEST PLAN (LOCAL)
- Pre-reqs: have AWS CLI v2 installed and at least one profile; or export `PATH` with a fake `aws` binary.
- Run `awx`, select profile & region.
- Navigate to EC2/Lambda/SSM and confirm the list & detail views.
- Toggle columns and verify JMESPath projection changes results.
- Confirm pagination works when number of items > 1000 (use fake aws to simulate).

# STRETCH (PUT BEHIND FLAGS)
- Export current view to CSV/JSON (`--export`).
- “Inspector” pane that shows the raw CLI command and timing.
- Remember last session (profile/region/service/op/columns) in `~/.config/awx/state.json`.

Please generate all source files with idiomatic Go, clear comments, and TODOs where appropriate. Include a concise README.


