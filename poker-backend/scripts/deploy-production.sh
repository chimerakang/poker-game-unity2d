#!/bin/bash

# Production Deployment Script for Poker Game
# This script automates the complete production deployment process

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" &> /dev/null && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
DOCKER_COMPOSE_FILE="$PROJECT_ROOT/docker/docker-compose.prod.yml"
ENV_FILE="$PROJECT_ROOT/.env"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
check_root() {
    if [[ $EUID -eq 0 ]]; then
        log_error "This script should not be run as root!"
        exit 1
    fi
}

# Check dependencies
check_dependencies() {
    log_info "Checking dependencies..."

    local deps=("docker" "docker-compose" "curl" "openssl")
    for dep in "${deps[@]}"; do
        if ! command -v "$dep" &> /dev/null; then
            log_error "$dep is not installed or not in PATH"
            exit 1
        fi
    done

    # Check Docker daemon
    if ! docker info &> /dev/null; then
        log_error "Docker daemon is not running"
        exit 1
    fi

    log_success "All dependencies are satisfied"
}

# Validate environment configuration
validate_environment() {
    log_info "Validating environment configuration..."

    if [ ! -f "$ENV_FILE" ]; then
        log_error "Environment file not found: $ENV_FILE"
        log_info "Please copy .env.prod to .env and customize it"
        exit 1
    fi

    # Check required environment variables
    local required_vars=(
        "JWT_SECRET"
        "DB_PASSWORD"
        "REDIS_PASSWORD"
        "ENVIRONMENT"
    )

    source "$ENV_FILE"

    for var in "${required_vars[@]}"; do
        if [ -z "${!var}" ]; then
            log_error "Required environment variable $var is not set"
            exit 1
        fi
    done

    if [ "$ENVIRONMENT" != "production" ]; then
        log_warning "Environment is set to '$ENVIRONMENT', expected 'production'"
    fi

    log_success "Environment configuration is valid"
}

# Setup secrets
setup_secrets() {
    log_info "Setting up production secrets..."

    local secrets_dir="$PROJECT_ROOT/docker/secrets"

    # Check if secrets exist
    if [ ! -f "$secrets_dir/jwt_secret.txt" ] ||
       [ ! -f "$secrets_dir/db_password.txt" ] ||
       [ ! -f "$secrets_dir/redis_password.txt" ]; then
        log_info "Generating production secrets..."
        "$SCRIPT_DIR/setup-production-secrets.sh"
    else
        log_success "Production secrets already exist"
    fi
}

# Setup SSL certificates
setup_ssl() {
    log_info "Setting up SSL certificates..."

    local ssl_dir="$PROJECT_ROOT/docker/nginx/ssl"
    local domain="${DOMAIN_NAME:-localhost}"

    if [ ! -f "$ssl_dir/server.crt" ] || [ ! -f "$ssl_dir/server.key" ]; then
        log_info "SSL certificates not found, generating self-signed certificates..."
        "$SCRIPT_DIR/setup-ssl-certificates.sh" "$domain" "self-signed"
    else
        # Check certificate expiry
        local days_until_expiry=$(openssl x509 -in "$ssl_dir/server.crt" -checkend 86400 && echo "valid" || echo "expired")

        if [ "$days_until_expiry" = "expired" ]; then
            log_warning "SSL certificate is expired or expires within 24 hours"
            log_info "Regenerating SSL certificate..."
            "$SCRIPT_DIR/setup-ssl-certificates.sh" "$domain" "self-signed"
        else
            log_success "SSL certificates are valid"
        fi
    fi
}

# Build Docker images
build_images() {
    log_info "Building Docker images..."

    cd "$PROJECT_ROOT"

    # Build images with caching
    docker-compose -f "$DOCKER_COMPOSE_FILE" build --parallel

    log_success "Docker images built successfully"
}

# Pre-deployment checks
pre_deployment_checks() {
    log_info "Running pre-deployment checks..."

    # Check if services are already running
    if docker-compose -f "$DOCKER_COMPOSE_FILE" ps | grep -q "Up"; then
        log_warning "Some services are already running"
        echo "Existing services:"
        docker-compose -f "$DOCKER_COMPOSE_FILE" ps
        echo ""
        read -p "Do you want to continue with deployment? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            log_info "Deployment cancelled by user"
            exit 0
        fi
    fi

    # Check available disk space (minimum 5GB)
    local available_space=$(df "$PROJECT_ROOT" | awk 'NR==2 {print $4}')
    local min_space=$((5 * 1024 * 1024)) # 5GB in KB

    if [ "$available_space" -lt "$min_space" ]; then
        log_error "Insufficient disk space. Available: $(($available_space / 1024 / 1024))GB, Required: 5GB"
        exit 1
    fi

    # Check available memory (minimum 4GB)
    local available_memory=$(free -m | awk 'NR==2{printf "%.0f", $7}')
    if [ "$available_memory" -lt 4096 ]; then
        log_warning "Low available memory: ${available_memory}MB. Recommended: 4GB+"
    fi

    log_success "Pre-deployment checks completed"
}

