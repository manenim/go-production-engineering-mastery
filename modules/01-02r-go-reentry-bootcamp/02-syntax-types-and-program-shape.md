# Refresher 1 - Syntax, Types, And Program Shape

## Learning Goals

Restore working recall of:

- package declarations and imports
- `main` and helper functions
- `var`, `:=`, assignment, constants, and zero values
- strings, booleans, integers, and floating-point values
- explicit conversion
- structs and JSON tags at a working level
- exported and unexported identifiers

## Program Shape

Every Go source file begins with a package declaration:

```go
package main
```

An executable program uses `package main` and has:

```go
func main() {
}
```

Imports name packages used by the file:

```go
import (
	"errors"
	"os"

	"go.uber.org/zap"
)
```

Go rejects unused imports and unused local variables. This keeps dependencies and unfinished ideas visible.

## Declarations And Assignment

Declare with `var` when the zero value is useful or when the type needs to be explicit:

```go
var exitCode int
var processing bool
var message string
```

Their zero values are:

```text
int     -> 0
bool    -> false
string  -> ""
pointer -> nil
slice   -> nil
map     -> nil
```

Declare and initialize a local variable with `:=`:

```go
name := "payment-service"
count := 3
```

Use `=` when the variable already exists:

```go
count = 4
```

This is invalid when all names already exist in the same scope:

```go
count := 4
```

It produces `no new variables on left side of :=`.

Multiple declarations are allowed:

```go
accepted, rejected, skipped := 0, 0, 0
```

The type comes before `=` only in a `var` declaration:

```go
var accepted, rejected, skipped int
```

## Constants

Constants represent values known at compile time:

```go
const appName = "deployment-auditor"
const appVersion = "0.1.0"
```

Use constants for values that are conceptually fixed. Do not turn every string into a constant automatically.

## Core Types

You will frequently use:

```go
var name string
var valid bool
var count int
var durationMS int64
var ratio float64
```

Go does not silently convert between numeric types:

```go
count := 10
ratio := float64(count) / 4.0
```

Conversion changes representation between compatible Go types. Parsing interprets text:

```go
value, err := strconv.ParseFloat("91.5", 64)
```

This cannot be replaced by `float64("91.5")`; a string is text, not a numeric value waiting for a cast.

## Strings, Bytes, And Runes

A Go string is an immutable sequence of bytes, commonly UTF-8 encoded.

```go
message := "hello"
data := []byte(message)
sameMessage := string(data)
```

File and JSON APIs often work with `[]byte`, while logging and string utilities work with `string`.

Indexing a string returns a byte. Ranging over a string returns runes:

```go
for index, r := range "Go" {
	_ = index
	_ = r
}
```

You will revisit bytes and runes more deeply later.

## Structs

A struct groups related fields:

```go
type Deployment struct {
	ID          string
	Service     string
	DurationMS  int
}
```

Create a value with named fields:

```go
deployment := Deployment{
	ID:         "dep-1001",
	Service:    "payments",
	DurationMS: 4200,
}
```

Named fields are clearer and survive field reordering.

Fields beginning with an uppercase letter are exported from their package. JSON encoding needs exported fields.

## Struct Tags And JSON

Tags attach metadata to struct fields:

```go
type Deployment struct {
	ID         string `json:"deployment_id"`
	Service    string `json:"service"`
	DurationMS int    `json:"duration_ms"`
}
```

The Go field is `DurationMS`; the JSON field is `duration_ms`.

Tags do not validate the data. They only guide packages such as `encoding/json`.

## Naming

Go favors short names whose meaning is clear in context:

```go
file, err := os.Open(path)
stats := Stats{}
```

Prefer `inputPath` over `thePathOfTheInputFile`. Avoid unexplained one-letter names outside very small scopes.

Common initialisms stay consistently capitalized in Go identifiers:

```text
ID
URL
HTTP
JSON
```

JSON and log field names commonly use snake case:

```text
deployment_id
duration_ms
request_id
```

## Recall Drills

Without looking above, write:

1. A `main` package importing `os` and zap.
2. Three integers initialized to zero in one statement.
3. A `Build` struct with `ID`, `Service`, `Successful`, and `DurationMS` fields.
4. JSON tags for those fields.
5. A conversion from `int` to `float64`.
6. A string-to-float parse that handles the returned error.

## Explain Before Advancing

You should be able to explain:

- why `:=` and `=` are not interchangeable
- why `float64("12.5")` is invalid
- why JSON fields must correspond to exported Go fields
- the difference between a zero-value string and an uninitialized concept in another language
- why `string(data)` is needed when `data` has type `[]byte`
