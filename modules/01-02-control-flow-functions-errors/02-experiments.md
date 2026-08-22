# Module 1.2 Experiments

Do these before Project 2. They are small drills for control flow and errors.

## Experiment 1: `if` With Early Return

Write a function:

```go
func requireNonEmpty(value string) error
```

Behavior:

- returns an error if `value == ""`
- returns nil otherwise

Run it from a tiny `main` or a test.

## Experiment 2: `switch`

Write:

```go
func classifyUnit(unit string) string
```

Return:

- `"memory"` for `mb`, `megabyte`, `megabytes`
- `"ratio"` for `percent`, `percentage`
- `"temperature"` for `celsius`
- `"counter"` for `count`
- `"unknown"` otherwise

Use `switch`.

## Experiment 3: `continue`

Given lines:

```go
lines := []string{
    "",
    "# comment",
    "cpu_usage,91.5,percent",
}
```

Loop through them.

- skip blank lines
- skip lines starting with `#`
- log or collect only real metric lines

Use:

```go
strings.TrimSpace(line)
strings.HasPrefix(line, "#")
continue
```

## Experiment 4: Sentinel Error

Create:

```go
var ErrInvalidMetricLine = errors.New("invalid metric line")
```

Return it wrapped:

```go
return fmt.Errorf("%w: got bad input", ErrInvalidMetricLine)
```

Then check:

```go
if errors.Is(err, ErrInvalidMetricLine) {
}
```

## Experiment 5: `defer` Order

Write:

```go
defer println("first")
defer println("second")
defer println("third")
```

Observe the order.

Question:

- Why does this matter for cleanup?

## Experiment 6: Closure Counter

Write:

```go
func newCounter() func() int
```

Each call to the returned function should increment and return a count.

This is just to feel what closure capture means.

## Quality Commands

For any scratch module:

```bash
go fmt ./...
go test ./...
go vet ./...
```
