#!/bin/bash

# Comprehensive Health Check Script for Poker Game Production Environment
# This script performs health checks on all system components

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" &> /dev/null && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
DOCKER_COMPOSE_FILE="$PROJECT_ROOT/docker/docker-compose.prod.yml"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Counters
TOTAL_CHECKS=0
PASSED_CHECKS=0
FAILED_CHECKS=0
WARNING_CHECKS=0

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[✓]${NC} $1"
    ((PASSED_CHECKS++))
}

log_warning() {
    echo -e "${YELLOW}[⚠]${NC} $1"
    ((WARNING_CHECKS++))
}

log_error() {
    echo -e "${RED}[✗]${NC} $1"
    ((FAILED_CHECKS++))
}

increment_total() {
    ((TOTAL_CHECKS++))
}

# Check if Docker services are running
check_docker_services() {
    log_info "Checking Docker services..."

    local services=("nginx" "api-gateway" "auth-service" "user-service" "game-service" "table-service" "postgres" "redis")

    for service in "${services[@]}"; do
        increment_total
        if docker-compose -f "$DOCKER_COMPOSE_FILE" ps "$service" | grep -q "Up"; then
            log_success "Service $service is running"
        else
            log_error "Service $service is not running"
            docker-compose -f "$DOCKER_COMPOSE_FILE" ps "$service"
        fi
    done
}

# Check service health endpoints
check_health_endpoints() {
    log_info "Checking service health endpoints..."

    local endpoints=(
        "http://localhost/api/health:API Gateway"
        "http://localhost:8001/health:Auth Service"
        "http://localhost:8002/health:User Service"
        "http://localhost:8003/health:Game Service"
        "http://localhost:8004/health:Table Service"
    )

    for endpoint_info in "${endpoints[@]}"; do
        increment_total
        local url=$(echo "$endpoint_info" | cut -d: -f1)
        local service_name=$(echo "$endpoint_info" | cut -d: -f2)

        if curl -f -s --max-time 10 "$url" >/dev/null 2>&1; then
            log_success "$service_name health check passed"
        else
            log_error "$service_name health check failed"
        fi
    done
}

# Check database connectivity
check_database_connectivity() {
    log_info "Checking database connectivity..."

    # PostgreSQL
    increment_total
    if docker exec poker-postgres pg_isready -U poker >/dev/null 2>&1; then
        log_success "PostgreSQL is accepting connections"
    else
        log_error "PostgreSQL is not accepting connections"
    fi

    # Redis
    increment_total
    if docker exec poker-redis redis-cli ping 2>/dev/null | grep -q PONG; then
        log_success "Redis is responding to ping"
    else
        log_error "Redis is not responding to ping"
    fi
}

# Check database performance
check_database_performance() {
    log_info "Checking database performance..."

    # PostgreSQL connection count
    increment_total
    local pg_connections=$(docker exec poker-postgres psql -U poker -t -c "SELECT count(*) FROM pg_stat_activity;" 2>/dev/null | tr -d ' \n' || echo "0")
    if [[ "$pg_connections" =~ ^[0-9]+$ ]] && [ "$pg_connections" -lt 80 ]; then
        log_success "PostgreSQL connections: $pg_connections (healthy)"
    elif [[ "$pg_connections" =~ ^[0-9]+$ ]] && [ "$pg_connections" -lt 95 ]; then
        log_warning "PostgreSQL connections: $pg_connections (high)"
    else
        log_error "PostgreSQL connections: $pg_connections (critical or invalid)"
    fi

    # Redis memory usage
    increment_total
    local redis_memory=$(docker exec poker-redis redis-cli info memory 2>/dev/null | grep "used_memory_human:" | cut -d: -f2 | tr -d '\r' || echo "N/A")
    if [ "$redis_memory" != "N/A" ]; then
        log_success "Redis memory usage: $redis_memory"
    else
        log_error "Could not retrieve Redis memory usage"
    fi
}

