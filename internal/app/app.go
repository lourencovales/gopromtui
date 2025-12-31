package app

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/dashboard"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	appwidgets "git.assilvestrar.club/lourenco/gopromtui/internal/widgets"
	ui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
)

const (
	tabBarHeight    = 3 // Tab bar takes 3 rows at top
	statusBarHeight = 3 // Status bar takes 3 rows at bottom
)

// App represents the main application
type App struct {
	mu          sync.RWMutex
	config      *config.Config
	client      *prometheus.Client
	dashboards  []*dashboard.Dashboard
	activeIndex int
	tabBar      *appwidgets.TabBar
	ticker      *time.Ticker
	quit        chan struct{}
	stopOnce    sync.Once
	status      string
	lastError   string
	debug       bool
	debugMu     sync.Mutex // protects debugLogs
	debugLogs   []string
}

// New creates a new application instance
func New(cfg *config.Config, debug bool) (*App, error) {
	client := prometheus.NewClient(cfg.Prometheus.URL, cfg.Prometheus.Timeout)

	// Create all dashboards
	dashboards := make([]*dashboard.Dashboard, 0, len(cfg.Dashboards))
	tabInfos := make([]appwidgets.TabInfo, 0, len(cfg.Dashboards))

	for _, def := range cfg.Dashboards {
		dash, err := dashboard.New(def)
		if err != nil {
			return nil, fmt.Errorf("creating dashboard %s: %w", def.ID, err)
		}
		dashboards = append(dashboards, dash)
		tabInfos = append(tabInfos, appwidgets.TabInfo{
			ID:    def.ID,
			Title: def.Title,
		})
	}

	// we need at least one dashboard
	if len(dashboards) == 0 {
		return nil, fmt.Errorf("at least one dashboard is required")
	}

	// Create tab bar
	tabBar := appwidgets.NewTabBar()
	tabBar.SetTabs(tabInfos)
	tabBar.SetActive(0)

	app := &App{
		config:      cfg,
		client:      client,
		dashboards:  dashboards,
		activeIndex: 0,
		tabBar:      tabBar,
		quit:        make(chan struct{}),
		status:      "Initializing...",
		debug:       debug,
		debugLogs:   make([]string, 0),
	}

	// setup debug logging
	if debug {
		app.logDebug("Debug mode enabled")
		app.logDebug("Prometheus URL: %s", cfg.Prometheus.URL)
		app.logDebug("Dashboard count: %d", len(cfg.Dashboards))
	}

	return app, nil
}

// activeDashboard returns the currently active dashboard
func (a *App) activeDashboard() *dashboard.Dashboard {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.activeIndex < 0 || a.activeIndex >= len(a.dashboards) {
		return a.dashboards[0] // fallback to first dashboard
	}
	return a.dashboards[a.activeIndex]
}

// activeRefreshInterval returns the refresh interval for the active dashboard
func (a *App) activeRefreshInterval() time.Duration {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.activeIndex < 0 || a.activeIndex >= len(a.config.Dashboards) {
		return 5 * time.Second // safe default
	}
	return a.config.Dashboards[a.activeIndex].RefreshInterval
}

// getActiveIndex is a helper to safely get an index
func (a *App) getActiveIndex() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.activeIndex
}

// getDashboardCount is a helper to safely get dasbhoard count
func (a *App) getDashboardCount() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.dashboards)
}

// getActiveIndexAndCount atomically gets both values to avoid race conditions
func (a *App) getActiveIndexAndCount() (int, int) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.activeIndex, len(a.dashboards)
}

// setStatus is a helper to safely set status
func (a *App) setStatus(status string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.status = status
}

// setError is a helper to safely set an error
func (a *App) setError(err string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastError = err
}

// getStatusInfo is a helper to safely read status for rendering
func (a *App) getStatusInfo() (status, lastError, dashTitle string, activeIdx, dashCount, panelCount int) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	dash := a.activeDashboardUnsafe()
	return a.status, a.lastError, dash.Title(), a.activeIndex, len(a.dashboards), dash.PanelCount()
}

func (a *App) activeDashboardUnsafe() *dashboard.Dashboard {
	// this is unsafe -- caller must hold the lock
	if a.activeIndex < 0 || a.activeIndex >= len(a.dashboards) {
		return a.dashboards[0]
	}
	return a.dashboards[a.activeIndex]
}

const maxDebugLogs = 1000 // cap debug log growth

