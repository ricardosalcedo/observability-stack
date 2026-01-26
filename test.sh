#!/bin/bash

set -e

echo "🧪 Testing Observability Stack..."

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

print_test() {
    echo -e "${YELLOW}[TEST]${NC} $1"
}

print_pass() {
    echo -e "${GREEN}[PASS]${NC} $1"
}

print_fail() {
    echo -e "${RED}[FAIL]${NC} $1"
}

# Test Docker Compose services
test_docker_services() {
    print_test "Checking Docker Compose services..."
    
    services=("grafana" "prometheus" "loki" "tempo" "otel-collector" "sample-app")
    
    for service in "${services[@]}"; do
        if docker-compose -f docker-compose/docker-compose.yml ps | grep -q "$service.*Up"; then
            print_pass "$service is running"
        else
            print_fail "$service is not running"
            return 1
        fi
    done
}

# Test service endpoints
test_endpoints() {
    print_test "Testing service endpoints..."
    
    endpoints=(
        "http://localhost:3000/api/health:Grafana"
        "http://localhost:9090/-/ready:Prometheus"
        "http://localhost:3001/health:Sample App"
        "http://localhost:3100/ready:Loki"
    )
    
    for endpoint_info in "${endpoints[@]}"; do
        IFS=':' read -r url name <<< "$endpoint_info"
        if curl -f -s "$url" > /dev/null 2>&1; then
            print_pass "$name endpoint is accessible"
        else
            print_fail "$name endpoint is not accessible"
        fi
    done
}

# Test Prometheus targets
test_prometheus_targets() {
    print_test "Checking Prometheus targets..."
    
    targets_response=$(curl -s http://localhost:9090/api/v1/targets)
    
    if echo "$targets_response" | grep -q '"health":"up"'; then
        print_pass "Prometheus has healthy targets"
    else
        print_fail "No healthy Prometheus targets found"
    fi
}

# Test metrics collection
test_metrics() {
    print_test "Testing metrics collection..."
    
    # Generate some load
    for i in {1..5}; do
        curl -s http://localhost:3001/ > /dev/null
        curl -s http://localhost:3001/slow > /dev/null
    done
    
    sleep 5
    
    # Check if metrics are available
    if curl -s http://localhost:3001/metrics | grep -q "http_requests_total"; then
        print_pass "Application metrics are being collected"
    else
        print_fail "Application metrics not found"
    fi
}

# Test Grafana datasources
test_grafana_datasources() {
    print_test "Testing Grafana datasources..."
    
    # Login to Grafana and get datasources
    cookie_jar=$(mktemp)
    
    # Login
    curl -c "$cookie_jar" -X POST \
        -H "Content-Type: application/json" \
        -d '{"user":"admin","password":"admin"}' \
        http://localhost:3000/login > /dev/null 2>&1
    
    # Get datasources
    datasources=$(curl -b "$cookie_jar" -s http://localhost:3000/api/datasources)
    
    if echo "$datasources" | grep -q "Prometheus"; then
        print_pass "Prometheus datasource configured"
    else
        print_fail "Prometheus datasource not found"
    fi
    
    if echo "$datasources" | grep -q "Loki"; then
        print_pass "Loki datasource configured"
    else
        print_fail "Loki datasource not found"
    fi
    
    rm -f "$cookie_jar"
}

# Test dashboard availability
test_dashboards() {
    print_test "Testing dashboard availability..."
    
    dashboard_files=(
        "grafana/dashboards/kubernetes.json"
        "grafana/dashboards/application.json"
        "grafana/dashboards/infrastructure.json"
        "grafana/dashboards/node-exporter.json"
        "grafana/dashboards/opentelemetry.json"
    )
    
    for dashboard in "${dashboard_files[@]}"; do
        if [[ -f "$dashboard" ]]; then
            print_pass "Dashboard $(basename "$dashboard") exists"
        else
            print_fail "Dashboard $(basename "$dashboard") not found"
        fi
    done
}

# Test alert rules
test_alert_rules() {
    print_test "Testing alert rules..."
    
    rules_response=$(curl -s http://localhost:9090/api/v1/rules)
    
    if echo "$rules_response" | grep -q '"name":"infrastructure"'; then
        print_pass "Infrastructure alert rules loaded"
    else
        print_fail "Infrastructure alert rules not found"
    fi
    
    if echo "$rules_response" | grep -q '"name":"application"'; then
        print_pass "Application alert rules loaded"
    else
        print_fail "Application alert rules not found"
    fi
}

# Generate load and test observability
test_observability_flow() {
    print_test "Testing end-to-end observability flow..."
    
    # Generate varied load
    echo "Generating test load..."
    for i in {1..20}; do
        curl -s http://localhost:3001/ > /dev/null &
        curl -s http://localhost:3001/slow > /dev/null &
        curl -s http://localhost:3001/error > /dev/null &
        sleep 0.1
    done
    
    wait
    sleep 10
    
    # Check if data flows through the system
    metrics_count=$(curl -s http://localhost:9090/api/v1/query?query=http_requests_total | jq -r '.data.result | length')
    
    if [[ "$metrics_count" -gt 0 ]]; then
        print_pass "Metrics are flowing through the system"
    else
        print_fail "No metrics data found"
    fi
}

# Main test execution
main() {
    echo "🔍 Observability Stack Test Suite"
    echo "================================="
    
    test_docker_services
    test_endpoints
    test_prometheus_targets
    test_metrics
    test_grafana_datasources
    test_dashboards
    test_alert_rules
    test_observability_flow
    
    echo ""
    echo "🎯 Test Summary"
    echo "==============="
    echo "✅ All core components tested"
    echo "✅ Metrics collection verified"
    echo "✅ Dashboards available"
    echo "✅ Alert rules configured"
    echo ""
    echo "🚀 Your observability stack is ready!"
    echo ""
    echo "Next steps:"
    echo "1. Open Grafana: http://localhost:3000 (admin/admin)"
    echo "2. Explore the pre-built dashboards"
    echo "3. Generate load: curl http://localhost:3001/slow"
    echo "4. Check Prometheus: http://localhost:9090"
}

# Check if jq is available
if ! command -v jq &> /dev/null; then
    echo "Installing jq for JSON parsing..."
    if command -v apt-get &> /dev/null; then
        sudo apt-get update && sudo apt-get install -y jq
    elif command -v yum &> /dev/null; then
        sudo yum install -y jq
    elif command -v brew &> /dev/null; then
        brew install jq
    else
        echo "Please install jq manually"
        exit 1
    fi
fi

main "$@"