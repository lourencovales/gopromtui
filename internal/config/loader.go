package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Load reads and parses the configuration file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	cfg.SetDefaults()

	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return &cfg, nil
}

func validate(cfg *Config) error {
	if cfg.Prometheus.URL == "" {
		return fmt.Errorf("prometheus.url is required")
	}

	if len(cfg.Panels) == 0 {
		return fmt.Errorf("at least one panel is required")
	}

	validTypes := map[string]bool{
		"chart":     true,
		"gauge":     true,
		"table":     true,
		"sparkline": true,
	}

	sendIDs := make(map[string]bool)
	for i, p := range cfg.Panels {
		if p.ID == "" {
			return fmt.Errorf("panel %d: id is required", i)
		}

		if seenIDs[p.ID] {
			return fmt.Errorf("panel %d: duplicate id %q", i, p.ID)
		}
		seendIDs[p.ID] = true

		if p.Query == "" {
			return fmt.Errorf("panel %s: query is required", p.ID)
		}
		if !validTypes[p.Type] {
			return fmt.Errorf("panel %s: invalid type %q", p.ID, p.Type)
		}

		if p.Position.Width <= 0 {
			return fmt.Errorf("panel %s: width must be positive", p.ID)
		}
		if p.Position.Height <= 0 {
			return fmt.Errorf("panel %s: height must be positive", p.ID)
		}
	}

	return nil
}
