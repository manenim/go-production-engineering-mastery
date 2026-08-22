# Refresher 5 - Testing From Scratch

## Learning Goals

Restore working recall of:

- Go test-file and test-function structure
- arranging, acting, and asserting
- table-driven tests and subtests
- testing errors with `errors.Is`
- testing file behavior with `t.TempDir()`
- injecting `zap.NewNop()`
- choosing pure unit tests and focused integration tests

## Test Shape

Test files end in `_test.go`:

```text
validator_test.go
```

A test function begins with `Test`:

```go
func TestNormalizeStatus(t *testing.T) {
}
```

Run all tests in the current module:

```bash
go test ./...
```

Verbose mode displays subtest names:

```bash
go test -v ./...
```

## Arrange, Act, Assert

A useful mental shape is:

```go
func TestSomething(t *testing.T) {
	// Arrange inputs and expected result.

	// Act by calling the function.

	// Assert the observable result.
}
```

Go does not require comments for these sections. The structure should be visible from the test itself.

## Start With Pure Functions

Test deterministic helpers first:

```go
func TestIsSlow(t *testing.T) {
	got := isSlow(6000, 5000)
	if !got {
		t.Fatal("isSlow(6000, 5000) = false, want true")
	}
}
```

A failure message should show:

- what was called or checked
- what was received
- what was expected

## Table-Driven Tests

Use a slice of anonymous structs to keep related cases together:

```go
tests := []struct {
	name  string
	input string
	want  string
}{
	{
		name:  "failed becomes failure",
		input: "failed",
		want:  "failure",
	},
	{
		name:  "success remains success",
		input: "success",
		want:  "success",
	},
}
```

The fields mean:

- `name`: identifies the scenario in test output
- `input`: value passed to the function
- `want`: expected result

Run each case as a subtest:

```go
for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) {
		got := normalizeStatus(tt.input)
		if got != tt.want {
			t.Fatalf("normalizeStatus(%q) = %q, want %q", tt.input, got, tt.want)
		}
	})
}
```

## Testing Expected Errors

Check that an error exists:

```go
if err == nil {
	t.Fatal("validateDeployment returned nil error, want error")
}
```

Check a sentinel category through wrapping:

```go
if !errors.Is(err, ErrInvalidDeployment) {
	t.Fatalf("err = %v, want ErrInvalidDeployment", err)
}
```

Avoid asserting an entire error string unless exact wording is part of the public contract. Prefer category and important behavior.

## Temporary Files

Use an isolated directory managed by the test:

```go
dir := t.TempDir()
inputPath := filepath.Join(dir, "input.jsonl")
outputPath := filepath.Join(dir, "output.jsonl")
```

Write test input:

```go
if err := os.WriteFile(inputPath, []byte(input), 0o644); err != nil {
	t.Fatalf("write test input: %v", err)
}
```

Call the processing function, then read and check output:

```go
data, err := os.ReadFile(outputPath)
if err != nil {
	t.Fatalf("read output: %v", err)
}
```

`t.TempDir()` is automatically cleaned up when the test finishes.

## Multiline Test Data

Raw string literals preserve newlines:

```go
input := `{"deployment_id":"dep-1","status":"success"}

not-json
`
```

Be intentional about the final newline because it becomes part of exact output comparisons.

## Logger Dependencies In Tests

When processing requires a logger but logging is not under test:

```go
logger := zap.NewNop()
```

This is not mocking behavior. It supplies the same concrete logger API while discarding output.

Later modules will cover observer cores and dependency interfaces when log assertions are genuinely useful.

## What To Test

Test observable behavior:

- valid records produce expected output
- invalid records are rejected
- processing continues after a record-level failure
- configuration failures abort the run
- returned stats match the input
- wrapped sentinel errors remain classifiable

Do not couple tests to private temporary variables or exact internal loop structure.

## Test Layers For The Gate Project

Use two layers:

1. Unit tests for normalization, validation, and classification helpers.
2. A focused file-processing test using `t.TempDir()`.

Do not test `os.Exit`. Do not manipulate global flags unless the brief explicitly requires it.

## Useful Commands

Run one test:

```bash
go test -run TestNormalizeStatus
```

Disable test caching while diagnosing repeated runs:

```bash
go test -count=1 ./...
```

Show coverage as a learning signal:

```bash
go test -cover ./...
```

Coverage does not prove test quality. It only shows which statements ran.

## Recall Drills

Write from a blank test file:

1. A single-case happy-path test.
2. A table-driven test with three cases.
3. A test that checks `errors.Is` through one wrapped error.
4. A `t.TempDir()` test that writes input and reads output.
5. A processing test that passes `zap.NewNop()`.

## Explain Before Advancing

You should be able to explain:

- what `name`, `input`, and `want` mean in a test table
- why tests call a processing function instead of `main`
- what `t.TempDir()` protects you from
- why `errors.Is` is preferable to exact wrapped-error strings
- why high statement coverage can still hide weak tests
