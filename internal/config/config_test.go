package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSetDefaults(t *testing.T) {
	t.Run("prometheus timeout default", func(t *testing.T) {
		cfg := Config{}
		cfg.SetDefaults()
		if cfg.Prometheus.Timeout != 10*time.Second {
			t.Errorf("Prometheus.Timeout = %v, want %v", cfg.Prometheus.Timeout, 10*time.Second)
		}
	})

	t.Run("legacy config converted to dashboards", func(t *testing.T) {
		cfg := Config{
			Dashboard: DashboardConfig{
				Title:           "My Dashboard",
				RefreshInterval: 10 * time.Second,
			},
			Panels: []PanelConfig{
				{ID: "test", Title: "Test", Type: "gauge", Query: "test", Position: PositionConfig{X: 0, Y: 0, Width: 50, Height: 50}},
			},
		}
		cfg.SetDefaults()

		if len(cfg.Dashboards) != 1 {
			t.Fatalf("len(Dashboards) = %d, want 1", len(cfg.Dashboards))
		}
		if cfg.Dashboards[0].Title != "My Dashboard" {
			t.Errorf("Dashboards[0].Title = %q, want %q", cfg.Dashboards[0].Title, "My Dashboard")
		}
		if cfg.Dashboards[0].RefreshInterval != 10*time.Second {
			t.Errorf("Dashboards[0].RefreshInterval = %v, want %v", cfg.Dashboards[0].RefreshInterval, 10*time.Second)
		}
	})

	t.Run("legacy config with empty title gets default", func(t *testing.T) {
		cfg := Config{
			Panels: []PanelConfig{
				{ID: "test", Title: "Test", Type: "gauge", Query: "test", Position: PositionConfig{X: 0, Y: 0, Width: 50, Height: 50}},
			},
		}
		cfg.SetDefaults()

		if len(cfg.Dashboards) != 1 {
			t.Fatalf("len(Dashboards) = %d, want 1", len(cfg.Dashboards))
		}
		if cfg.Dashboards[0].Title != "Prometheus Dashboard" {
			t.Errorf("Dashboards[0].Title = %q, want %q", cfg.Dashboards[0].Title, "Prometheus Dashboard")
		}
		if cfg.Dashboards[0].RefreshInterval != 5*time.Second {
			t.Errorf("Dashboards[0].RefreshInterval = %v, want %v", cfg.Dashboards[0].RefreshInterval, 5*time.Second)
		}
	})

	t.Run("multi-dashboard config preserves values", func(t *testing.T) {
		cfg := Config{
			Dashboards: []DashboardDefinition{
				{ID: "dash1", Title: "Dashboard 1", RefreshInterval: 15 * time.Second},
				{ID: "dash2", Title: "Dashboard 2"},
			},
		}
		cfg.SetDefaults()

		if len(cfg.Dashboards) != 2 {
			t.Fatalf("len(Dashboards) = %d, want 2", len(cfg.Dashboards))
		}
		if cfg.Dashboards[0].RefreshInterval != 15*time.Second {
			t.Errorf("Dashboards[0].RefreshInterval = %v, want %v", cfg.Dashboards[0].RefreshInterval, 15*time.Second)
		}
		if cfg.Dashboards[1].RefreshInterval != 5*time.Second {
			t.Errorf("Dashboards[1].RefreshInterval = %v, want %v", cfg.Dashboards[1].RefreshInterval, 5*time.Second)
		}
	})

	t.Run("dashboard id defaults", func(t *testing.T) {
		cfg := Config{
			Dashboards: []DashboardDefinition{
				{Title: "No ID Dashboard"},
			},
		}
		cfg.SetDefaults()

		if cfg.Dashboards[0].ID != "dashboard_1" {
			t.Errorf("Dashboards[0].ID = %q, want %q", cfg.Dashboards[0].ID, "dashboard_1")
		}
	})
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		expectError bool
		validate    func(t *testing.T, cfg *Config)
	}{
		{
			name: "valid legacy config converted to dashboards",
			content: `
prometheus:
  url: http://localhost:9090
  timeout: 15s
dashboard:
  title: Test Dashboard
  refresh_interval: 10s
panels:
  - id: cpu
    title: CPU Usage
    type: gauge
    query: "100 - avg(rate(cpu_idle[5m])) * 100"
    position:
      x: 0
      y: 0
      width: 50
      height: 50
`,
			expectError: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.Prometheus.URL != "http://localhost:9090" {
					t.Errorf("Prometheus.URL = %v, want http://localhost:9090", cfg.Prometheus.URL)
				}
				if cfg.Prometheus.Timeout != 15*time.Second {
					t.Errorf("Prometheus.Timeout = %v, want 15s", cfg.Prometheus.Timeout)
				}
				// Legacy format should be converted to Dashboards array
				if len(cfg.Dashboards) != 1 {
					t.Fatalf("len(Dashboards) = %d, want 1 (legacy should convert)", len(cfg.Dashboards))
				}
				if cfg.Dashboards[0].Title != "Test Dashboard" {
					t.Errorf("Dashboards[0].Title = %v, want Test Dashboard", cfg.Dashboards[0].Title)
				}
				if cfg.Dashboards[0].RefreshInterval != 10*time.Second {
					t.Errorf("Dashboards[0].RefreshInterval = %v, want 10s", cfg.Dashboards[0].RefreshInterval)
				}
				if len(cfg.Dashboards[0].Panels) != 1 {
					t.Fatalf("len(Dashboards[0].Panels) = %d, want 1", len(cfg.Dashboards[0].Panels))
				}
				if cfg.Dashboards[0].Panels[0].ID != "cpu" {
					t.Errorf("Dashboards[0].Panels[0].ID = %v, want cpu", cfg.Dashboards[0].Panels[0].ID)
				}
			},
		},
		{
			name: "valid multi-dashboard config",
			content: `
prometheus:
  url: http://localhost:9090
dashboards:
  - id: system
    title: System Metrics
    refresh_interval: 5s
    panels:
      - id: cpu
        title: CPU
        type: gauge
        query: "cpu_usage"
        position: {x: 0, y: 0, width: 50, height: 50}
  - id: network
    title: Network Metrics
    refresh_interval: 10s
    panels:
      - id: rx
        title: RX
        type: chart
        query: "net_rx"
        position: {x: 0, y: 0, width: 100, height: 100}
`,
			expectError: false,
			validate: func(t *testing.T, cfg *Config) {
				if len(cfg.Dashboards) != 2 {
					t.Fatalf("len(Dashboards) = %d, want 2", len(cfg.Dashboards))
				}
				// First dashboard
				if cfg.Dashboards[0].ID != "system" {
					t.Errorf("Dashboards[0].ID = %v, want system", cfg.Dashboards[0].ID)
				}
				if cfg.Dashboards[0].Title != "System Metrics" {
					t.Errorf("Dashboards[0].Title = %v, want System Metrics", cfg.Dashboards[0].Title)
				}
				if cfg.Dashboards[0].RefreshInterval != 5*time.Second {
					t.Errorf("Dashboards[0].RefreshInterval = %v, want 5s", cfg.Dashboards[0].RefreshInterval)
				}
				// Second dashboard
				if cfg.Dashboards[1].ID != "network" {
					t.Errorf("Dashboards[1].ID = %v, want network", cfg.Dashboards[1].ID)
				}
				if cfg.Dashboards[1].RefreshInterval != 10*time.Second {
					t.Errorf("Dashboards[1].RefreshInterval = %v, want 10s", cfg.Dashboards[1].RefreshInterval)
				}
			},
		},
		{
			name: "missing prometheus url",
			content: `
dashboard:
  title: Test
panels:
  - id: test
    title: Test
    type: gauge
    query: "test"
    position:
      x: 0
      y: 0
      width: 50
      height: 50
`,
			expectError: true,
		},
		{
			name: "missing panels",
			content: `
prometheus:
  url: http://localhost:9090
dashboard:
  title: Test
`,
			expectError: true,
		},
		{
			name: "invalid panel type",
			content: `
prometheus:
  url: http://localhost:9090
panels:
  - id: test
    title: Test
    type: invalid
    query: "test"
    position:
      x: 0
      y: 0
      width: 50
      height: 50
`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp file
			tmpDir := t.TempDir()
			tmpFile := filepath.Join(tmpDir, "config.yaml")
			if err := os.WriteFile(tmpFile, []byte(tt.content), 0644); err != nil {
				t.Fatalf("failed to write temp file: %v", err)
			}

			cfg, err := Load(tmpFile)
			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.validate != nil {
				tt.validate(t, cfg)
			}
		})
	}
}

