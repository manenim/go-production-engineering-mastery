# Project 3 - batch-sampler

## Goal

Build a CLI called `batch-sampler`.

It reads metric records from a JSON Lines file, groups valid records into fixed-size batches, and emits a deterministic sample of those batches.

This project is about arrays, slices, capacity, append behavior, copying, and avoiding accidental mutation.

You must build it yourself. I can explain, review, and guide, but I will not write the project code for you.

## Input Format

The input file contains one JSON object per line:

```jsonl
{"name":"cpu_usage","value":91.5,"unit":"%"}
{"name":"memory_usage","value":2048,"unit":"MB"}
{"name":"request_count","value":150,"unit":"count"}
{"name":"temperature","value":32,"unit":"C"}
{"name":"disk_usage","value":77.2,"unit":"%"}
```

Use this struct shape:

```go
type Metric struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}
```

## CLI Flags

Required flags:

- `-input`: input JSON Lines file path
- `-output`: output JSON file path
- `-batch-size`: number of records per batch
- `-sample-size`: number of batches to emit

Example:

```bash
go run . -input metrics.jsonl -output sample.json -batch-size 2 -sample-size 2
```

## Required Behavior

1. Read the input file line by line.
2. Skip blank lines.
3. Reject invalid JSON lines, but continue processing.
4. Decode valid metric records.
5. Group valid records into batches of size `batch-size`.
6. If the final batch has fewer than `batch-size` records, keep it as a smaller final batch.
7. Emit at most `sample-size` batches.
8. Sampling must be deterministic.
9. Do not accidentally mutate original records when building sampled batches.
10. Write the sampled batches to the output file as JSON.
11. Return or log stats:
    - records accepted
    - records rejected
    - records skipped
    - batches created
    - batches emitted

## Deterministic Sampling Rule

Keep this simple:

- emit the first `sample-size` batches

No randomness yet.

This project is about slice mechanics, not random sampling.

## Output Format

The output file should contain a JSON array of batches.

Each batch is an array of metric objects.

Example input:

```jsonl
{"name":"cpu_usage","value":91.5,"unit":"%"}
{"name":"memory_usage","value":2048,"unit":"MB"}
{"name":"request_count","value":150,"unit":"count"}
{"name":"temperature","value":32,"unit":"C"}
{"name":"disk_usage","value":77.2,"unit":"%"}
```

Command:

```bash
go run . -input metrics.jsonl -output sample.json -batch-size 2 -sample-size 2
```

Expected output:

```json
[
  [
    {"name":"cpu_usage","value":91.5,"unit":"%"},
    {"name":"memory_usage","value":2048,"unit":"MB"}
  ],
  [
    {"name":"request_count","value":150,"unit":"count"},
    {"name":"temperature","value":32,"unit":"C"}
  ]
]
```

The fifth record is valid, but it belongs to the third batch. Since `sample-size` is `2`, the third batch is not emitted.

## Slice Requirements

Your implementation must deliberately practice slice behavior:

- Use `append` to build batches.
- Preallocate slices where you have a good estimate.
- Copy batch contents before storing a completed batch if needed to avoid aliasing.
- Avoid returning or storing slices that can later be accidentally mutated.
- Write at least one test that would fail if batch aliasing occurred.

## Logging Requirement

Use `uber-go/zap` for all operational logs.

Log:

- application startup and completion
- invalid CLI usage
- input file opened
- invalid JSON line rejected
- batch completed
- final smaller batch completed
- output file written
- final stats

Use typed fields:

- `zap.Int("batch_size", batchSize)`
- `zap.Int("sample_size", sampleSize)`
- `zap.Int("accepted", stats.Accepted)`
- `zap.Int("rejected", stats.Rejected)`
- `zap.Int("skipped", stats.Skipped)`
- `zap.Int("batches_created", stats.BatchesCreated)`
- `zap.Int("batches_emitted", stats.BatchesEmitted)`

Avoid logging raw full input lines at `Info`. If you need raw lines while debugging, use `Debug`.

## Error Handling Requirements

Use sentinel errors only for categories the caller needs to classify, such as:

- missing input path
- missing output path
- invalid batch size
- invalid sample size

Wrap runtime errors with context:

```go
fmt.Errorf("open input file %q: %w", inputPath, err)
```

Do not create sentinel errors for every file or JSON failure.

## Suggested Function Shape

You may choose your own structure, but a good direction is:

```go
func Run(logger *zap.Logger) (Stats, error)
func processFile(inputPath, outputPath string, batchSize, sampleSize int, logger *zap.Logger) (Stats, error)
func buildBatches(records []Metric, batchSize int) [][]Metric
func sampleBatches(batches [][]Metric, sampleSize int) [][]Metric
```

This is a suggestion, not a command.

The important idea is that CLI parsing should stay thin and core behavior should be testable.

## Testing Requirements

Write tests for:

- valid JSON line decoding
- invalid JSON line rejection
- blank line skipping
- fixed-size batching
- final smaller batch
- sample size smaller than total batches
- sample size larger than total batches
- aliasing safety: mutating one returned batch should not unexpectedly mutate another
- `errors.Is` for sentinel CLI/config errors

Use `t.TempDir()` for file-based tests.

## README Requirements

Include:

- what the app does
- input format
- output format
- example input
- example command
- expected output
- how invalid lines are handled
- how blank lines are handled
- logging notes
- quality commands
- known limitations

## Quality Gate

Before review, run:

```bash
go fmt ./...
go test ./...
go vet ./...
go mod tidy
```

## What I Will Review Strictly

- slice correctness
- whether completed batches are safe from accidental mutation
- whether you understand `len` and `cap`
- whether you preallocate appropriately
- whether you avoid unnecessary copies
- whether error handling stays deliberate
- whether zap logs use useful numeric fields
- whether tests prove behavior instead of only checking happy paths
