# Zap Cheat Sheet

Package:

```go
import "go.uber.org/zap"
```

Zap is a structured logger. Prefer stable messages plus typed fields.

## Install

```bash
go get go.uber.org/zap
```

## Basic Production Logger

```go
logger, err := zap.NewProduction()
if err != nil {
    panic(err)
}
defer logger.Sync()

logger.Info("application started",
    zap.String("app", "hello-go"),
    zap.String("version", "0.1.0"),
)
```

## Basic Development Logger

```go
logger, err := zap.NewDevelopment()
if err != nil {
    panic(err)
}
defer logger.Sync()

logger.Debug("debug details",
    zap.String("component", "parser"),
)
```

## Common Log Levels

```go
logger.Debug("debugging details")
logger.Info("normal lifecycle event")
logger.Warn("recoverable problem")
logger.Error("operation failed", zap.Error(err))
```

Use `Fatal` rarely. It logs, then exits the process.

```go
logger.Fatal("cannot start application", zap.Error(err))
```

## Typed Fields

```go
logger.Info("metric parsed",
    zap.String("name", "cpu_usage"),
    zap.Float64("value", 82.4),
    zap.String("unit", "percent"),
    zap.Int("line", 42),
    zap.Bool("valid", true),
    zap.Duration("elapsed", elapsed),
    zap.Time("received_at", receivedAt),
    zap.Error(err),
)
```

Common fields:

```go
zap.String("key", value)
zap.Int("key", value)
zap.Int64("key", value)
zap.Float64("key", value)
zap.Bool("key", value)
zap.Duration("key", value)
zap.Time("key", value)
zap.Error(err)
zap.Any("key", value)
```

Prefer typed fields over `zap.Any` when possible.

## Bad vs Good

Bad:

```go
logger.Info("parsed metric " + name)
```

Better:

```go
logger.Info("parsed metric",
    zap.String("metric", name),
)
```

Bad:

```go
logger.Error("failed: " + err.Error())
```

Better:

```go
logger.Error("failed to parse metric",
    zap.Error(err),
)
```

## Add Stable Context With `With`

Use `With` to attach fields that should appear on many log lines.

```go
logger := baseLogger.With(
    zap.String("app", "metric-api"),
    zap.String("version", "0.1.0"),
)

logger.Info("server starting")
```

Component logger:

```go
parserLogger := logger.With(zap.String("component", "parser"))

parserLogger.Warn("skipping invalid record",
    zap.Int("line", lineNumber),
)
```

## Named Loggers

`Named` adds a logger name. This is useful for larger systems.

```go
workerLogger := logger.Named("worker")

workerLogger.Info("worker started",
    zap.Int("worker_id", id),
)
```

## Passing Loggers To Components

Prefer explicit dependency passing.

```go
type Parser struct {
    logger *zap.Logger
}

func NewParser(logger *zap.Logger) *Parser {
    return &Parser{
        logger: logger.With(zap.String("component", "parser")),
    }
}
```

Avoid hidden global loggers while learning.

## Sugared Logger

Zap also has a sugared logger:

```go
sugar := logger.Sugar()

sugar.Infof("processed %d records", count)
sugar.Infow("processed records",
    "count", count,
    "file", path,
)
```

For this curriculum, prefer the non-sugared `*zap.Logger` first. It builds better structured logging habits.

## Logging Errors

Return errors from lower layers. Log them at the boundary where a decision is made.

```go
if err := run(); err != nil {
    logger.Error("application failed", zap.Error(err))
    os.Exit(1)
}
```

Avoid logging the same error at every layer.

## Startup Logging

```go
logger.Info("application starting",
    zap.String("app", appName),
    zap.String("version", version),
    zap.Time("start_time", startTime),
)
```

## Completion Logging

```go
logger.Info("application completed",
    zap.String("status", "success"),
    zap.Duration("elapsed", time.Since(startTime)),
)
```

Failure:

```go
logger.Error("application completed",
    zap.String("status", "failure"),
    zap.Duration("elapsed", time.Since(startTime)),
    zap.Error(err),
)
```

## Custom Config

```go
cfg := zap.NewProductionConfig()
cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)

logger, err := cfg.Build()
if err != nil {
    panic(err)
}
defer logger.Sync()
```

## Development Console Encoding

```go
cfg := zap.NewDevelopmentConfig()
cfg.Encoding = "console"

logger, err := cfg.Build()
if err != nil {
    panic(err)
}
defer logger.Sync()
```

## Dynamic Level

```go
level := zap.NewAtomicLevelAt(zap.InfoLevel)

cfg := zap.NewProductionConfig()
cfg.Level = level

logger, err := cfg.Build()
if err != nil {
    panic(err)
}

level.SetLevel(zap.DebugLevel)
logger.Debug("debug logging is now enabled")
```

## Testing With Zap

Package:

```go
import "go.uber.org/zap/zaptest"
```

Example:

```go
func TestParser(t *testing.T) {
    logger := zaptest.NewLogger(t)

    parser := NewParser(logger)

    // test parser behavior
}
```

## Common Beginner Mistakes

- Using `fmt.Println` for logs.
- Logging strings instead of fields.
- Forgetting `defer logger.Sync()`.
- Logging an error in every function that returns it.
- Using `zap.Any` for everything.
- Creating a new logger inside every function.
- Logging sensitive values such as tokens, passwords, or raw secret config.

## Minimal Shape For `main`

```go
func main() {
    logger, err := zap.NewProduction()
    if err != nil {
        panic(err)
    }
    defer logger.Sync()

    if err := run(logger); err != nil {
        logger.Error("application failed", zap.Error(err))
        os.Exit(1)
    }
}

func run(logger *zap.Logger) error {
    logger.Info("application started")
    return nil
}
```
