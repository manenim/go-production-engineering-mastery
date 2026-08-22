# Module 1.1 Lecture: Syntax, Variables, Constants, And Basic Types

This is the first real Go language module. The goal is not to memorize every keyword. The goal is to understand the small set of rules that make Go code feel like Go.

By the end of this module, you should be comfortable reading and writing:

- package declarations
- imports
- variables
- constants
- zero values
- short declarations
- basic numeric types
- booleans
- strings
- bytes
- runes
- explicit type conversions
- exported and unexported names

## File Shape

Every Go file starts with a package declaration:

```go
package main
```

Then imports:

```go
import (
    "os"
    "time"

    "go.uber.org/zap"
)
```

Then declarations:

```go
const appName = "metric-normalizer"

func main() {
}
```

The compiler requires unused imports and unused variables to be removed. This is annoying for about a week, then you start to appreciate it.

## Variables

There are two common ways to declare variables.

Use `var` when you want to be explicit or need a package-level variable:

```go
var name string
var count int
var enabled bool
```

These get zero values:

```go
var name string // ""
var count int   // 0
var enabled bool // false
```

Use `:=` inside functions when the type is obvious from the value:

```go
name := "cpu_usage"
count := 42
enabled := true
```

Important rule: `:=` only works inside functions.

This is valid:

```go
func run() {
    name := "cpu_usage"
    _ = name
}
```

This is not valid at package level:

```go
name := "cpu_usage"
```

## Zero Values

Go gives every variable a default value.

```go
var s string  // ""
var i int     // 0
var f float64 // 0
var b bool    // false
var p *int    // nil
```

This matters because Go code often relies on useful zero values. You do not need constructors for every tiny thing.

## Constants

Constants are values known at compile time.

```go
const appName = "metric-normalizer"
const version = "0.1.0"
const defaultUnit = "count"
```

Constants can be typed or untyped.

Untyped:

```go
const maxRetries = 3
```

Typed:

```go
const maxRetries int = 3
```

Prefer untyped constants unless a typed constant communicates something important.

## Basic Numeric Types

Common integer types:

```go
var i int
var i64 int64
var u uint
```

Common floating-point type:

```go
var value float64
```

In backend Go code, you will commonly use:

- `int` for counts and indexes
- `int64` for database IDs, Unix timestamps, and large counters
- `float64` for parsed decimal values

Avoid using smaller integer types such as `int8` or `uint16` unless you have a real reason.

## Explicit Type Conversion

Go does not silently convert between numeric types.

This does not compile:

```go
var count int = 10
var total int64 = count
```

You must convert explicitly:

```go
var count int = 10
var total int64 = int64(count)
```

This is intentional. Go makes conversions visible because hidden conversions can cause bugs.

## Booleans

Booleans are `true` or `false`.

```go
valid := true
if valid {
    // ...
}
```

Go does not treat integers as booleans.

This is invalid:

```go
if 1 {
}
```

Use an actual boolean expression:

```go
if count > 0 {
}
```

## Strings

A string is an immutable sequence of bytes.

```go
name := "cpu_usage"
```

Immutable means you cannot modify a string in place.

This is invalid:

```go
name[0] = 'C'
```

You can read bytes from a string:

```go
first := name[0]
_ = first
```

But be careful: indexing a string gives you a byte, not necessarily a human character.

## Bytes And Runes

A byte is an alias for `uint8`.

```go
var b byte = 'a'
```

A rune is an alias for `int32`, usually used for a Unicode code point.

```go
var r rune = '界'
```

This matters because not every character is one byte.

```go
s := "hello"
len(s) // 5 bytes
```

But:

```go
s := "世界"
len(s) // 6 bytes, not 2 characters
```

To iterate over runes:

```go
for index, r := range "世界" {
    _ = index
    _ = r
}
```

We will use this more later. For now, remember:

- string indexing gives bytes
- `range` over a string gives runes
- `len(string)` gives byte length

## Naming

Go uses short names for short scopes and clear names for wider scopes.

Short scope:

```go
for i := 0; i < 10; i++ {
}
```

Wider scope:

```go
metricName := "cpu_usage"
normalizedUnit := "percent"
```

Do not force clever abbreviations.

## Exported And Unexported Names

In Go, capitalization controls visibility outside the package.

Exported:

```go
type Metric struct {
    Name string
}
```

Unexported:

```go
type metric struct {
    name string
}
```

If an identifier starts with an uppercase letter, other packages can access it. If it starts with lowercase, it is package-private.

Examples:

```go
func ParseMetric(line string) {}
func normalizeUnit(unit string) {}
```

`ParseMetric` is exported. `normalizeUnit` is unexported.

## The Go Way In This Module

The Go way here is:

- prefer clarity over cleverness
- let zero values work for you
- use `:=` in small local scopes
- use `var` when zero value matters or when declaring outside a function
- use constants for stable names and versions
- make type conversions explicit
- keep package APIs small

## Zap In This Module

Even though this module is about basic syntax, every project still uses zap for operational logs.

You should be able to write logs like:

```go
logger.Info("metric parsed",
    zap.String("app", appName),
    zap.String("metric", metricName),
    zap.Float64("value", value),
    zap.String("unit", unit),
)
```

No string-built logs like:

```go
logger.Info("metric parsed: " + metricName)
```

Structured fields are the habit.

## Common Beginner Mistakes

- Using `:=` at package level.
- Forgetting that `flag.String` returns `*string`.
- Expecting Go to auto-convert numeric types.
- Thinking `len(string)` counts characters.
- Using exported names everywhere.
- Logging with string concatenation instead of fields.
- Using `fmt.Println` for operational logs.
