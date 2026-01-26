# Observability Stack

A complete observability solution for containerized environments with minimal cost deployment options.

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Applications  │    │   Kubernetes    │    │  Infrastructure │
│                 │    │                 │    │                 │
│ • Node.js App   │    │ • Pods          │    │ • Nodes         │
│ • Python App    │    │ • Services      │    │ • Storage       │
│ • Go App        │    │ • Deployments   │    │ • Network       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │ OpenTelemetry         │ kube-state-metrics    │ node-exporter
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────────────────────────────────────────────────────┐
│                    OpenTelemetry Collector                     │
│                                                                 │
│ • Receives metrics, logs, traces                               │
│ • Processes and enriches data                                  │
│ • Routes to appropriate backends                               │
└─────────────────────────────────────────────────────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Prometheus    │    │      Loki       │    │     Tempo       │
│                 │    │                 │    │                 │
│ • Metrics       │    │ • Logs          │    │ • Traces        │
│ • Alerting      │    │ • Log queries   │    │ • Distributed   │
│ • Time series   │    │ • Aggregation   │    │   tracing       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 ▼
                    ┌─────────────────┐
                    │     Grafana     │
                    │                 │
                    │ • Dashboards    │
                    │ • Visualization │
                    │ • Alerting UI   │
                    └─────────────────┘
```

## Features

- **Complete Observability**: Metrics, logs, and traces in one stack
- **Cost Optimized**: Minimal deployment runs on t3.small (~$15/month)
- **Production Ready**: Scalable configuration for production workloads
- **Pre-built Dashboards**: 5 ready-to-use Grafana dashboards
- **Multi-language Support**: OpenTelemetry instrumentation for Node.js, Python, Go
- **Alert Rules**: Common scenarios covered out-of-the-box

## Quick Start (5 minutes)

### Local Development with Docker Compose

```bash
# Clone and start the stack
git clone <repository-url>
cd observability-stack
docker-compose -f docker-compose/docker-compose.yml up -d

# Access services
echo "Grafana: http://localhost:3000 (admin/admin)"
echo "Prometheus: http://localhost:9090"
echo "Sample App: http://localhost:3001"
```

### Kubernetes Deployment

```bash
# Minimal deployment (single node)
kubectl apply -f kubernetes/minimal/

# Production deployment
kubectl apply -f kubernetes/production/
```

## Dashboards

### 1. Kubernetes Overview
![Kubernetes Dashboard](screenshots/kubernetes-dashboard.png)
- Cluster resource utilization
- Pod status and health
- Node metrics
- Namespace breakdown

### 2. Application Performance
![Application Dashboard](screenshots/application-dashboard.png)
- Request rate and latency
- Error rates
- Database performance
- Custom business metrics

### 3. Infrastructure Monitoring
![Infrastructure Dashboard](screenshots/infrastructure-dashboard.png)
- System resources (CPU, Memory, Disk)
- Network metrics
- Storage utilization
- Service health

## Cost Breakdown

### Minimal Deployment
- **Local**: $0 (Docker Compose)
- **Cloud**: ~$15/month (t3.small + 20GB storage)
- **Retention**: 1 day
- **Use case**: Development, demos, small projects

### Production Deployment
- **Cloud**: ~$200-500/month (depending on scale)
- **Retention**: 30 days metrics, 7 days logs
- **High Availability**: Multi-AZ deployment
- **Use case**: Production workloads

## Components

| Component | Purpose | Port |
|-----------|---------|------|
| Grafana | Visualization and dashboards | 3000 |
| Prometheus | Metrics collection and storage | 9090 |
| Loki | Log aggregation | 3100 |
| Tempo | Distributed tracing | 3200 |
| OpenTelemetry Collector | Data collection and routing | 4317/4318 |
| AlertManager | Alert routing and management | 9093 |

## Sample Applications

### Node.js Application
- Express.js with OpenTelemetry
- Custom metrics and traces
- Database integration example

### Python Application
- Flask with OpenTelemetry
- Error tracking
- Performance monitoring

### Go Application
- Gin framework with OpenTelemetry
- gRPC instrumentation
- Custom metrics

## Alert Rules

Pre-configured alerts for:
- Node down or unreachable
- High CPU usage (>80%)
- High memory usage (>85%)
- Pod crash loops
- Application error rate (>5%)
- Disk space low (<10%)
- Service response time high (>1s)

## Getting Started

1. **Local Development**: Use Docker Compose for immediate setup
2. **Kubernetes**: Deploy minimal configuration for testing
3. **Production**: Scale up with production manifests
4. **Customize**: Modify dashboards and alerts for your needs

## Documentation

- [Quick Start Guide](QUICKSTART.md)
- [Kubernetes Deployment](docs/kubernetes.md)
- [Dashboard Configuration](docs/dashboards.md)
- [Alert Configuration](docs/alerts.md)
- [Instrumentation Guide](docs/instrumentation.md)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test with both Docker Compose and Kubernetes
5. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) file for details.