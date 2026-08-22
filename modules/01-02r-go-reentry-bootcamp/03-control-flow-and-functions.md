# Refresher 2 - Control Flow, Functions, And Scope

## Learning Goals

Restore working recall of:

- `if`, early returns, and short statements
- `switch`
- all common forms of `for`
- `range`, `break`, and `continue`
- function parameters and multiple returns
- scope and shadowing
- decomposition into testable helpers

## `if` And Early Returns

Go conditions do not use parentheses:

```go
if inputPath == "" {
	return ErrMissingInputPath
}
```

Use early returns to keep the successful path visible:

```go
if err != nil {
	return err
}

// Continue with the successful result.
```

An `if` statement can initialize a value whose scope belongs to that statement:

```go
if err := scanner.Err(); err != nil {
	return fmt.Errorf("scan input: %w", err)
}
```

That `err` is unavailable after the `if` block.

## `switch`

Go does not fall through to the next case by default:

```go
switch strings.ToLower(status) {
case "success", "succeeded":
	return "success"
case "failure", "failed":
	return "failure"
default:
	return "unknown"
}
```

A switch without an expression can replace a long conditional chain:

```go
switch {
case durationMS < 0:
	return "invalid"
case durationMS >= 5000:
	return "slow"
default:
	return "normal"
}
```

## `for`

Go has one loop keyword.

Classic loop:

```go
for i := 0; i < 5; i++ {
	// use i
}
```

Condition-only loop:

```go
for scanner.Scan() {
	line := scanner.Text()
	_ = line
}
```

Infinite loop:

```go
for {
	break
}
```

Use `continue` to skip the remainder of the current iteration:

```go
for scanner.Scan() {
	line := strings.TrimSpace(scanner.Text())
	if line == "" {
		continue
	}

	// Process a nonblank line.
}
```

## `range`

Range over a collection:

```go
statuses := []string{"success", "failure"}
for index, status := range statuses {
	_ = index
	_ = status
}
```

Ignore an unwanted value with `_`:

```go
for _, status := range statuses {
	_ = status
}
```

Do not assume map iteration order. Slice iteration follows index order.

## Functions

Parameters and return values have explicit types:

```go
func isSlow(durationMS, thresholdMS int) bool {
	return durationMS >= thresholdMS
}
```

Multiple return values are central to Go APIs:

```go
func parseDuration(raw string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("parse duration %q: %w", raw, err)
	}

	return value, nil
}
```

The zero value accompanies an error because the successful result is not usable.

## Function Responsibility

A useful beginner architecture is:

```text
main
  -> initialize process dependencies and choose exit code
Run
  -> parse CLI input
processFile
  -> coordinate file processing
parse/validate helpers
  -> perform small deterministic decisions
```

This is not a mandatory architecture for every Go program. It is a useful shape for a testable CLI.

Pure helpers are easiest to test:

```go
func normalizeStatus(status string) string
func validateDeployment(deployment Deployment) error
func shouldEmit(deployment Deployment, thresholdMS int) bool
```

They do not need flags, files, process exits, or loggers.

## Scope And Shadowing

An identifier declared inside a block belongs to that block:

```go
count := 1
if valid {
	count := 2
	_ = count
}
// count is still 1 here.
```

The inner `count` shadows the outer `count`. Shadowing is legal, but accidental shadowing can cause subtle bugs.

Reusing `err` is common when at least one variable on the left is new:

```go
file, err := os.Open(path)
if err != nil {
	return err
}

data, err := io.ReadAll(file)
```

`data` is new, so `:=` is valid. The existing `err` is assigned a new value.

## Named Returns

Named return values are legal:

```go
func split(value string) (left, right string) {
	return left, right
}
```

Use them only when they improve understanding. Long functions with bare returns are usually harder to read.

## Recall Drills

Write these without copying old code:

1. `requirePositive(value int) error`.
2. `normalizeStatus(status string) string` using `switch`.
3. A loop that skips blank strings and counts all remaining values.
4. `classifyDuration(durationMS, thresholdMS int) (string, error)`.
5. A function that returns a `Stats` value after counting three categories.

## Explain Before Advancing

You should be able to explain:

- why early returns make error paths clear
- when `continue` changes processing behavior
- why `data, err := ...` can be valid when `err` already exists
- what shadowing means
- why pure functions are easier to test
- which layer should call `os.Exit`
