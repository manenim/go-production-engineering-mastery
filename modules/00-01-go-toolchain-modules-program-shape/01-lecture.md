# Module 0.1 Lecture: Go Toolchain, Modules, And Program Shape

This module is about getting comfortable with the basic machinery of Go. Do not try to be clever yet. A senior Go engineer is expected to move through the toolchain calmly, understand what each file is for, and create a small executable without fighting the environment.

## Learning Goals

By the end of this module, you should understand:

- What the Go toolchain is.
- What a Go module is.
- What `go.mod` and `go.sum` do.
- What `package main` means.
- What a `main` function is.
- How imports work.
- How to add a dependency.
- How to run, build, format, vet, and test a Go program.
- How to initialize and use `uber-go/zap` for structured logging.

## The Essential Commands

You should be able to explain and run these:

```bash
go version
go mod init <module-name>
go get go.uber.org/zap
go run .
go build .
go test ./...
go fmt ./...
go vet ./...
```

Later we will add:

```bash
go test -race ./...
go test -bench ./...
go test -cover ./...
staticcheck ./...
govulncheck ./...
```

For now, you only need to know what those later commands are for:

- `go test -race ./...` detects data races in concurrent code.
- `go test -bench ./...` runs benchmarks.
- `go test -cover ./...` reports test coverage.
- `staticcheck ./...` catches deeper static-analysis issues than `go vet`.
- `govulncheck ./...` checks whether your dependencies expose known vulnerabilities through reachable code paths.

## What Is A Go Module?

A Go module is the unit of dependency management. When you run:

```bash
go mod init example.com/hello-go
```

Go creates a `go.mod` file. That file records:

- the module path
- the Go version
- direct dependencies
- some indirect dependencies when needed

The module path does not have to be a real website for local learning, but it should look like an import path. In production, it usually matches the repository path.

## What Is `go.sum`?

`go.sum` records cryptographic checksums for module dependencies. It helps Go verify that downloaded dependency code has not changed unexpectedly.

You should not hand-edit `go.sum`. Let the Go toolchain update it.

## Program Shape

A Go executable starts with `package main`:

```go
package main

func main() {
}
```

Important ideas:

- `package main` means this package can compile into an executable.
- `func main()` is where execution begins.
- Every `.go` file starts with a package declaration.
- Imports must be explicit.
- Unused imports and unused variables are compile errors.

Go is intentionally strict here. This can feel annoying at first, but it keeps codebases clean.

## Imports

Imports tell Go which packages this file uses:

```go
import (
    "os"

    "go.uber.org/zap"
)
```

Standard library imports usually come first. Third-party imports usually come after a blank line. Formatting tools handle this for you.

## The Go Way At This Stage

For beginner Go, the "Go way" is:

- Keep `main` simple.
- Handle errors explicitly.
- Do not hide control flow.
- Prefer boring names over clever names.
- Let tools format your code.
- Use the standard library first.
- Add third-party packages only when they clearly earn their place.

Zap is an explicit exception in this course because structured logging is part of your muscle memory goal.

## Zap Logging Basics

Zap gives you structured logs. Instead of building strings, you attach typed fields.

Example shape:

```go
logger.Info("application started",
    zap.String("app", "hello-go"),
    zap.String("version", "0.1.0"),
)
```

The important parts:

- The message is stable and human-readable.
- Fields are structured and machine-queryable.
- Use typed fields such as `zap.String`, `zap.Int`, `zap.Bool`, `zap.Duration`, and `zap.Error`.

Do not use the standard `log` package in course projects.

Do not use `fmt.Println` as a substitute for logging.

## Under The Hood

At a high level:

- `go run .` compiles and runs your program in one step.
- `go build .` compiles a binary.
- `go test ./...` discovers and runs tests in the current module and subpackages.
- `go fmt ./...` formats Go files using the official formatter.
- `go vet ./...` catches suspicious code patterns.
- `go mod tidy` removes unused dependencies and adds missing ones.

Go compiles quickly because the language and build system were designed together. Package boundaries, imports, and dependency metadata are all part of that speed.

## What To Pay Attention To

When you build Project 0, pay attention to:

- Where you initialize the logger.
- Whether you call `Sync` before exit.
- Whether your logs have useful fields.
- Whether you return or handle errors deliberately.
- Whether your README makes the project easy to run.
- Whether your code still feels understandable after formatting.
