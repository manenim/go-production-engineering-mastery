package main

import (
	"errors"
	"flag"
	"os"
	"time"

	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	logger.Info(
		"application started",
		zap.String("app", "hello-go"),
		zap.String("version", "0.1.0"),
		zap.Time("start_time", time.Now()),
	)

	exitCode := 0

	if err := run(logger); err != nil {
		logger.Error(
			"application error",
			zap.String("app", "hello-go"),
			zap.String("version", "0.1.0"),
			zap.Error(err),
			zap.Time("start_time", time.Now()),
			zap.String("status", "failure"),
		)
		exitCode = 1
	}

	logger.Sync()
	os.Exit(exitCode)
}

func run(logger *zap.Logger) error {
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		return errors.New("missing name argument")
	}

	name := args[0]

	logger.Info(
		"application completed",
		zap.String("app", "hello-go"),
		zap.String("version", "0.1.0"),
		zap.String("name", name),
		zap.String("status", "success"),
	)

	return nil
}
