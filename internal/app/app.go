package app

import (
	"context"
	"fmt"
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
	status    string
	lastError string
}

// New creates a new application instance
func New(cfg *config.Config) (*App, error) {
	client := prometheus.NewClient(cfg.Prometheus.URL, cfg.Prometheus.Timeout)

	dash, err := dashboard.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("creating dashboard: %w", err)
	}

	return &App{
		config:    cfg,
		client:    client,
		dashboard: dash,
		quit:      make(chan struct{}),
		status:    "Initializing...",
	}, nil
}

// Run starts the application
func (a *App) Run() error {
	// initialize gotui
	if err := ui.Init(); err != nil {
		return fmt.Errorf("initializing gotui: %w", err)
	}
	defer ui.Close()

	// check Prometheus connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := a.client.Health(ctx); err != nil {
		a.status = fmt.Sprintf("Prometheus: %v", err)
	} else {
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
	ctx, cancel := context.WithTimeout(context.Background(), a.config.Prometheus.Timeout)
	defer cancel()

	errs := a.dashboard.Refresh(ctx, a.client)
	if len(errs) > 0 {
		a.status = fmt.Sprintf("Errors: %d", len(errs))
		a.lastError = errs[0].Error() // store first error for display
	} else {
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
	close(a.quit)
}
