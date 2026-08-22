# Module 1.2R Review Checklist

Use this checklist before asking for the gate-project review.

## Independent Execution

- [ ] The project began from an empty directory.
- [ ] No previous project was copied as the implementation base.
- [ ] Every function can be explained in your own words.
- [ ] Compiler and test failures encountered were recorded in the learning journal.

## Program Shape

- [ ] `main` owns logger setup, final status, and exit-code selection.
- [ ] CLI parsing is thin.
- [ ] The processing core accepts explicit arguments.
- [ ] Small deterministic decisions live in testable helpers.
- [ ] `os.Exit` is not called below `main`.
- [ ] Names communicate purpose without unnecessary length.

## Syntax And Control Flow

- [ ] `:=` is used only when declaring at least one new variable in the current scope.
- [ ] `=` is used for reassignment.
- [ ] Early returns keep failure paths clear.
- [ ] Blank, comment, rejected, filtered, accepted, and emitted paths are unambiguous.
- [ ] No accidental variable shadowing changes behavior.
- [ ] Counters increment exactly once for each applicable path.

## Error Handling

- [ ] Fixed classified errors use deliberate sentinel values.
- [ ] Runtime errors are wrapped with operation and useful context.
- [ ] `%w` preserves errors that callers inspect.
- [ ] `errors.Is` is used instead of equality for wrapped sentinels.
- [ ] No sentinel exists merely to rename every file or JSON error.
- [ ] Record-level failures continue processing.
- [ ] Fatal failures stop processing.
- [ ] Errors are logged once at the layer that handles them.
- [ ] Panic is not used for normal failures.

## Resources And Files

- [ ] All configuration is validated before output is created or truncated.
- [ ] Files are closed after successful acquisition.
- [ ] Scanner errors are checked after the loop.
- [ ] Write or encode errors are checked.
- [ ] Input and output paths are included in relevant wrapped errors.
- [ ] Program output contains JSON data only.

## JSON And Validation

- [ ] JSON tags match the documented contract.
- [ ] Decoding and domain validation are separate concepts in the code.
- [ ] Required strings are checked after trimming.
- [ ] Status and environment normalization are deterministic.
- [ ] Unsupported values are rejected.
- [ ] Output contains normalized values.

## Statistics

- [ ] Every line becomes accepted, rejected, or skipped exactly once.
- [ ] Emitted never exceeds accepted.
- [ ] Valid records from another environment are skipped.
- [ ] Accepted fast successful records are not emitted.
- [ ] Failed or slow accepted records are emitted.
- [ ] Final logs report all four counters.

## Zap Logging

- [ ] Zap is used for all operational logs.
- [ ] Levels reflect operational meaning.
- [ ] Numeric values use typed numeric fields.
- [ ] Field names are stable snake case.
- [ ] Full raw records are not logged.
- [ ] Logs contain no secrets or credentials.
- [ ] Rejected records have useful line and error context.
- [ ] Completion logs include app, version, status, and statistics.
- [ ] Tests that do not inspect logs use `zap.NewNop()`.

## Tests

- [ ] Pure normalization helpers have focused tests.
- [ ] Validation failures are tested.
- [ ] Threshold boundary behavior is tested.
- [ ] Failed and slow emit behavior is tested independently.
- [ ] Wrapped sentinel classification is tested with `errors.Is`.
- [ ] Table-driven tests use meaningful case names.
- [ ] A file-processing test uses `t.TempDir()`.
- [ ] The file test checks statistics and exact output.
- [ ] Invalid records in the middle do not prevent later output.
- [ ] Tests assert behavior rather than private implementation structure.

## Documentation And Tooling

- [ ] README includes input, command, expected output, and expected statistics.
- [ ] README defines all four statistics.
- [ ] README documents known limitations.
- [ ] `go fmt ./...` is clean.
- [ ] `go test ./...` passes.
- [ ] `go vet ./...` passes.
- [ ] `go mod tidy` leaves module files clean.
- [ ] `go build .` succeeds.

## Oral Readiness Questions

Answer these without opening the implementation:

1. What is the difference between `:=` and `=`?
2. Why does `flag.String` return a pointer?
3. Why does `json.Unmarshal` need a pointer to the destination?
4. What is the difference between invalid JSON and an invalid deployment?
5. Which record failures continue processing, and which failures abort?
6. What does `%w` preserve?
7. Why is `errors.Is` used instead of direct equality?
8. Why should the output file be created only after validating configuration?
9. Why is `scanner.Err()` checked after scanning?
10. Where is each fatal error logged, and why only there?
11. Why is a failed record accepted and emitted instead of rejected?
12. Why can `Emitted` be lower than `Accepted`?
13. How does `t.TempDir()` make a file test safer?
14. Why do tests use `zap.NewNop()`?
15. What does exit code `0`, `1`, and `2` mean in your CLI?

## Return-To-Module-1.3 Gate

The gate passes when:

- all required behavior and tests pass
- no unresolved P0 or P1 review finding remains
- you can answer at least 12 of the 15 oral questions accurately
- you can trace one successful, one rejected, and one fatal path without reading the source
- you can write a small error-returning helper and its test from memory

Once this passes, return to:

```text
modules/01-03-arrays-slices-backing-memory/batch-sampler/
```

Resume from the existing collected `records` slice. Module 1.3 will then teach how to batch those records without accidental backing-memory bugs.
