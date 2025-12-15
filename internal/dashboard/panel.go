package dashboard

import (
	"context"
	"fmt"
	"time"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	"git.assilvestrar.club/lourenco/gopromtui/internal/widgets"
	ui "github.com/metaspartan/gotui"
)

// PanelType represents the type of panel
type PanelType int

const (
	PanelTypeChart PanelType = iota
	PanelTypeGauge
	PanelTypeTable
	PanelTypeSparkline
)

// Panel represents a single dashboard panel
type Panel struct {
	ID       string
	Title    string
	Type     PanelType
	Query    string
	Range    time.Duration
	Step     time.Duration
	Position config.PositionConfig
	Widget   widgets.MetricWidget
}

// NewPanel creates a new panel from configuration
func NewPanel(cfg config.PanelConfig) (*Panel, error) {
	p := &Panel{
		ID:       cfg.ID,
		Title:    cfg.Title,
		Query:    cfg.Query,
		Position: cfg.Position,
	}

	// parse range duration with defaults
	if cfg.Range != "" {
		d, err := time.ParseDuration(cfg.Range)
		if err != nil {
			return nil, fmt.Errorf("invalid range %q: %w", cfg.Range, err)
		}
		p.Range = d
	} else {
		p.Range = time.Hour // default to 1h
	}

	// parse step duration with defaults
	if cfg.Step != "" {
		d, err := time.ParseDuration(cfg.Step)
		if err != nil {
			return nil, fmt.Errorf("invalid step %q: %w", cfg.Step, err)
		}
		p.Step = d
	} else {
		p.Step = 15 * time.Second // default to 15s
	}

	// create appropriate widget based on type
	switch cfg.Type {
	case "chart":
		p.Type = PanelTypeChart
		p.Widget = widgets.NewChart(cfg)
	case "gauge":
		p.Type = PanelTypeGauge
		p.Widget = widgets.NewGauge(cfg)
	case "table":
		p.Type = PanelTypeTable
		p.Widget = widgets.NewTable(cfg)
	case "sparkline":
		p.Type = PanelTypeSparkline
		p.Widget = widgets.NewSparkline(cfg)
	default:
		return nil, fmt.Errorf("unknown panel type: %s", cfg.Type)
	}

	// set initial widget position
	p.Widget.SetRect(
		cfg.Position.X,
		cfg.Position.Y,
		cfg.Position.X+cfg.Position.Width,
		cfg.Position.Y+cfg.Position.Height,
	)

	return p, nil
}

// Update fetches new data from Prometheus and updates the widget
func (p *Panel) Update(ctx context.Context, client *prometheus.Client) error {
	var resp *prometheus.QueryResponse
	var err error

	// use range query for charts and sparklines, instant for others
	switch p.Type {
	case PanelTypeChart, PanelTypeSparkline:
		end := time.Now()
		start := end.Add(-p.Range)
		resp, err = client.QueryRange(ctx, p.Query, start, end, p.Step)
	default:
		resp, err = client.Query(ctx, p.Query)
	}

	if err != nil {
		return fmt.Errorf("querying prometheus for panel %s: %w", p.ID, err)
	}

	p.Widget.UpdateData(resp.Data.Result)
	return nil
}

// Drawable returns the widget's drawable interface
func (p *Panel) Drawable() ui.Drawable {
	return p.Widget.Drawable()
}

// SetRect updates the panel's position
func (p *Panel) SetRect(x1, y1, x2, y2 int) {
	p.Widget.SetRect(x1, y1, x2, y2)
	p.Position.X = x1
	p.Position.Y = y1
	p.Position.Width = x2 - x1
	p.Position.Height = y2 - y1
}
