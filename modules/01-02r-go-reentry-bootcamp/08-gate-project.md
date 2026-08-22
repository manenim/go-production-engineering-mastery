# Re-entry Gate Project - `deployment-auditor`

## Purpose

Build a small production-minded CLI from an empty project directory.

This project proves that the concepts from Modules 0.1 through 1.2 are available again before you return to Module 1.3.

You must write the project code independently. I can explain concepts, clarify requirements, diagnose errors, and review your work, but I will not implement the project for you.

## Project Directory

Create:

```text
modules/01-02r-go-reentry-bootcamp/deployment-auditor/
```

Initialize it as its own Go module and Git repository, following the pattern used by your earlier projects.

Do not copy either metric-normalizer project. Start with an empty `main.go`.

## Scenario

An engineering platform exports deployment events as JSON Lines. Operators need a CLI that validates those events and emits only deployments that deserve investigation.

A deployment deserves investigation when:

- its status is `failure`, or
- its duration is at least the configured slow threshold

The CLI processes only one target environment per run.

## Input Type

Use this shape:

```go
type DeploymentEvent struct {
	DeploymentID string `json:"deployment_id"`
	Service      string `json:"service"`
	Environment  string `json:"environment"`
	Status       string `json:"status"`
	DurationMS   int    `json:"duration_ms"`
}
```

## CLI Contract

Required flags:

- `-input`: input JSON Lines file path
- `-output`: output JSON Lines file path
- `-environment`: target environment
- `-slow-threshold-ms`: minimum duration considered slow

Example:

```bash
go run . \
  -input deployments.jsonl \
  -output findings.jsonl \
  -environment production \
  -slow-threshold-ms 5000
```

All four flags are required. The threshold must be at least `1`.

## Input Rules

Process the input line by line.

- Blank lines are skipped.
- Lines whose first non-space character is `#` are skipped.
- Invalid JSON records are rejected, logged, and processing continues.
- Syntactically valid records that fail validation are rejected, logged, and processing continues.
- Valid records for another environment are skipped.
- Valid records for the target environment are accepted.
- Accepted records are emitted only when they failed or are slow.

Normalize surrounding whitespace and case where appropriate for `environment` and `status`.

Accepted statuses after normalization:

```text
success
failure
```

Accepted environments after normalization:

```text
development
staging
production
```

Validation requirements:

- deployment ID is not empty
- service is not empty
- environment is supported
- status is supported
- duration is not negative

## Statistics

Return this behavior through a stats value:

```go
type Stats struct {
	Accepted int
	Rejected int
	Skipped  int
	Emitted  int
}
```

Definitions:

- `Accepted`: valid records belonging to the target environment
- `Rejected`: invalid JSON or invalid deployment data
- `Skipped`: blank lines, comment lines, or valid records for another environment
- `Emitted`: accepted records written because they failed or were slow

Every input line must end in exactly one of accepted, rejected, or skipped. `Emitted` is an additional count and cannot exceed accepted.

## Example Input

```jsonl
# deployment export
{"deployment_id":"dep-1001","service":"payments","environment":"production","status":"success","duration_ms":4200}
{"deployment_id":"dep-1002","service":"ledger","environment":"production","status":"failed","duration_ms":1800}

{"deployment_id":"dep-1003","service":"search","environment":"staging","status":"success","duration_ms":9200}
{"deployment_id":"dep-1004","service":"checkout","environment":"production","status":"success","duration_ms":6700}
{"deployment_id":"","service":"identity","environment":"production","status":"success","duration_ms":900}
not-json
```

## Expected Behavior

For target environment `production` and threshold `5000`:

```text
accepted = 3
rejected = 2
skipped  = 3
emitted  = 2
```

Explanation:

- `dep-1001` is accepted but not emitted because it succeeded below the threshold.
- `dep-1002` is accepted and emitted because it failed.
- the blank line and comment are skipped.
- `dep-1003` is valid but skipped because it belongs to staging.
- `dep-1004` is accepted and emitted because it is slow.
- the missing deployment ID and invalid JSON records are rejected.

