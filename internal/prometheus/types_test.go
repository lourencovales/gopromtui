package prometheus

import (
	"testing"
	"time"
)

func TestSampleGetInstantValue(t *testing.T) {
	tests := []struct {
		name        string
		sample      Sample
		expectValue float64
		expectError bool
	}{
		{
			name: "valid instant value with string",
			sample: Sample{
				Value: []any{float64(1700000000), "42.5"},
			},
			expectValue: 42.5,
			expectError: false,
		},
		{
			name: "valid instant value with float",
			sample: Sample{
				Value: []any{float64(1700000000), float64(100)},
			},
			expectValue: 100,
			expectError: false,
		},
		{
			name: "valid instant value with int",
			sample: Sample{
				Value: []any{float64(1700000000), int(50)},
			},
			expectValue: 50,
			expectError: false,
		},
		{
			name: "empty value",
			sample: Sample{
				Value: []any{},
			},
			expectError: true,
		},
		{
			name: "single element",
			sample: Sample{
				Value: []any{float64(1700000000)},
			},
			expectError: true,
		},
		{
			name: "invalid timestamp type",
			sample: Sample{
				Value: []any{"not-a-timestamp", "42.5"},
			},
			expectError: true,
		},
		{
			name: "invalid value type",
			sample: Sample{
				Value: []any{float64(1700000000), []string{"invalid"}},
			},
			expectError: true,
		},
		{
			name: "unparseable string value",
			sample: Sample{
				Value: []any{float64(1700000000), "not-a-number"},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, ts, err := tt.sample.GetInstantValue()
			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if val != tt.expectValue {
				t.Errorf("value = %v, want %v", val, tt.expectValue)
			}

			if ts.IsZero() {
				t.Error("timestamp should not be zero")
			}
		})
	}
}

func TestSampleGetRangeValues(t *testing.T) {
	tests := []struct {
		name         string
		sample       Sample
		expectLen    int
		expectValues []float64
		expectError  bool
	}{
		{
			name: "valid range values",
			sample: Sample{
				Values: [][]any{
					{float64(1700000000), "10"},
					{float64(1700000015), "20"},
					{float64(1700000030), "30"},
				},
			},
			expectLen:    3,
			expectValues: []float64{10, 20, 30},
			expectError:  false,
		},
		{
			name: "empty values",
			sample: Sample{
				Values: [][]any{},
			},
			expectLen:   0,
			expectError: false,
		},
		{
			name: "invalid timestamp returns error",
			sample: Sample{
				Values: [][]any{
					{float64(1700000000), "10"},
					{"invalid", "20"}, // invalid timestamp
					{float64(1700000030), "30"},
				},
			},
			expectError: true,
		},
		{
			name: "invalid format returns error",
			sample: Sample{
				Values: [][]any{
					{float64(1700000000)}, // missing value
				},
			},
			expectError: true,
		},
		{
			name: "mixed value types",
			sample: Sample{
				Values: [][]any{
					{float64(1700000000), "10.5"},
					{float64(1700000015), float64(20.5)},
					{float64(1700000030), int(30)},
				},
			},
			expectLen:    3,
			expectValues: []float64{10.5, 20.5, 30},
			expectError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, timestamps, err := tt.sample.GetRangeValues()
			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(values) != tt.expectLen {
				t.Errorf("len(values) = %d, want %d", len(values), tt.expectLen)
			}

			if len(timestamps) != tt.expectLen {
				t.Errorf("len(timestamps) = %d, want %d", len(timestamps), tt.expectLen)
			}

			for i, expected := range tt.expectValues {
				if i >= len(values) {
					break
				}
				if values[i] != expected {
					t.Errorf("values[%d] = %v, want %v", i, values[i], expected)
				}
			}
		})
	}
}

func TestSampleGetLabel(t *testing.T) {
	tests := []struct {
		name     string
		sample   Sample
		label    string
		expected string
	}{
		{
			name: "existing label",
			sample: Sample{
				Metric: map[string]string{
					"__name__": "cpu_usage",
					"instance": "localhost:9090",
					"job":      "prometheus",
				},
			},
			label:    "instance",
			expected: "localhost:9090",
		},
		{
			name: "non-existing label",
			sample: Sample{
				Metric: map[string]string{
					"__name__": "cpu_usage",
				},
			},
			label:    "instance",
			expected: "",
		},
		{
			name: "nil metric map",
			sample: Sample{
				Metric: nil,
			},
			label:    "instance",
			expected: "",
		},
		{
			name: "__name__ label",
			sample: Sample{
				Metric: map[string]string{
					"__name__": "http_requests_total",
				},
			},
			label:    "__name__",
			expected: "http_requests_total",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.sample.GetLabel(tt.label)
			if result != tt.expected {
				t.Errorf("GetLabel(%q) = %q, want %q", tt.label, result, tt.expected)
			}
		})
	}
}

func TestParseTimestamp(t *testing.T) {
	tests := []struct {
		name        string
		input       any
		expectUnix  int64
		expectError bool
	}{
		{
			name:       "float64 timestamp",
			input:      float64(1700000000),
			expectUnix: 1700000000,
		},
		{
			name:       "int64 timestamp",
			input:      int64(1700000000),
			expectUnix: 1700000000,
		},
		{
			name:       "int timestamp",
			input:      int(1700000000),
			expectUnix: 1700000000,
		},
		{
			name:        "string timestamp",
			input:       "1700000000",
			expectError: true,
		},
		{
			name:        "nil timestamp",
			input:       nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts, err := parseTimestamp(tt.input)
			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if ts.Unix() != tt.expectUnix {
				t.Errorf("timestamp = %d, want %d", ts.Unix(), tt.expectUnix)
			}
		})
	}
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		name        string
		input       any
		expected    float64
		expectError bool
	}{
		{
			name:     "string value",
			input:    "42.5",
			expected: 42.5,
		},
		{
			name:     "float64 value",
			input:    float64(100.5),
			expected: 100.5,
		},
		{
			name:     "int64 value",
			input:    int64(50),
			expected: 50,
		},
		{
			name:     "int value",
			input:    int(25),
			expected: 25,
		},
		{
			name:     "negative string",
			input:    "-10.5",
			expected: -10.5,
		},
		{
			name:     "scientific notation",
			input:    "1.5e3",
			expected: 1500,
		},
		{
			name:        "invalid string",
			input:       "not-a-number",
			expectError: true,
		},
		{
			name:        "nil value",
			input:       nil,
			expectError: true,
		},
		{
			name:        "slice value",
			input:       []int{1, 2, 3},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, err := parseValue(tt.input)
			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if val != tt.expected {
				t.Errorf("value = %v, want %v", val, tt.expected)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	// formatDuration always uses seconds for precision - Prometheus accepts seconds
	tests := []struct {
		input    time.Duration
		expected string
	}{
		{15 * time.Second, "15s"},
		{30 * time.Second, "30s"},
		{59 * time.Second, "59s"},
		{1 * time.Minute, "60s"},
		{5 * time.Minute, "300s"},
		{59 * time.Minute, "3540s"},
		{1 * time.Hour, "3600s"},
		{24 * time.Hour, "86400s"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := formatDuration(tt.input)
			if result != tt.expected {
				t.Errorf("formatDuration(%v) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
