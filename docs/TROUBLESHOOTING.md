# Troubleshooting Guide

Common issues and how to resolve them.

## Connection Issues

### Prometheus not reachable

**Symptoms:**
```
Prometheus: Get "http://localhost:9090/-/healthy": dial tcp 127.0.0.1:9090: connect: connection refused
```

**Solutions:**

1. **Verify Prometheus is running:**
   ```bash
   curl http://localhost:9090/-/healthy
   ```

2. **Check Prometheus URL in config:**
   ```yaml
   prometheus:
     url: "http://YOUR_PROMETHEUS_HOST:9090"
   ```

3. **Test network connectivity:**
   ```bash
   telnet localhost 9090
   # or
   nc -zv localhost 9090
   ```

4. **Check firewall rules** if Prometheus is on a remote host

### Query timeouts

**Symptoms:**
```
querying prometheus: context deadline exceeded
```

**Solutions:**

Increase the timeout in your config:
```yaml
prometheus:
  url: "http://localhost:9090"
  timeout: 30s  # Increase from default 10s
```

## Data Display Issues

### Empty panels / "No data"

**Possible causes:**

1. **Query returns no results**
   - Verify the metric exists in Prometheus
   - Check that labels match your data
   - Test query in Prometheus UI first

2. **Time range is too short**
   ```yaml
   # Increase range for slow-changing metrics
   range: 1h  # or 6h, 24h
   ```

3. **Metrics not yet collected**
   - Wait for the next scrape interval
   - Check `up` metric to verify targets are up

### Negative or invalid values

**Symptoms:**
- Gauge shows 0 or "N/A"
- Chart lines have gaps

**Causes:**
- Division by zero in PromQL
- Missing labels
- Counter resets

**Solutions:**
```yaml
# Handle potential division by zero
query: "100 * (1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes))"

# Use max() to avoid negative values
query: "max(0, 100 - (avg(rate(node_cpu_seconds_total{mode='idle'}[5m])) * 100))"

# Use irate() instead of rate() for counter resets
query: "100 - (avg(irate(node_cpu_seconds_total{mode='idle'}[5m])) * 100)"
```

### Panel overlapping or cut off

**Symptoms:**
- Panels outside visible area
- Content clipped at edges

**Solutions:**

Ensure positions stay within bounds:
- `x + width ≤ 100`
- `y + height ≤ 100`

Example corrected:
```yaml
# Wrong: exceeds 100%
position: {x: 0, y: 0, width: 60, height: 60}
position: {x: 40, y: 40, width: 60, height: 60}  # Overlaps

# Correct: within bounds
position: {x: 0, y: 0, width: 50, height: 50}
position: {x: 50, y: 50, width: 50, height: 50}
```

## Query Issues

### Query syntax errors

**Symptoms:**
```
query failed: invalid_parameter: invalid parameter 'query'
```

**Solution:**
Test queries in Prometheus UI before adding to config. Common issues:

- Missing curly braces
- Unescaped special characters
- Invalid label matchers

```yaml
# Correct
query: 'rate(http_requests_total{status="200"}[5m])'

# Also valid (single quotes in query)
query: "rate(http_requests_total{status='200'}[5m])"
```

### Rate on counter metrics

**Important:** Use `rate()` on counter metrics, not gauges.

```yaml
# Correct - counter metric
query: "rate(http_requests_total[5m])"

# Wrong - gauge metric
query: "rate(node_memory_MemAvailable_bytes[5m])"  # This is a gauge!
```

## Configuration Issues

### Invalid YAML syntax

**Symptoms:**
```
failed to load config file: yaml: unmarshal errors
```

**Solution:**
Use a YAML validator:
```bash
# Install yamllint
pip install yamllint
yamllint config.yaml

# Or use Python to check
python -c "import yaml; yaml.safe_load(open('config.yaml'))"
```

### Panel ID conflicts

**Symptoms:**
```
dashboard system: duplicate id "cpu"
```

**Solution:**
Ensure all panel IDs are unique within each dashboard:
```yaml
panels:
  - id: cpu
  - id: memory  # Not "cpu" again!
  - id: disk
```

## Debugging

### Enable debug mode

```bash
gopromtui -config config.yaml -debug
```

Debug logs include:
- Full Prometheus API requests
- Query results
- Error stack traces
- Timing information

### Check Prometheus API directly

```bash
# Test query endpoint
curl 'http://localhost:9090/api/v1/query?query=up'

# Test range query endpoint
curl 'http://localhost:9090/api/v1/query_range?query=up&start=...&end=...&step=15s'

# Check health
curl http://localhost:9090/-/healthy

# Check targets
curl http://localhost:9090/api/v1/targets
```

## Performance Issues

### Slow refresh rates

**Symptoms:**
- Updates take several seconds
- UI feels laggy

**Solutions:**

1. **Reduce data volume:**
   ```yaml
   # Limit chart points
   maxPoints: 50  # Reduce from default 100
   ```

2. **Increase refresh interval:**
   ```yaml
   refresh_interval: 10s  # Increase from 5s
   ```

3. **Optimize queries:**
   ```yaml
   # Use more specific filters
   query: "rate(http_requests_total{job='myapp'}[5m])"
   
   # Instead of
   query: "rate(http_requests_total[5m])"
   ```

4. **Limit time range:**
   ```yaml
   range: 10m  # Use smaller range when possible
   ```

### High CPU/memory usage

**Solutions:**

1. Reduce number of panels
2. Use simpler visualizations (sparkline vs chart)
3. Decrease refresh frequency
4. Close unused dashboards

## Known Limitations

- Terminal must support 256 colors for best appearance
- Very long queries may truncate in status bar
- Large datasets (thousands of data points) may render slowly
- Some unicode symbols may not display on all terminals

## Getting Help

If you encounter issues not covered here:

1. Check [GitHub Issues](https://git.assilvestrar.club/lourenco/gopromtui/issues)
2. Enable debug mode and review logs
3. Test Prometheus queries in Prometheus UI first
4. Verify your config with a YAML validator