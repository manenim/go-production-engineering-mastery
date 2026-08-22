# Refresher 4 - Flags, Files, JSON, And Zap

## Learning Goals

Restore working recall of:

- parsing CLI flags
- opening, creating, reading, and writing files
- scanning line-oriented input
- converting between `string` and `[]byte`
- encoding and decoding JSON
- using zap with deliberate levels and fields
- separating operational logs from program output

## CLI Flags

The standard `flag` package defines pointers to flag values:

```go
inputPath := flag.String("input", "", "path to input file")
threshold := flag.Int("slow-threshold-ms", 5000, "slow deployment threshold in milliseconds")

flag.Parse()
```

Dereference the returned pointers after parsing:

```go
path := *inputPath
limit := *threshold
```

At this stage, a thin `Run` function may parse global flags and pass explicit values into a testable core function:

```text
Run(logger)
  parses flags
  calls processFile(inputPath, outputPath, threshold, logger)
```

Tests should usually call the core function directly rather than manipulating global process flags.

## Opening And Creating Files

Open an existing file for reading:

```go
file, err := os.Open(inputPath)
if err != nil {
	return fmt.Errorf("open input file %q: %w", inputPath, err)
}
defer file.Close()
```

Create or truncate a file for writing:

```go
output, err := os.Create(outputPath)
if err != nil {
	return fmt.Errorf("create output file %q: %w", outputPath, err)
}
defer output.Close()
```

Be aware that `os.Create` truncates an existing file. Validate inputs before creating output so invalid CLI usage cannot destroy an existing output file.

## Reading A Whole File

For small files:

```go
data, err := os.ReadFile(path)
if err != nil {
	return fmt.Errorf("read file %q: %w", path, err)
}

text := string(data)
```

`data` is `[]byte`; converting it to `string` is explicit.

## Scanning Line By Line

For line-oriented or potentially larger input:

```go
scanner := bufio.NewScanner(file)
for scanner.Scan() {
	line := scanner.Text()
	// Process line.
}

if err := scanner.Err(); err != nil {
	return fmt.Errorf("scan input file %q: %w", inputPath, err)
}
```

`Scan` returning false means either end-of-file or failure. `scanner.Err()` distinguishes them after the loop.

The scanner has a token-size limit. This is acceptable for these projects because each input line is intentionally small. Production code should set an appropriate limit or use another reader when records may be large.

## Writing

Write text:

```go
if _, err := output.WriteString(line + "\n"); err != nil {
	return fmt.Errorf("write output file %q: %w", outputPath, err)
}
```

Write bytes:

```go
if _, err := output.Write(data); err != nil {
	return fmt.Errorf("write output file %q: %w", outputPath, err)
}
```

Always inspect write errors. A successful open does not guarantee later writes will succeed.

## JSON Decoding

Decode one JSON line into a struct:

```go
var deployment Deployment
if err := json.Unmarshal([]byte(line), &deployment); err != nil {
	// Reject this record or return, depending on the contract.
}
```

`json.Unmarshal` needs a pointer so it can populate the value.

Syntactically valid JSON is not necessarily valid domain input. Decode first, then validate required fields and allowed values.

## JSON Encoding

Encode a value into bytes:

```go
data, err := json.Marshal(deployment)
if err != nil {
	return fmt.Errorf("encode deployment: %w", err)
}
```

For a stream of JSON objects, add a newline after each encoded value.

An encoder can write directly to an `io.Writer`:

```go
encoder := json.NewEncoder(output)
if err := encoder.Encode(deployment); err != nil {
	return fmt.Errorf("encode deployment: %w", err)
}
```

`Encode` adds a newline. Choose one encoding approach deliberately; do not duplicate newlines accidentally.

## Zap Logger Construction

Production logger:

```go
logger, err := zap.NewProduction()
if err != nil {
	panic(err)
}
```

Development logger:

```go
logger, err := zap.NewDevelopment()
```

Production output is compact JSON and generally suitable for machine ingestion. Development output is human-oriented, colored when supported, and includes development-friendly details. The same application can choose one based on configuration, but it should use one configured logger instance for a process rather than logging every event twice.

Use a no-op logger when tests do not assert logs:

```go
logger := zap.NewNop()
```

## Levels

Use levels according to operational meaning:

```text
Debug -> diagnostic detail normally disabled in production
Info  -> meaningful normal lifecycle or business event
Warn  -> handled abnormal condition worth attention
Error -> operation or request failed
```

Examples:

- application started: `Info`
- input file opened: `Info`
- raw line while debugging: `Debug`
- malformed record rejected while processing continues: `Warn`
- input file cannot be opened and run aborts: `Error` at the process boundary

Blank input lines usually do not need one production log each. Count them and report the aggregate unless each skip is operationally meaningful.

## Structured Fields

Use typed fields:

```go
logger.Info("processing completed",
	zap.String("app", "deployment_auditor"),
	zap.Int("accepted", stats.Accepted),
	zap.Int("rejected", stats.Rejected),
	zap.Duration("elapsed", elapsed),
)
```

Prefer stable snake-case keys such as:

```text
deployment_id
duration_ms
input_file
status
```

Do not put secrets, tokens, credentials, or sensitive raw records in logs.

## Logger Flushing

`logger.Sync()` asks zap to flush buffered log entries to its output destination.

Call it before the final `os.Exit`, because `os.Exit` skips deferred functions:

```go
_ = logger.Sync()
os.Exit(exitCode)
```

Some terminals return a harmless sync error. Later modules will discuss when and how to handle sync failures by destination.

## Logs Versus Output

Operational logs describe what the program is doing. Program output is the data the program produces.

For a CLI:

```text
zap logs       -> stderr or configured log destination
JSON results   -> explicit output file or stdout contract
```

Never mix log lines into a JSON output file.

## Recall Drills

Without copying an existing project:

1. Parse `-input` and `-limit` flags.
2. Open the input path and scan nonblank lines.
3. Decode one line into a struct.
4. Validate one required field after decoding.
5. Encode the value to a different file.
6. Log one rejected record without logging the raw record.
7. Log final numeric statistics with typed zap fields.

## Explain Before Advancing

You should be able to explain:

- why `flag.String` returns a pointer
- why `json.Unmarshal` receives `&value`
- why `scanner.Err()` is checked after the loop
- why `os.Create` should happen after configuration validation
- why logs and JSON output are separate
- when `Info`, `Warn`, and `Error` are appropriate
