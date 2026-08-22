# Module 1.2 Lecture: Control Flow, Functions, And Errors

This module is about how Go programs make decisions, organize work into functions, and report failure.

The big idea: Go prefers explicit control flow. You should be able to read the code from top to bottom and see what happens on success and failure without hunting for exceptions or hidden framework behavior.

## Learning Goals

By the end of this module, you should understand:

- `if`, `else`, and short statements in `if`
- `switch`
- `for` as Go's only loop keyword
- `range`
- function declarations
- multiple return values
- anonymous functions and closures
- explicit error returns
- sentinel errors
- typed errors
- `errors.Is`
- `errors.As`
- error wrapping with `%w`
- `defer`
- why `panic` is not normal error handling

## `if` And `else`

Basic shape:

```go
if count > 0 {
    // ...
} else {
    // ...
}
```

Go does not require parentheses:

```go
if count > 0 {
}
```

This is not Go style:

```go
if (count > 0) {
}
```

## `if` With A Short Statement

Go lets you initialize a value inside the `if`.

```go
if err := doWork(); err != nil {
    return err
}
```

The variable only exists inside the `if` and `else` scope.

This is extremely common in Go.

For parsing:

```go
value, err := strconv.ParseFloat(rawValue, 64)
if err != nil {
    return 0, fmt.Errorf("invalid value %q: %w", rawValue, err)
}
```

## `switch`

Use `switch` when checking one value against several cases.

```go
switch unit {
case "percent", "percentage":
    return "%"
case "mb", "megabyte", "megabytes":
    return "MB"
default:
    return unit
}
```

Go's `switch` does not fall through by default.

That means this:

```go
case "percent":
    return "%"
case "percentage":
    return "%"
```

can be written as:

```go
case "percent", "percentage":
    return "%"
```

## `for`

Go has one loop keyword: `for`.

Classic form:

```go
for i := 0; i < 10; i++ {
}
```

While-style form:

```go
for scanner.Scan() {
    line := scanner.Text()
    _ = line
}
```

Infinite loop:

```go
for {
    // ...
}
```

Use `break` to leave a loop and `continue` to skip to the next iteration.

```go
for scanner.Scan() {
    line := strings.TrimSpace(scanner.Text())
    if line == "" {
        continue
    }
}
```

## `range`

Use `range` to iterate over strings, slices, arrays, maps, and channels.

Slice:

```go
items := []string{"a", "b", "c"}
for i, item := range items {
    _ = i
    _ = item
}
```

String:

```go
for index, r := range "世界" {
    _ = index
    _ = r
}
```

Map:

```go
units := map[string]string{
    "percent": "%",
}

for key, value := range units {
    _ = key
    _ = value
}
```

Map iteration order is not stable. Do not depend on it.

## Functions

Basic function:

```go
func normalizeUnit(unit string) string {
    return unit
}
```

Multiple parameters of the same type can be grouped:

```go
func add(a, b int) int {
    return a + b
}
```

Multiple return values:

```go
func parseMetricLine(line string) (string, float64, string, error) {
    // ...
}
```

Named return values exist:

```go
func parseMetricLine(line string) (name string, value float64, unit string, err error) {
    return name, value, unit, nil
}
```

Use named returns carefully. They can help documentation for small functions, but they can also make code harder to read if overused.

## Anonymous Functions

Functions can be values.

```go
normalize := func(unit string) string {
    return strings.ToLower(unit)
}

unit := normalize("MB")
_ = unit
```

Anonymous functions are useful in tests, small callbacks, and goroutines later.

## Closures

A closure captures variables from the surrounding scope.

```go
count := 0

increment := func() {
    count++
}

increment()
increment()
```

Now `count` is `2`.

Closures are powerful, but later in concurrency they can create subtle bugs if you capture loop variables carelessly.

## Errors Are Values

Go does not use exceptions for ordinary failures. Functions return errors.

```go
file, err := os.Open(path)
if err != nil {
    return err
}
```

The pattern:

```go
result, err := doThing()
if err != nil {
    return err
}
```

This is not noise. It is the program showing you the failure path.

## Creating Errors

Use `errors.New` for fixed messages:

```go
return errors.New("input path is required")
```

Use `fmt.Errorf` when adding values:

```go
return fmt.Errorf("invalid metric line %q", line)
```

Use `%w` to wrap another error:

```go
return fmt.Errorf("failed to open input file %q: %w", path, err)
```

## Sentinel Errors

A sentinel error is a package-level error value that callers can compare with `errors.Is`.

```go
var ErrInvalidMetricLine = errors.New("invalid metric line")
```

Wrap it:

```go
return fmt.Errorf("%w: got %d fields", ErrInvalidMetricLine, len(parts))
```

Check it:

```go
if errors.Is(err, ErrInvalidMetricLine) {
    // handle invalid line
}
```

Sentinel errors are useful when the caller needs to make a decision based on the kind of failure.

## Typed Errors

A typed error carries structured information.

```go
type ParseError struct {
    Line string
    Reason string
}

func (e ParseError) Error() string {
    return e.Reason + ": " + e.Line
}
```

Check with `errors.As`:

```go
var parseErr ParseError
if errors.As(err, &parseErr) {
    // inspect parseErr.Line or parseErr.Reason
}
```

Do not overuse typed errors. Use them when callers need structured error details.

## `errors.Is`

Use `errors.Is` to ask:

```text
Is this error, or anything it wraps, this known error?
```

Example:

```go
if errors.Is(err, ErrInvalidMetricLine) {
    // ...
}
```

This works even if the error was wrapped with `%w`.

## `errors.As`

Use `errors.As` to ask:

```text
Does this error chain contain an error of this type?
```

Example:

```go
var pathErr *os.PathError
if errors.As(err, &pathErr) {
    // pathErr.Path, pathErr.Op
}
```

## `defer`

`defer` schedules a function call to run when the surrounding function returns.

```go
file, err := os.Open(path)
if err != nil {
    return err
}
defer file.Close()
```

Deferred calls run in last-in, first-out order.

```go
defer fmt.Println("first")
defer fmt.Println("second")
```

Output:

```text
second
first
```

Important: `os.Exit` skips deferred calls.

## Panic Is Not Normal Error Handling

Use `panic` for truly unrecoverable programmer errors or impossible states.

Do not use panic for:

- missing CLI flags
- invalid input files
- parse errors
- database errors
- network errors

Those should return errors.

Panic recovery belongs at process or server boundaries, not everywhere.

## The Go Way In This Module

The Go way here is:

- keep branches obvious
- return errors early
- wrap errors with context
- use sentinel or typed errors only when callers need classification
- keep functions small enough to test
- use `defer` for cleanup
- avoid panic-driven control flow

## Applying This To `metric-normalizer`

Your next parser should:

- skip blank lines
- skip comment lines
- classify invalid lines
- continue processing after rejected records
- count accepted, rejected, and skipped records
- log rejected records at warning level
- return meaningful errors for setup failures

This is where `if`, `continue`, `for`, helper functions, and error values all start to work together.
