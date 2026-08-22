package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
)

type Metric struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

type Stats struct {
	Accepted int
	Rejected int
	Skipped  int
}

var supportedUnitSet = map[string]struct{}{
	"%":     {},
	"MB":    {},
	"C":     {},
	"count": {},
}

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	logger.Info("application started",
		zap.String("app", "metric-normalizer"),
		zap.String("version", "0.1.0"),
	)

	exitCode := 0

	stats, err := Run(logger)
	if err != nil {
		exitCode = 1

		if errors.Is(err, ErrMissingInputPath) || errors.Is(err, ErrMissingOutputPath) {
			logger.Warn("invalid command line usage",
				zap.String("app", "metric-normalizer"),
				zap.String("version", "0.1.0"),
				zap.Error(err),
				zap.Time("failed_at", time.Now()),
				zap.String("status", "failure"),
			)
			exitCode = 2

		} else {
			logger.Error("application failed",
				zap.String("app", "metric-normalizer"),
				zap.String("version", "0.1.0"),
				zap.Error(err),
				zap.Time("failed_at", time.Now()),
				zap.String("status", "failure"),
			)
		}

	}

	if exitCode == 0 {
		logger.Info("application completed",
			zap.String("app", "metric-normalizer"),
			zap.String("version", "0.1.0"),
			zap.String("status", "success"),
			zap.Int("accepted", stats.Accepted),
			zap.Int("rejected", stats.Rejected),
			zap.Int("skipped", stats.Skipped),
		)
	}

	logger.Sync()
	os.Exit(exitCode)

}

func Run(logger *zap.Logger) (Stats, error) {
	in := flag.String("input", "", "input file path")
	out := flag.String("output", "", "output file path")

	flag.Parse()

	return processFile(*in, *out, logger)
}

func processFile(inputPath, outputPath string, logger *zap.Logger) (Stats, error) {

	if inputPath == "" {
		return Stats{}, ErrMissingInputPath
	}

	if outputPath == "" {
		return Stats{}, ErrMissingOutputPath
	}

	file, err := os.Open(inputPath)
	if err != nil {
		return Stats{}, fmt.Errorf("failed to open input file %q: %w", inputPath, err)
	}

	logger.Info("input file opened",
		zap.String("app", "metric-normalizer"),
		zap.String("version", "0.1.0"),
		zap.Time("opened_at", time.Now()),
	)
	defer file.Close()

	outfile, err := os.Create(outputPath)
	if err != nil {
		return Stats{}, fmt.Errorf("failed to create output file %q: %w", outputPath, err)
	}
	defer outfile.Close()

	accepted, rejected, skipped := 0, 0, 0

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		logger.Debug("line read",
			zap.String("line", line),
			zap.Time("read_at", time.Now()),
		)

		trimmedLine := strings.TrimSpace(line)

		if trimmedLine == "" {
			logger.Info("empty line detected",
				zap.String("app", "metric-normalizer"),
				zap.String("version", "0.1.0"),
				zap.Time("warn_at", time.Now()),
				zap.String("line", line),
			)
			skipped += 1
			continue
		}

		if strings.HasPrefix(trimmedLine, "#") {
			logger.Info("comment line detected",
				zap.String("app", "metric-normalizer"),
				zap.String("version", "0.1.0"),
				zap.Time("detected_at", time.Now()),
				zap.String("line", line),
			)
			skipped += 1
			continue
		}

		name, value, unit, err := parseMetricLine(trimmedLine)
		if err != nil {
			if errors.Is(err, ErrInvalidMetricLine) || errors.Is(err, ErrInvalidMetricValue) {
				logger.Warn("invalid metric line or value detected",
					zap.String("app", "metric-normalizer"),
					zap.String("version", "0.1.0"),
					zap.Time("warn_at", time.Now()),
					zap.String("line", line),
				)
				rejected += 1
				continue
			}
			return Stats{}, fmt.Errorf("error parsing line %q: %w", line, err)
		}

		_, exists := supportedUnitSet[unit]

		if !exists {
			logger.Warn("unknown unit detected",
				zap.String("app", "metric-normalizer"),
				zap.String("version", "0.1.0"),
				zap.Time("detected_at", time.Now()),
				zap.String("unit", unit),
				zap.String("name", name),
			)
		}

		metric := Metric{
			Name:  name,
			Value: value,
			Unit:  unit,
		}

		data, err := json.Marshal(metric)
		if err != nil {
			return Stats{}, fmt.Errorf("error marshalling metric data %v: %w", metric, err)

		}

		outputLine := string(data)

		_, err = outfile.WriteString(outputLine + "\n")
		if err != nil {
			return Stats{}, fmt.Errorf("error writing to file %v: %w", outputLine, err)
		}

		accepted += 1
	}

	if err := scanner.Err(); err != nil {
		return Stats{}, fmt.Errorf("error reading the file %q: %w", inputPath, err)
	}

	return Stats{
		Accepted: accepted,
		Rejected: rejected,
		Skipped:  skipped,
	}, nil

}

func parseMetricLine(line string) (name string, value float64, unit string, err error) {
	parts := strings.Split(line, ",")
	if len(parts) != 3 {
		return "", 0, "", ErrInvalidMetricLine
	}

	name = strings.TrimSpace(parts[0])
	rawValue := strings.TrimSpace(parts[1])
	unit = strings.TrimSpace(parts[2])

	value, err = strconv.ParseFloat(rawValue, 64)

	if err != nil {
		return "", 0, "", fmt.Errorf("%w: %q", ErrInvalidMetricValue, rawValue)
	}

	return name, value, normalizeUnit(unit), nil

}

func normalizeUnit(unit string) string {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "percent", "percentage":
		return "%"
	case "mb", "megabyte", "megabytes":
		return "MB"
	case "count":
		return "count"
	case "celsius":
		return "C"
	default:
		return unit
	}
}
