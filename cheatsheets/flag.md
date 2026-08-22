# `flag` Package Cheat Sheet

Package:

```go
import "flag"
```

The standard `flag` package parses command-line flags.

## Basic Flags

```go
name := flag.String("name", "world", "name to greet")
verbose := flag.Bool("verbose", false, "enable verbose logging")
count := flag.Int("count", 1, "number of times to run")

flag.Parse()

// name, verbose, and count are pointers.
_ = *name
_ = *verbose
_ = *count
```

Run:

```bash
go run . -name Manny -verbose -count 3
```

## Common Flag Types

```go
str := flag.String("input", "", "input file path")
n := flag.Int("workers", 4, "number of workers")
enabled := flag.Bool("debug", false, "enable debug mode")
timeout := flag.Duration("timeout", 5*time.Second, "request timeout")
```

For `Duration`, import `time`:

```go
import "time"
```

Run:

```bash
go run . -timeout 2s
go run . -timeout 500ms
go run . -timeout 1m30s
```

## Binding To Existing Variables

```go
var input string
var workers int
var debug bool

flag.StringVar(&input, "input", "", "input file path")
flag.IntVar(&workers, "workers", 4, "number of workers")
flag.BoolVar(&debug, "debug", false, "enable debug mode")

flag.Parse()
```

Use this when you want ordinary variables instead of pointers.

## Positional Arguments

Flags come first, then positional arguments.

```go
flag.Parse()

args := flag.Args()
if len(args) == 0 {
    return errors.New("missing name argument")
}

name := args[0]
```

Run:

```bash
go run . -debug Manny
```

Here, `-debug` is a flag and `Manny` is a positional argument.

## Validating Flags

```go
var input string
var workers int

flag.StringVar(&input, "input", "", "input file path")
flag.IntVar(&workers, "workers", 4, "number of workers")
flag.Parse()

if input == "" {
    return errors.New("input file path is required")
}

if workers <= 0 {
    return errors.New("workers must be greater than zero")
}
```

The `flag` package parses. Your code validates.

## Custom Usage Text

```go
flag.Usage = func() {
    fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [flags] <name>\n", os.Args[0])
    flag.PrintDefaults()
}
```

Imports:

```go
import (
    "flag"
    "fmt"
    "os"
)
```

This is user-facing help text, not operational logging. It is acceptable to use `fmt.Fprintf` for usage output.

## Avoid Exiting During Tests With `FlagSet`

For testable code, use `flag.FlagSet` instead of the global flag set.

```go
type Config struct {
    Input   string
    Workers int
    Debug   bool
}

func ParseConfig(args []string) (Config, error) {
    var cfg Config

    fs := flag.NewFlagSet("metricctl", flag.ContinueOnError)
    fs.StringVar(&cfg.Input, "input", "", "input file path")
    fs.IntVar(&cfg.Workers, "workers", 4, "number of workers")
    fs.BoolVar(&cfg.Debug, "debug", false, "enable debug mode")

    if err := fs.Parse(args); err != nil {
        return Config{}, err
    }

    if cfg.Input == "" {
        return Config{}, errors.New("input file path is required")
    }
    if cfg.Workers <= 0 {
        return Config{}, errors.New("workers must be greater than zero")
    }

    return cfg, nil
}
```

Imports:

```go
import (
    "errors"
    "flag"
)
```

Use it from `main`:

```go
cfg, err := ParseConfig(os.Args[1:])
if err != nil {
    return err
}
```

## Testing Flag Parsing

```go
func TestParseConfig(t *testing.T) {
    cfg, err := ParseConfig([]string{
        "-input", "metrics.jsonl",
        "-workers", "8",
        "-debug",
    })
    if err != nil {
        t.Fatalf("ParseConfig returned error: %v", err)
    }

    if cfg.Input != "metrics.jsonl" {
        t.Fatalf("Input = %q, want %q", cfg.Input, "metrics.jsonl")
    }
    if cfg.Workers != 8 {
        t.Fatalf("Workers = %d, want %d", cfg.Workers, 8)
    }
    if !cfg.Debug {
        t.Fatal("Debug = false, want true")
    }
}
```

## Parsing Into A Config Struct

```go
type Config struct {
    InputPath  string
    OutputPath string
    Debug      bool
    Timeout    time.Duration
}

func ParseConfig(args []string) (Config, error) {
    var cfg Config

    fs := flag.NewFlagSet("app", flag.ContinueOnError)
    fs.StringVar(&cfg.InputPath, "input", "", "input file path")
    fs.StringVar(&cfg.OutputPath, "output", "", "output file path")
    fs.BoolVar(&cfg.Debug, "debug", false, "enable debug logging")
    fs.DurationVar(&cfg.Timeout, "timeout", 5*time.Second, "operation timeout")

    if err := fs.Parse(args); err != nil {
        return Config{}, err
    }

    if cfg.InputPath == "" {
        return Config{}, errors.New("input file path is required")
    }

    return cfg, nil
}
```

## Required Flags

The `flag` package does not have built-in required flags. Validate after parsing.

```go
if input == "" {
    return errors.New("missing required -input flag")
}
```

## Repeated Flags With A Custom Type

The standard package supports custom values by implementing `flag.Value`.

```go
type stringList []string

func (s *stringList) String() string {
    return strings.Join(*s, ",")
}

func (s *stringList) Set(value string) error {
    *s = append(*s, value)
    return nil
}
```

Use it:

```go
var tags stringList

fs := flag.NewFlagSet("app", flag.ContinueOnError)
fs.Var(&tags, "tag", "tag to attach; may be repeated")

if err := fs.Parse(args); err != nil {
    return err
}
```

Run:

```bash
go run . -tag prod -tag api -tag critical
```

## Flag Parsing Stops At First Non-Flag Argument

With the standard `flag` package:

```bash
go run . -debug input.txt
```

`-debug` is parsed as a flag and `input.txt` is positional.

But:

```bash
go run . input.txt -debug
```

`-debug` is treated as positional because parsing stops at `input.txt`.

This behavior matters for CLI design.

## `main` Shape With Flags And Zap

```go
func main() {
    logger, err := zap.NewProduction()
    if err != nil {
        panic(err)
    }
    defer logger.Sync()

    if err := run(os.Args[1:], logger); err != nil {
        logger.Error("application failed", zap.Error(err))
        os.Exit(1)
    }
}

func run(args []string, logger *zap.Logger) error {
    cfg, err := ParseConfig(args)
    if err != nil {
        return err
    }

    logger.Info("configuration loaded",
        zap.String("input", cfg.InputPath),
        zap.Bool("debug", cfg.Debug),
        zap.Duration("timeout", cfg.Timeout),
    )

    return nil
}
```

Imports:

```go
import (
    "os"

    "go.uber.org/zap"
)
```

## Common Beginner Mistakes

- Forgetting `flag.Parse()`.
- Forgetting that `flag.String` returns `*string`.
- Treating parsing as validation.
- Using global flags in code that should be unit tested.
- Mixing operational logs with user-facing usage text.
- Building a complex CLI before the problem needs one.
