package widgets

import (
	"fmt"
	"math"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	ui "github.com/metaspartan/gotui"
	"github.com/metaspartan/gotui/widgets"
)

// Table displays multiple metrics in a tabular format
type Table struct {
	table   *widgets.Table
	columns []config.ColumnConfig
	headers []string
}

// NewTable creates a new Table widget
func NewTable(cfg config.PanelConfig) *Table {
	t := widgets.NewTable()
	t.Title = cfg.Title
	t.TextStyle = ui.NewStyle(ui.ColorWhite)
	t.RowSeparator = true
	t.FillRow = true
	t.TextAlignment = ui.AlignLeft

	// build header row from columns config
	headers := make([]string, 0, len(cfg.Columns))
	for _, col := range cfg.Columns {
		if col.Label != "" {
			headers = append(headers, col.Label)
		} else if col.Value {
			headers = append(headers, "Value")
		}
	}

	// set initial rows with just headers
	t.Rows = [][]string{headers}

	// style the header row differently
	t.RowStyles = map[int]ui.Style{
		0: ui.NewStyle(ui.ColorYellow, ui.ColorClear, ui.ModifierBold),
	}

	return &Table{
		table:   t,
		columns: cfg.Columns,
		headers: headers,
	}
}

// UpdateData updates the table with new Prometheus samples
func (t *Table) UpdateData(samples []prometheus.Sample) {
	// start with header row
	rows := [][]string{t.headers}

	for _, sample := range samples {
		row := make([]string, 0, len(t.columns))

		for _, col := range t.columns {
			if col.Label != "" {
				// extract label value from metric
				if val := sample.GetLabel(col.Label); val != "" {
					row = append(row, val)
				} else {
					row = append(row, "-")
				}
			} else if col.Value {
				// extract metric value
				val, _, err := sample.GetInstantValue()
				if err != nil {
					row = append(row, "error")
				} else if math.IsNaN(val) || math.IsInf(val, 0) {
					row = append(row, "N/A")
				} else {
					row = append(row, formatValue(val))
				}
			}
		}
		if len(row) > 0 {
			rows = append(rows, row)
		}
	}

	t.table.Rows = rows
}

// SetRect sets the widget's position and dimensions
func (t *Table) SetRect(x1, y1, x2, y2 int) {
	t.table.SetRect(x1, y1, x2, y2)
}

// Drawable returns the underlying gotui drawable
func (t *Table) Drawable() ui.Drawable {
	return t.table
}

// formatValue formats a metric value for display
func formatValue(val float64) string {
	// special handling for common status values
	if val == 1 {
		return "UP"
	}
	if val == 0 {
		return "DOWN"
	}

	// format based on magnitude
	absVal := math.Abs(val)
	switch {
	case absVal >= 1e9:
		return fmt.Sprintf("%.2fG", val/1e9)
	case absVal >= 1e6:
		return fmt.Sprintf("%.2fM", val/1e6)
	case absVal >= 1e3:
		return fmt.Sprintf("%.2fK", val/1e3)
	case absVal < 0.01 && absVal > 0:
		return fmt.Sprintf("%.4f", val)
	default:
		return fmt.Sprintf("%.2f", val)
	}
}
