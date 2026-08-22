package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"go.uber.org/zap"
)

type Metric struct {
	Name  string `json:"name"`
	Value float64    `json:"value"`
	Unit  string `json:"unit"`
}

type Stats struct {
	Accepted       int
	Rejected       int
	Skipped        int
	BatchesCreated int
	BatchesEmitted int
}

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	logger.Info("application started",
		zap.String("app", "batch_sampler"),
		zap.String("version", "0.1.0"),
	)

	exitCode := 0

	stats, err := Run(logger)
	if err != nil {
		exitCode = 1

		if errors.Is(err, ErrMissingInputPath) || errors.Is(err, ErrMissingOutputPath) || errors.Is(err, ErrInvalidBatchSize) || errors.Is(err, ErrInvalidSampleSize) {
			logger.Warn("invalid command line usage",
				zap.String("app", "batch_sampler"),
				zap.String("version", "0.1.0"),
				zap.Error(err),
				zap.Time("failed_at", time.Now()),
				zap.String("status", "failure"),
			)
			exitCode = 2

		} else {
			logger.Error("application failed",
				zap.String("app", "batch_sampler"),
				zap.String("version", "0.1.0"),
				zap.Error(err),
				zap.Time("failed_at", time.Now()),
				zap.String("status", "failure"),
			)
		}

	}

	if exitCode == 0 {
		logger.Info("application completed",
			zap.String("app", "batch_sampler"),
			zap.String("version", "0.1.0"),
			zap.Int("accepted", stats.Accepted),
			zap.Int("rejected", stats.Rejected),
			zap.Int("skipped", stats.Skipped),
			zap.Int("batches_created", stats.BatchesCreated),
			zap.Int("batches_emitted", stats.BatchesEmitted),
			zap.String("status", "success"),
		)
	}

	logger.Sync()
	os.Exit(exitCode)

}

func Run(logger *zap.Logger) (Stats, error) {
	in := flag.String("input", "", "path to the input file")
	out := flag.String("output", "", "path to the output file")
	batchSize := flag.Int("batch-size", 0, "size of each batch")
	sampleSize := flag.Int("sample-size", 0, "total number of batch samples")

	flag.Parse()

	return processFile(*in, *out, *batchSize, *sampleSize, logger)
}

func processFile(inputFile, outputFile string, batchSize, sampleSize int, logger *zap.Logger) (Stats, error) {

	stats := Stats{
		Accepted:       0,
		Rejected:       0,
		Skipped:        0,
		BatchesCreated: 0,
		BatchesEmitted: 0,
	}

	if inputFile == "" {
		return Stats{}, ErrMissingInputPath
	}
	if outputFile == "" {
		return Stats{}, ErrMissingOutputPath
	}
	if batchSize < 1 {
		return Stats{}, ErrInvalidBatchSize
	}
	if sampleSize < 1 {
		return Stats{}, ErrInvalidSampleSize
	}

	logger.Info("began file processing",
		zap.String("app", "batch_sampler"),
		zap.String("version", "0.1.0"),
		zap.String("input_file", inputFile),
		zap.String("output_file", outputFile),
		zap.Int("batch_size", batchSize),
		zap.Int("sample_size", sampleSize),
		zap.Time("started_at", time.Now()),
	)

	// now we have the file lets open it and read it line by line
	file, err := os.Open(inputFile)
	if err != nil {
		return Stats{}, fmt.Errorf("failed to open file %q: %w", inputFile, err)
	}
	defer file.Close()

	records := []Metric{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			stats.Skipped += 1

			logger.Info("blank line detected",
				zap.String("app", "batch_sampler"),
				zap.String("version", "0.1.0"),
				zap.Time("detected_at", time.Now()),
			)
			continue
		}
		var result Metric
		err := json.Unmarshal([]byte(trimmedLine), &result)
		if err != nil {
			stats.Rejected += 1
			logger.Warn("unable to parse line",
				zap.String("app", "batch_sampler"),
				zap.String("version", "0.1.0"),
				zap.String("line", line),
				zap.Time("warn_at", time.Now()),
			)
			continue
		}
		records = append(records, Metric{
			Name:  result.Name,
			Value: result.Value,
			Unit:  result.Unit,
		})
		stats.Accepted += 1
	}

	err = scanner.Err()
	if err != nil {
		return Stats{}, fmt.Errorf("error reading file %q: %w", inputFile, err)
	}

	return stats, nil
}
