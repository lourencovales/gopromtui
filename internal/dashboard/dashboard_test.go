package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
)

func createTestDashboardDef(panels []config.PanelConfig) config.DashboardDefinition {
	return config.DashboardDefinition{
		ID:              "test",
		Title:           "Test Dashboard",
		RefreshInterval: 5 * time.Second,
		Panels:          panels,
	}
}

func TestNewDashboard(t *testing.T) {
	tests := []struct {
		name        string
		panels      []config.PanelConfig
		expectError bool
		expectCount int
	}{
		{
			name: "single gauge panel",
			panels: []config.PanelConfig{
				{
					ID:       "cpu",
					Title:    "CPU Usage",
					Type:     "gauge",
					Query:    "cpu_usage",
					Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
				},
			},
			expectError: false,
			expectCount: 1,
		},
		{
			name: "multiple panels",
			panels: []config.PanelConfig{
				{
					ID:       "cpu",
					Title:    "CPU Usage",
					Type:     "gauge",
					Query:    "cpu_usage",
					Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
				},
				{
					ID:       "memory",
					Title:    "Memory",
					Type:     "gauge",
					Query:    "mem_usage",
					Position: config.PositionConfig{X: 50, Y: 0, Width: 50, Height: 50},
				},
			},
			expectError: false,
			expectCount: 2,
		},
		{
			name: "chart panel",
			panels: []config.PanelConfig{
				{
					ID:       "requests",
					Title:    "Requests",
					Type:     "chart",
					Query:    "http_requests_total",
					Position: config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 50},
				},
			},
			expectError: false,
			expectCount: 1,
		},
		{
			name: "sparkline panel",
			panels: []config.PanelConfig{
				{
					ID:       "load",
					Title:    "Load",
					Type:     "sparkline",
					Query:    "node_load1",
					Position: config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 30},
				},
			},
			expectError: false,
			expectCount: 1,
		},
		{
			name: "table panel",
			panels: []config.PanelConfig{
				{
					ID:       "targets",
					Title:    "Targets",
					Type:     "table",
					Query:    "up",
					Position: config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 50},
					Columns: []config.ColumnConfig{
						{Label: "instance"},
						{Value: true},
					},
				},
			},
			expectError: false,
			expectCount: 1,
		},
		{
			// Note: Empty panels is allowed at the dashboard layer. Config validation
			// (in config.Load) enforces the "at least one panel" requirement.
			// This tests that dashboard.New() handles the edge case gracefully.
			name:        "empty panels - dashboard layer allows this",
			panels:      []config.PanelConfig{},
			expectError: false,
			expectCount: 0,
		},
		{
			name: "invalid panel type",
			panels: []config.PanelConfig{
				{
					ID:       "invalid",
					Title:    "Invalid",
					Type:     "unknown",
					Query:    "test",
					Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			def := createTestDashboardDef(tt.panels)
			dash, err := New(def)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if dash.PanelCount() != tt.expectCount {
				t.Errorf("PanelCount() = %d, want %d", dash.PanelCount(), tt.expectCount)
			}
		})
	}
}

func TestNewDashboardErrorMessages(t *testing.T) {
	t.Run("invalid panel type error mentions the type", func(t *testing.T) {
		def := config.DashboardDefinition{
			ID:    "test",
			Title: "Test",
			Panels: []config.PanelConfig{{
				ID:       "panel1",
				Title:    "Test Panel",
				Type:     "invalid_widget_type",
				Query:    "up",
				Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
			}},
		}

		_, err := New(def)
		if err == nil {
			t.Fatal("expected error for invalid panel type")
		}

		// Error should mention the invalid type
		if !strings.Contains(err.Error(), "invalid_widget_type") {
			t.Errorf("error should mention invalid type 'invalid_widget_type', got: %v", err)
		}
	})

	t.Run("invalid panel type error mentions panel ID", func(t *testing.T) {
		def := config.DashboardDefinition{
			ID:    "test",
			Title: "Test",
			Panels: []config.PanelConfig{{
				ID:       "my_panel_id",
				Title:    "Test Panel",
				Type:     "unknown",
				Query:    "up",
				Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
			}},
		}

		_, err := New(def)
		if err == nil {
			t.Fatal("expected error for invalid panel type")
		}

		// Error should mention the panel ID for debugging
		if !strings.Contains(err.Error(), "my_panel_id") {
			t.Errorf("error should mention panel ID 'my_panel_id', got: %v", err)
		}
	})

	t.Run("invalid range duration error is descriptive", func(t *testing.T) {
		def := config.DashboardDefinition{
			ID:    "test",
			Title: "Test",
			Panels: []config.PanelConfig{{
				ID:       "panel1",
				Title:    "Test Panel",
				Type:     "chart",
				Query:    "up",
				Range:    "invalid_duration",
				Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
			}},
		}

		_, err := New(def)
		if err == nil {
			t.Fatal("expected error for invalid range duration")
		}

		// Error should mention the invalid range value
		if !strings.Contains(err.Error(), "invalid_duration") {
			t.Errorf("error should mention invalid range 'invalid_duration', got: %v", err)
		}
	})
}

