# Module 1.1 Experiments

These experiments are small. Do them before the project. They are designed to make basic syntax feel less mysterious.

Create a scratch directory inside this module if you want:

```text
modules/01-01-syntax-variables-constants-basic-types/scratch/
```

You can delete it later.

## Experiment 1: Zero Values

Write a tiny program that declares these variables without assigning values:

```go
var name string
var count int
var value float64
var enabled bool
```

Log them with zap.

Question to answer in notes:

- What is each zero value?

## Experiment 2: `var` vs `:=`

Inside a function, declare the same kind of values using `var` and `:=`.

Example:

```go
var explicit string = "cpu_usage"
inferred := "memory_usage"
```

Question:

- When does `:=` feel cleaner?
- When does `var` feel clearer?

## Experiment 3: Type Conversion

Try this:

```go
var count int = 10
var total int64 = count
```

It should fail.

Then fix it:

```go
var count int = 10
var total int64 = int64(count)
```

Question:

- Why does Go force you to write the conversion?

## Experiment 4: Strings, Bytes, And Runes

Write a tiny program that logs:

- `len("hello")`
- `len("世界")`
- each byte in `"Go"`
- each rune in `"世界"`

Questions:

- What does `len` count?
- What does `range` over a string produce?

## Experiment 5: Exported vs Unexported Names

Create two functions:

```go
func NormalizeUnit(unit string) string {
    return unit
}

func normalizeUnit(unit string) string {
    return unit
}
```

Question:

- Which one is exported from the package?
- Which one should you prefer if only the current package needs it?

## Experiment 6: Zap Fields

Log a fake parsed metric:

```go
logger.Info("metric parsed",
    zap.String("name", "cpu_usage"),
    zap.Float64("value", 91.5),
    zap.String("unit", "percent"),
)
```

Then try the bad version:

```go
logger.Info("metric parsed: cpu_usage 91.5 percent")
```

Question:

- Which one would be easier to search in production logs?

## Quality Commands

For any scratch module you create, run:

```bash
go fmt ./...
go test ./...
go vet ./...
```
