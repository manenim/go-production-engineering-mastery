# Project 0 Review Checklist

Use this before asking for review.

## Tooling

- `go.mod` exists.
- `go.sum` exists if dependencies require it.
- `go mod tidy` has been run.
- `go fmt ./...` has been run.
- `go test ./...` has been run.
- `go vet ./...` has been run.

## Program Shape

- The executable uses `package main`.
- The program has a clear `main` function.
- The code is small enough that extra packages are not needed yet.
- Imports are minimal and used.

## Zap Logging

- The project uses `go.uber.org/zap`.
- The standard `log` package is not used.
- `fmt` is not used for operational logging.
- Logs use typed zap fields.
- The logger is flushed with `Sync` where appropriate.
- Log messages are stable and not overly chatty.

## CLI Behavior

- The program accepts a name argument.
- Missing or invalid arguments are handled deliberately.
- The program reports completion status.
- Exit behavior is sensible for success and failure.

## README

- The README explains how to run the project.
- The README lists quality commands.
- The README mentions any known limitations.

## Strict Review Questions

I will ask:

- Did you initialize dependencies in the right place?
- Did you use zap fields instead of formatted log strings?
- Did you accidentally hide an error?
- Is `main` already doing too much?
- Are you separating user-facing output from operational logs?
- Could another engineer run this project without guessing?