// logDebug logs a message if debug mode is enabled
func (a *App) logDebug(format string, args ...any) {
	if !a.debug {
		return
	}
	msg := fmt.Sprintf("[DEBUG] %s %s", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
	a.debugMu.Lock()
	if len(a.debugLogs) >= maxDebugLogs {
		// drop oldest logs when at capacity
		a.debugLogs = a.debugLogs[len(a.debugLogs)-maxDebugLogs/2:]
	}
	a.debugLogs = append(a.debugLogs, msg)
	a.debugMu.Unlock()
}

// logError logs an error if debug mode is enabled
func (a *App) logError(err error, context string) {
	if !a.debug {
		return
	}
	msg := fmt.Sprintf("[ERROR] %s [%s]: %v", time.Now().Format("15:04:05.000"), context, err)
	a.debugMu.Lock()
	if len(a.debugLogs) >= maxDebugLogs {
		// drop oldest logs when at capacity
		a.debugLogs = a.debugLogs[len(a.debugLogs)-maxDebugLogs/2:]
	}
	a.debugLogs = append(a.debugLogs, msg)
	a.debugMu.Unlock()
}

// dumpDebugLogs prints all collected debug logs to stderr
func (a *App) dumpDebugLogs() {
	if !a.debug {
		return
	}
	a.debugMu.Lock()
	logs := make([]string, len(a.debugLogs))
	copy(logs, a.debugLogs)
	a.debugMu.Unlock()

	if len(logs) > 0 {
		fmt.Fprintln(os.Stderr, "\n=== LOGS ===")
		for _, msg := range logs {
			fmt.Fprintln(os.Stderr, msg)
		}
		fmt.Fprintln(os.Stderr, "=== ===")
	}
}

// Run starts the application
func (a *App) Run() error {
	a.logDebug("Starting application")
	defer a.dumpDebugLogs()

	// initialize gotui
	if err := ui.Init(); err != nil {
		a.logError(err, "gotui init")
		return fmt.Errorf("initializing gotui: %w", err)
	}
	defer ui.Close()

	// set initial positions based on terminal size
	termWidth, termHeight := ui.TerminalDimensions()
	a.tabBar.SetRect(0, 0, termWidth, tabBarHeight)
	a.activeDashboard().Resize(termWidth, termHeight, tabBarHeight, statusBarHeight)

	// check Prometheus connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := a.client.Health(ctx); err != nil {
		a.logError(err, "prometheus health check")
		a.status = fmt.Sprintf("Prometheus: %v", err)
	} else {
		a.logDebug("Successfully connected to Prometheus")
		a.status = "Connected to Prometheus"
	}
	cancel()

	// initial refresh
	a.refresh()

	// start refresh ticker with active dashboard's interval
	a.ticker = time.NewTicker(a.activeRefreshInterval())
	defer a.ticker.Stop()

	// enter event loop
	return a.eventLoop()
}

func (a *App) eventLoop() error {
	uiEvents := ui.PollEvents()

	for {
		select {
		case e := <-uiEvents:
			switch e.ID {
			case "q", "<C-c>", "<Escape>":
				return nil
			case "r", "R":
				a.setStatus("Refreshing...")
				a.render()
				a.refresh()
			case "?", "h", "H":
				a.showHelp()
			case "<Resize>":
				if payload, ok := e.Payload.(ui.Resize); ok {
					a.tabBar.SetRect(0, 0, payload.Width, tabBarHeight)
					a.activeDashboard().Resize(payload.Width, payload.Height, tabBarHeight, statusBarHeight)
					a.render()
				}
			// Tab switching
			case "<Tab>":
				idx, count := a.getActiveIndexAndCount()
				if count > 0 {
					a.switchDashboard((idx + 1) % count)
				}
			case "<BackTab>": // Shift+Tab
				idx, count := a.getActiveIndexAndCount()
				if count > 0 {
					a.switchDashboard((idx - 1 + count) % count)
				}
			case "<Left>":
				idx, count := a.getActiveIndexAndCount()
				if count > 0 {
					a.switchDashboard((idx - 1 + count) % count)
				}
			case "<Right>":
				idx, count := a.getActiveIndexAndCount()
				if count > 0 {
					a.switchDashboard((idx + 1) % count)
				}
			case "1", "2", "3", "4", "5", "6", "7", "8", "9":
				targetIdx := int(e.ID[0] - '1') // '1' -> 0, '2' -> 1, etc.
				count := a.getDashboardCount()
				if targetIdx < count {
					a.switchDashboard(targetIdx)
				} else {
					a.setStatus(fmt.Sprintf("only %d dashboard(s) available", count))
					a.render()
				}
			}
		case <-a.ticker.C:
			a.refresh()
		case <-a.quit:
			return nil
		}
	}
}

