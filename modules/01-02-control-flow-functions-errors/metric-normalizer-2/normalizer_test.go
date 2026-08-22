package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"
)

func testLogger() *zap.Logger {
	return zap.NewNop()
}

func TestNormalizeUnit(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "percent becomes symbol",
			input: "percent",
			want:  "%",
		},
		{
			name:  "megabytes becomes MB",
			input: "megabytes",
			want:  "MB",
		},
		{
			name:  "unknown unit stays unchanged",
			input: "widgets",
			want:  "widgets",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeUnit(tt.input)
			if got != tt.want {
				t.Fatalf("normalizeUnit(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}

}

func TestParseMetricLineValid(t *testing.T) {
	name, value, unit, err := parseMetricLine("cpu_usage,91.5,percent")
	if err != nil {
		t.Fatalf("parseMetricLine returned error: %v", err)
	}

	if name != "cpu_usage" {
		t.Fatalf("name = %s, want %s", name, "cpu_usage")
	}

	if value != 91.5 {
		t.Fatalf("value = %v, want %v", value, 91.5)
	}

	if unit != "%" {
		t.Fatalf("unit = %s, want %s", unit, "%")
	}
}

func TestParseMetricLineInvalidValue(t *testing.T) {
	_, _, _, err := parseMetricLine("cpu_usage,nope,percent")
	if !errors.Is(err, ErrInvalidMetricValue) {
		t.Fatalf("err = %v, want ErrInvalidMetricValue", err)
	}
}

func TestParseMetricLineInvalidFieldCount(t *testing.T) {
	_, _, _, err := parseMetricLine("bad_line")
	if !errors.Is(err, ErrInvalidMetricLine) {
		t.Fatalf("err = %v, want ErrInvalidMetricLine", err)
	}
}

func TestProcessFileWritesValidMetricsAndCountsStats(t *testing.T) {
	input := `cpu_usage,91.5,percent
memory_usage,2048,megabytes

# comment
bad_line
disk_usage,nope,percent
requests,42,count
`

	wantOutput := `{"name":"cpu_usage","value":91.5,"unit":"%"}
{"name":"memory_usage","value":2048,"unit":"MB"}
{"name":"requests","value":42,"unit":"count"}
`
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	outputPath := filepath.Join(dir, "output.json")
	err := os.WriteFile(inputPath, []byte(input), 0644)
	if err != nil {
		t.Fatalf("write input file: %v", err)
	}

	stats, err := processFile(inputPath, outputPath, testLogger())

	if err != nil {
		t.Fatalf("processFile returned error: %v", err)
	}

	if stats.Accepted != 3 {
		t.Fatalf("accepted = %d, want = %d", stats.Accepted, 3)
	}

	if stats.Rejected != 2 {
		t.Fatalf("rejected = %d, want = %d", stats.Rejected, 2)
	}

	if stats.Skipped != 2 {
		t.Fatalf("skipped = %d, want = %d", stats.Skipped, 2)
	}

	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("unable to readfile: %v", err)
	}

	if wantOutput != string(data) {
		t.Fatalf("read = %s, want = %s", string(data), wantOutput)

	}

}
