package widgets

import (
	"math"
	"strings"
	"testing"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	ui "github.com/metaspartan/gotui/v5"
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
		// Edge cases
		{
			name:       "warning equals critical - critical takes precedence",
			thresholds: Thresholds{Warning: ptr(50), Critical: ptr(50)},
			value:      50,
			expected:   ui.ColorRed, // Critical checked first
		},
		{
			name:       "warning greater than critical - both trigger at critical",
			thresholds: Thresholds{Warning: ptr(90), Critical: ptr(50)},
			value:      70,
			expected:   ui.ColorRed, // Value >= critical
		},
		{
			name:       "value exactly at warning boundary",
			thresholds: Thresholds{Warning: ptr(50), Critical: ptr(80)},
			value:      50.0,
			expected:   ui.ColorYellow,
		},
		{
			name:       "value just below warning",
			thresholds: Thresholds{Warning: ptr(50), Critical: ptr(80)},
			value:      49.9,
			expected:   ui.ColorGreen,
		},
		{
			name:       "negative value with positive thresholds",
			thresholds: Thresholds{Warning: ptr(50), Critical: ptr(80)},
			value:      -10,
			expected:   ui.ColorGreen,
		},
		{
			name:       "very large value",
			thresholds: Thresholds{Warning: ptr(50), Critical: ptr(80)},
			value:      1e15,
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
		name          string
		unit          string
		samples       []prometheus.Sample
		expectPercent int
		expectLabel   string // Exact label match
	}{
		{
			name:          "no samples",
			unit:          "%",
			samples:       []prometheus.Sample{},
			expectPercent: 0,
			expectLabel:   "No data",
		},
		{
			name: "normal value with unit",
			unit: "%",
			samples: []prometheus.Sample{
				{Value: []any{float64(1700000000), "50"}},
			},
			expectPercent: 50,
			expectLabel:   "50.0%", // Exact: value + unit
		},
		{
			name: "value without unit",
			unit: "",
			samples: []prometheus.Sample{
				{Value: []any{float64(1700000000), "75"}},
			},
			expectPercent: 75,
			expectLabel:   "75.0", // No unit suffix
		},
		{
			name: "value over 100 clamped for percent but shows actual in label",
			unit: "%",
			samples: []prometheus.Sample{
				{Value: []any{float64(1700000000), "150"}},
			},
			expectPercent: 100,          // Clamped to 100 for display
			expectLabel:   "150.0%",     // Shows actual value
		},
		{
			name: "negative value clamped to 0 for percent",
			unit: "%",
			samples: []prometheus.Sample{
				{Value: []any{float64(1700000000), "-10"}},
			},
			expectPercent: 0,            // Clamped to 0
			expectLabel:   "-10.0%",     // Shows actual value
		},
		{
			name: "invalid sample shows error",
			unit: "%",
			samples: []prometheus.Sample{
				{Value: []any{}},
			},
			expectPercent: 0,
			expectLabel:   "Error",
		},
		{
			name: "decimal precision is one digit",
			unit: " MB",
			samples: []prometheus.Sample{
				{Value: []any{float64(1700000000), "42.567"}},
			},
			expectPercent: 42,
			expectLabel:   "42.6 MB", // Rounded to 1 decimal
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGauge(config.PanelConfig{
				ID:    "test",
				Title: "Test",
				Unit:  tt.unit,
			})

			g.UpdateData(tt.samples)

			if g.gauge.Percent != tt.expectPercent {
				t.Errorf("Percent = %d, want %d", g.gauge.Percent, tt.expectPercent)
			}

			if g.gauge.Label != tt.expectLabel {
				t.Errorf("Label = %q, want %q", g.gauge.Label, tt.expectLabel)
			}
		})
	}
}

