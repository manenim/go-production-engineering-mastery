# Project 2 Brief: `metric-normalizer-v2`

Extend `metric-normalizer` into a more reliable parser.

Create your project inside this module directory:

```text
modules/01-02-control-flow-functions-errors/metric-normalizer-v2/
```

You may copy your approved Project 1 code into this new directory as a starting point. After copying, evolve it yourself.

## Learning Focus

This project focuses on:

- `if`
- `switch`
- `for`
- `continue`
- helper functions
- multiple return values
- explicit error handling
- error wrapping
- sentinel errors
- `errors.Is`
- `defer`
- meaningful zap log levels

## New Input Behavior

The parser must now support:

- blank lines
- comments
- malformed lines

Blank lines should be skipped.

Comment lines start with `#` after trimming spaces.

Example:

```text
# system metrics
cpu_usage,91.5,percent

memory_usage,2048,mb
bad_line
request_count,150,count
temperature,not-a-number,celsius
```

## Expected Processing Behavior

For the sample above:

- accepted: `3`
- rejected: `2`
- skipped: `2`

Accepted:

```text
cpu_usage,91.5,percent
memory_usage,2048,mb
request_count,150,count
```

Rejected:

```text
bad_line
temperature,not-a-number,celsius
```

Skipped:

```text
# system metrics
blank line
```

The output file should contain only accepted normalized records:

```json
{"name":"cpu_usage","value":91.5,"unit":"%"}
{"name":"memory_usage","value":2048,"unit":"MB"}
{"name":"request_count","value":150,"unit":"count"}
```

## Error Handling Requirements

Setup errors should still fail the program:

- missing input path
- missing output path
- cannot open input file
- cannot create output file
- scanner read error
- output write error

Record-level parse errors should not stop the whole program in this module.

Instead:

- increment rejected count
- log the rejected record with zap at warning level
- continue to the next line

## Sentinel Error Requirement

Define at least one sentinel error:

```go
var ErrInvalidMetricLine = errors.New("invalid metric line")
```

Use `errors.Is` somewhere meaningful, most likely when deciding whether a record-level parse error should be counted as rejected.

You may also define:

```go
var ErrInvalidMetricValue = errors.New("invalid metric value")
```

## Stats Requirement

Track run stats:

```go
type Stats struct {
    Accepted int
    Rejected int
    Skipped  int
}
```

Log final stats at completion:

```json
{"msg":"application completed","accepted":3,"rejected":2,"skipped":2,"status":"success"}
```

## Logging Requirements

Use zap for operational logs.

Required log events:

- application started
- input file opened
- record skipped
- record rejected
- unknown unit encountered
- application completed with stats
- application failed for setup/runtime errors

Rejected record logs should include:

- line number
- raw line
- error

Unknown unit logs should include:

- line number
- metric name
- unit

## Tests Required

Add or update tests for:

- blank line detection
- comment line detection
- valid line parsing
- invalid field count
- invalid numeric value
- `errors.Is` works for your sentinel parse error
- stats counting for a small input slice if you extract logic into a testable function

Keep tests focused. You do not need to test every CLI flag through `os.Args`.

## CLI

Support:

```bash
go run . -input metrics.txt -output normalized.jsonl
```

## Constraints

- Do not use panic for normal input problems.
- Do not stop the whole run for malformed metric records.
- Do not use a CLI framework.
- Do not add concurrency.
- Do not add a database.
- Do not use `fmt.Println` for operational logs.

## README Requirements

Document:

- what changed from v1
- input format
- comments and blank line behavior
- rejected record behavior
- example input
- expected output
- run/build/test commands
- known limitations

## Done Means

- Valid records are normalized into JSON-lines.
- Blank lines and comments are skipped.
- Malformed records are rejected and logged, not fatal.
- Final stats are logged.
- Setup/runtime errors still fail the program.
- Tests cover the required behavior.
- README is updated.
- These pass:

```bash
go fmt ./...
go test ./...
go vet ./...
go mod tidy
```
