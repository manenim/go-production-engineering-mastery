# Module 1.1 Testing Guide

This guide is for Project 1, `metric-normalizer`.

The goal is not to write a huge test suite. The goal is to prove the small pieces of logic work without running the whole CLI.

## What A Go Test File Looks Like

Test files end with `_test.go`.

For this project, create:

```text
metric-normalizer/
└── normalizer_test.go
```

Use the same package:

```go
package main
```

Import testing:

```go
import "testing"
```

Test functions must start with `Test`:

```go
func TestSomething(t *testing.T) {
}
```

Run tests with:

```bash
go test ./...
```

## What To Test First

Start with the pure functions:

- `normalizeUnit`
- `parseMetricLine`

Pure functions are easiest to test because they do not open files, parse flags, write output, or need zap.

## Test 1: `normalizeUnit`

You want to check:

- `percent` becomes `%`
- `percentage` becomes `%`
- `mb` becomes `MB`
- `megabytes` becomes `MB`
- `count` stays `count`
- `celsius` becomes `C`
- unknown units stay unchanged

The shape:

```go
func TestNormalizeUnit(t *testing.T) {
    tests := []struct {
        name  string
        input string
        want  string
    }{
        // Fill cases here.
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := normalizeUnit(tt.input)
            if got != tt.want {
                t.Fatalf("normalizeUnit(%q) = %q, want %q", tt.input, got, tt.want)
            }
        })
    }
}
```

Your job: fill the test cases.

## Test 2: Valid `parseMetricLine`

Pick one valid line:

```text
cpu_usage,91.5,percent
```

You want to prove:

- name is `cpu_usage`
- value is `91.5`
- unit is `%`
- error is nil

The shape:

```go
func TestParseMetricLineValid(t *testing.T) {
    name, value, unit, err := parseMetricLine("cpu_usage,91.5,percent")
    if err != nil {
        t.Fatalf("parseMetricLine returned error: %v", err)
    }

    // Check name.
    // Check value.
    // Check unit.
}
```

For float values, direct comparison is okay here because `91.5` is simple enough for this beginner project.

Example check shape:

```go
if value != 91.5 {
    t.Fatalf("value = %v, want %v", value, 91.5)
}
```

## Test 3: Invalid Numeric Value

Use a line where the value is not a number:

```text
cpu_usage,nope,percent
```

You want to prove:

- an error is returned

Shape:

```go
func TestParseMetricLineInvalidValue(t *testing.T) {
    _, _, _, err := parseMetricLine("cpu_usage,nope,percent")
    if err == nil {
        t.Fatal("parseMetricLine returned nil error, want error")
    }
}
```

This test does not need to check the full error string yet. For now, proving that bad numeric input fails is enough.

## Optional Test: Invalid Field Count

Use:

```text
bad_line
```

Shape:

```go
func TestParseMetricLineInvalidFieldCount(t *testing.T) {
    _, _, _, err := parseMetricLine("bad_line")
    if err == nil {
        t.Fatal("parseMetricLine returned nil error, want error")
    }
}
```

## Table-Driven Test Pattern

This is a common Go style:

```go
tests := []struct {
    name string
    input string
    want string
}{
    {
        name: "percent",
        input: "percent",
        want: "%",
    },
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        got := normalizeUnit(tt.input)
        if got != tt.want {
            t.Fatalf("got %q, want %q", got, tt.want)
        }
    })
}
```

Why use this?

- It keeps related cases together.
- It makes adding cases easy.
- `t.Run` names each case in test output.

## What Not To Test Yet

Do not start with full CLI tests.

Avoid testing this first:

- `flag.Parse`
- `os.Exit`
- full file input/output
- zap log output

Those are useful later, but they add too much noise right now.

For this project, your required tests are about the small pure logic.

## Checklist

Before asking for review, make sure:

- `normalizer_test.go` exists.
- `TestNormalizeUnit` exists.
- `TestParseMetricLineValid` exists.
- `TestParseMetricLineInvalidValue` exists.
- `go test ./...` passes.
- You understand what each test proves.
