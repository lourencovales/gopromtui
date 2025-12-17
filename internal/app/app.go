package app

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"git.assilvestrar.club/lourenco/gopromtui/internal/config"
	"git.assilvestrar.club/lourenco/gopromtui/internal/dashboard"
	"git.assilvestrar.club/lourenco/gopromtui/internal/prometheus"
	appwidgets "git.assilvestrar.club/lourenco/gopromtui/internal/widgets"
	ui "github.com/metaspartan/gotui"
	"github.com/metaspartan/gotui/widgets"
)

const (
	tabBarHeight    = 2 // Tab bar takes 2 rows at top
	statusBarHeight = 3 // Status bar takes 3 rows at bottom
)

// App represents the main application
type App struct {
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
	return a.dashboards[a.activeIndex]
}

// activeRefreshInterval returns the refresh interval for the active dashboard
func (a *App) activeRefreshInterval() time.Duration {
	return a.config.Dashboards[a.activeIndex].RefreshInterval
}

// logDebug logs a message if debug mode is enabled
func (a *App) logDebug(format string, args ...any) {
	if a.debug {
		msg := fmt.Sprintf("[DEBUG] %s %s", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
		a.debugLogs = append(a.debugLogs, msg)
	}
}

// logError logs an error if debug mode is enabled
func (a *App) logError(err error, context string) {
	if a.debug {
		msg := fmt.Sprintf("[ERROR] %s [%s]: %v", time.Now().Format("15:04:05.000"), context, err)
		a.debugLogs = append(a.debugLogs, msg)
	}
}

// dumpDebugLogs prints all collected debug logs to stderr
func (a *App) dumpDebugLogs() {
	if a.debug && len(a.debugLogs) > 0 {
		fmt.Fprintln(os.Stderr, "\n=== LOGS ===")
		for _, msg := range a.debugLogs {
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
				a.status = "Refreshing..."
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
				a.switchDashboard((a.activeIndex + 1) % len(a.dashboards))
			case "<BackTab>": // Shift+Tab
				a.switchDashboard((a.activeIndex - 1 + len(a.dashboards)) % len(a.dashboards))
			case "<Left>":
				a.switchDashboard((a.activeIndex - 1 + len(a.dashboards)) % len(a.dashboards))
			case "<Right>":
				a.switchDashboard((a.activeIndex + 1) % len(a.dashboards))
			case "1", "2", "3", "4", "5", "6", "7", "8", "9":
				idx := int(e.ID[0] - '1') // '1' -> 0, '2' -> 1, etc.
				if idx < len(a.dashboards) {
					a.switchDashboard(idx)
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
	if index == a.activeIndex || index < 0 || index >= len(a.dashboards) {
		return
	}

	a.activeIndex = index
	a.tabBar.SetActive(index)

	// Resize the newly active dashboard
	termWidth, termHeight := ui.TerminalDimensions()
	a.activeDashboard().Resize(termWidth, termHeight, tabBarHeight, statusBarHeight)

	// Reset ticker to new dashboard's interval
	a.ticker.Reset(a.activeRefreshInterval())

	// Update status and render
	a.status = fmt.Sprintf("Switched to: %s", a.activeDashboard().Title())
	a.render()

	// Trigger refresh for new dashboard
	go a.refresh()
}

func (a *App) refresh() {
	a.logDebug("Refreshing active dashboard...")

	ctx, cancel := context.WithTimeout(context.Background(), a.config.Prometheus.Timeout)
	defer cancel()

	errs := a.activeDashboard().Refresh(ctx, a.client)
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
	p.Title = a.activeDashboard().Title()

	statusText := fmt.Sprintf(" %s | Tab %d/%d | Panels: %d | [q] quit [r] refresh [Tab/1-9] switch [?] help",
		a.status, a.activeIndex+1, len(a.dashboards), a.activeDashboard().PanelCount())

	if a.lastError != "" {
		// truncate if too long
		errMsg := a.lastError
		if len(errMsg) > 50 {
			errMsg = errMsg[:47] + "..."
		}
		statusText += fmt.Sprintf(" | Error: %s", errMsg)
	}

	p.Text = statusText
	p.TextStyle = ui.NewStyle(ui.ColorWhite)
	p.BorderStyle = ui.NewStyle(ui.ColorCyan)

	termWidth, termHeight := ui.TerminalDimensions()
	p.SetRect(0, termHeight-statusBarHeight, termWidth, termHeight)

	return p
}

func (a *App) showHelp() {
	a.status = "q=quit r=refresh Tab/arrows=switch 1-9=jump ?=help"
	a.render()
}

// stop gracefully
func (a *App) Stop() {
	a.stopOnce.Do(func() {
		close(a.quit)
	})
}
