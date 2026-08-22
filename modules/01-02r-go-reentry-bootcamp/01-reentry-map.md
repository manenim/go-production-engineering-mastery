# Module 1.2R - Go Re-entry Bootcamp

## Why This Module Exists

You previously completed Modules 0.1, 1.1, and 1.2, then stopped partway through Module 1.3.

The gap did not erase that learning. It weakened retrieval: recognizing old code may still feel possible, while producing the same code from a blank file feels difficult.

This module restores production fluency before you return to arrays, slices, and backing memory. It is deliberately practical and repetitive.

## What You Had Already Learned

You had used:

- packages, imports, modules, and `main`
- variables, short declarations, zero values, strings, integers, and floats
- structs and JSON tags at a working level
- `if`, `switch`, `for`, and `continue`
- functions with multiple return values
- CLI flags with the `flag` package
- line-oriented file processing with `bufio.Scanner`
- JSON encoding and decoding
- explicit errors, sentinel errors, `%w`, and `errors.Is`
- `defer` for file cleanup
- structured logging with `uber-go/zap`
- table-driven tests, subtests, `t.TempDir()`, and `zap.NewNop()`
- separating `main`, CLI parsing, and testable processing logic

Structs and JSON were used early to make the projects useful. They receive deeper treatment in Module 1.4.

## Exact Return Point

Your unfinished Module 1.3 project is:

```text
modules/01-03-arrays-slices-backing-memory/batch-sampler/
```

It currently validates flags, reads JSON Lines, skips blank lines, rejects invalid JSON, collects valid records, and counts basic statistics.

Do not continue that project during this bootcamp. Preserve it as the place where you will resume after passing the re-entry gate.

## Learning Method

Each study session has four parts:

1. Recall: write down what you remember before opening the lesson.
2. Study: read only the relevant lesson.
3. Retrieve: close the lesson and reproduce the important syntax.
4. Build: complete one or more exercises without copying an old project.

Recognition is not the goal. You are ready when you can explain and produce the code.

## Suggested Schedule

Use 60 to 90 focused minutes per day. Stop after two hours even when the work is going well.

| Day | Focus |
|---|---|
| 1 | Program shape, declarations, types, and structs |
| 2 | Control flow, functions, and scope |
| 3 | Errors, wrapping, classification, and cleanup |
| 4 | Flags, files, scanners, and JSON |
| 5 | Zap logging and operational boundaries |
| 6 | Tests, temporary files, and behavior checks |
| 7 | Retrieval exercises and weak-area review |
| 8-10 | Independent gate project |

The schedule is a guide. Advance based on demonstrated recall, not the calendar.

## Diagnostic: No Score

Before reading the other files, create a temporary scratch directory outside the gate project and try to write a program that:

- accepts one positional argument
- returns an error when the argument is missing
- initializes a production zap logger
- logs success with the provided value
- exits non-zero on failure

Give yourself 30 minutes. You may use `go doc`, existing cheatsheets, and compiler messages, but do not copy an old `main.go`.

Record what slowed you down:

- remembering syntax
- understanding the desired control flow
- selecting a package or function
- interpreting compiler errors
- structuring the program

This is diagnostic information, not a verdict.

## Rules During The Bootcamp

- You write every exercise and all gate-project code yourself.
- Zap remains mandatory for operational logging.
- `fmt` may be used for formatting errors with `fmt.Errorf`; do not use `fmt.Println` as the application logger.
- Use documentation, cheatsheets, compiler errors, and focused questions.
- Do not copy an earlier project wholesale.
- Run formatting, tests, and vet frequently.
- Keep a short learning journal of mistakes you want to remember.

## Quality Loop

Use this loop continually:

```bash
go fmt ./...
go test ./...
go vet ./...
go mod tidy
```

## Completion Standard

You complete Module 1.2R when:

- the retrieval exercises are complete
- the gate project satisfies its brief
- its tests pass
- you can answer the review questions without reading your implementation
- you can explain the path of one successful record and one failed record through the program

Then you return to Module 1.3. You do not rewrite the existing `batch-sampler` from scratch.
