package widgets

import (
	"fmt"
	"math"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	ui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
)

type Gauge struct {
	gauge      *widgets.Gauge
	unit       string
	thresholds Thresholds
}

// NewGauge creates a new Gauge widget
func NewGauge(cfg config.PanelConfig) *Gauge {
	g := widgets.NewGauge()
	g.Title = cfg.Title
	g.LabelStyle = ui.NewStyle(ui.ColorWhite)

	g.BarColor = ParseColor(cfg.Color, ui.ColorGreen)

	var thresh Thresholds
	if cfg.Thresholds != nil {
		thresh = Thresholds{
			Warning:  &cfg.Thresholds.Warning,
			Critical: &cfg.Thresholds.Critical,
		}
	}

	return &Gauge{
		gauge:      g,
		unit:       cfg.Unit,
		thresholds: thresh,
	}
}

// UpdateData updates the gauge with new Prometheus samples
func (g *Gauge) UpdateData(samples []prometheus.Sample) {
	if len(samples) == 0 {
		g.gauge.Percent = 0
		g.gauge.Label = "No data"
		return
	}

	value, _, err := samples[0].GetInstantValue()
	if err != nil {
		g.gauge.Percent = 0
		g.gauge.Label = "Error"
		return
	}

	// handle nan and inf
	if math.IsNaN(value) || math.IsInf(value, 0) {
		g.gauge.Percent = 0
		g.gauge.Label = "N/A"
		return
	}

	// store original value for label
	displayValue := value

	// set to 0-100 for % display
	if value < 0 {
		value = 0
	}
	if value > 100 {
		value = 100
	}

	g.gauge.Percent = int(value)
	g.gauge.Label = fmt.Sprintf("%.1f%s", displayValue, g.unit)
	g.gauge.BarColor = g.thresholds.ThresholdColor(displayValue)
}

// SetRect sets the widget's position and dimensions
func (g *Gauge) SetRect(x1, y1, x2, y2 int) {
	g.gauge.SetRect(x1, y1, x2, y2)
}

// Drawable returns the underlying gotui drawable
func (g *Gauge) Drawable() ui.Drawable {
	return g.gauge
}
