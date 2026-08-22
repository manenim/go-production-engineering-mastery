# Re-entry Retrieval Exercises

## How To Use These Exercises

Create your own directory inside this module:

```text
modules/01-02r-go-reentry-bootcamp/exercises/
```

You may use one Go module with several `_test.go` files or separate small subdirectories. Keep each exercise small.

For the first attempt:

- use the standard documentation and your cheatsheets
- do not open the completed metric projects
- do not ask AI to generate the solution
- ask focused conceptual or syntax questions when blocked

After each exercise, write one or two sentences describing what you had to relearn.

## Exercise 1 - Declaration Repair

Write a program containing these variables:

- application name: string
- accepted count: integer starting at zero
- threshold: integer set to `5000`
- production mode: boolean set to true

Then:

- update the accepted count with assignment
- convert the accepted count to `float64`
- log all values with zap typed fields

Be ready to explain every use of `var`, `:=`, and `=`.

## Exercise 2 - Status Normalizer

Write:

```go
func normalizeStatus(status string) string
```

Rules:

- trim surrounding whitespace
- compare case-insensitively
- `success`, `succeeded`, and `ok` become `success`
- `failure`, `failed`, and `error` become `failure`
- anything else becomes `unknown`

Use `switch`. Add a table-driven test with at least six cases.

## Exercise 3 - Duration Classifier

Write:

```go
func classifyDuration(durationMS, slowThresholdMS int) (string, error)
```

Rules:

- a negative duration is invalid
- a threshold below `1` is invalid
- duration at or above the threshold is `slow`
- other durations are `normal`

Use early returns. Test boundary values, including a duration exactly equal to the threshold.

## Exercise 4 - Sentinel Chain

Create:

```go
var ErrInvalidEnvironment = errors.New("invalid environment")
```

Write a validator that accepts only:

- `development`
- `staging`
- `production`

Wrap the sentinel with the rejected value. Write a test proving `errors.Is` still detects it.

Then write three sentences explaining why direct equality would be fragile after wrapping.

## Exercise 5 - Line Classification

Write a helper that classifies a text line as one of:

- blank
- comment
- data

Comments start with `#` after surrounding whitespace is trimmed.

Use a named type or constants for the returned classification. Add tests for whitespace-only input and indented comments.

Do not read a file yet.

## Exercise 6 - JSON Decode And Validate

Define:

```go
type BuildEvent struct {
	BuildID    string `json:"build_id"`
	Service    string `json:"service"`
	Status     string `json:"status"`
	DurationMS int    `json:"duration_ms"`
}
```

Write one function that decodes a JSON string and another that validates the decoded event.

Validation rules:

- build ID is required
- service is required
- status must normalize to success or failure
- duration cannot be negative

Keep JSON syntax errors distinguishable from domain validation errors in your reasoning. They do not need a sentinel for every possible cause.

## Exercise 7 - Scanner And Stats

Write a function that accepts an `io.Reader`, scans lines, and returns:

```go
type Stats struct {
	Accepted int
	Rejected int
	Skipped  int
}
```

Rules:

- blank and comment lines are skipped
- valid build-event JSON is accepted
- invalid JSON or invalid event data is rejected
- one bad record must not stop the scan
- scanner failures must be returned

For this exercise, collect no output. Focus only on control flow and accurate statistics.

Although the earlier projects used file paths, accepting `io.Reader` here gives you a small preview of a standard-library boundary you will study properly in Phase 2.

## Exercise 8 - JSON Lines Writer

Write a function that accepts an `io.Writer` and writes one valid JSON object per line.

Test it with `bytes.Buffer`.

Be ready to explain:

- whether you used `json.Marshal` or `json.Encoder`
- who owns the newline
- how a write failure would be returned

## Exercise 9 - File Boundary

Combine Exercises 7 and 8 in a function that accepts explicit input and output paths.

Requirements:

- validate paths before creating output
- wrap file errors with operation and path
- close acquired files
- return `Stats`
- accept a zap logger
- do not parse flags inside the processing function

Write one test using `t.TempDir()`.

## Exercise 10 - Explain An Existing Program

Only after completing Exercises 1-9, reopen:

```text
modules/01-02-control-flow-functions-errors/metric-normalizer-2/main.go
```

Trace one valid line through the program. Then trace:

- one blank line
- one malformed line
- one missing input path

For each path, identify:

- functions entered
- branches taken
- errors created or handled
- stats changed
- logs emitted
- final exit code

Write this explanation in your learning journal. Do not change the old project.

## Exercise Quality Gate

Before beginning the gate project:

```bash
go fmt ./...
go test ./...
go vet ./...
go mod tidy
```

You should be able to recreate the important syntax without opening previous project code. Looking up exact standard-library signatures is always acceptable engineering practice.
