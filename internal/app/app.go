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
	ui "github.com/metaspartan/gotui"
	"github.com/metaspartan/gotui/widgets"
)

// App represents the main application
type App struct {
	config    *config.Config
	client    *prometheus.Client
	dashboard *dashboard.Dashboard
	ticker    *time.Ticker
	quit      chan struct{}
	stopOnce  sync.Once
	status    string
	lastError string
	debug     bool
	debugLogs []string
}

// New creates a new application instance
func New(cfg *config.Config, debug bool) (*App, error) {
	client := prometheus.NewClient(cfg.Prometheus.URL, cfg.Prometheus.Timeout)

	dash, err := dashboard.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("creating dashboard: %w", err)
	}

	app := &App{
		config:    cfg,
		client:    client,
		dashboard: dash,
		quit:      make(chan struct{}),
		status:    "Initializing...",
		debug:     debug,
		debugLogs: make([]string, 0),
	}

	// setup debug logging
	if debug {
		app.logDebug("Debug mode enabled")
		app.logDebug("Prometheus URL: %s", cfg.Prometheus.URL)
		app.logDebug("Refresh interval: %s", cfg.Dashboard.RefreshInterval)
		app.logDebug("Panel count: %d", len(cfg.Panels))
	}

	return app, nil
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

	// set initial panel positions based on terminal size
	termWidth, termHeight := ui.TerminalDimensions()
	a.dashboard.Resize(termWidth, termHeight)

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

	// start refresh ticker
	interval := a.config.Dashboard.RefreshInterval
	if interval == 0 {
		interval = 5 * time.Second // 5s default
	}
	a.ticker = time.NewTicker(interval)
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
					a.dashboard.Resize(payload.Width, payload.Height)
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

func (a *App) refresh() {
	a.logDebug("Refreshing dashboard...")

	ctx, cancel := context.WithTimeout(context.Background(), a.config.Prometheus.Timeout)
	defer cancel()

	errs := a.dashboard.Refresh(ctx, a.client)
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
	drawables := a.dashboard.Drawables()

	// add status bar
	statusBar := a.createStatusBar()
	drawables = append(drawables, statusBar)

	ui.Render(drawables...)
}

func (a *App) createStatusBar() ui.Drawable {
	p := widgets.NewParagraph()
	p.Title = a.dashboard.Title()

	statusText := fmt.Sprintf(" %s | Panels: %d | [q] quit | [r] refresh | [?] help",
		a.status, a.dashboard.PanelCount())

	if a.lastError != "" {
		// truncate if too long
		errMsg := a.lastError
		if len(errMsg) > 50 {
			errMsg = errMsg[:47] + "..."
		}
		statusText += fmt.Sprintf(" | Last Error: %s", errMsg)
	}

	p.Text = statusText
	p.TextStyle = ui.NewStyle(ui.ColorWhite)
	p.BorderStyle = ui.NewStyle(ui.ColorCyan)

	termWidth, termHeight := ui.TerminalDimensions()
	p.SetRect(0, termHeight-3, termWidth, termHeight)

	return p
}

func (a *App) showHelp() {
	a.status = "keys: q = quit; r = refresh; ? = help | arrows to navigate"
	a.render()
}

// stop gracefully
func (a *App) Stop() {
	a.stopOnce.Do(func() {
		close(a.quit)
	})
}
