# Project 3 Review Checklist

Use this before asking for review.

## Behavior

- [ ] CLI accepts `-input`, `-output`, `-batch-size`, and `-sample-size`.
- [ ] Missing required paths return meaningful errors.
- [ ] Invalid `batch-size` is rejected.
- [ ] Invalid `sample-size` is rejected.
- [ ] Blank lines are skipped.
- [ ] Invalid JSON lines are rejected and processing continues.
- [ ] Valid records are batched.
- [ ] Final partial batch is preserved.
- [ ] Output contains at most `sample-size` batches.
- [ ] Sampling is deterministic.

## Slice Correctness

- [ ] Batches are built with clear `append` behavior.
- [ ] Completed batches are safe from later accidental mutation.
- [ ] Tests would catch batch aliasing.
- [ ] Preallocation is used where there is a good estimate.
- [ ] Capacity choices are intentional, not random.
- [ ] No unnecessary copies are made just to feel safe.

## Errors

- [ ] Sentinel errors exist only for categories callers branch on.
- [ ] Runtime errors are wrapped with useful context.
- [ ] `errors.Is` works for sentinel/config errors.
- [ ] The program does not panic for normal user or file errors.
- [ ] `main` owns exit-code decisions.

## Logging

- [ ] All operational logs use zap.
- [ ] Logs include typed fields.
- [ ] Logs include final stats.
- [ ] Invalid records are logged without dumping too much raw data.
- [ ] Raw lines are not logged at `Info`.
- [ ] No misleading `zap.Error(nil)` fields.

## Tests

- [ ] Unit tests cover batch construction.
- [ ] Unit tests cover deterministic sampling.
- [ ] File-processing tests use `t.TempDir()`.
- [ ] Tests check output contents, not only stats.
- [ ] Tests check blank-line skipping.
- [ ] Tests check invalid JSON rejection.
- [ ] Tests check final partial batch behavior.
- [ ] Tests check aliasing safety.

## Documentation

- [ ] README explains input format.
- [ ] README explains output format.
- [ ] README includes example input and expected output.
- [ ] README explains invalid-line behavior.
- [ ] README explains blank-line behavior.
- [ ] README lists quality commands.
- [ ] README lists known limitations.

## Quality Gate

- [ ] `go fmt ./...`
- [ ] `go test ./...`
- [ ] `go vet ./...`
- [ ] `go mod tidy`

## Review Questions You Should Be Able To Answer

1. What is the difference between `len` and `cap` in your batching code?
2. Where can `append` allocate?
3. Where can `append` reuse backing memory?
4. How did you prevent accidental aliasing?
5. Why did you copy or not copy a batch?
6. Which slices did you preallocate and why?
7. What happens when `sample-size` is larger than the number of batches?
8. What happens when the input has invalid JSON in the middle?
9. What errors does `main` classify?
10. What stats prove the run behaved correctly?
