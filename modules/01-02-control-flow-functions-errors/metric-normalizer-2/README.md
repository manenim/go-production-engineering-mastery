# metric-normalizer-2

`metric-normalizer-2` is a Go CLI that reads metric records from a text file, normalizes supported units, writes valid records as JSON Lines, and reports processing stats.

It is part of Module 1.2 and is used to practice:

- Control flow
- Functions
- Sentinel errors
- Error wrapping with `%w`
- `errors.Is`
- File I/O
- JSON encoding
- Table-style tests
- Structured logging with `uber-go/zap`

## Input Format

Each metric line should use this format:

```text
metric_name,value,unit
```

Example:

```text
cpu_usage,91.5,percent
memory_usage,2048,megabytes

# comments are skipped
bad_line
disk_usage,nope,percent
requests,42,count
```

## Behavior

- Valid metric lines are written to the output file.
- Blank lines are skipped.
- Full-line comments beginning with `#` are skipped.
- Invalid metric lines are rejected and processing continues.
- Invalid numeric values are rejected and processing continues.
- Unknown units are preserved and logged as warnings.
- Inline comments are not supported.

## Output Format

The app writes normalized JSON Lines records.

Expected output for the example above:

```jsonl
{"name":"cpu_usage","value":91.5,"unit":"%"}
{"name":"memory_usage","value":2048,"unit":"MB"}
{"name":"requests","value":42,"unit":"count"}
```

## Unit Normalization

| Input Unit | Normalized Unit |
|---|---|
| `percent` | `%` |
| `percentage` | `%` |
| `mb` | `MB` |
| `megabyte` | `MB` |
| `megabytes` | `MB` |
| `count` | `count` |
| `celsius` | `C` |

## Run

```bash
go run . -input metrics.txt -output normalized.jsonl
```

## Build

Build the binary:

```bash
go build -o metric-normalizer .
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

- Application startup and completion
- Invalid command-line usage
- Input file opened
- Lines read
- Blank/comment lines skipped
- Invalid records rejected
- Unknown units
- Final accepted/rejected/skipped stats

## Known Limitations

- The parser uses simple comma splitting, not Go's `encoding/csv`.
- Quoted CSV fields are not supported.
- Inline comments are not supported.
- Raw input lines are currently logged for learning purposes.
- Output is always written to a file.