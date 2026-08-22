package main

import "errors"

var (
	ErrInvalidMetricLine  = errors.New("invalid metric line")
	ErrInvalidMetricValue = errors.New("invalid metric value")
	ErrMissingInputPath   = errors.New("missing input path")
	ErrMissingOutputPath  = errors.New("missing output path")
)
