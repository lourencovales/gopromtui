# Documentation Index

Welcome to gopromtui documentation. Choose a guide based on your needs.

## Getting Started

- **[README](../README.md)** - Overview, quick start, and high-level information
- **[Configuration](configuration.md)** - Complete configuration reference
- **[Troubleshooting](troubleshooting.md)** - Fix common issues

## Configuration Reference

### Core Configuration
- Prometheus settings
- Dashboard definitions
- Panel configurations
- Position and layout
- Color theming

### Panel Types
- [Gauge](configuration.md#gauge) - Single value with thresholds
- [Chart](configuration.md#chart) - Time-series line plots
- [Sparkline](configuration.md#sparkline) - Compact trend lines
- [Table](configuration.md#table) - Tabular data display

### Examples
- System monitoring dashboard
- Network traffic visualization
- Custom layouts and positioning
- Common PromQL queries

## Advanced Topics

- **[Troubleshooting](troubleshooting.md)** - Debug mode, query issues, performance
- **[Common Queries](configuration.md#common-prometheus-queries)** - Ready-to-use PromQL snippets
- **[API Reference](configuration.md#api-reference)** - Internal interfaces and methods

## Contributing

- **[Contributing](CONTRIBUTING.md)** - Development setup and guidelines

## Quick Links

| Topic | Documentation |
|-------|---------------|
| Installation | [README](../README.md#installation) |
| Configuration | [Configuration](configuration.md) |
| Panel Types | [Configuration #Panel Types](configuration.md#panel-types) |
| Keyboard Shortcuts | [README](../README.md#keyboard-shortcuts) |
| Troubleshooting | [Troubleshooting](troubleshooting.md) |
| Contributing | [Contributing](CONTRIBUTING.md) |

## File Structure

```
docs/
├── README.md                    # This file
├── configuration.md             # Configuration reference
├── troubleshooting.md           # Fix common issues
└── CONTRIBUTING.md              # Development guidelines
```

## Need More Help?

- Check the [troubleshooting guide](troubleshooting.md)
- Enable debug mode: `gopromtui -config config.yaml -debug`
- Review [CHANGELOG.md](../CHANGELOG.md) for recent changes