# Deploy services
deploy_services() {
    log_info "Deploying services..."

    cd "$PROJECT_ROOT"

    # Create Docker networks if they don't exist
    docker network inspect poker-network &>/dev/null || \
        docker network create poker-network

    # Deploy database services first
    log_info "Starting database services..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" up -d postgres redis

    # Wait for databases to be ready
    log_info "Waiting for databases to be ready..."
    timeout 60 bash -c 'until docker-compose -f "'$DOCKER_COMPOSE_FILE'" exec postgres pg_isready -U poker; do sleep 2; done' || {
        log_error "PostgreSQL failed to start within 60 seconds"
        exit 1
    }

    timeout 30 bash -c 'until docker-compose -f "'$DOCKER_COMPOSE_FILE'" exec redis redis-cli ping | grep -q PONG; do sleep 2; done' || {
        log_error "Redis failed to start within 30 seconds"
        exit 1
    }

    log_success "Database services are ready"

    # Deploy application services
    log_info "Starting application services..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" up -d

    # Wait for services to be healthy
    log_info "Waiting for services to be healthy..."
    sleep 30

    log_success "All services deployed successfully"
}

# Post-deployment verification
verify_deployment() {
    log_info "Verifying deployment..."

    # Check service status
    local unhealthy_services=$(docker-compose -f "$DOCKER_COMPOSE_FILE" ps --filter "status=unhealthy" -q)
    if [ ! -z "$unhealthy_services" ]; then
        log_error "Some services are unhealthy:"
        docker-compose -f "$DOCKER_COMPOSE_FILE" ps
        exit 1
    fi

    # Check if all services are running
    local expected_services=("nginx" "api-gateway" "auth-service" "user-service" "game-service" "table-service" "postgres" "redis")
    for service in "${expected_services[@]}"; do
        if ! docker-compose -f "$DOCKER_COMPOSE_FILE" ps "$service" | grep -q "Up"; then
            log_error "Service $service is not running"
            exit 1
        fi
    done

    # Test API endpoints
    log_info "Testing API endpoints..."

    # Wait a bit more for services to fully initialize
    sleep 10

    # Test health endpoint
    local health_url="http://localhost/api/health"
    if command -v curl &> /dev/null; then
        if curl -f -s "$health_url" &> /dev/null; then
            log_success "Health endpoint is responding"
        else
            log_warning "Health endpoint test failed - services might still be initializing"
        fi
    fi

    log_success "Deployment verification completed"
}

# Display deployment summary
show_deployment_summary() {
    log_info "Deployment Summary"
    echo "===================="

    # Service status
    echo "Service Status:"
    docker-compose -f "$DOCKER_COMPOSE_FILE" ps
    echo ""

    # Access URLs
    echo "Access URLs:"
    echo "- API Gateway: http://localhost/api/"
    echo "- Grafana: http://localhost:3000 (admin/$(cat $PROJECT_ROOT/docker/secrets/grafana_password.txt))"
    echo "- Prometheus: http://localhost:9090"
    echo "- Kibana: http://localhost:5601"
    echo ""

    # Configuration files
    echo "Configuration Files:"
    echo "- Environment: $ENV_FILE"
    echo "- Docker Compose: $DOCKER_COMPOSE_FILE"
    echo "- Nginx Config: $PROJECT_ROOT/docker/nginx/nginx.conf"
    echo "- SSL Certificates: $PROJECT_ROOT/docker/nginx/ssl/"
    echo ""

    # Next steps
    echo "Next Steps:"
    echo "1. Configure your domain DNS to point to this server"
    echo "2. Set up Let's Encrypt certificates for production"
    echo "3. Configure Unity client endpoints"
    echo "4. Set up monitoring alerts"
    echo "5. Schedule regular backups"
    echo ""

    # Monitoring
    echo "Monitoring:"
    echo "- View logs: docker-compose -f $DOCKER_COMPOSE_FILE logs [service-name]"
    echo "- Check status: docker-compose -f $DOCKER_COMPOSE_FILE ps"
    echo "- Monitor resources: docker stats"
    echo ""

    log_success "🎉 Poker Game production deployment completed successfully!"
}

# Cleanup function
cleanup() {
    log_info "Performing cleanup..."
    # Add any cleanup operations here
}

# Main execution
main() {
    log_info "🎮 Starting Poker Game Production Deployment"
    echo "=============================================="

    # Set trap for cleanup on exit
    trap cleanup EXIT

    # Execute deployment steps
    check_root
    check_dependencies
    validate_environment
    setup_secrets
    setup_ssl
    build_images
    pre_deployment_checks
    deploy_services
    verify_deployment
    show_deployment_summary
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --help|-h)
            echo "Poker Game Production Deployment Script"
            echo ""
            echo "Usage: $0 [options]"
            echo ""
            echo "Options:"
            echo "  -h, --help     Show this help message"
            echo "  --skip-build   Skip Docker image building"
            echo "  --force        Force deployment without prompts"
            echo ""
            exit 0
            ;;
        --skip-build)
            SKIP_BUILD=true
            shift
            ;;
        --force)
            FORCE_DEPLOY=true
            shift
            ;;
        *)
            log_error "Unknown option: $1"
            exit 1
            ;;
    esac
done

# Run main function
main "$@"