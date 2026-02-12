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

## Color Configuration

All widgets support custom colors to match your terminal theme or branding.

### Supported Colors

- `red`
- `green`
- `yellow`
- `blue`
- `magenta`
- `cyan`
- `white`
- `light_cyan` (sparkline default)

### Application-Level Colors

Colors can be set globally for all panels or individually per panel.

```yaml
dashboards:
  - id: system
    title: "System Overview"
    panels:
      # Use custom color for this gauge
      - id: cpu
        title: "CPU Usage"
        type: gauge
        color: "cyan"  # Override default green
        query: "..."

      # Use a different color for the chart
      - id: requests
        title: "HTTP Requests"
        type: chart
        color: "magenta"
        query: "..."
```

### Color Behavior by Panel Type

| Panel Type | Default Color | Color Purpose |
|------------|---------------|---------------|
| `gauge` | green | Bar fill color |
| `chart` | cyan/multi | Line colors (first in cycle) |
| `sparkline` | cyan | Sparkline line color |
| `table` | white | Text color |

### Combining Colors with Thresholds

For gauges, color thresholds take precedence over the configured widget color:

```yaml
- id: memory
  title: "Memory Usage"
  type: gauge
  color: "blue"  # Base color when below threshold
  query: "..."
  thresholds:
    warning: 80   # Turns yellow at 80%
    critical: 95  # Turns red at 95%
```

In this example:
- Below 80%: blue (from `color` setting)
- 80-94%: yellow (from `thresholds.warning`)
- 95%+: red (from `thresholds.critical`)

## Dashboard Layout Guide

### Calculating Panel Positions

Positions are defined as percentages of the terminal window. The usable area excludes the tab bar (top, 3 rows) and status bar (bottom, 3 rows).

#### Basic Layout Patterns

**Single full-screen panel:**
```yaml
position: {x: 0, y: 0, width: 100, height: 94}
```

**Two-column layout:**
```yaml
# Left panel
position: {x: 0, y: 0, width: 50, height: 100}
# Right panel
position: {x: 50, y: 0, width: 50, height: 100}
```

**Three-column layout:**
```yaml
# Panel 1: 33% width
position: {x: 0, y: 0, width: 33, height: 100}
# Panel 2: 33% width  
position: {x: 33, y: 0, width: 34, height: 100}
# Panel 3: 33% width
position: {x: 67, y: 0, width: 33, height: 100}
```

**Custom layout (2x2 grid):**
```yaml
# Top-left: 40% width, 50% height
position: {x: 0, y: 0, width: 40, height: 50}
# Top-right: 60% width, 50% height
position: {x: 40, y: 0, width: 60, height: 50}
# Bottom-left: 25% width, 50% height
position: {x: 0, y: 50, width: 25, height: 50}
# Bottom-right: 75% width, 50% height
position: {x: 25, y: 50, width: 75, height: 50}
```

### Panel Spacing

To add visual spacing between panels, reduce their width/height and use the empty space:

```yaml
# Panels with 2% margin between them
position: {x: 0, y: 0, width: 32, height: 49}  # Left
position: {x: 34, y: 0, width: 32, height: 49}  # Middle
position: {x: 68, y: 0, width: 30, height: 49}  # Right
```

## Common Prometheus Queries

### System Metrics (Node Exporter)

| Metric | Query | Description |
|--------|-------|-------------|
| CPU Usage | `100 - (avg(rate(node_cpu_seconds_total{mode='idle'}[5m])) * 100)` | CPU utilization % |
| Memory Usage | `(1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) * 100` | RAM usage % |
| Disk Usage | `(1 - (node_filesystem_avail_bytes{mountpoint='/'} / node_filesystem_size_bytes{mountpoint='/'})) * 100` | Root FS usage % |
| Load Average (1m) | `node_load1` | 1-minute system load |
| Network Traffic In | `rate(node_network_receive_bytes_total{device!='lo'}[5m])` | Incoming bytes/sec |
| Network Traffic Out | `rate(node_network_transmit_bytes_total{device!='lo'}[5m])` | Outgoing bytes/sec |

### Application Metrics

| Metric | Query | Description |
|--------|-------|-------------|
| HTTP Request Rate | `rate(http_requests_total[5m])` | Requests per second |
| Request Latency | `histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))` | 95th percentile latency |
| Error Rate | `rate(http_requests_total{status=~"5.."}[5m])` | 5xx errors per second |
| Active Connections | `sum(go_goroutines)` | Active goroutines |

## Debug Mode

Enable debug logging to troubleshoot issues:

```bash
gopromtui -config config.yaml -debug
```

Debug logs are written to stderr and include:
- Prometheus API calls
- Query execution details
- Error messages with full context
- Timing information

Use `gopromtui --help` to see all available flags.

## API Reference

### Prometheus Client Methods

| Method | Description |
|--------|-------------|
| `Query(ctx, query)` | Execute instant query |
| `QueryRange(ctx, query, start, end, step)` | Execute range query |
| `Health(ctx)` | Check Prometheus health endpoint |
| `Ready(ctx)` | Check Prometheus readiness endpoint |

### Widget Interface

| Method | Description |
|--------|-------------|
| `UpdateData(samples)` | Update widget with Prometheus samples |
| `SetRect(x1, y1, x2, y2)` | Set widget bounds |
| `Drawable()` | Get UI drawable object |

