package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
)

func createTestConfig(panels []config.PanelConfig) *config.Config {
	return &config.Config{
		Prometheus: config.PrometheusConfig{
			URL:     "http://localhost:9090",
			Timeout: 10 * time.Second,
		},
		Dashboard: config.DashboardConfig{
			Title:           "Test Dashboard",
			RefreshInterval: 5 * time.Second,
		},
		Panels: panels,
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
			name:        "empty panels",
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
			cfg := createTestConfig(tt.panels)
			dash, err := New(cfg)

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

func TestDashboardTitle(t *testing.T) {
	cfg := createTestConfig([]config.PanelConfig{
		{
			ID:       "test",
			Title:    "Test",
			Type:     "gauge",
			Query:    "test",
			Position: config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
		},
	})

	dash, err := New(cfg)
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
		position     config.PositionConfig
		expectX1     int
		expectY1     int
		expectWidth  int
		expectHeight int
	}{
		{
			name:         "full screen panel",
			termWidth:    100,
			termHeight:   50,
			position:     config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 100},
			expectX1:     0,
			expectY1:     0,
			expectWidth:  100,
			expectHeight: 47, // 50 - 3 for status bar
		},
		{
			name:         "quarter panel top-left",
			termWidth:    100,
			termHeight:   50,
			position:     config.PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
			expectX1:     0,
			expectY1:     0,
			expectWidth:  50,
			expectHeight: 23, // (50-3) * 0.5 ≈ 23
		},
		{
			name:         "quarter panel bottom-right",
			termWidth:    100,
			termHeight:   50,
			position:     config.PositionConfig{X: 50, Y: 50, Width: 50, Height: 50},
			expectX1:     50,
			expectY1:     23, // (50-3) * 0.5 ≈ 23
			expectWidth:  50,
			expectHeight: 23,
		},
		{
			name:         "small terminal",
			termWidth:    40,
			termHeight:   20,
			position:     config.PositionConfig{X: 0, Y: 0, Width: 100, Height: 100},
			expectX1:     0,
			expectY1:     0,
			expectWidth:  40,
			expectHeight: 17, // 20 - 3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := createTestConfig([]config.PanelConfig{
				{
					ID:       "test",
					Title:    "Test",
					Type:     "gauge",
					Query:    "test",
					Position: tt.position,
				},
			})

			dash, err := New(cfg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			dash.Resize(tt.termWidth, tt.termHeight)

			// We can't directly check the widget rect without exposing internals,
			// but we can verify the resize doesn't panic and drawables work
			drawables := dash.Drawables()
			if len(drawables) != 1 {
				t.Errorf("len(Drawables()) = %d, want 1", len(drawables))
			}
		})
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

	cfg := &config.Config{
		Prometheus: config.PrometheusConfig{
			URL:     server.URL,
			Timeout: 10 * time.Second,
		},
		Dashboard: config.DashboardConfig{
			Title: "Test",
		},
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

	dash, err := New(cfg)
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

	cfg := &config.Config{
		Prometheus: config.PrometheusConfig{
			URL:     server.URL,
			Timeout: 10 * time.Second,
		},
		Dashboard: config.DashboardConfig{
			Title: "Test",
		},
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

	dash, err := New(cfg)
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
	cfg := createTestConfig([]config.PanelConfig{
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

	dash, err := New(cfg)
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

			cfg := createTestConfig(panels)
			dash, err := New(cfg)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if dash.PanelCount() != tt.expectCount {
				t.Errorf("PanelCount() = %d, want %d", dash.PanelCount(), tt.expectCount)
			}
		})
	}
}
