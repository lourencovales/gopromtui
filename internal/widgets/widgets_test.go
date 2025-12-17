package widgets

import (
	"math"
	"testing"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	ui "github.com/metaspartan/gotui"
)

// ptr is a helper to create float64 pointers for tests
func ptr(f float64) *float64 {
	return &f
}

func TestThresholdColor(t *testing.T) {
	tests := []struct {
		name       string
		thresholds Thresholds
		value      float64
		expected   ui.Color
	}{
		{
			name:       "below warning",
			thresholds: Thresholds{Warning: ptr(70), Critical: ptr(90)},
			value:      50,
			expected:   ui.ColorGreen,
		},
		{
			name:       "at warning",
			thresholds: Thresholds{Warning: ptr(70), Critical: ptr(90)},
			value:      70,
			expected:   ui.ColorYellow,
		},
		{
			name:       "between warning and critical",
			thresholds: Thresholds{Warning: ptr(70), Critical: ptr(90)},
			value:      80,
			expected:   ui.ColorYellow,
		},
		{
			name:       "at critical",
			thresholds: Thresholds{Warning: ptr(70), Critical: ptr(90)},
			value:      90,
			expected:   ui.ColorRed,
		},
		{
			name:       "above critical",
			thresholds: Thresholds{Warning: ptr(70), Critical: ptr(90)},
			value:      100,
			expected:   ui.ColorRed,
		},
		{
			name:       "nil thresholds",
			thresholds: Thresholds{Warning: nil, Critical: nil},
			value:      100,
			expected:   ui.ColorGreen,
		},
		{
			name:       "zero thresholds - should trigger",
			thresholds: Thresholds{Warning: ptr(0), Critical: ptr(0)},
			value:      0,
			expected:   ui.ColorRed, // critical at 0, value is 0
		},
		{
			name:       "only warning set",
			thresholds: Thresholds{Warning: ptr(50), Critical: nil},
			value:      60,
			expected:   ui.ColorYellow,
		},
		{
			name:       "only critical set",
			thresholds: Thresholds{Warning: nil, Critical: ptr(80)},
			value:      90,
			expected:   ui.ColorRed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.thresholds.ThresholdColor(tt.value)
			if result != tt.expected {
				t.Errorf("ThresholdColor(%v) = %v, want %v", tt.value, result, tt.expected)
			}
		})
	}
}

func TestNewGauge(t *testing.T) {
	tests := []struct {
		name   string
		config config.PanelConfig
	}{
		{
			name: "basic gauge",
			config: config.PanelConfig{
				ID:    "test",
				Title: "Test Gauge",
				Type:  "gauge",
				Unit:  "%",
			},
		},
		{
			name: "gauge with thresholds",
			config: config.PanelConfig{
				ID:    "test",
				Title: "Test Gauge",
				Type:  "gauge",
				Unit:  "%",
				Thresholds: &config.ThresholdConfig{
					Warning:  70,
					Critical: 90,
				},
			},
		},
		{
			name: "gauge without unit",
			config: config.PanelConfig{
				ID:    "test",
				Title: "Test Gauge",
				Type:  "gauge",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGauge(tt.config)
			if g == nil {
				t.Fatal("NewGauge returned nil")
			}
			if g.gauge == nil {
				t.Error("gauge.gauge is nil")
			}
			if g.Drawable() == nil {
				t.Error("Drawable() returned nil")
			}
		})
	}
}

func TestGaugeUpdateData(t *testing.T) {
	tests := []struct {
		name           string
		samples        []prometheus.Sample
		expectPercent  int
		expectLabelHas string
	}{
		{
			name:           "no samples",
			samples:        []prometheus.Sample{},
			expectPercent:  0,
			expectLabelHas: "No data",
		},
		{
			name: "normal value",
			samples: []prometheus.Sample{
				{Value: []any{float64(1700000000), "50"}},
			},
			expectPercent:  50,
			expectLabelHas: "50.0",
		},
		{
			name: "value over 100",
			samples: []prometheus.Sample{
				{Value: []any{float64(1700000000), "150"}},
			},
			expectPercent:  100,
			expectLabelHas: "150.0",
		},
		{
			name: "negative value",
			samples: []prometheus.Sample{
				{Value: []any{float64(1700000000), "-10"}},
			},
			expectPercent:  0,
			expectLabelHas: "-10.0",
		},
		{
			name: "invalid sample",
			samples: []prometheus.Sample{
				{Value: []any{}},
			},
			expectPercent:  0,
			expectLabelHas: "Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGauge(config.PanelConfig{
				ID:    "test",
				Title: "Test",
				Unit:  "%",
			})

			g.UpdateData(tt.samples)

			if g.gauge.Percent != tt.expectPercent {
				t.Errorf("Percent = %d, want %d", g.gauge.Percent, tt.expectPercent)
			}
		})
	}
}

