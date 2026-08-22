# Refresher 3 - Errors And Resource Lifecycles

## Learning Goals

Restore working recall of:

- errors as returned values
- `errors.New` and `fmt.Errorf`
- `%w`, `%q`, and error chains
- sentinel errors and `errors.Is`
- typed errors and `errors.As` recognition
- error ownership and logging boundaries
- `defer` and resource cleanup
- process exit codes

## Errors Are Values

Ordinary failures are returned explicitly:

```go
file, err := os.Open(path)
if err != nil {
	return fmt.Errorf("open input file %q: %w", path, err)
}
```

The caller decides what the failure means at its level.

## `errors.New` And `fmt.Errorf`

Use `errors.New` for a fixed error value or fixed message:

```go
var ErrMissingInputPath = errors.New("missing input path")
```

Use `fmt.Errorf` when adding context or values:

```go
return fmt.Errorf("invalid environment %q", environment)
```

The package is `fmt`, and the function is `Errorf`:

```go
fmt.Errorf(...)
```

## Formatting Verbs Used So Far

`%q` formats a quoted value:

```go
fmt.Errorf("open file %q", path)
```

This helps expose whitespace and boundaries in strings.

`%v` prints a general value:

```go
fmt.Errorf("invalid deployment: %v", deployment)
```

`%w` includes another error in the error chain:

```go
return fmt.Errorf("decode deployment: %w", err)
```

Only use `%w` for an error you intend to preserve for inspection.

## Error Wrapping

Wrapping gives both context and identity:

```text
open input file "events.jsonl": permission denied
```

The caller gets an understandable operation, path, and original cause.

Avoid context-free propagation at important boundaries:

```go
return err
```

Also avoid vague context:

```go
return fmt.Errorf("something failed: %w", err)
```

Describe the attempted operation.

## Sentinel Errors

A sentinel error is a stable package-level value:

```go
var ErrInvalidDeployment = errors.New("invalid deployment")
```

Wrap it with details:

```go
return fmt.Errorf("%w: missing service", ErrInvalidDeployment)
```

Classify it later:

```go
if errors.Is(err, ErrInvalidDeployment) {
	// Reject this record and continue.
}
```

Create a sentinel only when a caller needs to make a decision based on the category.

Good candidates in a CLI include:

- missing required flags
- invalid configuration categories
- a known record-validation category

File-open, write, and scanner errors usually need contextual wrapping, not a unique sentinel for every operation.

## `errors.Is`

Direct equality fails once an error is wrapped:

```go
err == ErrInvalidDeployment
```

Use:

```go
errors.Is(err, ErrInvalidDeployment)
```

It walks the error chain created by `%w`.

## `errors.As`

`errors.As` finds an error by type and exposes its fields:

```go
var pathErr *os.PathError
if errors.As(err, &pathErr) {
	// pathErr.Op and pathErr.Path are available.
}
```

You only need recognition-level fluency with typed errors here. They return in greater depth later.

## Error Ownership

Use this model:

```text
parse helper
  identifies what is invalid and returns an error

processing function
  decides whether to reject one record or abort the run

main
  chooses log severity and process exit code for fatal errors
```

Avoid logging the same error at every layer. A returned error should usually be logged once at the boundary that finally handles it.

Record rejection is different: the processor handles the error by logging the rejection and continuing. It should not also return that handled error as a fatal failure.

## `defer`

Use `defer` after successfully acquiring a resource:

```go
file, err := os.Open(path)
if err != nil {
	return err
}
defer file.Close()
```

Do not defer before checking `err`; the resource may not exist.

Deferred calls run when the surrounding function returns, in last-in-first-out order.

`os.Exit` ends the process immediately and skips deferred calls. This is one reason resource-owning work belongs below `main`, while `main` calls `os.Exit` only after that work has returned.

## Exit Codes

Common CLI meanings:

```text
0 -> success
1 -> runtime/application failure
2 -> invalid command-line usage
```

These meanings are conventions, not Go type-system rules. Be consistent and document them.

## Panic

Do not use panic for:

- invalid flags
- malformed input records
- missing files
- network failures
- database failures

Panic is appropriate for unrecoverable programmer errors or initialization states where continuing is impossible. Recovery belongs at carefully chosen process or server boundaries.

## Recall Drills

Write and test:

1. A sentinel `ErrInvalidStatus`.
2. A validator that wraps it with `%w` and includes the bad status with `%q`.
3. A caller that detects it with `errors.Is`.
4. A function that opens a file, defers close, and wraps the open error with the path.
5. A short written explanation of where that error should be logged.

## Explain Before Advancing

You should be able to explain:

- the difference between `errors.New` and `fmt.Errorf`
- what `%w` preserves
- what `%q` changes in an error message
- when a sentinel error is justified
- why a parse helper normally should not log
- why `os.Exit` and deferred cleanup require careful placement