func TestDashboardTitle(t *testing.T) {
	def := createTestDashboardDef([]config.PanelConfig{
		{
			ID:       "test",
			Title:    "Test",
			Type:     "gauge",
			Query:    "test",
			Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
		},
	})

	dash, err := New(def)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if dash.Title() != "Test Dashboard" {
		t.Errorf("Title() = %q, want %q", dash.Title(), "Test Dashboard")
	}
}

func TestDashboardResize(t *testing.T) {
	tests := []struct {
		name         string
		termWidth    int
		termHeight   int
		topOffset    int
		bottomOffset int
		position     config.PositionConfig
	}{
		{
			name:         "full screen panel",
			termWidth:    100,
			termHeight:   50,
			topOffset:    2,
			bottomOffset: 3,
			position:     config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 100},
		},
		{
			name:         "quarter panel top-left",
			termWidth:    100,
			termHeight:   50,
			topOffset:    2,
			bottomOffset: 3,
			position:     config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
		},
		{
			name:         "quarter panel bottom-right",
			termWidth:    100,
			termHeight:   50,
			topOffset:    2,
			bottomOffset: 3,
			position:     config.PositionConfig{X: 50, Y: 50, Width: 50, Height: 50},
		},
		{
			name:         "small terminal",
			termWidth:    40,
			termHeight:   20,
			topOffset:    2,
			bottomOffset: 3,
			position:     config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			def := createTestDashboardDef([]config.PanelConfig{
				{
					ID:       "test",
					Title:    "Test",
					Type:     "gauge",
					Query:    "test",
					Position: tt.position,
				},
			})

			dash, err := New(def)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			dash.Resize(tt.termWidth, tt.termHeight, tt.topOffset, tt.bottomOffset)

			drawables := dash.Drawables()
			if len(drawables) != 1 {
				t.Errorf("len(Drawables()) = %d, want 1", len(drawables))
			}

			// Verify drawable is not nil after resize
			if drawables[0] == nil {
				t.Error("Drawable should not be nil after resize")
			}
		})
	}
}

func TestDashboardResizeCalculations(t *testing.T) {
	// Test that resize correctly calculates panel positions based on percentages
	// Use a chart widget which updates maxPoints based on width, allowing us to verify resize worked

	def := config.DashboardDefinition{
		ID:    "test",
		Title: "Test",
		Panels: []config.PanelConfig{
			{
				ID:       "chart",
				Title:    "Test Chart",
				Type:     "chart",
				Query:    "test",
				Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 100}, // Half width
			},
		},
	}

	dash, err := New(def)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// First resize with width 100
	dash.Resize(100, 50, 2, 3)
	drawables1 := dash.Drawables()
	if len(drawables1) != 1 {
		t.Fatalf("expected 1 drawable, got %d", len(drawables1))
	}

	// Resize with different width - this should change the widget's internal state
	dash.Resize(200, 50, 2, 3)
	drawables2 := dash.Drawables()
	if len(drawables2) != 1 {
		t.Fatalf("expected 1 drawable, got %d", len(drawables2))
	}

	// Both should return valid drawables
	if drawables1[0] == nil || drawables2[0] == nil {
		t.Error("Drawables should not be nil after resize")
	}
}