func TestGaugeSetRect(t *testing.T) {
	g := NewGauge(config.PanelConfig{
		ID:    "test",
		Title: "Test",
	})

	// SetRect should work and drawable should remain valid
	g.SetRect(0, 0, 50, 10)

	if g.Drawable() == nil {
		t.Error("Drawable() should not be nil after SetRect")
	}

	// Multiple SetRect calls should work (simulating resize)
	g.SetRect(0, 0, 100, 20)
	g.SetRect(10, 5, 80, 15)

	if g.Drawable() == nil {
		t.Error("Drawable() should not be nil after multiple SetRect calls")
	}

	// Edge case: very small dimensions
	g.SetRect(0, 0, 5, 3)
	if g.Drawable() == nil {
		t.Error("Drawable() should not be nil after small SetRect")
	}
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
	t.Run("no samples clears data", func(t *testing.T) {
		c := NewChart(config.PanelConfig{ID: "test", Title: "Test"})
		c.UpdateData([]prometheus.Sample{})

		if c.plot.Data != nil {
			t.Errorf("Data should be nil for no samples, got %v", c.plot.Data)
		}
	})

	t.Run("single series stores values", func(t *testing.T) {
		c := NewChart(config.PanelConfig{ID: "test", Title: "Test"})
		samples := []prometheus.Sample{{
			Metric: map[string]string{"instance": "server1"},
			Values: [][]any{
				{float64(1700000000), "10"},
				{float64(1700000015), "20"},
				{float64(1700000030), "30"},
			},
		}}
		c.UpdateData(samples)

		// Verify data was stored
		if len(c.plot.Data) != 1 {
			t.Fatalf("Data series count = %d, want 1", len(c.plot.Data))
		}
		if len(c.plot.Data[0]) != 3 {
			t.Errorf("Data points = %d, want 3", len(c.plot.Data[0]))
		}

		// Verify values
		expected := []float64{10, 20, 30}
		for i, want := range expected {
			if c.plot.Data[0][i] != want {
				t.Errorf("Data[0][%d] = %v, want %v", i, c.plot.Data[0][i], want)
			}
		}

		// Verify label was extracted from metric
		if len(c.plot.DataLabels) != 1 || c.plot.DataLabels[0] != "server1" {
			t.Errorf("DataLabels = %v, want ['server1']", c.plot.DataLabels)
		}
	})

	t.Run("multiple series stored separately", func(t *testing.T) {
		c := NewChart(config.PanelConfig{ID: "test", Title: "Test"})
		samples := []prometheus.Sample{
			{
				Metric: map[string]string{"instance": "a"},
				Values: [][]any{{float64(1700000000), "10"}},
			},
			{
				Metric: map[string]string{"instance": "b"},
				Values: [][]any{{float64(1700000000), "20"}},
			},
		}
		c.UpdateData(samples)

		// Verify both series stored
		if len(c.plot.Data) != 2 {
			t.Fatalf("Data series count = %d, want 2", len(c.plot.Data))
		}

		// Verify labels
		if len(c.plot.DataLabels) != 2 {
			t.Fatalf("DataLabels count = %d, want 2", len(c.plot.DataLabels))
		}
		if c.plot.DataLabels[0] != "a" || c.plot.DataLabels[1] != "b" {
			t.Errorf("DataLabels = %v, want ['a', 'b']", c.plot.DataLabels)
		}
	})

	t.Run("limits to maxPoints keeps last N values", func(t *testing.T) {
		c := NewChart(config.PanelConfig{ID: "test", Title: "Test"})
		c.maxPoints = 3 // Set low for testing

		// Create 5 values
		values := make([][]any, 5)
		for i := 0; i < 5; i++ {
			values[i] = []any{float64(1700000000 + i*15), float64((i + 1) * 10)}
		}
		samples := []prometheus.Sample{{
			Metric: map[string]string{"instance": "test"},
			Values: values,
		}}
		c.UpdateData(samples)

		// Should be limited to 3 (maxPoints)
		if len(c.plot.Data[0]) != 3 {
			t.Errorf("Data points = %d, want 3 (limited to maxPoints)", len(c.plot.Data[0]))
		}

		// Should keep last 3 values (30, 40, 50)
		if c.plot.Data[0][0] != 30 {
			t.Errorf("First value = %v, want 30 (should keep last N values)", c.plot.Data[0][0])
		}
	})

	t.Run("falls back to job label if instance missing", func(t *testing.T) {
		c := NewChart(config.PanelConfig{ID: "test", Title: "Test"})
		samples := []prometheus.Sample{{
			Metric: map[string]string{"job": "prometheus"},
			Values: [][]any{{float64(1700000000), "10"}},
		}}
		c.UpdateData(samples)

		if len(c.plot.DataLabels) != 1 || c.plot.DataLabels[0] != "prometheus" {
			t.Errorf("DataLabels = %v, want ['prometheus'] (fallback to job)", c.plot.DataLabels)
		}
	})
}