func TestValidatePositionPercentages(t *testing.T) {
	tests := []struct {
		name        string
		position    PositionConfig
		expectError bool
	}{
		{
			name:        "valid percentages",
			position:    PositionConfig{X: 0, Y: 0, Width: 50, Height: 50},
			expectError: false,
		},
		{
			name:        "full width and height",
			position:    PositionConfig{X: 0, Y: 0, Width: 100, Height: 100},
			expectError: false,
		},
		{
			name:        "positioned panel",
			position:    PositionConfig{X: 25, Y: 25, Width: 50, Height: 50},
			expectError: false,
		},
		{
			name:        "x too high",
			position:    PositionConfig{X: 101, Y: 0, Width: 50, Height: 50},
			expectError: true,
		},
		{
			name:        "negative x",
			position:    PositionConfig{X: -1, Y: 0, Width: 50, Height: 50},
			expectError: true,
		},
		{
			name:        "y too high",
			position:    PositionConfig{X: 0, Y: 101, Width: 50, Height: 50},
			expectError: true,
		},
		{
			name:        "width zero",
			position:    PositionConfig{X: 0, Y: 0, Width: 0, Height: 50},
			expectError: true,
		},
		{
			name:        "width too high",
			position:    PositionConfig{X: 0, Y: 0, Width: 101, Height: 50},
			expectError: true,
		},
		{
			name:        "height zero",
			position:    PositionConfig{X: 0, Y: 0, Width: 50, Height: 0},
			expectError: true,
		},
		{
			name:        "x + width exceeds 100",
			position:    PositionConfig{X: 60, Y: 0, Width: 50, Height: 50},
			expectError: true,
		},
		{
			name:        "y + height exceeds 100",
			position:    PositionConfig{X: 0, Y: 60, Width: 50, Height: 50},
			expectError: true,
		},
	}

	baseConfig := `
prometheus:
  url: http://localhost:9090
panels:
  - id: test
    title: Test
    type: gauge
    query: "test"
    position:
      x: %v
      y: %v
      width: %v
      height: %v
`

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := []byte(fmt.Sprintf(baseConfig,
				tt.position.X, tt.position.Y, tt.position.Width, tt.position.Height))

			tmpDir := t.TempDir()
			tmpFile := filepath.Join(tmpDir, "config.yaml")
			if err := os.WriteFile(tmpFile, content, 0644); err != nil {
				t.Fatalf("failed to write temp file: %v", err)
			}

			_, err := Load(tmpFile)
			if tt.expectError && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestLoadFileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(tmpFile, []byte("invalid: yaml: content:"), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	_, err := Load(tmpFile)
	if err == nil {
		t.Error("expected error for invalid YAML, got nil")
	}
}

func TestValidateDuplicatePanelIDs(t *testing.T) {
	content := `
prometheus:
  url: http://localhost:9090
panels:
  - id: same
    title: Panel 1
    type: gauge
    query: "test"
    position:
      x: 0
      y: 0
      width: 50
      height: 50
  - id: same
    title: Panel 2
    type: gauge
    query: "test"
    position:
      x: 50
      y: 0
      width: 50
      height: 50
`
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	_, err := Load(tmpFile)
	if err == nil {
		t.Error("expected error for duplicate panel IDs, got nil")
	}
}

func TestValidateMissingPanelQuery(t *testing.T) {
	content := `
prometheus:
  url: http://localhost:9090
panels:
  - id: test
    title: Test
    type: gauge
    position:
      x: 0
      y: 0
      width: 50
      height: 50
`
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	_, err := Load(tmpFile)
	if err == nil {
		t.Error("expected error for missing query, got nil")
	}
}
