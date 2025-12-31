package widgets

import (
	"fmt"
	"strings"

	ui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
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
	width     int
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
	t.width = x2 - x1 - 2 // account for borders
	t.render()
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
	visibleLen := 0
	for i, tab := range t.tabs {
		if i == t.active {
			// highlight active tab with color
			label := fmt.Sprintf("[» %d:%s «](fg:cyan,mod:bold)", i+1, tab.Title)
			parts = append(parts, label)
			visibleLen += len(fmt.Sprintf("» %d:%s «", i+1, tab.Title))
		} else {
			label := fmt.Sprintf("  %d:%s  ", i+1, tab.Title)
			parts = append(parts, label)
			visibleLen += len(label)
		}
	}

	// add separators
	visibleLen += len(parts) - 1

	text := strings.Join(parts, "│")

	// center the text if we have width info
	if t.width > visibleLen {
		padding := (t.width - visibleLen) / 2
		text = strings.Repeat(" ", padding) + text
	}

	t.paragraph.Text = text
}
