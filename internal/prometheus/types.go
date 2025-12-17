package prometheus

import (
	"fmt"
	"strconv"
	"time"
)

// QueryResponse represents the Prometheus API response
type QueryResponse struct {
	Status    string    `json:"status"`
	Data      QueryData `json:"data"`
	ErrorType string    `json:"errorType,omitempty"`
	Error     string    `json:"error,omitempty"`
}

// QueryData contains the query results data
type QueryData struct {
	ResultType string   `json:"resultType"` // vector, matrix, scalar
	Result     []Sample `json:"result"`
}

// Sample represents a single metric sample
type Sample struct {
	Metric map[string]string `json:"metric"`
	Value  []any             `json:"value,omitempty"`  // instant query: [timestamp, value]
	Values [][]any           `json:"values,omitempty"` // range query: [[[ts, val], ...]
}

// GetInstantValue extracts the float value from an instant query result
func (s *Sample) GetInstantValue() (float64, time.Time, error) {
	if len(s.Value) != 2 {
		return 0, time.Time{}, fmt.Errorf("invalid value format, expected 2 elements, got %d", len(s.Value))
	}

	ts, err := parseTimestamp(s.Value[0])
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("parsing timestamp: %w", err)
	}

	val, err := parseValue(s.Value[1])
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("parsing value: %w", err)
	}

	return val, ts, nil
}

// GetRangeValue extracts all value from a range query result
func (s *Sample) GetRangeValues() ([]float64, []time.Time, error) {
	if len(s.Values) == 0 {
		return nil, nil, nil
	}

	values := make([]float64, 0, len(s.Values))
	timestamps := make([]time.Time, 0, len(s.Values))

	for i, v := range s.Values {
		if len(v) != 2 {
			return nil, nil, fmt.Errorf("invalid value at index %d: expected 2 elements", i)
		}

		ts, err := parseTimestamp(v[0])
		if err != nil {
			return nil, nil, fmt.Errorf("invalid timestamp at index %d: %w", i, err)
		}

		val, err := parseValue(v[1])
		if err != nil {
			return nil, nil, fmt.Errorf("invalid value at index %d: %w", i, err)
		}

		timestamps = append(timestamps, ts)
		values = append(values, val)
	}

	return values, timestamps, nil
}

// GetLabel returns the value of a specific label from the metric
func (s *Sample) GetLabel(name string) string {
	if s.Metric == nil {
		return ""
	}
	return s.Metric[name]
}

// parseTimestamp converts an `any` to a time.Time
func parseTimestamp(v any) (time.Time, error) {
	switch ts := v.(type) {
	case float64:
		return time.Unix(int64(ts), 0), nil
	case int64:
		return time.Unix(ts, 0), nil
	case int:
		return time.Unix(int64(ts), 0), nil
	default:
		return time.Time{}, fmt.Errorf("unexpected timestamp type: %T", v)
	}
}

// parseValue converts an `any` to a float64
func parseValue(v any) (float64, error) {
	switch val := v.(type) {
	case string:
		i, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return 0, fmt.Errorf("error parsing value %v: %w", val, err)
		}
		return i, nil
	case float64:
		return val, nil
	case int64:
		return float64(val), nil
	case int:
		return float64(val), nil
	default:
		return 0, fmt.Errorf("unexpected value type: %T", v)
	}
}
