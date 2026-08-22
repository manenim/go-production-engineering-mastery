# metric-normalizer

`metric-normalizer` is a small Go CLI that reads metric records from a text file, normalizes the metric unit, and writes JSON Lines output.

It is part of Module 1.1 and is used to practice Go basics, including:

- Strings
- Numeric parsing
- Constants
- Explicit errors
- File I/O
- JSON encoding
- Tests
- Structured logging with `uber-go/zap`

## Input Format

The input file should contain one metric per line:

```text
metric_name,value,unit
```

Example:

```text
cpu_usage,91.5,percent
memory_usage,2048,mb
request_count,150,count
temperature,32,celsius
```

## Output Format

The app writes normalized JSON Lines records.

Example output:

```jsonl
{"name":"cpu_usage","value":91.5,"unit":"%"}
{"name":"memory_usage","value":2048,"unit":"MB"}
{"name":"request_count","value":150,"unit":"count"}
{"name":"temperature","value":32,"unit":"C"}
```

## Unit Normalization

Supported unit mappings:

| Input Unit | Normalized Unit |
|---|---|
| `percent` | `%` |
| `percentage` | `%` |
| `mb` | `MB` |
| `megabyte` | `MB` |
| `megabytes` | `MB` |
| `count` | `count` |
| `celsius` | `C` |

Unknown units are preserved and logged as warnings.

## Run

```bash
go run . -input metrics.txt -output normalized.jsonl
```

## Build

Build the binary:

```bash
go build .
```

Then run the binary:

```bash
./metric-normalizer -input metrics.txt -output normalized.jsonl
```

## Quality Commands

```bash
go fmt ./...
go test ./...
go vet ./...
go mod tidy
```

## Logging

All operational logs use `go.uber.org/zap`.

The app logs:

- Application startup
- Input file opened
- Each line read
- Unknown units
- Application failure
- Application completion

## Known Limitations

- The parser uses simple comma splitting, not Go's `encoding/csv`.
- Quoted CSV fields are not supported.
- Blank lines and comments are not handled yet.
- The app stops on the first invalid line.
- Output is always written to a file.