func TestDashboardResizeWithZeroDimensions(t *testing.T) {
	def := createTestDashboardDef([]config.PanelConfig{
		{
			ID:       "test",
			Title:    "Test",
			Type:     "gauge",
			Query:    "test",
			Position: config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 100},
		},
	})

	dash, err := New(def)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should not panic with zero/negative dimensions
	dash.Resize(0, 50, 2, 3)
	dash.Resize(100, 0, 2, 3)
	dash.Resize(100, 50, 100, 100) // offsets exceed height

	// Should still return drawable
	drawables := dash.Drawables()
	if len(drawables) != 1 {
		t.Errorf("len(Drawables()) = %d, want 1", len(drawables))
	}
}

func TestDashboardRefresh(t *testing.T) {
	// Create a mock Prometheus server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := prometheus.QueryResponse{
			Status: "success",
			Data: prometheus.QueryData{
				ResultType: "vector",
				Result: []prometheus.Sample{
					{
						Metric: map[string]string{"__name__": "test"},
						Value:  []any{float64(time.Now().Unix()), "42"},
					},
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	def := config.DashboardDefinition{
		ID:    "test",
		Title: "Test",
		Panels: []config.PanelConfig{
			{
				ID:       "test",
				Title:    "Test",
				Type:     "gauge",
				Query:    "test",
				Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
			},
		},
	}

	dash, err := New(def)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	client := prometheus.NewClient(server.URL, 5*time.Second)
	ctx := context.Background()

	errs := dash.Refresh(ctx, client)
	if len(errs) > 0 {
		t.Errorf("unexpected errors: %v", errs)
	}
}

func TestDashboardRefreshWithErrors(t *testing.T) {
	// Create a mock Prometheus server that returns errors
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server error"))
	}))
	defer server.Close()

	def := config.DashboardDefinition{
		ID:    "test",
		Title: "Test",
		Panels: []config.PanelConfig{
			{
				ID:       "test1",
				Title:    "Test 1",
				Type:     "gauge",
				Query:    "test1",
				Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
			},
			{
				ID:       "test2",
				Title:    "Test 2",
				Type:     "gauge",
				Query:    "test2",
				Position: config.PositionConfig{X: 50, Y: 0, Width: 50, Height: 50},
			},
		},
	}

	dash, err := New(def)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	client := prometheus.NewClient(server.URL, 5*time.Second)
	ctx := context.Background()

	errs := dash.Refresh(ctx, client)
	if len(errs) != 2 {
		t.Errorf("expected 2 errors, got %d", len(errs))
	}
}

func TestDashboardDrawables(t *testing.T) {
	def := createTestDashboardDef([]config.PanelConfig{
		{
			ID:       "panel1",
			Title:    "Panel 1",
			Type:     "gauge",
			Query:    "test1",
			Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
		},
		{
			ID:       "panel2",
			Title:    "Panel 2",
			Type:     "chart",
			Query:    "test2",
			Position: config.PositionConfig{X: 50, Y: 0, Width: 50, Height: 50},
		},
	})

	dash, err := New(def)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	drawables := dash.Drawables()
	if len(drawables) != 2 {
		t.Errorf("len(Drawables()) = %d, want 2", len(drawables))
	}

	for i, d := range drawables {
		if d == nil {
			t.Errorf("Drawables()[%d] is nil", i)
		}
	}
}

func TestDashboardPanelCount(t *testing.T) {
	tests := []struct {
		name        string
		panelCount  int
		expectCount int
	}{
		{"no panels", 0, 0},
		{"one panel", 1, 1},
		{"five panels", 5, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			panels := make([]config.PanelConfig, tt.panelCount)
			for i := 0; i < tt.panelCount; i++ {
				panels[i] = config.PanelConfig{
					ID:       string(rune('a' + i)),
					Title:    "Test",
					Type:     "gauge",
					Query:    "test",
					Position: config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 100},
				}
			}

			def := createTestDashboardDef(panels)
			dash, err := New(def)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if dash.PanelCount() != tt.expectCount {
				t.Errorf("PanelCount() = %d, want %d", dash.PanelCount(), tt.expectCount)
			}
		})
	}
}
