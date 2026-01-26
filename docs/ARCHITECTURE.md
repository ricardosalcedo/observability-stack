# Observability Stack Documentation

## Architecture Overview

The observability stack provides complete monitoring, logging, and tracing capabilities for containerized applications. It follows the three pillars of observability:

### 1. Metrics (Prometheus)
- Time-series data collection
- Alert rule evaluation
- Long-term storage with configurable retention

### 2. Logs (Loki)
- Centralized log aggregation
- Label-based indexing for efficient queries
- Integration with Grafana for visualization

### 3. Traces (Tempo)
- Distributed tracing collection
- Correlation with metrics and logs
- Performance bottleneck identification

## Components

### Core Services

| Service | Purpose | Technology | Port |
|---------|---------|------------|------|
| Grafana | Visualization & Dashboards | Grafana OSS | 3000 |
| Prometheus | Metrics Collection | Prometheus | 9090 |
| Loki | Log Aggregation | Grafana Loki | 3100 |
| Tempo | Distributed Tracing | Grafana Tempo | 3200 |
| OpenTelemetry Collector | Data Pipeline | OTEL Collector | 4317/4318 |
| AlertManager | Alert Management | Prometheus AlertManager | 9093 |

### Sample Applications

| Application | Language | Framework | Port |
|-------------|----------|-----------|------|
| sample-app | Node.js | Express | 3001 |
| python-app | Python | Flask | 3002 |
| go-app | Go | Gin | 3003 |

## Deployment Options

### 1. Local Development (Docker Compose)
- **Cost**: Free
- **Resources**: 4GB RAM, 2 CPU cores
- **Retention**: 1 day
- **Use Case**: Development, testing, demos

### 2. Minimal Cloud (Kubernetes)
- **Cost**: ~$15-30/month
- **Resources**: t3.small (2GB RAM, 1 vCPU)
- **Retention**: 1 day metrics, 6 hours logs
- **Use Case**: Small projects, proof of concept

### 3. Production (Kubernetes)
- **Cost**: ~$200-500/month
- **Resources**: Multiple nodes, persistent storage
- **Retention**: 30 days metrics, 7 days logs, 3 days traces
- **Use Case**: Production workloads

## Configuration

### Prometheus Configuration
```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'kubernetes-pods'
    kubernetes_sd_configs:
    - role: pod
```

### Grafana Datasources
- **Prometheus**: Metrics visualization and alerting
- **Loki**: Log exploration and analysis
- **Tempo**: Trace visualization and correlation

### Alert Rules
Pre-configured alerts for:
- Infrastructure: CPU, memory, disk usage
- Application: Error rates, response times
- Kubernetes: Pod crashes, resource limits

## Instrumentation Guide

### Node.js (OpenTelemetry)
```javascript
const { NodeSDK } = require('@opentelemetry/sdk-node');
const { getNodeAutoInstrumentations } = require('@opentelemetry/auto-instrumentations-node');

const sdk = new NodeSDK({
  instrumentations: [getNodeAutoInstrumentations()],
});
sdk.start();
```

### Python (OpenTelemetry)
```python
from opentelemetry.instrumentation.flask import FlaskInstrumentor
from opentelemetry.instrumentation.requests import RequestsInstrumentor

FlaskInstrumentor().instrument_app(app)
RequestsInstrumentor().instrument()
```

### Go (OpenTelemetry)
```go
import "go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

r := gin.Default()
r.Use(otelgin.Middleware("service-name"))
```

## Dashboard Guide

### 1. Kubernetes Overview
- **Purpose**: Cluster health and resource utilization
- **Key Metrics**: CPU, memory, pod status, node health
- **Alerts**: Node down, high resource usage

### 2. Application Performance
- **Purpose**: Application-specific monitoring
- **Key Metrics**: Request rate, error rate, response time
- **Alerts**: High error rate, slow responses

### 3. Infrastructure Monitoring
- **Purpose**: System-level monitoring
- **Key Metrics**: System load, disk usage, network I/O
- **Alerts**: Disk space low, high system load

### 4. Node Exporter
- **Purpose**: Detailed node metrics
- **Key Metrics**: Hardware metrics, OS metrics
- **Alerts**: Hardware failures, resource exhaustion

### 5. OpenTelemetry Overview
- **Purpose**: Tracing and service map
- **Key Metrics**: Trace volume, service dependencies
- **Alerts**: Trace ingestion issues

## Best Practices

### 1. Metric Naming
- Use consistent naming conventions
- Include units in metric names
- Use labels for dimensions

### 2. Log Structured Data
- Use JSON format for structured logs
- Include correlation IDs
- Add contextual information

### 3. Trace Sampling
- Configure appropriate sampling rates
- Use head-based sampling for high-volume services
- Implement tail-based sampling for error traces

### 4. Alert Design
- Create actionable alerts
- Avoid alert fatigue
- Use severity levels appropriately

## Troubleshooting

### Common Issues

#### 1. No Data in Dashboards
**Symptoms**: Empty graphs, no metrics
**Solutions**:
- Check Prometheus targets: `/targets`
- Verify service discovery configuration
- Ensure applications expose metrics endpoints

#### 2. High Memory Usage
**Symptoms**: OOM kills, slow queries
**Solutions**:
- Reduce retention periods
- Implement metric relabeling
- Scale up resources

#### 3. Missing Traces
**Symptoms**: No traces in Tempo
**Solutions**:
- Check OTLP endpoint configuration
- Verify network connectivity
- Review sampling configuration

#### 4. Alert Fatigue
**Symptoms**: Too many alerts, ignored notifications
**Solutions**:
- Review alert thresholds
- Implement alert grouping
- Use inhibition rules

### Performance Tuning

#### Prometheus
- Adjust `--storage.tsdb.retention.time`
- Configure `--storage.tsdb.retention.size`
- Use recording rules for expensive queries

#### Loki
- Set appropriate `retention_period`
- Configure `ingestion_rate_mb` limits
- Use structured metadata

#### Tempo
- Configure trace retention
- Adjust `max_block_duration`
- Use appropriate storage backend

## Security Considerations

### 1. Network Security
- Use TLS for all communications
- Implement network policies
- Restrict access to admin interfaces

### 2. Authentication
- Enable authentication in Grafana
- Use RBAC for Kubernetes deployments
- Implement service mesh security

### 3. Data Privacy
- Sanitize sensitive data in logs
- Use trace sampling for PII
- Implement data retention policies

## Scaling Guidelines

### Horizontal Scaling
- **Prometheus**: Use federation or Thanos
- **Loki**: Deploy multiple ingesters
- **Tempo**: Scale distributors and ingesters

### Vertical Scaling
- **Memory**: Increase for higher cardinality
- **CPU**: Scale for query performance
- **Storage**: Use fast SSDs for better performance

## Cost Optimization

### 1. Retention Policies
- Reduce retention for non-critical data
- Use different retention for different metrics
- Implement data lifecycle policies

### 2. Resource Limits
- Set appropriate CPU/memory limits
- Use resource quotas
- Monitor resource utilization

### 3. Storage Optimization
- Use compression
- Implement data deduplication
- Choose appropriate storage classes

## Migration Guide

### From Existing Monitoring
1. **Assessment**: Inventory current monitoring
2. **Planning**: Design migration strategy
3. **Parallel Running**: Run both systems
4. **Validation**: Verify data accuracy
5. **Cutover**: Switch to new system

### Data Migration
- Export historical data
- Convert dashboard configurations
- Migrate alert rules
- Update documentation