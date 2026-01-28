package widgets

import (
	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	ui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
)

// Chart displays time-series data as a lien plot
type Chart struct {
	plot      *widgets.Plot
	maxPoints int
	title     string
}

// NewChart creates a new Chart widget
func NewChart(cfg config.PanelConfig) *Chart {
	p := widgets.NewPlot()
	p.Title = cfg.Title
	p.AxesColor = ui.ColorWhite

	if cfg.Color != "" {
		color := ParseColor(cfg.Color, ui.ColorLightCyan)
		p.LineColors = []ui.Color{color}
	} else {
		p.LineColors = []ui.Color{
			ui.ColorCyan,
			ui.ColorYellow,
			ui.ColorGreen,
			ui.ColorMagenta,
			ui.ColorBlue,
		}
	}

	p.Marker = widgets.MarkerBraille
	p.PlotType = widgets.LineChart
	p.ShowAxes = true

	return &Chart{
		plot:      p,
		maxPoints: 100, // reasonable default for time-series data
		title:     cfg.Title,
	}
}

// UpdateData updates the chart with the new Prometheus samples
func (c *Chart) UpdateData(samples []prometheus.Sample) {
	if len(samples) == 0 {
		c.plot.Data = nil
		return
	}

	data := make([][]float64, 0, len(samples))
	labels := make([]string, 0, len(samples))

	for _, sample := range samples {
		values, _, err := sample.GetRangeValues()
		if err != nil || len(values) == 0 {
			continue
		}

		// limit to maxPoints
		if len(values) > c.maxPoints {
			values = values[len(values)-c.maxPoints:]
		}

		data = append(data, values)

		// create label from metric labels
		label := sample.GetLabel("instance")
		if label == "" {
			label = sample.GetLabel("job")
		}
		labels = append(labels, label)
	}

	c.plot.Data = data
	if len(labels) > 0 {
		c.plot.DataLabels = labels
	}
}

// SetRect sets the widget's position and dimensions
func (c *Chart) SetRect(x1, y1, x2, y2 int) {
	c.plot.SetRect(x1, y1, x2, y2)
	c.maxPoints = x2 - x1 - 4
	if c.maxPoints < 10 {
		c.maxPoints = 10
	}
}

// Drawable returns the underlying gotui drawable
func (c *Chart) Drawable() ui.Drawable {
	return c.plot
}
