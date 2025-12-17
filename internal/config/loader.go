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

	if len(cfg.Dashboards) == 0 {
		return fmt.Errorf("at least one dashboard is required")
	}

	// Validate unique dashboard IDs
	seenDashIDs := make(map[string]bool)
	for i, dash := range cfg.Dashboards {
		if seenDashIDs[dash.ID] {
			return fmt.Errorf("dashboard %d: duplicate id %q", i, dash.ID)
		}
		seenDashIDs[dash.ID] = true

		if len(dash.Panels) == 0 {
			return fmt.Errorf("dashboard %s: at least one panel is required", dash.ID)
		}

		// Validate panels within this dashboard
		if err := validatePanels(dash.ID, dash.Panels); err != nil {
			return err
		}
	}

	return nil
}

func validatePanels(dashID string, panels []PanelConfig) error {
	validTypes := map[string]bool{
		"chart":     true,
		"gauge":     true,
		"table":     true,
		"sparkline": true,
	}

	seenIDs := make(map[string]bool)
	for i, p := range panels {
		if p.ID == "" {
			return fmt.Errorf("dashboard %s, panel %d: id is required", dashID, i)
		}

		if seenIDs[p.ID] {
			return fmt.Errorf("dashboard %s, panel %d: duplicate id %q", dashID, i, p.ID)
		}
		seenIDs[p.ID] = true

		if p.Query == "" {
			return fmt.Errorf("dashboard %s, panel %s: query is required", dashID, p.ID)
		}
		if !validTypes[p.Type] {
			return fmt.Errorf("dashboard %s, panel %s: invalid type %q", dashID, p.ID, p.Type)
		}

		// validate percentage positions (0-100 range)
		if p.Position.X < 0 || p.Position.X > 100 {
			return fmt.Errorf("dashboard %s, panel %s: x must be between 0 and 100", dashID, p.ID)
		}
		if p.Position.Y < 0 || p.Position.Y > 100 {
			return fmt.Errorf("dashboard %s, panel %s: y must be between 0 and 100", dashID, p.ID)
		}
		if p.Position.Width <= 0 || p.Position.Width > 100 {
			return fmt.Errorf("dashboard %s, panel %s: width must be between 0 and 100", dashID, p.ID)
		}
		if p.Position.Height <= 0 || p.Position.Height > 100 {
			return fmt.Errorf("dashboard %s, panel %s: height must be between 0 and 100", dashID, p.ID)
		}
		if p.Position.X+p.Position.Width > 100 {
			return fmt.Errorf("dashboard %s, panel %s: x + width exceeds 100%%", dashID, p.ID)
		}
		if p.Position.Y+p.Position.Height > 100 {
			return fmt.Errorf("dashboard %s, panel %s: y + height exceeds 100%%", dashID, p.ID)
		}
	}

	return nil
}