func TestChartSetRect(t *testing.T) {
	c := NewChart(config.PanelConfig{
		ID:    "test",
		Title: "Test",
	})

	// Test maxPoints is adjusted based on width
	c.SetRect(0, 0, 100, 30)
	expectedMaxPoints := 100 - 0 - 4 // x2 - x1 - 4
	if c.maxPoints != expectedMaxPoints {
		t.Errorf("maxPoints = %d, want %d", c.maxPoints, expectedMaxPoints)
	}

	// Test minimum clamping (maxPoints should be at least 10)
	c.SetRect(0, 0, 10, 5)
	if c.maxPoints < 10 {
		t.Errorf("maxPoints should be at least 10 for narrow charts, got %d", c.maxPoints)
	}

	// Test with offset x1
	c.SetRect(20, 0, 80, 30)
	expectedMaxPoints = 80 - 20 - 4 // 56
	if c.maxPoints != expectedMaxPoints {
		t.Errorf("maxPoints with offset = %d, want %d", c.maxPoints, expectedMaxPoints)
	}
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
	t.Run("no samples shows no data message", func(t *testing.T) {
		s := NewSparkline(config.PanelConfig{ID: "test", Title: "Test"})
		s.UpdateData([]prometheus.Sample{})

		if s.sparkline.Data != nil {
			t.Errorf("Data should be nil for no samples, got %v", s.sparkline.Data)
		}
		if !strings.Contains(s.sparkline.Title, "(no data)") {
			t.Errorf("Title should contain '(no data)', got %q", s.sparkline.Title)
		}
	})

	t.Run("with data stores values and updates title", func(t *testing.T) {
		s := NewSparkline(config.PanelConfig{ID: "test", Title: "Test"})
		samples := []prometheus.Sample{{
			Values: [][]any{
				{float64(1700000000), "10"},
				{float64(1700000015), "20"},
				{float64(1700000030), "30"},
			},
		}}
		s.UpdateData(samples)

		// Verify data was stored
		if len(s.sparkline.Data) != 3 {
			t.Errorf("Data length = %d, want 3", len(s.sparkline.Data))
		}

		// Verify title includes current value (last value: 30)
		if !strings.Contains(s.sparkline.Title, "30.00") {
			t.Errorf("Title should contain current value '30.00', got %q", s.sparkline.Title)
		}
	})

	t.Run("filters NaN and Inf values", func(t *testing.T) {
		s := NewSparkline(config.PanelConfig{ID: "test", Title: "Test"})
		samples := []prometheus.Sample{{
			Values: [][]any{
				{float64(1700000000), "10"},
				{float64(1700000015), "NaN"},           // NaN as string
				{float64(1700000030), float64(20)},    // Normal float
				{float64(1700000045), "+Inf"},         // Inf as string
				{float64(1700000060), "30"},
			},
		}}
		s.UpdateData(samples)

		// Should have 3 valid values (10, 20, 30) - NaN and Inf filtered
		if len(s.sparkline.Data) != 3 {
			t.Errorf("Data length = %d, want 3 (NaN/Inf should be filtered)", len(s.sparkline.Data))
		}
	})

	t.Run("limits to maxPoints", func(t *testing.T) {
		s := NewSparkline(config.PanelConfig{ID: "test", Title: "Test"})
		s.maxPoints = 5 // Set low for testing

		// Create 10 values
		values := make([][]any, 10)
		for i := 0; i < 10; i++ {
			values[i] = []any{float64(1700000000 + i*15), float64(i * 10)}
		}
		samples := []prometheus.Sample{{Values: values}}
		s.UpdateData(samples)

		// Should be limited to 5 (maxPoints)
		if len(s.sparkline.Data) != 5 {
			t.Errorf("Data length = %d, want 5 (limited to maxPoints)", len(s.sparkline.Data))
		}

		// Should keep the last 5 values (50, 60, 70, 80, 90)
		if s.sparkline.Data[0] != 50 {
			t.Errorf("First value = %v, want 50 (should keep last N values)", s.sparkline.Data[0])
		}
	})

	t.Run("error sample shows error message", func(t *testing.T) {
		s := NewSparkline(config.PanelConfig{ID: "test", Title: "Test"})
		// Sample with invalid Value field (wrong format for range query)
		samples := []prometheus.Sample{{
			Value: []any{float64(1700000000), "10"}, // Instant value, not range
		}}
		s.UpdateData(samples)

		if !strings.Contains(s.sparkline.Title, "(error)") {
			t.Errorf("Title should contain '(error)' for invalid sample, got %q", s.sparkline.Title)
		}
	})
}

