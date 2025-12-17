# Configuration Guide

gopromtui uses YAML configuration files to define Prometheus connection settings and dashboard layouts.

## Configuration File Structure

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
        query: "cpu_usage_percent"
        position: {x: 0, y: 0, width: 50, height: 50}
```

## Sections

### `prometheus` (required)

Prometheus server connection settings.

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `url` | string | Yes | - | Prometheus server URL |
| `timeout` | duration | No | `10s` | Query timeout |

Example:
```yaml
prometheus:
  url: "http://prometheus.local:9090"
  timeout: 15s
```

### `dashboards` (required)

Array of dashboard definitions. Each dashboard appears as a tab in the UI.

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `id` | string | No | `dashboard_N` | Unique identifier for the dashboard |
| `title` | string | No | `Dashboard N` | Display title shown in tab bar and status |
| `refresh_interval` | duration | No | `5s` | How often to refresh this dashboard's data |
| `panels` | array | Yes | - | List of panel configurations |

Example:
```yaml
dashboards:
  - id: overview
    title: "System Overview"
    refresh_interval: 5s
    panels: [...]

  - id: network
    title: "Network Metrics"
    refresh_interval: 10s
    panels: [...]
```

### `panels` (within each dashboard)

Each panel displays a metric visualization.

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `id` | string | Yes | - | Unique identifier within the dashboard |
| `title` | string | Yes | - | Panel title |
| `type` | string | Yes | - | Panel type: `gauge`, `chart`, `sparkline`, or `table` |
| `query` | string | Yes | - | PromQL query |
| `position` | object | Yes | - | Panel position and size |
| `unit` | string | No | - | Unit label (e.g., `%`, `ms`, `bytes`) |
| `range` | duration | No | `1h` | Time range for chart/sparkline queries |
| `step` | duration | No | `15s` | Query step interval |
| `thresholds` | object | No | - | Warning/critical thresholds (gauge only) |
| `columns` | array | No | - | Column definitions (table only) |

#### Panel Types

**`gauge`** - Single value display with optional color thresholds
```yaml
- id: cpu
  title: "CPU Usage"
  type: gauge
  query: "100 - (avg(rate(node_cpu_seconds_total{mode='idle'}[5m])) * 100)"
  unit: "%"
  position: {x: 0, y: 0, width: 33, height: 50}
  thresholds:
    warning: 70
    critical: 90
```

**`chart`** - Time-series line chart
```yaml
- id: requests
  title: "HTTP Requests"
  type: chart
  query: "rate(http_requests_total[5m])"
  range: 1h
  step: 15s
  position: {x: 0, y: 0, width: 100, height: 50}
```

**`sparkline`** - Compact inline trend visualization
```yaml
- id: load
  title: "System Load"
  type: sparkline
  query: "node_load1"
  range: 30m
  position: {x: 0, y: 50, width: 50, height: 25}
```

**`table`** - Tabular data display
```yaml
- id: targets
  title: "Scrape Targets"
  type: table
  query: "up"
  position: {x: 0, y: 0, width: 100, height: 50}
  columns:
    - label: instance
    - label: job
    - value: true
```

### `position` (required for each panel)

Panel position using percentage-based coordinates (0-100).

| Field | Type | Description |
|-------|------|-------------|
| `x` | number | Percentage from left edge (0-100) |
| `y` | number | Percentage from top edge (0-100) |
| `width` | number | Width as percentage (1-100) |
| `height` | number | Height as percentage (1-100) |

Constraints:
- `x + width` must not exceed 100
- `y + height` must not exceed 100

Example layouts:

**Two columns:**
```yaml
# Left panel
position: {x: 0, y: 0, width: 50, height: 100}
# Right panel
position: {x: 50, y: 0, width: 50, height: 100}
```

**Four quadrants:**
```yaml
# Top-left
position: {x: 0, y: 0, width: 50, height: 50}
# Top-right
position: {x: 50, y: 0, width: 50, height: 50}
# Bottom-left
position: {x: 0, y: 50, width: 50, height: 50}
# Bottom-right
position: {x: 50, y: 50, width: 50, height: 50}
```

### `thresholds` (gauge panels only)

Color thresholds for gauge panels.

| Field | Type | Description |
|-------|------|-------------|
| `warning` | number | Value at which gauge turns yellow |
| `critical` | number | Value at which gauge turns red |

Values below warning threshold display green.

### `columns` (table panels only)

Column definitions for table panels.

| Field | Type | Description |
|-------|------|-------------|
| `label` | string | Metric label to display |
| `value` | bool | If true, display the metric value |

## Backwards Compatibility

The legacy single-dashboard format is still supported:

```yaml
prometheus:
  url: "http://localhost:9090"

dashboard:
  title: "My Dashboard"
  refresh_interval: 5s

panels:
  - id: cpu
    title: "CPU"
    type: gauge
    query: "cpu_usage"
    position: {x: 0, y: 0, width: 100, height: 100}
```

This is automatically converted to the multi-dashboard format internally.

## Complete Example

```yaml
prometheus:
  url: "http://localhost:9090"
  timeout: 15s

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
        position: {x: 0, y: 0, width: 33, height: 50}
        thresholds:
          warning: 70
          critical: 90

      - id: memory
        title: "Memory Usage"
        type: gauge
        query: "(1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) * 100"
        unit: "%"
        position: {x: 33, y: 0, width: 33, height: 50}
        thresholds:
          warning: 80
          critical: 95

      - id: disk
        title: "Disk Usage"
        type: gauge
        query: "(1 - (node_filesystem_avail_bytes{mountpoint='/'} / node_filesystem_size_bytes{mountpoint='/'})) * 100"
        unit: "%"
        position: {x: 66, y: 0, width: 34, height: 50}
        thresholds:
          warning: 80
          critical: 90

      - id: load
        title: "System Load (1m)"
        type: sparkline
        query: "node_load1"
        range: 30m
        position: {x: 0, y: 50, width: 100, height: 50}

  - id: network
    title: "Network"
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

  - id: services
    title: "Services"
    refresh_interval: 30s
    panels:
      - id: targets
        title: "Scrape Targets"
        type: table
        query: "up"
        position: {x: 0, y: 0, width: 100, height: 100}
        columns:
          - label: instance
          - label: job
          - value: true
```

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `q` / `Ctrl+C` / `Esc` | Quit |
| `r` | Manual refresh |
| `Tab` / `Right Arrow` | Next dashboard |
| `Shift+Tab` / `Left Arrow` | Previous dashboard |
| `1`-`9` | Jump to dashboard by number |
| `?` / `h` | Show help |
