# hello-go

`hello-go` is a tiny Go CLI used to practice Go modules, command-line arguments, and structured logging with `uber-go/zap`.

## What It Does

The app accepts one positional name argument and writes structured zap logs for the application lifecycle.

Expected behavior:

- If a name is provided, the app logs startup and completion information.
- If no name is provided, the app logs an error and exits with a non-zero status.

## Run

```bash
go run . Manny
```
## Missing Argument Example
```bash 
go run .
```

This should log an error and exit with status code 

### 1. Build
```bash 
go build .
```
### Quality Commands
```bash
go fmt ./...
go test ./...
go vet ./...
go mod tidy
```

## Logging
All operational logs use go.uber.org/zap.

The logs include:

- app name
- app version
- provided name when available
- start time
- completion status

## Known Limitations

The app only accepts one positional argument.
There are no tests yet because this first project is mostly CLI wiring.
The app does not support configuration files or environment variables.

