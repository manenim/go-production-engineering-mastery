# Project 0 Brief: `hello-go`

Build a tiny CLI called `hello-go`.

Create your project inside this module directory. Suggested location:

```text
modules/00-01-go-toolchain-modules-program-shape/hello-go/
```

You should write the implementation yourself. Do not ask me for the complete project code. If you get stuck, ask for conceptual help or a review of the specific issue.

## Requirements

Your CLI must:

- Be a Go module.
- Use `go.uber.org/zap` for all operational logging.
- Accept a name argument from the command line.
- Emit structured zap logs containing:
  - app name
  - app version
  - provided name
  - start time
  - completion status
- Avoid the standard `log` package entirely.
- Avoid `fmt` for logging.
- Include a tiny README.

## README Requirements

Your README should include:

- What the program does.
- How to run it.
- How to build it.
- Which quality commands you ran.
- Any issue you hit or tradeoff you made.

## Suggested Commands

From inside your `hello-go` project directory:

```bash
go mod init example.com/hello-go
go get go.uber.org/zap
go mod tidy
go fmt ./...
go test ./...
go vet ./...
go run . <your-name>
```

If `go test ./...` says there are no test files, that is acceptable for this first project.

## Example Input And Expected Output

Example command:

```bash
go run . Manny
```

Expected log shape:

```json
{"level":"info","ts":1790000000.000000,"caller":"hello-go/main.go:25","msg":"application starting","app":"hello-go","version":"0.1.0","name":"Manny","start_time":"2026-05-29T10:00:00+01:00"}
{"level":"info","ts":1790000000.010000,"caller":"hello-go/main.go:40","msg":"application completed","app":"hello-go","version":"0.1.0","name":"Manny","status":"success"}
```

Your exact timestamp, caller path, and field order may differ depending on your zap configuration. The important part is that the logs are structured and include:

- app name
- app version
- provided name
- start time
- completion status

Missing-name example:

```bash
go run .
```

Acceptable expected behavior:

```json
{"level":"error","ts":1790000000.000000,"caller":"hello-go/main.go:35","msg":"missing required name argument","app":"hello-go","version":"0.1.0","status":"failure"}
```

For missing input, the program should exit with a non-zero status.

## Constraints

- Keep the program small.
- Do not create a complex folder structure yet.
- Do not add a CLI framework.
- Do not add configuration files.
- Do not add concurrency.
- Do not use global logger variables unless you can justify the choice.

## Hints Without Giving The Solution Away

You will probably need the standard library for command-line arguments and time.

You will need zap for logging.

Think about these questions:

- What should happen if the user does not provide a name?
- Should that be an error log, a warning log, or a normal usage message?
- What exit status should the program use for bad input?
- What stable fields belong on every log line?
- Where should `logger.Sync()` be called?

## Done Means

- I can run your program with a name argument.
- I can see structured zap logs.
- I can understand the app name, version, provided name, start time, and completion status from the logs.
- `go fmt ./...` has been run.
- `go vet ./...` does not report issues.
- The README tells me how to run the project.
