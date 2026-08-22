package main

import "testing"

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
	if err == nil {
		t.Fatal("parseMetricLine returned nil error, want error")
	}
}

func TestParseMetricLineInvalidFieldCount(t *testing.T) {
	_, _, _, err := parseMetricLine("bad_line")
	if err == nil {
		t.Fatal("parseMetricLine returned nil error, want error")
	}
}
