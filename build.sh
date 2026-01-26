#!/bin/bash

set -e

echo "🚀 Building Observability Stack..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check prerequisites
check_prerequisites() {
    print_status "Checking prerequisites..."
    
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed"
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is not installed"
        exit 1
    fi
    
    print_status "Prerequisites check passed ✓"
}

# Build sample application
build_sample_app() {
    print_status "Building sample application..."
    
    cd examples/sample-app
    docker build -t sample-app:latest .
    cd ../..
    
    print_status "Sample app built ✓"
}

# Build load generator
build_load_generator() {
    print_status "Building load generator..."
    
    cd examples/load-generator
    docker build -t load-generator:latest .
    cd ../..
    
    print_status "Load generator built ✓"
}

# Start Docker Compose stack
start_docker_stack() {
    print_status "Starting Docker Compose stack..."
    
    docker-compose -f docker-compose/docker-compose.yml up -d
    
    print_status "Waiting for services to be ready..."
    sleep 30
    
    # Check if services are running
    if curl -f http://localhost:3000/api/health &> /dev/null; then
        print_status "Grafana is ready ✓"
    else
        print_warning "Grafana might still be starting..."
    fi
    
    if curl -f http://localhost:9090/-/ready &> /dev/null; then
        print_status "Prometheus is ready ✓"
    else
        print_warning "Prometheus might still be starting..."
    fi
}

# Deploy to Kubernetes (optional)
deploy_kubernetes() {
    if command -v kubectl &> /dev/null; then
        print_status "Kubernetes detected. Deploying minimal stack..."
        kubectl apply -f kubernetes/minimal/
        print_status "Kubernetes deployment completed ✓"
    else
        print_warning "kubectl not found. Skipping Kubernetes deployment."
    fi
}

# Show access information
show_access_info() {
    print_status "🎉 Observability Stack is ready!"
    echo ""
    echo "Access your services:"
    echo "📊 Grafana:     http://localhost:3000 (admin/admin)"
    echo "📈 Prometheus:  http://localhost:9090"
    echo "🔔 AlertManager: http://localhost:9093"
    echo "🚀 Sample App:  http://localhost:3001"
    echo ""
    echo "Generate some load:"
    echo "curl http://localhost:3001/"
    echo "curl http://localhost:3001/slow"
    echo "curl http://localhost:3001/error"
    echo ""
    echo "View logs:"
    echo "docker-compose -f docker-compose/docker-compose.yml logs -f"
}

# Main execution
main() {
    echo "🔧 Observability Stack Builder"
    echo "=============================="
    
    check_prerequisites
    build_sample_app
    build_load_generator
    start_docker_stack
    
    if [[ "${1:-}" == "--k8s" ]]; then
        deploy_kubernetes
    fi
    
    show_access_info
}

# Handle script arguments
case "${1:-}" in
    --help|-h)
        echo "Usage: $0 [--k8s] [--help]"
        echo ""
        echo "Options:"
        echo "  --k8s    Also deploy to Kubernetes (requires kubectl)"
        echo "  --help   Show this help message"
        exit 0
        ;;
    *)
        main "$@"
        ;;
esac