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

	if err := Run(logger); err != nil {
		logger.Error("application failed",
			zap.String("app", "metric-normalizer"),
			zap.String("version", "0.1.0"),
			zap.Error(err),
			zap.Time("failed_at", time.Now()),
			zap.String("status", "failure"),
		)

		exitCode = 1
	}

	if exitCode == 0 {
		logger.Info("application completed",
			zap.String("app", "metric-normalizer"),
			zap.String("version", "0.1.0"),
			zap.String("status", "success"),
		)
	}

	logger.Sync()
	os.Exit(exitCode)

}

func Run(logger *zap.Logger) error {
	in := flag.String("input", "", "input file path")
	out := flag.String("output", "", "output file path")

	flag.Parse()

	inputPath := *in
	outputPath := *out

	if inputPath == "" {
		return errors.New("input path is required")
	}

	if outputPath == "" {
		return errors.New("output path is required")
	}

	file, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file %q: %w", inputPath, err)
	}

	logger.Info("input file opened",
		zap.String("app", "metric-normalizer"),
		zap.String("version", "0.1.0"),
		zap.Time("opened_at", time.Now()),
	)
	defer file.Close()

	outfile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file %q: %w", outputPath, err)
	}
	defer outfile.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		logger.Info("line read",
			zap.String("line", line),
			zap.Time("read_at", time.Now()),
		)

		name, value, unit, err := parseMetricLine(line)
		if err != nil {
			return fmt.Errorf("error parsing line %q: %w", line, err)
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
			return fmt.Errorf("error marshalling metric data %v: %w", metric, err)

		}

		outputLine := string(data)

		_, err = outfile.WriteString(outputLine + "\n")
		if err != nil {
			return err
		}

	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading the file %q: %w", inputPath, err)
	}

	return nil

}

func parseMetricLine(line string) (name string, value float64, unit string, err error) {
	parts := strings.Split(line, ",")
	if len(parts) != 3 {
		return "", 0, "", errors.New("invalid metric line")
	}

	name = strings.TrimSpace(parts[0])
	rawValue := strings.TrimSpace(parts[1])
	unit = strings.TrimSpace(parts[2])

	value, err = strconv.ParseFloat(rawValue, 64)

	if err != nil {
		return "", 0, "", fmt.Errorf("invalid metric value %q: %w", rawValue, err)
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
