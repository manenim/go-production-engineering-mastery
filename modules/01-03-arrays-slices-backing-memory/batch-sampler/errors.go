package main

import "errors"

var (
	ErrMissingInputPath  = errors.New("missing input path")
	ErrMissingOutputPath = errors.New("missing output path")
	ErrInvalidBatchSize  = errors.New("invalid batch size")
	ErrInvalidSampleSize = errors.New("invalid sample size")
)
