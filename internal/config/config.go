package config

import "time"

type Config struct {
	Prometheus PrometheusConfig `yaml:"prometheus"`
	Dashboard  DashboardConfig  `yaml:"dashboard"`
	Panels     []PanelConfig    `yaml:"panels"`
}

type PrometheusConfig struct {
	URL     string        `yaml:"url"`
	Timeout time.Duration `yaml:"timeout"`
}

type DashboardConfig struct {
	Title           string        `yaml:"title"`
	RefreshInterval time.Duration `yaml:"refresh_interval"`
}

type PanelConfig struct {
	ID         string           `yaml:"id"`
	Title      string           `yaml:"title"`
	Type       string           `yaml:"type"` // chard, gauge, table, sparkline
	Position   PositionConfig   `yaml:"position"`
	Query      string           `yaml:"query"`
	Unit       string           `yaml:"unit"`
	Range      string           `yaml:"range,omitempty"`
	Step       string           `yaml"step,omitempty"`
	Thresholds *ThresholdConfig `yaml:"thresholds,omitempty"`
	Columns    []ColumnConfig   `yaml:"columns,omitempty"`
}

type PositionConfig struct {
	X      int `yaml:"x"`
	Y      int `yaml:"y"`
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

type ThresholdConfig struct {
	Warning  float64 `yaml:"warning"`
	Critical float64 `yaml:"critical"`
}

type ColumnConfig struct {
	Label string `yaml:"label,omitempty"`
	Value bool   `yaml:"value,omitempty"`
}
