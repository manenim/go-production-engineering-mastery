# Module 0.1 Experiments

These are small hands-on experiments. They are not the project. Use them to become familiar with the toolchain before building `hello-go`.

Run these inside a scratch directory, or inside the project directory you create for this module.

## Experiment 1: Inspect The Toolchain

Run:

```bash
go version
go env GOPATH
go env GOMODCACHE
go env GOPROXY
```

Write down:

- your installed Go version
- where your module cache lives
- what proxy Go uses for dependency downloads

You do not need to memorize every `go env` value. You only need to know that Go exposes its build and dependency environment through `go env`.

## Experiment 2: Create A Tiny Module

Create a temporary module:

```bash
mkdir scratch-module
cd scratch-module
go mod init example.com/scratch-module
```

Inspect the generated `go.mod`.

Then run:

```bash
go run .
```

You should see an error because there is no Go program yet. That is fine. Read the error carefully.

## Experiment 3: Add A Minimal Program Shape

Create a small `main.go` with:

```go
package main

func main() {
}
```

Run:

```bash
go run .
go build .
go test ./...
go fmt ./...
go vet ./...
```

Notice that an empty program can still build and test successfully.

## Experiment 4: Add Zap As A Dependency

Run:

```bash
go get go.uber.org/zap
```

Inspect:

- `go.mod`
- `go.sum`

Then run:

```bash
go mod tidy
```

The point is not to memorize the exact file contents. The point is to see how dependency metadata changes.

## Experiment 5: Try A Compile Error

Add an unused variable or import, then run:

```bash
go run .
```

Observe that Go refuses to compile unused code. Then remove the unused code.

This strictness is part of the culture: Go codebases tend to stay tidy because the compiler enforces some tidiness.

## Cleanup

If you used a scratch directory, you can delete it after you understand the flow.
