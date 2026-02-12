# gopromtui

A terminal UI dashboard for visualizing Prometheus metrics. Built with Go and gotui.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/git.assilvestrar.club/lourenco/gopromtui)](https://goreportcard.com/report/git.assilvestrar.club/lourenco/gopromtui)

## Features

- **Real-time Prometheus metrics** - Live data updates with configurable refresh intervals
- **Multiple widget types** - Gauge, Chart, Table, and Sparkline visualizations
- **YAML-based configuration** - Simple, human-readable config files
- **Auto-refresh** - Background updates without manual intervention
- **Responsive layout** - Percentage-based positioning adapts to any terminal size
- **Multi-dashboard support** - Tabbed interface for organizing metrics
- **Theming support** - Custom colors for widgets and thresholds
- **Debug mode** - Detailed logging for troubleshooting

## Quick Start

### Installation

```bash
# Using go install
go install git.assilvestrar.club/lourenco/gopromtui@latest

# From source
git clone https://git.assilvestrar.club/lourenco/gopromtui.git
cd gopromtui
make install
```

### Basic Usage

1. **Create a configuration file** (`config.yaml`):

```yaml
prometheus:
  url: "http://localhost:9090"
  timeout: 10s

dashboards:
  - id: system
    title: "System Overview"
    refresh_interval: 5s
    panels:
      - id: cpu
        title: "CPU Usage"
        type: gauge
        query: "100 - (avg(rate(node_cpu_seconds_total{mode='idle'}[5m])) * 100)"
        unit: "%"
        position: {x: 0, y: 0, width: 33, height: 30}
        thresholds:
          warning: 70
          critical: 90
```

2. **Run the application**:

```bash
gopromtui
```

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `q` / `Ctrl+C` / `Esc` | Quit the application |
| `r` | Force manual refresh |
| `Tab` / `→` | Switch to next dashboard |
| `Shift+Tab` / `←` | Switch to previous dashboard |
| `1`-`9` | Jump to dashboard by number (1=first) |
| `?` / `h` | Show quick help |

## Architecture

```
gopromtui/
├── config          # YAML parser and validator
├── prometheus      # Prometheus API client (query, health, ready)
├── dashboard       # Dashboard management and panel rendering
├── widgets         # UI widgets (Gauge, Chart, Table, Sparkline)
└── app             # Main application logic and event loop
```

## Panel Types

### Gauge
Single-value indicators with color-coded thresholds.

```yaml
type: gauge
query: "100 - (avg(rate(node_cpu_seconds_total{mode='idle'}[5m])) * 100)"
unit: "%"
thresholds:
  warning: 70
  critical: 90
```

### Chart
Time-series line charts for trend visualization.

```yaml
type: chart
query: "rate(http_requests_total[5m])"
range: 1h
step: 15s
```

### Sparkline
Compact trend indicators, ideal for dashboards.

```yaml
type: sparkline
query: "node_load1"
range: 30m
max_value: 10  # Optional
```

### Table
Tabular display of metric labels and values.

```yaml
type: table
query: "up"
columns:
  - label: instance
  - label: job
  - value: true
```

## Configuration

See [docs/configuration.md](docs/configuration.md) for complete configuration documentation including:

- Prometheus server settings
- Dashboard and panel definitions
- Position and layout calculations
- Threshold configuration
- Column definitions for tables
- Backwards compatibility with legacy configs

## Building from Source

```bash
# Build for current platform
make build

# Build for specific platforms
make build-linux-amd64
make build-linux-arm64
make cross-build  # Build for both

# Run tests
make test
make test-coverage  # Generate coverage report
```

## Example Configurations

### System Monitoring Dashboard

A complete system monitoring setup with CPU, memory, disk, and load:

```yaml
prometheus:
  url: "http://localhost:9090"
  timeout: 15s

dashboards:
  - id: system
    title: "System Overview"
    refresh_interval: 5s
    panels:
      # CPU, Memory, Disk gauges (top third)
      - id: cpu
        title: "CPU Usage"
        type: gauge
        query: "100 - (avg(rate(node_cpu_seconds_total{mode='idle'}[5m])) * 100)"
        unit: "%"
        position: {x: 0, y: 0, width: 33, height: 30}
        thresholds: {warning: 70, critical: 90}
      
      - id: memory
        title: "Memory Usage"
        type: gauge
        query: "(1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) * 100"
        unit: "%"
        position: {x: 33, y: 0, width: 33, height: 30}
        thresholds: {warning: 80, critical: 95}
      
      - id: disk
        title: "Disk Usage"
        type: gauge
        query: "(1 - (node_filesystem_avail_bytes{mountpoint='/'} / node_filesystem_size_bytes{mountpoint='/'}) * 100)"
        unit: "%"
        position: {x: 66, y: 0, width: 34, height: 30}
        thresholds: {warning: 80, critical: 90}
      
      # System load sparkline (bottom half)
      - id: load
        title: "System Load (1m)"
        type: sparkline
        query: "node_load1"
        range: 30m
        position: {x: 0, y: 30, width: 100, height: 50}
```

### Network Monitoring Dashboard

Traffic visualization using chart widgets:

```yaml
dashboards:
  - id: network
    title: "Network Traffic"
    refresh_interval: 10s
    panels:
      - id: rx
        title: "Network Received"
        type: chart
        query: "rate(node_network_receive_bytes_total{device!='lo'}[5m])"
        range: 1h
        position: {x: 0, y: 0, width: 50, height: 100}
      
      - id: tx
        title: "Network Transmitted"
        type: chart
        query: "rate(node_network_transmit_bytes_total{device!='lo'}[5m])"
        range: 1h
        position: {x: 50, y: 0, width: 50, height: 100}
```

## Troubleshooting

### Prometheus connection fails

Enable debug mode to see detailed logs:
```bash
gopromtui -config config.yaml -debug
```

### Panels overlap or don't display correctly

Ensure position calculations don't exceed 100%:
- `x + width ≤ 100`
- `y + height ≤ 100`

### Invalid queries return empty data

Verify your PromQL queries work in Prometheus UI first. Check that:
- The metric name exists
- Labels used in the query are present in the data
- Time range is appropriate for available data

## License

Distributed under the MIT License. See `LICENSE` for more information.

## Acknowledgments

- Built with [gotui v5](https://github.com/metaspartan/gotui)
- Uses [Prometheus API](https://prometheus.io/docs/prometheus/latest/querying/api/)

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for version history.