func (a *App) switchDashboard(index int) {
	a.mu.Lock()

	if index == a.activeIndex || index < 0 || index >= len(a.dashboards) {
		a.mu.Unlock()
		return
	}

	a.activeIndex = index
	targetDashboard := a.dashboards[index]
	refreshInterval := a.config.Dashboards[index].RefreshInterval
	dashTitle := targetDashboard.Title()

	a.mu.Unlock()

	a.tabBar.SetActive(index)

	// Resize the newly active dashboard
	termWidth, termHeight := ui.TerminalDimensions()
	targetDashboard.Resize(termWidth, termHeight, tabBarHeight, statusBarHeight)

	// Reset ticker to new dashboard's interval
	a.ticker.Reset(refreshInterval)

	// Update status and render
	a.setStatus(fmt.Sprintf("Switched to: %s", dashTitle))
	a.render()

	// Trigger refresh for new dashboard
	go a.refreshDashboard(targetDashboard)
}

func (a *App) refreshDashboard(dash *dashboard.Dashboard) {
	a.logDebug("Refreshing dashboard...")

	ctx, cancel := context.WithTimeout(context.Background(), a.config.Prometheus.Timeout)
	defer cancel()

	errs := dash.Refresh(ctx, a.client)

	a.mu.Lock()
	if len(errs) > 0 {
		a.status = fmt.Sprintf("Errors: %d", len(errs))
		a.lastError = errs[0].Error()
		for i, err := range errs {
			a.logError(err, fmt.Sprintf("panel refresh %d/%d", i+1, len(errs)))
		}
	} else {
		a.logDebug("Dashboard refreshed successfully")
		a.status = fmt.Sprintf("Updated: %s", time.Now().Format("15:04:05"))
		a.lastError = ""
	}
	a.mu.Unlock()

	a.render()
}

func (a *App) refresh() {
	a.logDebug("Refreshing active dashboard...")

	ctx, cancel := context.WithTimeout(context.Background(), a.config.Prometheus.Timeout)
	defer cancel()

	dash := a.activeDashboard()

	errs := dash.Refresh(ctx, a.client)

	a.mu.Lock()
	if len(errs) > 0 {
		a.status = fmt.Sprintf("Errors: %d", len(errs))
		a.lastError = errs[0].Error() // store first error for display
		for i, err := range errs {
			a.logError(err, fmt.Sprintf("panel refresh %d/%d", i+1, len(errs)))
		}
	} else {
		a.logDebug("Dashboard refreshed successfully")
		a.status = fmt.Sprintf("Updated: %s", time.Now().Format("15:04:05"))
		a.lastError = ""
	}
	a.mu.Unlock()

	a.render()
}

func (a *App) render() {
	drawables := []ui.Drawable{a.tabBar.Drawable()}

	// add active dashboard panels
	drawables = append(drawables, a.activeDashboard().Drawables()...)

	// add status bar
	statusBar := a.createStatusBar()
	drawables = append(drawables, statusBar)

	ui.Render(drawables...)
}

func (a *App) createStatusBar() ui.Drawable {
	p := widgets.NewParagraph()

	// Get all status info atomically
	status, lastError, dashTitle, activeIdx, dashCount, panelCount := a.getStatusInfo()

	p.Title = dashTitle

	statusText := fmt.Sprintf("%s | Tab %d/%d | Panels: %d | [q] quit [r] refresh [Tab/1-9] switch [?] help",
		status, activeIdx+1, dashCount, panelCount)

	if lastError != "" {
		// truncate if too long
		errMsg := lastError
		if len(errMsg) > 50 {
			errMsg = errMsg[:47] + "..."
		}
		statusText += fmt.Sprintf(" | Error: %s", errMsg)
	}

	// center the text
	termWidth, termHeight := ui.TerminalDimensions()
	contentWidth := termWidth - 2 // account for borders
	if contentWidth > len(statusText) {
		padding := (contentWidth - len(statusText)) / 2
		statusText = strings.Repeat(" ", padding) + statusText
	}

	p.Text = statusText
	p.TextStyle = ui.NewStyle(ui.ColorWhite)
	p.BorderStyle = ui.NewStyle(ui.ColorCyan)

	p.SetRect(0, termHeight-statusBarHeight, termWidth, termHeight)

	return p
}

func (a *App) showHelp() {
	a.setStatus("q=quit r=refresh Tab/arrows=switch 1-9=jump ?=help")
	a.render()
}

// stop gracefully
func (a *App) Stop() {
	a.stopOnce.Do(func() {
		close(a.quit)
	})
}
