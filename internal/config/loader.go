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

		if sendIDs[p.ID] {
			return fmt.Errorf("panel %d: duplicate id %q", i, p.ID)
		}
		sendIDs[p.ID] = true

		if p.Query == "" {
			return fmt.Errorf("panel %s: query is required", p.ID)
		}
		if !validTypes[p.Type] {
			return fmt.Errorf("panel %s: invalid type %q", p.ID, p.Type)
		}

		// validate percentage positions (0-100 range)
		if p.Position.X < 0 || p.Position.X > 100 {
			return fmt.Errorf("panel %s: x must be between 0 and 100", p.ID)
		}
		if p.Position.Y < 0 || p.Position.Y > 100 {
			return fmt.Errorf("panel %s: y must be between 0 and 100", p.ID)
		}
		if p.Position.Width <= 0 || p.Position.Width > 100 {
			return fmt.Errorf("panel %s: width must be between 0 and 100", p.ID)
		}
		if p.Position.Height <= 0 || p.Position.Height > 100 {
			return fmt.Errorf("panel %s: height must be between 0 and 100", p.ID)
		}
		if p.Position.X+p.Position.Width > 100 {
			return fmt.Errorf("panel %s: x + width exceeds 100%%", p.ID)
		}
		if p.Position.Y+p.Position.Height > 100 {
			return fmt.Errorf("panel %s: y + height exceeds 100%%", p.ID)
		}
	}

	return nil
}