func TestGaugeSetRect(t *testing.T) {
	g := NewGauge(config.PanelConfig{
		ID:    "test",
		Title: "Test",
	})

	// Should not panic
	g.SetRect(0, 0, 50, 10)
}

func TestNewChart(t *testing.T) {
	cfg := config.PanelConfig{
		ID:    "test",
		Title: "Test Chart",
		Type:  "chart",
	}

	c := NewChart(cfg)
	if c == nil {
		t.Fatal("NewChart returned nil")
	}
	if c.plot == nil {
		t.Error("chart.plot is nil")
	}
	if c.maxPoints != 100 {
		t.Errorf("maxPoints = %d, want 100", c.maxPoints)
	}
	if c.Drawable() == nil {
		t.Error("Drawable() returned nil")
	}
}

func TestChartUpdateData(t *testing.T) {
	tests := []struct {
		name    string
		samples []prometheus.Sample
	}{
		{
			name:    "no samples",
			samples: []prometheus.Sample{},
		},
		{
			name: "single series",
			samples: []prometheus.Sample{
				{
					Metric: map[string]string{"__name__": "test"},
					Values: [][]any{
						{float64(1700000000), "10"},
						{float64(1700000015), "20"},
						{float64(1700000030), "30"},
					},
				},
			},
		},
		{
			name: "multiple series",
			samples: []prometheus.Sample{
				{
					Metric: map[string]string{"instance": "a"},
					Values: [][]any{{float64(1700000000), "10"}},
				},
				{
					Metric: map[string]string{"instance": "b"},
					Values: [][]any{{float64(1700000000), "20"}},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewChart(config.PanelConfig{
				ID:    "test",
				Title: "Test",
			})

			// Should not panic
			c.UpdateData(tt.samples)
		})
	}
}

func TestChartSetRect(t *testing.T) {
	c := NewChart(config.PanelConfig{
		ID:    "test",
		Title: "Test",
	})

	// Should not panic
	c.SetRect(0, 0, 100, 30)
}

func TestNewSparkline(t *testing.T) {
	cfg := config.PanelConfig{
		ID:    "test",
		Title: "Test Sparkline",
		Type:  "sparkline",
	}

	s := NewSparkline(cfg)
	if s == nil {
		t.Fatal("NewSparkline returned nil")
	}
	if s.sparkline == nil {
		t.Error("sparkline.sparkline is nil")
	}
	if s.group == nil {
		t.Error("sparkline.group is nil")
	}
	if s.maxPoints != 100 {
		t.Errorf("maxPoints = %d, want 100", s.maxPoints)
	}
	if s.Drawable() == nil {
		t.Error("Drawable() returned nil")
	}
}

func TestSparklineUpdateData(t *testing.T) {
	tests := []struct {
		name    string
		samples []prometheus.Sample
	}{
		{
			name:    "no samples",
			samples: []prometheus.Sample{},
		},
		{
			name: "with data",
			samples: []prometheus.Sample{
				{
					Values: [][]any{
						{float64(1700000000), "10"},
						{float64(1700000015), "20"},
						{float64(1700000030), "30"},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSparkline(config.PanelConfig{
				ID:    "test",
				Title: "Test",
			})

			// Should not panic
			s.UpdateData(tt.samples)
		})
	}
}

func TestSparklineSetRect(t *testing.T) {
	s := NewSparkline(config.PanelConfig{
		ID:    "test",
		Title: "Test",
	})

	// Should not panic
	s.SetRect(0, 0, 50, 10)
}

func TestNewTable(t *testing.T) {
	tests := []struct {
		name          string
		columns       []config.ColumnConfig
		expectHeaders []string
	}{
		{
			name: "label and value columns",
			columns: []config.ColumnConfig{
				{Label: "instance"},
				{Value: true},
			},
			expectHeaders: []string{"instance", "Value"},
		},
		{
			name: "multiple labels",
			columns: []config.ColumnConfig{
				{Label: "job"},
				{Label: "instance"},
				{Value: true},
			},
			expectHeaders: []string{"job", "instance", "Value"},
		},
		{
			name:          "empty columns",
			columns:       []config.ColumnConfig{},
			expectHeaders: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.PanelConfig{
				ID:      "test",
				Title:   "Test Table",
				Type:    "table",
				Columns: tt.columns,
			}

			tbl := NewTable(cfg)
			if tbl == nil {
				t.Fatal("NewTable returned nil")
			}

			if len(tbl.headers) != len(tt.expectHeaders) {
				t.Errorf("len(headers) = %d, want %d", len(tbl.headers), len(tt.expectHeaders))
			}

			for i, h := range tt.expectHeaders {
				if i < len(tbl.headers) && tbl.headers[i] != h {
					t.Errorf("headers[%d] = %q, want %q", i, tbl.headers[i], h)
				}
			}

			if tbl.Drawable() == nil {
				t.Error("Drawable() returned nil")
			}
		})
	}
}

func TestTableUpdateData(t *testing.T) {
	tests := []struct {
		name       string
		columns    []config.ColumnConfig
		samples    []prometheus.Sample
		expectRows int
	}{
		{
			name: "no samples",
			columns: []config.ColumnConfig{
				{Label: "instance"},
				{Value: true},
			},
			samples:    []prometheus.Sample{},
			expectRows: 1, // header only
		},
		{
			name: "with samples",
			columns: []config.ColumnConfig{
				{Label: "instance"},
				{Value: true},
			},
			samples: []prometheus.Sample{
				{
					Metric: map[string]string{"instance": "localhost:9090"},
					Value:  []any{float64(1700000000), "1"},
				},
				{
					Metric: map[string]string{"instance": "localhost:9091"},
					Value:  []any{float64(1700000000), "0"},
				},
			},
			expectRows: 3, // header + 2 data rows
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.PanelConfig{
				ID:      "test",
				Title:   "Test",
				Columns: tt.columns,
			}

			tbl := NewTable(cfg)
			tbl.UpdateData(tt.samples)

			if len(tbl.table.Rows) != tt.expectRows {
				t.Errorf("len(Rows) = %d, want %d", len(tbl.table.Rows), tt.expectRows)
			}
		})
	}
}

func TestTableSetRect(t *testing.T) {
	tbl := NewTable(config.PanelConfig{
		ID:    "test",
		Title: "Test",
	})

	// Should not panic
	tbl.SetRect(0, 0, 100, 20)
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		input    float64
		expected string
	}{
		{0, "0.00"},
		{1, "1.00"},
		{42.5, "42.50"},
		{0.001, "0.0010"},
		{0.1, "0.10"},
		{999, "999.00"},
		{1000, "1.00K"},
		{1500, "1.50K"},
		{1000000, "1.00M"},
		{1500000000, "1.50G"},
		{-1000, "-1.00K"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := formatValue(tt.input)
			if result != tt.expected {
				t.Errorf("formatValue(%v) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestGaugeNaNInfHandling(t *testing.T) {
	g := NewGauge(config.PanelConfig{
		ID:    "test",
		Title: "Test",
	})

	// Test NaN
	samples := []prometheus.Sample{
		{Value: []any{float64(1700000000), float64(math.NaN())}},
	}
	g.UpdateData(samples)
	if g.gauge.Label != "N/A" {
		t.Errorf("NaN label = %q, want 'N/A'", g.gauge.Label)
	}

	// Test Inf
	samples = []prometheus.Sample{
		{Value: []any{float64(1700000000), float64(math.Inf(1))}},
	}
	g.UpdateData(samples)
	if g.gauge.Label != "N/A" {
		t.Errorf("Inf label = %q, want 'N/A'", g.gauge.Label)
	}
}

func TestMetricWidgetInterface(t *testing.T) {
	// Verify all widgets implement MetricWidget interface
	var _ MetricWidget = (*Gauge)(nil)
	var _ MetricWidget = (*Chart)(nil)
	var _ MetricWidget = (*Sparkline)(nil)
	var _ MetricWidget = (*Table)(nil)
}
