# Project 1 Brief: `metric-normalizer`

Build `metric-normalizer`, a CLI that reads simple metric lines from a text file and writes normalized JSON-lines records.

Create your project inside this module directory:

```text
modules/01-01-syntax-variables-constants-basic-types/metric-normalizer/
```

You write the implementation yourself. I can explain concepts and review your code, but I will not write the project code for you.

## Learning Focus

This project is about basic Go syntax and types:

- strings
- numeric parsing
- booleans where useful
- constants
- variable declarations
- explicit conversions
- exported vs unexported names
- structured zap logging

Do not overbuild it.

## Input Format

The input file contains one metric per line.

For this module, use a simple comma-separated format:

```text
metric_name,value,unit
```

Example input file:

```text
cpu_usage,91.5,percent
memory_usage,2048,mb
request_count,150,count
temperature,32,celsius
```

## Normalization Rules

Normalize unit names like this:

```text
percent -> %
percentage -> %
mb -> MB
megabyte -> MB
megabytes -> MB
count -> count
celsius -> C
```

If a unit is unknown, keep the original unit and log a warning with zap.

## Expected Output

Write normalized records as JSON-lines to stdout or an output file.

Expected output for the sample input:

```json
{"name":"cpu_usage","value":91.5,"unit":"%"}
{"name":"memory_usage","value":2048,"unit":"MB"}
{"name":"request_count","value":150,"unit":"count"}
{"name":"temperature","value":32,"unit":"C"}
```

Field order in JSON may differ. That is acceptable.

## Logging Requirements

Use zap for operational logs.

Required log events:

- application started
- input file opened
- metric parsed
- unknown unit encountered
- application completed

Example log shape:

```json
{"level":"info","msg":"metric parsed","app":"metric-normalizer","name":"cpu_usage","value":91.5,"unit":"%"}
```

Logs must not be mixed into JSON-lines output. If you write records to stdout, configure logs so they do not corrupt the output stream. A simple approach is to write output records to a file for this project.

## CLI Requirements

Support at least:

```bash
go run . -input metrics.txt -output normalized.jsonl
```

You may use the standard `flag` package.

Missing `-input` should be an error.

If `-output` is omitted, you may either:

- write JSON-lines to stdout, while logs go elsewhere
- or return an error requiring `-output`

Choose one behavior and document it in your README.

## Testing Requirements

This is the first real parser project, so tests are required.

Add tests for:

- unit normalization
- parsing one valid metric line
- handling an invalid numeric value

You do not need a large test suite yet. Keep it small and focused.

## Constraints

- Use `go.uber.org/zap` for logs.
- Do not use `fmt` or `log` for operational logging.
- Keep the folder structure simple.
- Do not add a CLI framework.
- Do not add concurrency.
- Do not add databases.
- Do not use reflection or generics.

## Suggested Project Shape

For this module, keep it simple:

```text
metric-normalizer/
├── go.mod
├── go.sum
├── main.go
├── README.md
└── normalizer_test.go
```

If `main.go` starts getting too large, you may split logic into another file in the same package:

```text
normalizer.go
```

Do not create many packages yet.

## Done Means

- `go run . -input metrics.txt -output normalized.jsonl` works.
- Output records are valid JSON-lines.
- Logs are structured zap logs.
- Missing input path fails clearly.
- Unknown units are logged as warnings.
- Tests cover the required parser behavior.
- README explains run/build/test commands and any tradeoffs.
- These pass:

```bash
go fmt ./...
go test ./...
go vet ./...
go mod tidy
```
