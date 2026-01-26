# Quick Start Guide

Get the observability stack running in under 5 minutes.

## Prerequisites

- Docker and Docker Compose
- 4GB RAM available
- Ports 3000, 3001, 9090, 9093 available

## Local Setup (Docker Compose)

### 1. Clone and Start

```bash
git clone <repository-url>
cd observability-stack
docker-compose -f docker-compose/docker-compose.yml up -d
```

### 2. Wait for Services

```bash
# Check all services are running
docker-compose -f docker-compose/docker-compose.yml ps

# Wait for Grafana to be ready (takes ~30 seconds)
curl -f http://localhost:3000/api/health || echo "Still starting..."
```

### 3. Access Services

| Service | URL | Credentials |
|---------|-----|-------------|
| Grafana | http://localhost:3000 | admin/admin |
| Prometheus | http://localhost:9090 | - |
| Sample App | http://localhost:3001 | - |
| AlertManager | http://localhost:9093 | - |

### 4. View Dashboards

1. Open Grafana: http://localhost:3000
2. Login with admin/admin
3. Navigate to Dashboards
4. Open "Application Performance" dashboard
5. Generate some load: `curl http://localhost:3001/slow`

## Kubernetes Setup

### 1. Build Sample App

```bash
cd examples/sample-app
docker build -t sample-app:latest .
```

### 2. Deploy to Kubernetes

```bash
kubectl apply -f kubernetes/minimal/
```

### 3. Access Services

```bash
# Get Grafana NodePort
kubectl get svc grafana -n observability

# Port forward for easy access
kubectl port-forward svc/grafana 3000:3000 -n observability
```

## Verification

### Check Metrics
```bash
# Prometheus targets
curl http://localhost:9090/api/v1/targets

# Sample app metrics
curl http://localhost:3001/metrics
```

### Generate Load
```bash
# Simple load test
for i in {1..100}; do
  curl http://localhost:3001/
  curl http://localhost:3001/slow
  curl http://localhost:3001/error
  sleep 0.1
done
```

## Troubleshooting

### Services Not Starting
```bash
# Check logs
docker-compose -f docker-compose/docker-compose.yml logs grafana
docker-compose -f docker-compose/docker-compose.yml logs prometheus
```

### No Data in Dashboards
1. Check Prometheus targets: http://localhost:9090/targets
2. Verify sample app is running: http://localhost:3001/health
3. Generate some traffic to the sample app

### Port Conflicts
```bash
# Stop conflicting services
sudo lsof -i :3000
sudo lsof -i :9090
```

## Next Steps

1. Explore the pre-built dashboards
2. Set up alerts in AlertManager
3. Add your own applications
4. Customize dashboards for your metrics

## Clean Up

```bash
# Docker Compose
docker-compose -f docker-compose/docker-compose.yml down -v

# Kubernetes
kubectl delete namespace observability
```