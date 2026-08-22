# Go File I/O Cheat Sheet

Packages you will use often:

```go
import (
    "bufio"
    "io"
    "os"
)
```

For parsing strings and numbers:

```go
import (
    "strconv"
    "strings"
)
```

## Read Entire File

Use `os.ReadFile` when the file is small enough to fit comfortably in memory.

```go
data, err := os.ReadFile("metrics.txt")
if err != nil {
    return err
}

content := string(data)
_ = content
```

Good for:

- config files
- small fixtures
- small input files

Avoid for:

- very large logs
- large JSON-lines files
- files where streaming is better

## Open A File

Use `os.Open` when you want a file handle.

```go
file, err := os.Open("metrics.txt")
if err != nil {
    return err
}
defer file.Close()
```

`os.Open` opens a file for reading only.

## Read File Line By Line

Use `bufio.Scanner` for simple line-by-line reading.

```go
file, err := os.Open("metrics.txt")
if err != nil {
    return err
}
defer file.Close()

scanner := bufio.NewScanner(file)
for scanner.Scan() {
    line := scanner.Text()
    _ = line
}

if err := scanner.Err(); err != nil {
    return err
}
```

Good for:

- line-based formats
- JSON-lines
- simple CSV-ish text
- logs

Important: always check `scanner.Err()` after the loop.

## Scanner Buffer For Long Lines

`bufio.Scanner` has a default token limit. If lines may be long, increase the buffer.

```go
scanner := bufio.NewScanner(file)
scanner.Buffer(make([]byte, 1024), 1024*1024) // max 1 MB line
```

For extremely large records, use `bufio.Reader` instead.

## Create Or Truncate A File

Use `os.Create` to create a file for writing. If the file exists, it is truncated.

```go
file, err := os.Create("normalized.jsonl")
if err != nil {
    return err
}
defer file.Close()
```

## Write Bytes To A File

```go
file, err := os.Create("normalized.jsonl")
if err != nil {
    return err
}
defer file.Close()

_, err = file.Write([]byte("hello\n"))
if err != nil {
    return err
}
```

## Write Strings To A File

```go
file, err := os.Create("normalized.jsonl")
if err != nil {
    return err
}
defer file.Close()

_, err = file.WriteString(`{"name":"cpu_usage","value":91.5,"unit":"%"}` + "\n")
if err != nil {
    return err
}
```

## Buffered Writing

Use `bufio.Writer` when writing many small pieces.

```go
file, err := os.Create("normalized.jsonl")
if err != nil {
    return err
}
defer file.Close()

writer := bufio.NewWriter(file)

_, err = writer.WriteString("first line\n")
if err != nil {
    return err
}

_, err = writer.WriteString("second line\n")
if err != nil {
    return err
}

if err := writer.Flush(); err != nil {
    return err
}
```

Important: `Flush` pushes buffered data to the underlying file.

## Write Entire File

Use `os.WriteFile` for small outputs.

```go
data := []byte("hello\n")

err := os.WriteFile("output.txt", data, 0644)
if err != nil {
    return err
}
```

`0644` means:

- owner can read/write
- group can read
- others can read

## Copy One File To Another

Use `io.Copy`.

```go
src, err := os.Open("input.txt")
if err != nil {
    return err
}
defer src.Close()

dst, err := os.Create("output.txt")
if err != nil {
    return err
}
defer dst.Close()

written, err := io.Copy(dst, src)
if err != nil {
    return err
}

_ = written
```

`io.Copy` streams from reader to writer. It does not load the whole file into memory.

## Open With Flags

Use `os.OpenFile` when you need more control.

```go
file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
if err != nil {
    return err
}
defer file.Close()
```

Common flags:

```go
os.O_RDONLY // read only
os.O_WRONLY // write only
os.O_RDWR   // read and write
os.O_CREATE // create if missing
os.O_TRUNC  // truncate existing file
os.O_APPEND // append to file
```

## Check If File Exists

```go
_, err := os.Stat("metrics.txt")
if err != nil {
    if os.IsNotExist(err) {
        return errors.New("file does not exist")
    }
    return err
}
```

Import:

```go
import "errors"
```

Often, you do not need to check separately. Just try to open the file and handle the error.

## Read And Normalize Lines Shape

This is the rough shape for a line-based parser.

```go
func processFile(inputPath string, outputPath string) error {
    input, err := os.Open(inputPath)
    if err != nil {
        return err
    }
    defer input.Close()

    output, err := os.Create(outputPath)
    if err != nil {
        return err
    }
    defer output.Close()

    scanner := bufio.NewScanner(input)
    writer := bufio.NewWriter(output)

    for scanner.Scan() {
        line := scanner.Text()

        normalized := line // replace this with real parsing

        if _, err := writer.WriteString(normalized + "\n"); err != nil {
            return err
        }
    }

    if err := scanner.Err(); err != nil {
        return err
    }

    if err := writer.Flush(); err != nil {
        return err
    }

    return nil
}
```

## Close Errors

For beginner projects, this is usually acceptable:

```go
defer file.Close()
```

But for write files, close can theoretically return an error. Later, we will handle this more carefully.

Simple explicit version:

```go
if err := file.Close(); err != nil {
    return err
}
```

If you use `defer`, remember that deferred close errors are ignored unless you capture them.

## File I/O With Zap

Use zap for operational events.

```go
logger.Info("input file opened",
    zap.String("path", inputPath),
)
```

```go
logger.Error("failed to open input file",
    zap.String("path", inputPath),
    zap.Error(err),
)
```

Do not use `fmt.Println` for operational logs.

## Common Beginner Mistakes

- Forgetting to close files.
- Forgetting `scanner.Err()`.
- Using `os.ReadFile` for huge files.
- Forgetting `writer.Flush()`.
- Mixing logs into stdout when stdout is supposed to contain machine-readable output.
- Ignoring write errors.
- Using `fmt.Println` for debugging instead of structured zap logs.
- Checking if a file exists before opening it when simply opening and handling the error is enough.
