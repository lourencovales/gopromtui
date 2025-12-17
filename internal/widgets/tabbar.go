package widgets

import (
	"fmt"
	"strings"

	ui "github.com/metaspartan/gotui"
	"github.com/metaspartan/gotui/widgets"
)

// TabInfo contains information about a tab
type TabInfo struct {
	ID    string
	Title string
}

// TabBar displays a horizontal tab bar for switching between dashboards
type TabBar struct {
	paragraph *widgets.Paragraph
	tabs      []TabInfo
	active    int
}

// NewTabBar creates a new TabBar widget
func NewTabBar() *TabBar {
	p := widgets.NewParagraph()
	p.Border = true
	p.BorderStyle = ui.NewStyle(ui.ColorCyan)
	p.TextStyle = ui.NewStyle(ui.ColorWhite)

	return &TabBar{
		paragraph: p,
		tabs:      []TabInfo{},
		active:    0,
	}
}

// SetTabs sets the available tabs
func (t *TabBar) SetTabs(tabs []TabInfo) {
	t.tabs = tabs
	t.render()
}

// SetActive sets the active tab index
func (t *TabBar) SetActive(index int) {
	if index >= 0 && index < len(t.tabs) {
		t.active = index
		t.render()
	}
}

// SetRect sets the widget's position and dimensions
func (t *TabBar) SetRect(x1, y1, x2, y2 int) {
	t.paragraph.SetRect(x1, y1, x2, y2)
}

// Drawable returns the underlying gotui drawable
func (t *TabBar) Drawable() ui.Drawable {
	return t.paragraph
}

// render updates the paragraph text based on current tabs and selection
func (t *TabBar) render() {
	if len(t.tabs) == 0 {
		t.paragraph.Text = ""
		return
	}

	var parts []string
	for i, tab := range t.tabs {
		label := fmt.Sprintf(" %d:%s ", i+1, tab.Title)
		if i == t.active {
			// Highlight active tab with brackets
			label = fmt.Sprintf("[%d:%s]", i+1, tab.Title)
		}
		parts = append(parts, label)
	}

	t.paragraph.Text = strings.Join(parts, " │ ")
}