## Expected Output

Write compact JSON Lines in input order:

```jsonl
{"deployment_id":"dep-1002","service":"ledger","environment":"production","status":"failure","duration_ms":1800}
{"deployment_id":"dep-1004","service":"checkout","environment":"production","status":"success","duration_ms":6700}
```

The normalized status `failed` becomes `failure` in output.

## Error Requirements

Define sentinel errors only for categories a caller must classify. At minimum, support classification for:

- missing input path
- missing output path
- invalid target environment
- invalid slow threshold
- invalid deployment record

You may choose whether missing environment has its own sentinel or is wrapped as invalid target environment. Be consistent and test the chosen contract.

Use `%w` when preserving an underlying or sentinel error. Use `%q` when a quoted value makes the context clearer.

Fatal run errors include:

- invalid CLI configuration
- inability to open input
- inability to create output
- scanner failure
- output encoding or writing failure

Record-level JSON and validation failures are handled rejections, not fatal run errors.

## Process Boundaries

Your structure does not need to match exact function names, but it must make these responsibilities clear:

```text
main
  logger lifecycle, final fatal log, success log, exit code

Run
  CLI parsing and handoff

processing core
  file ownership, scanning, decisions, output, stats

small helpers
  normalization, validation, and emit classification
```

The processing core must accept explicit values rather than reading global flags itself. It must be callable from tests without invoking `main`.

## Logging Requirements

Use `uber-go/zap` for every operational log.

Required events:

- application started
- invalid command-line usage
- processing started
- invalid record rejected
- investigation record emitted
- processing completed with final statistics
- fatal application failure

Use deliberate fields, including where relevant:

```text
app
version
environment
slow_threshold_ms
line_number
deployment_id
service
status
duration_ms
accepted
rejected
skipped
emitted
```

Do not log full raw deployment lines. A malformed record log may include line number, error category, and a bounded description, but not the complete input record.

Do not log a fatal error in both the processing function and `main`.

## Testing Requirements

Write tests for at least:

- status normalization
- environment normalization or validation
- valid deployment validation
- missing deployment ID
- unsupported status
- negative duration
- slow deployment classification at the exact threshold boundary
- failed deployment classification below the threshold
- successful fast deployment not emitted
- `errors.Is` through a wrapped validation error
- missing or invalid CLI/config values at the processing boundary
- complete file processing with valid, rejected, skipped, and emitted records
- exact output contents and order

Use:

- table-driven tests where cases share behavior
- `t.TempDir()` for the file-processing test
- `zap.NewNop()` when logs are not under assertion

You do not need to test `os.Exit`, global flag parsing, timestamps, or zap's own implementation.

## README Requirements

Document:

- what the CLI does
- input and output formats
- required flags
- normalization and validation rules
- accepted, rejected, skipped, and emitted definitions
- example input, command, output, and expected stats
- logging behavior and sensitive-data restraint
- build, run, test, format, and vet commands
- known limitations

## Constraints

- No concurrency.
- No database.
- No third-party CLI framework.
- No `fmt.Println` or standard `log` package for operational logging.
- No copying an old project as a starting implementation.
- No random sampling or batching; those belong to Module 1.3.
- Keep all code in `package main` for this gate. Package organization is taught in Module 1.6.

## Quality Gate

Before requesting review:

```bash
go fmt ./...
go test ./...
go vet ./...
go mod tidy
```

Also build and manually run the example:

```bash
go build .
```

## Done Means

- The example produces the exact expected records and statistics.
- One malformed record does not prevent later valid records from being processed.
- Fatal and record-level errors have different control flow.
- Errors retain useful context and classification.
- Tests prove decisions and complete file behavior.
- Logs use stable structured fields and avoid raw records.
- You can explain the implementation without reading it line by line.
