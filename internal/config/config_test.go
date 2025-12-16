package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSetDefaults(t *testing.T) {
	tests := []struct {
		name     string
		input    Config
		expected Config
	}{
		{
			name:  "empty config gets defaults",
			input: Config{},
			expected: Config{
				Prometheus: PrometheusConfig{
					Timeout: 10 * time.Second,
				},
				Dashboard: DashboardConfig{
					Title:           "Prometheus Dashboard",
					RefreshInterval: 5 * time.Second,
				},
			},
		},
		{
			name: "existing values preserved",
			input: Config{
				Prometheus: PrometheusConfig{
					URL:     "http://localhost:9090",
					Timeout: 30 * time.Second,
				},
				Dashboard: DashboardConfig{
					Title:           "Custom Dashboard",
					RefreshInterval: 10 * time.Second,
				},
			},
			expected: Config{
				Prometheus: PrometheusConfig{
					URL:     "http://localhost:9090",
					Timeout: 30 * time.Second,
				},
				Dashboard: DashboardConfig{
					Title:           "Custom Dashboard",
					RefreshInterval: 10 * time.Second,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.input
			cfg.SetDefaults()

			if cfg.Prometheus.Timeout != tt.expected.Prometheus.Timeout {
				t.Errorf("Prometheus.Timeout = %v, want %v", cfg.Prometheus.Timeout, tt.expected.Prometheus.Timeout)
			}
			if cfg.Dashboard.Title != tt.expected.Dashboard.Title {
				t.Errorf("Dashboard.Title = %v, want %v", cfg.Dashboard.Title, tt.expected.Dashboard.Title)
			}
			if cfg.Dashboard.RefreshInterval != tt.expected.Dashboard.RefreshInterval {
				t.Errorf("Dashboard.RefreshInterval = %v, want %v", cfg.Dashboard.RefreshInterval, tt.expected.Dashboard.RefreshInterval)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		expectError bool
		validate    func(t *testing.T, cfg *Config)
	}{
		{
			name: "valid config",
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
				if cfg.Dashboard.Title != "Test Dashboard" {
					t.Errorf("Dashboard.Title = %v, want Test Dashboard", cfg.Dashboard.Title)
				}
				if len(cfg.Panels) != 1 {
					t.Errorf("len(Panels) = %d, want 1", len(cfg.Panels))
				}
				if cfg.Panels[0].ID != "cpu" {
					t.Errorf("Panels[0].ID = %v, want cpu", cfg.Panels[0].ID)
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
