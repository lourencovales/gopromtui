package widgets

import (
	"strings"
	"testing"
)

func TestTabBarRender(t *testing.T) {
	tb := NewTabBar()

	tabs := []TabInfo{
		{ID: "dash1", Title: "System Overview"},
		{ID: "dash2", Title: "Network"},
		{ID: "dash3", Title: "Services"},
	}

	tb.SetTabs(tabs)

	text := tb.paragraph.Text

	// Verify all dashboard titles appear in output
	for _, tab := range tabs {
		if !strings.Contains(text, tab.Title) {
			t.Errorf("TabBar text should contain title %q, got: %q", tab.Title, text)
		}
	}

	// Verify first tab (index 0) is active by default - should have styling markup
	if !strings.Contains(text, "[»") || !strings.Contains(text, "1:System Overview") {
		t.Errorf("First tab should be highlighted with styling, got: %q", text)
	}

	// Verify inactive tabs don't have the active styling
	if strings.Contains(text, "[» 2:") {
		t.Errorf("Second tab should not be highlighted initially, got: %q", text)
	}
}

func TestTabBarSetActive(t *testing.T) {
	tb := NewTabBar()
	tabs := []TabInfo{
		{ID: "dash1", Title: "First"},
		{ID: "dash2", Title: "Second"},
		{ID: "dash3", Title: "Third"},
	}
	tb.SetTabs(tabs)

	// Switch to second tab
	tb.SetActive(1)
	text := tb.paragraph.Text

	// Verify second tab is now active
	if !strings.Contains(text, "[» 2:Second «]") {
		t.Errorf("Second tab should be highlighted after SetActive(1), got: %q", text)
	}

	// Verify first tab is no longer active (should not have [» prefix)
	if strings.Contains(text, "[» 1:") {
		t.Errorf("First tab should not be highlighted after SetActive(1), got: %q", text)
	}

	// Switch to third tab
	tb.SetActive(2)
	text = tb.paragraph.Text

	if !strings.Contains(text, "[» 3:Third «]") {
		t.Errorf("Third tab should be highlighted after SetActive(2), got: %q", text)
	}
}

func TestTabBarSetActiveOutOfBounds(t *testing.T) {
	tb := NewTabBar()
	tabs := []TabInfo{
		{ID: "dash1", Title: "First"},
		{ID: "dash2", Title: "Second"},
	}
	tb.SetTabs(tabs)

	// Try to set active to out-of-bounds index
	tb.SetActive(5)

	// Should remain at index 0 (no change)
	if tb.active != 0 {
		t.Errorf("SetActive with out-of-bounds index should not change active, got active=%d", tb.active)
	}

	// Try negative index
	tb.SetActive(-1)
	if tb.active != 0 {
		t.Errorf("SetActive with negative index should not change active, got active=%d", tb.active)
	}
}

func TestTabBarEmptyTabs(t *testing.T) {
	tb := NewTabBar()
	tb.SetTabs([]TabInfo{})

	if tb.paragraph.Text != "" {
		t.Errorf("Empty tabs should result in empty text, got: %q", tb.paragraph.Text)
	}
}

func TestTabBarSingleTab(t *testing.T) {
	tb := NewTabBar()
	tabs := []TabInfo{
		{ID: "only", Title: "Only Dashboard"},
	}
	tb.SetTabs(tabs)

	text := tb.paragraph.Text

	// Single tab should still be rendered and highlighted
	if !strings.Contains(text, "Only Dashboard") {
		t.Errorf("Single tab title should appear, got: %q", text)
	}

	if !strings.Contains(text, "[» 1:Only Dashboard «]") {
		t.Errorf("Single tab should be highlighted, got: %q", text)
	}

	// Should not contain separator since there's only one tab
	if strings.Contains(text, "│") {
		t.Errorf("Single tab should not have separator, got: %q", text)
	}
}

func TestTabBarCentering(t *testing.T) {
	tb := NewTabBar()
	tabs := []TabInfo{
		{ID: "dash1", Title: "Test"},
	}
	tb.SetTabs(tabs)

	// Set a wide width to trigger centering
	tb.SetRect(0, 0, 100, 3)
	text := tb.paragraph.Text

	// With centering, text should start with spaces
	if !strings.HasPrefix(text, " ") {
		t.Errorf("Centered text should have leading spaces for wide terminals, got: %q", text)
	}
}

func TestTabBarSetRectUpdatesRender(t *testing.T) {
	tb := NewTabBar()
	tabs := []TabInfo{
		{ID: "dash1", Title: "Dashboard"},
	}
	tb.SetTabs(tabs)

	// Get text before SetRect
	textBefore := tb.paragraph.Text

	// SetRect with wide width should re-render with centering
	tb.SetRect(0, 0, 200, 3)
	textAfter := tb.paragraph.Text

	// Width should be stored
	expectedWidth := 200 - 2 // subtract borders
	if tb.width != expectedWidth {
		t.Errorf("width = %d, want %d", tb.width, expectedWidth)
	}

	// Text should be different due to centering
	if textBefore == textAfter {
		t.Error("SetRect should trigger re-render with different padding")
	}
}
