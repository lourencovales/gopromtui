package config

import "time"

// Config represents the complete application configuration
type Config struct {
	Prometheus PrometheusConfig `yaml:"prometheus"`
	Dashboard  DashboardConfig  `yaml:"dashboard"`
	Panels     []PanelConfig    `yaml:"panels"`
}

// PrometheusConfig holds Prometheus server connection settings
type PrometheusConfig struct {
	URL     string        `yaml:"url"`
	Timeout time.Duration `yaml:"timeout"`
}

// DashboardConfig holds the dashboard display settings
type DashboardConfig struct {
	Title           string        `yaml:"title"`
	RefreshInterval time.Duration `yaml:"refresh_interval"`
}

// PanelConfig defines a single dashboard panel
type PanelConfig struct {
	ID         string           `yaml:"id"`
	Title      string           `yaml:"title"`
	Type       string           `yaml:"type"` // chard, gauge, table, sparkline
	Position   PositionConfig   `yaml:"position"`
	Query      string           `yaml:"query"`
	Unit       string           `yaml:"unit"`
	Range      string           `yaml:"range,omitempty"`
	Step       string           `yaml:"step,omitempty"`
	Thresholds *ThresholdConfig `yaml:"thresholds,omitempty"`
	Columns    []ColumnConfig   `yaml:"columns,omitempty"`
}

// PositionConfig defines panel position and dimensions as percentages (0-100)
type PositionConfig struct {
	X      float64 `yaml:"x"`      // percentage from left edge (0-100)
	Y      float64 `yaml:"y"`      // percentage from top edge (0-100)
	Width  float64 `yaml:"width"`  // percentage of terminal width (0-100)
	Height float64 `yaml:"height"` // percentage of terminal height (0-100)
}

// ThresholdConfig defines warnings and critical thresholds for gauges
type ThresholdConfig struct {
	Warning  float64 `yaml:"warning"`
	Critical float64 `yaml:"critical"`
}

// ColumnConfig defines table column configuration
type ColumnConfig struct {
	Label string `yaml:"label,omitempty"`
	Value bool   `yaml:"value,omitempty"`
}

// SetDefaults applies default values to the configuration
func (c *Config) SetDefaults() {
	if c.Prometheus.Timeout == 0 {
		c.Prometheus.Timeout = 10 * time.Second
	}

	if c.Dashboard.RefreshInterval == 0 {
		c.Dashboard.RefreshInterval = 5 * time.Second
	}

	if c.Dashboard.Title == "" {
		c.Dashboard.Title = "Prometheus Dashboard"
	}
}
