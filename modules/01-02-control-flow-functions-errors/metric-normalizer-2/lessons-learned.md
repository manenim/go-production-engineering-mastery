# Lessons Learned: metric-normalizer-2

Date: 2026-06-16

This project looked simple, but it taught several important Go and production-engineering lessons.

## 1. Errors Need Ownership

Lower-level functions should usually return errors instead of logging them.

The boundary layer decides what the error means:

- `parseMetricLine` identifies parse problems.
- `processFile` decides whether a bad line should be rejected or whether processing should stop.
- `main` decides log level and process exit code.

This prevents the same error from being logged in multiple places.

## 2. Sentinel Errors Are For Decisions

Not every error needs a sentinel value.

Sentinel errors are useful when code needs to branch with `errors.Is`, such as:

- missing input path
- missing output path
- invalid metric line
- invalid metric value

Runtime errors like failing to open, read, create, or write files should usually be wrapped with context instead of becoming custom sentinel errors.

## 3. `%w` Preserves Error Identity

Wrapping with `%w` allows callers to inspect the original error later:

```go
return fmt.Errorf("parse line %q: %w", line, err)
```

Then another layer can use:

```go
errors.Is(err, ErrInvalidMetricLine)
```

This is how Go keeps both context and error classification.

## 4. `main` Owns Exit Codes

The process boundary should decide whether an error means:

- success
- user mistake
- application failure

For example, missing CLI flags can return exit code `2`, while unexpected runtime failures can return exit code `1`.

## 5. Thin `Run`, Testable Core

`Run` originally did too much: parse flags and process files.

The better shape is:

- `Run` parses CLI flags.
- `processFile` accepts explicit input/output paths and does the real work.

That made tests much easier because tests can call `processFile` directly without fighting global `flag` state.

## 6. Stats Make Behavior Explicit

Returning a `Stats` struct made the program behavior easier to reason about:

- `Accepted`: valid records written
- `Rejected`: invalid records skipped because of parse errors
- `Skipped`: blank lines or full-line comments ignored intentionally

This turned vague behavior into testable behavior.

## 7. Tests Should Prove Behavior, Not Just Errors

A strong test checked:

- valid lines are written
- invalid lines are rejected
- blank lines are skipped
- comment lines are skipped
- stats are correct
- output file contents are correct
- sentinel errors work with `errors.Is`

Using `t.TempDir()` kept tests isolated and avoided leaving generated files in the project.

## 8. Raw String Literals Are Great For Test Data

Backtick strings make multi-line test input easy:

```go
input := `cpu_usage,91.5,percent
# comment
bad_line
requests,42,count
`
```

They preserve newlines, which is useful for file-processing tests.

## 9. Zap Should Be Used Deliberately

Structured logging is not just "log everything."

Useful lessons:

- final application status belongs in `main`
- operational events can be logged inside `processFile`
- expected skipped lines do not need `Error`
- raw input lines are okay for learning, but risky in production
- `zap.NewNop()` is useful in tests when logs are not being asserted

## 10. AI Is Most Useful As A Reviewer

AI can generate this code quickly, but the real skill is knowing whether the generated code is good.

The goal is not to beat AI at typing.

The goal is to become the engineer who can review, steer, correct, and improve AI-generated code.

## Key Takeaway

Today was not just about building a CLI.

It was about learning how Go code becomes maintainable:

- clear function responsibility
- explicit error flow
- testable design
- structured logs
- small but meaningful production habits

That is senior-engineering practice, even in a small project.
