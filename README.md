# gopromtui

A terminal UI dashboard for Prometheus metrics, written in Go.

## Features

- Real-time Prometheus metrics visualization
- Multiple widget types: charts, gauges, tables, sparklines
- YAML-based configuration
- Auto-refresh with configurable intervals
- Responsive layout with percentage-based positioning

## Installation

```bash
go install git.assilvestrar.club/lourenco/gopromtui@latest
```

Or build from source:

```bash
git clone https://git.assilvestrar.club/lourenco/gopromtui.git
cd gopromtui
make build
```

## Usage

```bash
gopromtui -config config.yaml
```

### Flags

- `-config` - Path to configuration file (default: `config.yaml`)
- `-debug` - Enable debug mode

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `q` / `Esc` / `Ctrl+C` | Quit |
| `r` | Refresh |
| `?` / `h` | Help |

## Configuration

```yaml
prometheus:
  url: "http://localhost:9090"
  timeout: 10s

dashboard:
  title: "My Dashboard"
  refresh_interval: 5s

panels:
  - id: cpu
    title: "CPU Usage"
    type: gauge
    query: "100 - (avg(irate(node_cpu_seconds_total{mode='idle'}[5m])) * 100)"
    unit: "%"
    position:
      x: 0
      y: 0
      width: 50
      height: 50
    thresholds:
      warning: 70
      critical: 90
```

### Panel Types

- `chart` - Line chart for time series data
- `gauge` - Single value with thresholds
- `table` - Tabular data display
- `sparkline` - Compact inline chart

## License

MIT