# Check system resources
check_system_resources() {
    log_info "Checking system resources..."

    # Disk space
    increment_total
    local disk_usage=$(df "$PROJECT_ROOT" | awk 'NR==2 {print $5}' | sed 's/%//')
    if [ "$disk_usage" -lt 80 ]; then
        log_success "Disk usage: ${disk_usage}% (healthy)"
    elif [ "$disk_usage" -lt 90 ]; then
        log_warning "Disk usage: ${disk_usage}% (high)"
    else
        log_error "Disk usage: ${disk_usage}% (critical)"
    fi

    # Memory usage
    increment_total
    local memory_usage=$(free | awk '/^Mem:/{printf "%.0f", $3/$2 * 100.0}')
    if [ "$memory_usage" -lt 80 ]; then
        log_success "Memory usage: ${memory_usage}% (healthy)"
    elif [ "$memory_usage" -lt 90 ]; then
        log_warning "Memory usage: ${memory_usage}% (high)"
    else
        log_error "Memory usage: ${memory_usage}% (critical)"
    fi

    # Load average
    increment_total
    local load_avg=$(uptime | awk -F'[a-z]:' '{ print $2 }' | awk '{print $1}' | tr -d ',')
    local cpu_cores=$(nproc)
    local load_percentage=$(echo "$load_avg * 100 / $cpu_cores" | bc -l | cut -d. -f1)

    if [ "$load_percentage" -lt 70 ]; then
        log_success "Load average: ${load_avg} (${load_percentage}% of ${cpu_cores} cores)"
    elif [ "$load_percentage" -lt 90 ]; then
        log_warning "Load average: ${load_avg} (${load_percentage}% of ${cpu_cores} cores)"
    else
        log_error "Load average: ${load_avg} (${load_percentage}% of ${cpu_cores} cores)"
    fi
}

# Check SSL certificates
check_ssl_certificates() {
    log_info "Checking SSL certificates..."

    increment_total
    local cert_file="$PROJECT_ROOT/docker/nginx/ssl/server.crt"

    if [ -f "$cert_file" ]; then
        local days_until_expiry=$(openssl x509 -in "$cert_file" -checkend $((30 * 86400)) && echo "valid" || echo "expiring")

        if [ "$days_until_expiry" = "valid" ]; then
            local expiry_date=$(openssl x509 -in "$cert_file" -noout -enddate | cut -d= -f2)
            log_success "SSL certificate is valid (expires: $expiry_date)"
        else
            log_warning "SSL certificate expires within 30 days"
        fi
    else
        log_error "SSL certificate file not found"
    fi
}

# Check Docker container health
check_container_health() {
    log_info "Checking Docker container health..."

    local containers=$(docker-compose -f "$DOCKER_COMPOSE_FILE" ps -q)

    for container in $containers; do
        increment_total
        local container_name=$(docker inspect --format='{{.Name}}' "$container" | sed 's/\///')
        local health_status=$(docker inspect --format='{{.State.Health.Status}}' "$container" 2>/dev/null || echo "none")

        case $health_status in
            "healthy")
                log_success "Container $container_name is healthy"
                ;;
            "unhealthy")
                log_error "Container $container_name is unhealthy"
                ;;
            "starting")
                log_warning "Container $container_name is still starting"
                ;;
            "none")
                # Check if container is running
                local status=$(docker inspect --format='{{.State.Status}}' "$container")
                if [ "$status" = "running" ]; then
                    log_success "Container $container_name is running (no health check configured)"
                else
                    log_error "Container $container_name is not running (status: $status)"
                fi
                ;;
            *)
                log_error "Container $container_name has unknown health status: $health_status"
                ;;
        esac
    done
}

# Check network connectivity
check_network_connectivity() {
    log_info "Checking network connectivity..."

    # Check internal network
    increment_total
    if docker network inspect poker-backend_poker-network >/dev/null 2>&1; then
        log_success "Docker network poker-backend_poker-network exists"
    else
        log_error "Docker network poker-backend_poker-network does not exist"
    fi

    # Check external connectivity
    increment_total
    if curl -f -s --max-time 5 https://www.google.com >/dev/null 2>&1; then
        log_success "External network connectivity is working"
    else
        log_warning "External network connectivity test failed"
    fi
}

# Check log files for errors
check_error_logs() {
    log_info "Checking for recent errors in logs..."

    increment_total
    local error_count=$(docker-compose -f "$DOCKER_COMPOSE_FILE" logs --since "1h" 2>&1 | grep -i -c "error\|exception\|fatal" || echo "0")

    if [ "$error_count" -eq 0 ]; then
        log_success "No errors found in recent logs"
    elif [ "$error_count" -lt 10 ]; then
        log_warning "Found $error_count errors in recent logs"
    else
        log_error "Found $error_count errors in recent logs (high)"
    fi
}

# Check monitoring services
check_monitoring() {
    log_info "Checking monitoring services..."

    # Prometheus
    increment_total
    if curl -f -s --max-time 10 "http://localhost:9090/-/healthy" >/dev/null 2>&1; then
        log_success "Prometheus is healthy"
    else
        log_error "Prometheus health check failed"
    fi

    # Grafana
    increment_total
    if curl -f -s --max-time 10 "http://localhost:3000/api/health" >/dev/null 2>&1; then
        log_success "Grafana is healthy"
    else
        log_error "Grafana health check failed"
    fi
}

