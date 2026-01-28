package widgets

import (
	"strings"

	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	ui "github.com/metaspartan/gotui/v5"
)

// MetricWidget is the interface all metric widgets must implement
type MetricWidget interface {
	// UpdateData updates the widget with new Prometheus samples
	UpdateData(samples []prometheus.Sample)

	// SetRect sets the widget's position and dimensions
	SetRect(x1, y1, x2, y2 int)

	// Drawable returns the underlying gotui drawable
	Drawable() ui.Drawable
}

// Thresholds defines warning and critical thresholds for visual indicators
// Pointer types allow distinguishing between "not set" and "set to zero"
type Thresholds struct {
	Warning  *float64
	Critical *float64
}

// ThresholdColor returns the appropriate color based on the value and thresholds
func (t Thresholds) ThresholdColor(value float64) ui.Color {
	if t.Critical != nil && value >= *t.Critical {
		return ui.ColorRed
	}

	if t.Warning != nil && value >= *t.Warning {
		return ui.ColorYellow
	}

	return ui.ColorGreen
}

// ParseColor converts a color name string to ui.Color
func ParseColor(name string, defaultColor ui.Color) ui.Color {
	switch strings.ToLower(name) {
	case "red":
		return ui.ColorRed
	case "green":
		return ui.ColorGreen
	case "yellow":
		return ui.ColorYellow
	case "blue":
		return ui.ColorBlue
	case "magenta":
		return ui.ColorMagenta
	case "cyan":
		return ui.ColorLightCyan
	case "white":
		return ui.ColorWhite
	default:
		return defaultColor
	}
}
