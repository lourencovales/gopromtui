package dashboard

import (
	"context"
	"fmt"
	"sync"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	ui "github.com/metaspartan/gotui"
)

// Dashboard manages a collection of panels
type Dashboard struct {
	title  string
	panels []*Panel
	mu     sync.RWMutex
}

// New creates a new dashboard from configuration
func New(cfg *config.Config) (*Dashboard, error) {
	d := &Dashboard{
		title:  cfg.Dashboard.Title,
		panels: make([]*Panel, 0, len(cfg.Panels)),
	}

	for _, panelCfg := range cfg.Panels {
		panel, err := NewPanel(panelCfg)
		if err != nil {
			return nil, fmt.Errorf("creating panel %s: %w", panelCfg.ID, err)
		}
		d.panels = append(d.panels, panel)
	}

	return d, nil
}

// Title returns the dashboard's title
func (d *Dashboard) Title() string {
	return d.title
}

// Refresh updates all panels concurrently
func (d *Dashboard) Refresh(ctx context.Context, client *prometheus.Client) []error {
	d.mu.Lock()
	panels := make([]*Panel, len(d.panels))
	copy(panels, d.panels)
	d.mu.Unlock()

	if len(panels) == 0 {
		return nil
	}

	var wg sync.WaitGroup
	errChan := make(chan error, len(panels))

	for _, panel := range panels {
		wg.Add(1)
		go func(p *Panel) {
			defer wg.Done()
			if err := p.Update(ctx, client); err != nil {
				errChan <- err
			}
		}(panel)
	}

	wg.Wait()
	close(errChan)

	var errs []error
	for err := range errChan {
		errs = append(errs, err)
	}

	return errs
}

// Drawables returns all panel drawables
func (d *Dashboard) Drawables() []ui.Drawable {
	d.mu.RLock()
	defer d.mu.RUnlock()

	drawables := make([]ui.Drawable, len(d.panels))
	for i, panel := range d.panels {
		drawables[i] = panel.Drawable()
	}
	return drawables
}

// Resize handles terminal resize events and recalculates panel positions
func (d *Dashboard) Resize(width, height int) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// reserve space for status bar (3 rows at bottom)
	usableHeight := height - 3

	for _, panel := range d.panels {
		x1 := int(float64(width) * panel.Position.X / 100)
		y1 := int(float64(usableHeight) * panel.Position.Y / 100)
		x2 := x1 + int(float64(width)*panel.Position.Width/100)
		y2 := y1 + int(float64(usableHeight)*panel.Position.Height/100)
		panel.Widget.SetRect(x1, y1, x2, y2)
	}
}

// PanelCount returns the number of panels
func (d *Dashboard) PanelCount() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.panels)
}