# Generate health report summary
generate_summary() {
    echo ""
    echo "=================================================="
    echo "           HEALTH CHECK SUMMARY"
    echo "=================================================="
    echo "Total checks performed: $TOTAL_CHECKS"
    echo -e "Passed: ${GREEN}$PASSED_CHECKS${NC}"
    echo -e "Warnings: ${YELLOW}$WARNING_CHECKS${NC}"
    echo -e "Failed: ${RED}$FAILED_CHECKS${NC}"
    echo ""

    local health_percentage=$((PASSED_CHECKS * 100 / TOTAL_CHECKS))

    if [ "$FAILED_CHECKS" -eq 0 ]; then
        if [ "$WARNING_CHECKS" -eq 0 ]; then
            echo -e "Overall Status: ${GREEN}EXCELLENT${NC} (${health_percentage}%)"
        else
            echo -e "Overall Status: ${YELLOW}GOOD${NC} (${health_percentage}%) - Some warnings"
        fi
    elif [ "$FAILED_CHECKS" -lt 3 ]; then
        echo -e "Overall Status: ${YELLOW}DEGRADED${NC} (${health_percentage}%) - Minor issues"
    else
        echo -e "Overall Status: ${RED}CRITICAL${NC} (${health_percentage}%) - Major issues"
    fi

    echo ""
    echo "Next Steps:"

    if [ "$FAILED_CHECKS" -gt 0 ]; then
        echo "1. Address failed checks immediately"
        echo "2. Review error logs for root cause analysis"
        echo "3. Consider scaling resources if performance issues persist"
    fi

    if [ "$WARNING_CHECKS" -gt 0 ]; then
        echo "1. Monitor warning conditions closely"
        echo "2. Plan capacity upgrades if resource usage is high"
    fi

    if [ "$FAILED_CHECKS" -eq 0 ] && [ "$WARNING_CHECKS" -eq 0 ]; then
        echo "✅ System is healthy - continue monitoring"
    fi

    echo ""
    echo "Monitoring URLs:"
    echo "- Grafana Dashboard: http://localhost:3000"
    echo "- Prometheus Metrics: http://localhost:9090"
    echo "- API Health: http://localhost/api/health"
}

# Save results to file
save_results() {
    local timestamp=$(date '+%Y-%m-%d_%H-%M-%S')
    local report_file="$PROJECT_ROOT/health-check-report-${timestamp}.txt"

    {
        echo "Health Check Report - Generated: $(date)"
        echo "=================================================="
        echo "Total checks: $TOTAL_CHECKS"
        echo "Passed: $PASSED_CHECKS"
        echo "Warnings: $WARNING_CHECKS"
        echo "Failed: $FAILED_CHECKS"
        echo ""
        echo "Health Percentage: $((PASSED_CHECKS * 100 / TOTAL_CHECKS))%"
    } > "$report_file"

    log_info "Health report saved to: $report_file"
}

# Main execution function
main() {
    log_info "🏥 Starting Comprehensive Health Check"
    echo "========================================="
    echo "Timestamp: $(date)"
    echo "Environment: $(cat "$PROJECT_ROOT/.env" 2>/dev/null | grep "ENVIRONMENT=" | cut -d= -f2 || echo "Unknown")"
    echo ""

    # Run all health checks
    check_docker_services
    check_health_endpoints
    check_database_connectivity
    check_database_performance
    check_system_resources
    check_ssl_certificates
    check_container_health
    check_network_connectivity
    check_error_logs
    check_monitoring

    # Generate summary
    generate_summary

    # Save results
    save_results

    # Exit with appropriate code
    if [ "$FAILED_CHECKS" -gt 0 ]; then
        exit 1
    elif [ "$WARNING_CHECKS" -gt 0 ]; then
        exit 2
    else
        exit 0
    fi
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --help|-h)
            echo "Poker Game Health Check Script"
            echo ""
            echo "Usage: $0 [options]"
            echo ""
            echo "Options:"
            echo "  -h, --help     Show this help message"
            echo "  --quiet        Suppress non-error output"
            echo ""
            echo "Exit Codes:"
            echo "  0 - All checks passed"
            echo "  1 - One or more checks failed"
            echo "  2 - Warnings detected"
            echo ""
            exit 0
            ;;
        --quiet)
            exec > /dev/null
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