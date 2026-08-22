# Project 2 Review Checklist

Use this before asking for review.

## Tooling

- `go fmt ./...` passes.
- `go test ./...` passes.
- `go vet ./...` passes.
- `go mod tidy -diff` is clean.

## Control Flow

- Blank lines are skipped with clear control flow.
- Comment lines are skipped with clear control flow.
- Malformed records are rejected without stopping the whole run.
- Setup errors still stop the program.
- The code does not use panic for normal input problems.

## Error Handling

- File open/create/write/read errors are wrapped with context.
- Parse errors are meaningful.
- At least one sentinel error exists.
- `errors.Is` is used meaningfully.
- Error messages include enough context for debugging.

## Logging

- Zap is used for all operational logs.
- Rejected records are logged at warning level.
- Unknown units are logged at warning level.
- Final completion log includes accepted/rejected/skipped counts.
- Failure logs include `status:"failure"`.
- Success logs include `status:"success"`.
- Logs include line numbers where useful.

## Output

- Only accepted records are written.
- Output is valid JSON-lines.
- Logs do not corrupt the output file.

## Tests

- Blank line behavior is tested.
- Comment line behavior is tested.
- Valid line parsing is tested.
- Invalid field count is tested.
- Invalid numeric value is tested.
- Sentinel error classification is tested.
- Stats counting is tested if you extract a testable processing function.

## README

- Explains v2 behavior.
- Shows example input and expected output.
- Documents rejected/skipped behavior.
- Shows run/build/test commands.
- Lists known limitations.

## Strict Review Questions

I will ask:

- Is the control flow simple?
- Are record-level failures separated from program-level failures?
- Are errors wrapped without losing classification?
- Are rejected records observable?
- Are stats accurate?
- Did you keep this as a beginner-level parser, or did you overbuild it?
