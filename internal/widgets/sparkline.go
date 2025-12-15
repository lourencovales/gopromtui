package widgets

import (
	"fmt"
	"math"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	ui "github.com/metaspartan/gotui"
	"github.com/metaspartan/gotui/widgets"
)

type Sparkline struct {
	sparkline *widgets.Sparkline
	group     *widgets.SparklineGroup
	maxPoints int
	title     string
}

// NewSparkline creates a new Sparkline widget
func NewSparkline(cfg config.PanelConfig) *Sparkline {
	sl := widgets.NewSparkline()
	sl.Title = cfg.Title
	sl.LineColor = ui.ColorCyan
	sl.TitleStyle = ui.NewStyle(ui.ColorWhite)

	slg := widgets.NewSparklineGroup(sl)
	slg.Title = cfg.Title

	maxPoints := cfg.Position.Width - 2
	if maxPoints < 10 {
		maxPoints = 10
	}

	return &Sparkline{
		sparkline: sl,
		group:     slg,
		maxPoints: maxPoints,
		title:     cfg.Title,
	}
}

// UpdateData updates the sparkline with new Prometheus samples
func (s *Sparkline) UpdateData(samples []prometheus.Sample) {
	if len(samples) == 0 {
		s.sparkline.Data = nil
		s.sparkline.Title = s.title + " (no data)"
		return
	}

	values, _, err := samples[0].GetRangeValues()
	if err != nil || len(values) == 0 {
		s.sparkline.Data = nil
		s.sparkline.Title = s.title + " (error)"
		return
	}

	// filter out Nan and Inf values
	filtered := make([]float64, 0, len(values))
	for _, v := range values {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			filtered = append(filtered, v)
		}
	}
	values = filtered

	// limit to maxPoints
	if len(values) > s.maxPoints {
		values = values[len(values)-s.maxPoints:]
	}

	s.sparkline.Data = values

	// show current value in title
	if len(values) > 0 {
		current := values[len(values)-1]
		s.sparkline.Title = fmt.Sprintf("%s: %.2f", s.title, current)
	}
}

// SetRect sets the widget's position and dimensions
func (s *Sparkline) SetRect(x1, y1, x2, y2 int) {
	s.group.SetRect(x1, y1, x2, y2)
	s.maxPoints = x2 - x1 - 2
	if s.maxPoints < 10 {
		s.maxPoints = 10
	}
}

// Drawable returns the underlying gotui drawable
func (s *Sparkline) Drawable() ui.Drawable {
	return s.group
}