func TestSparklineSetRect(t *testing.T) {
	s := NewSparkline(config.PanelConfig{
		ID:    "test",
		Title: "Test",
	})

	// Test maxPoints is adjusted based on width (x2 - x1 - 2)
	s.SetRect(0, 0, 50, 10)
	expectedMaxPoints := 50 - 0 - 2 // 48
	if s.maxPoints != expectedMaxPoints {
		t.Errorf("maxPoints = %d, want %d", s.maxPoints, expectedMaxPoints)
	}

	// Test minimum clamping (maxPoints should be at least 10)
	s.SetRect(0, 0, 8, 5)
	if s.maxPoints < 10 {
		t.Errorf("maxPoints should be at least 10 for narrow sparklines, got %d", s.maxPoints)
	}

	// Test with offset x1
	s.SetRect(10, 0, 60, 10)
	expectedMaxPoints = 60 - 10 - 2 // 48
	if s.maxPoints != expectedMaxPoints {
		t.Errorf("maxPoints with offset = %d, want %d", s.maxPoints, expectedMaxPoints)
	}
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
	t.Run("no samples shows header only", func(t *testing.T) {
		cfg := config.PanelConfig{
			ID:      "test",
			Title:   "Test",
			Columns: []config.ColumnConfig{{Label: "instance"}, {Value: true}},
		}
		tbl := NewTable(cfg)
		tbl.UpdateData([]prometheus.Sample{})

		if len(tbl.table.Rows) != 1 {
			t.Errorf("Rows = %d, want 1 (header only)", len(tbl.table.Rows))
		}
		// Verify header content
		if tbl.table.Rows[0][0] != "instance" {
			t.Errorf("Header[0] = %q, want 'instance'", tbl.table.Rows[0][0])
		}
	})

	t.Run("with samples shows correct content", func(t *testing.T) {
		cfg := config.PanelConfig{
			ID:      "test",
			Title:   "Test",
			Columns: []config.ColumnConfig{{Label: "instance"}, {Value: true}},
		}
		tbl := NewTable(cfg)
		samples := []prometheus.Sample{
			{
				Metric: map[string]string{"instance": "localhost:9090"},
				Value:  []any{float64(1700000000), "42.5"},
			},
			{
				Metric: map[string]string{"instance": "localhost:9091"},
				Value:  []any{float64(1700000000), "100"},
			},
		}
		tbl.UpdateData(samples)

		// Verify row count
		if len(tbl.table.Rows) != 3 {
			t.Fatalf("Rows = %d, want 3 (header + 2 data)", len(tbl.table.Rows))
		}

		// Verify first data row content (instance label + formatted value)
		if tbl.table.Rows[1][0] != "localhost:9090" {
			t.Errorf("Row 1 instance = %q, want 'localhost:9090'", tbl.table.Rows[1][0])
		}
		if tbl.table.Rows[1][1] != "42.50" {
			t.Errorf("Row 1 value = %q, want '42.50'", tbl.table.Rows[1][1])
		}

		// Verify second data row
		if tbl.table.Rows[2][0] != "localhost:9091" {
			t.Errorf("Row 2 instance = %q, want 'localhost:9091'", tbl.table.Rows[2][0])
		}
	})

	t.Run("missing label shows placeholder dash", func(t *testing.T) {
		cfg := config.PanelConfig{
			ID:      "test",
			Title:   "Test",
			Columns: []config.ColumnConfig{{Label: "instance"}, {Value: true}},
		}
		tbl := NewTable(cfg)
		samples := []prometheus.Sample{
			{
				Metric: map[string]string{}, // No instance label
				Value:  []any{float64(1700000000), "50"},
			},
		}
		tbl.UpdateData(samples)

		// Verify missing label gets "-" placeholder
		if len(tbl.table.Rows) < 2 {
			t.Fatalf("Expected at least 2 rows, got %d", len(tbl.table.Rows))
		}
		if tbl.table.Rows[1][0] != "-" {
			t.Errorf("Missing label = %q, want '-' placeholder", tbl.table.Rows[1][0])
		}
	})

	t.Run("NaN and Inf values show N/A", func(t *testing.T) {
		cfg := config.PanelConfig{
			ID:      "test",
			Title:   "Test",
			Columns: []config.ColumnConfig{{Label: "name"}, {Value: true}},
		}
		tbl := NewTable(cfg)
		samples := []prometheus.Sample{
			{
				Metric: map[string]string{"name": "nan-metric"},
				Value:  []any{float64(1700000000), "NaN"},
			},
		}
		tbl.UpdateData(samples)

		if len(tbl.table.Rows) < 2 {
			t.Fatalf("Expected at least 2 rows, got %d", len(tbl.table.Rows))
		}
		if tbl.table.Rows[1][1] != "N/A" {
			t.Errorf("NaN value = %q, want 'N/A'", tbl.table.Rows[1][1])
		}
	})

	t.Run("values are formatted with magnitude suffixes", func(t *testing.T) {
		cfg := config.PanelConfig{
			ID:      "test",
			Title:   "Test",
			Columns: []config.ColumnConfig{{Label: "name"}, {Value: true}},
		}
		tbl := NewTable(cfg)
		samples := []prometheus.Sample{
			{
				Metric: map[string]string{"name": "big-number"},
				Value:  []any{float64(1700000000), "1500000"},
			},
		}
		tbl.UpdateData(samples)

		if len(tbl.table.Rows) < 2 {
			t.Fatalf("Expected at least 2 rows, got %d", len(tbl.table.Rows))
		}
		if tbl.table.Rows[1][1] != "1.50M" {
			t.Errorf("Large value = %q, want '1.50M'", tbl.table.Rows[1][1])
		}
	})
}

func TestTableSetRect(t *testing.T) {
	tbl := NewTable(config.PanelConfig{
		ID:      "test",
		Title:   "Test",
		Columns: []config.ColumnConfig{{Label: "name"}, {Value: true}},
	})

	// SetRect should work and drawable should remain valid
	tbl.SetRect(0, 0, 100, 20)

	if tbl.Drawable() == nil {
		t.Error("Drawable() should not be nil after SetRect")
	}

	// Multiple SetRect calls should work (simulating resize)
	tbl.SetRect(0, 0, 80, 30)
	tbl.SetRect(5, 2, 95, 25)

	if tbl.Drawable() == nil {
		t.Error("Drawable() should not be nil after multiple SetRect calls")
	}

	// Verify table data is preserved after SetRect
	samples := []prometheus.Sample{
		{
			Metric: map[string]string{"name": "test-metric"},
			Value:  []any{float64(1700000000), "123"},
		},
	}
	tbl.UpdateData(samples)
	tbl.SetRect(0, 0, 120, 40) // Resize after data

	if len(tbl.table.Rows) != 2 { // header + 1 data row
		t.Errorf("Table rows should be preserved after SetRect, got %d rows", len(tbl.table.Rows))
	}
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
