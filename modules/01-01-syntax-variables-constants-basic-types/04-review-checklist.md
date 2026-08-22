# Project 1 Review Checklist

Use this before asking for review.

## Tooling

- `go.mod` exists.
- `go.sum` is present if dependencies require it.
- `go mod tidy` has been run.
- `go fmt ./...` passes.
- `go test ./...` passes.
- `go vet ./...` passes.

## CLI Behavior

- The app accepts `-input`.
- The app documents what happens with `-output`.
- Missing `-input` returns an error.
- The app exits non-zero on failure.
- The app does not panic for ordinary bad input.

## Parsing

- Valid metric lines are parsed.
- Numeric values become `float64` or another justified numeric type.
- Invalid numeric values are handled deliberately.
- Unit normalization is implemented.
- Unknown units are kept or rejected according to your documented choice.

## Output

- Output is JSON-lines.
- Output records contain:
  - `name`
  - `value`
  - `unit`
- Operational logs do not corrupt JSON-lines output.

## Zap Logging

- The project uses `go.uber.org/zap`.
- No standard `log` package.
- No `fmt` for operational logging.
- Logs use typed zap fields.
- Unknown units use a warning-level log.
- Success and failure lifecycle logs are clear.
- `logger.Sync()` happens before process exit.

## Tests

- There is a test for unit normalization.
- There is a test for parsing a valid metric line.
- There is a test for invalid numeric input.
- Tests are focused and readable.

## README

- Explains what the app does.
- Shows example input.
- Shows expected output.
- Shows how to run.
- Shows how to build.
- Lists quality commands.
- Documents known limitations or tradeoffs.

## Strict Review Questions

I will ask:

- Are names clear and Go-like?
- Are constants used for stable app values?
- Are type conversions explicit?
- Are errors returned instead of hidden?
- Are logs structured and useful?
- Is parser logic testable without running the CLI?
- Did you keep the implementation simple?
