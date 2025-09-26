#!/bin/bash
# 測試服務健康檢查腳本
# 版本: 1.0.0
# 用途: 等待測試服務就緒

set -e

# 顏色定義
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
MAX_WAIT_TIME=300  # 最大等待時間（秒）
CHECK_INTERVAL=5   # 檢查間隔（秒）
REQUIRED_SERVICES=(
    "postgres:localhost:5433:PostgreSQL"
    "redis:localhost:6380:Redis"
)

# 可選服務（如果存在則檢查）
OPTIONAL_SERVICES=(
    "http:localhost:9001/health:Auth Service"
    "http:localhost:9002/health:Game Service"
    "http:localhost:9003/health:User Service"
)

# 日誌函數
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

# 檢查PostgreSQL
check_postgres() {
    local host=$1
    local port=$2
    local service_name=$3

    if command -v pg_isready &> /dev/null; then
        pg_isready -h "$host" -p "$port" -U testuser &> /dev/null
    else
        # 備用方法：使用nc檢查端口
        nc -z "$host" "$port" &> /dev/null
    fi
}

# 檢查Redis
check_redis() {
    local host=$1
    local port=$2
    local service_name=$3

    if command -v redis-cli &> /dev/null; then
        echo "ping" | timeout 3 redis-cli -h "$host" -p "$port" -a testpass &> /dev/null
    else
        # 備用方法：使用nc檢查端口
        nc -z "$host" "$port" &> /dev/null
    fi
}

# 檢查HTTP服務
check_http() {
    local url=$1
    local service_name=$2

    if command -v curl &> /dev/null; then
        curl -f -s --max-time 5 "$url" &> /dev/null
    elif command -v wget &> /dev/null; then
        timeout 5 wget --quiet --spider "$url" &> /dev/null
    else
        log_warning "curl 和 wget 都不可用，跳過HTTP檢查: $service_name"
        return 0
    fi
}

# 檢查單個服務
check_service() {
    local service_info=$1
    local is_required=${2:-true}

    IFS=':' read -r service_type address port_or_path service_name <<< "$service_info"

    case "$service_type" in
        "postgres")
            check_postgres "$address" "$port_or_path" "$service_name"
            ;;
        "redis")
            check_redis "$address" "$port_or_path" "$service_name"
            ;;
        "http")
            check_http "http://$address/$port_or_path" "$service_name"
            ;;
        *)
            log_warning "未知服務類型: $service_type"
            return 1
            ;;
    esac
}

# 等待服務就緒
wait_for_service() {
    local service_info=$1
    local is_required=${2:-true}
    local max_attempts=$((MAX_WAIT_TIME / CHECK_INTERVAL))
    local attempt=1

    IFS=':' read -r service_type address port_or_path service_name <<< "$service_info"

    log_info "等待 $service_name 就緒 ($address:$port_or_path)..."

    while [ $attempt -le $max_attempts ]; do
        if check_service "$service_info" "$is_required"; then
            log_success "$service_name 已就緒"
            return 0
        fi

        if [ $attempt -eq $max_attempts ]; then
            if [ "$is_required" = true ]; then
                log_error "$service_name 在 ${MAX_WAIT_TIME} 秒內未就緒"
                return 1
            else
                log_warning "$service_name 未就緒，但為可選服務，繼續執行"
                return 0
            fi
        fi

        log_info "$service_name 尚未就緒，等待中... (嘗試 $attempt/$max_attempts)"
        sleep $CHECK_INTERVAL
        ((attempt++))
    done
}

# 快速連接測試
quick_connection_test() {
    log_info "執行快速連接測試..."

    local all_ok=true

    # 檢查Docker服務是否運行
    if ! docker ps &> /dev/null; then
        log_warning "Docker 服務似乎未運行"
        all_ok=false
    fi

    # 檢查docker-compose服務
    if [ -f "docker-compose.test.yml" ]; then
        local running_services=$(docker-compose -f docker-compose.test.yml ps --services --filter "status=running" 2>/dev/null || echo "")
        if [ -z "$running_services" ]; then
            log_warning "沒有運行中的docker-compose服務"
        else
            log_info "運行中的服務: $running_services"
        fi
    fi

    if [ "$all_ok" = true ]; then
        log_success "快速連接測試通過"
    else
        log_warning "快速連接測試發現一些問題"
    fi
}

# 顯示服務狀態
show_service_status() {
    log_info "服務狀態檢查："
    echo

    # 檢查所有服務狀態
    for service_info in "${REQUIRED_SERVICES[@]}" "${OPTIONAL_SERVICES[@]}"; do
        IFS=':' read -r service_type address port_or_path service_name <<< "$service_info"

        printf "  %-15s " "$service_name:"
        if check_service "$service_info" false; then
            echo -e "${GREEN}✓ 就緒${NC}"
        else
            echo -e "${RED}✗ 未就緒${NC}"
        fi
    done

    echo
}

# 等待所有必需服務
wait_for_all_services() {
    log_info "等待所有必需服務就緒..."
    echo

    local failed_services=()

    # 等待必需服務
    for service_info in "${REQUIRED_SERVICES[@]}"; do
        if ! wait_for_service "$service_info" true; then
            failed_services+=("$service_info")
        fi
    done

    echo

    # 等待可選服務
    log_info "檢查可選服務..."
    for service_info in "${OPTIONAL_SERVICES[@]}"; do
        wait_for_service "$service_info" false
    done

    echo

    # 檢查是否有失敗的必需服務
    if [ ${#failed_services[@]} -gt 0 ]; then
        log_error "以下必需服務未能就緒："
        for failed in "${failed_services[@]}"; do
            IFS=':' read -r _ _ _ service_name <<< "$failed"
            log_error "  - $service_name"
        done
        return 1
    fi

    log_success "所有必需服務已就緒！"
    return 0
}

# 提供故障排除建議
troubleshooting_tips() {
    echo
    log_info "故障排除建議："
    echo "  1. 檢查Docker是否運行: docker ps"
    echo "  2. 檢查服務狀態: docker-compose -f docker-compose.test.yml ps"
    echo "  3. 查看服務日誌: docker-compose -f docker-compose.test.yml logs [service-name]"
    echo "  4. 重啟服務: docker-compose -f docker-compose.test.yml restart [service-name]"
    echo "  5. 完全重建: docker-compose -f docker-compose.test.yml down && docker-compose -f docker-compose.test.yml up -d"
    echo
    echo "常用除錯指令："
    echo "  - 檢查PostgreSQL: pg_isready -h localhost -p 5433 -U testuser"
    echo "  - 檢查Redis: redis-cli -h localhost -p 6380 -a testpass ping"
    echo "  - 檢查端口: netstat -tlnp | grep :5433"
    echo
}

# 主函數
main() {
    local show_status=false
    local skip_optional=false

    # 處理參數
    while [[ $# -gt 0 ]]; do
        case $1 in
            --status|-s)
                show_status=true
                shift
                ;;
            --skip-optional|-o)
                skip_optional=true
                shift
                ;;
            --help|-h)
                echo "用法: $0 [選項]"
                echo
                echo "選項:"
                echo "  --status, -s      只顯示服務狀態，不等待"
                echo "  --skip-optional, -o  跳過可選服務檢查"
                echo "  --help, -h        顯示此幫助資訊"
                echo
                exit 0
                ;;
            *)
                log_warning "未知參數: $1"
                shift
                ;;
        esac
    done

    echo -e "${BLUE}🔍 撲克遊戲測試服務健康檢查${NC}"
    echo

    # 如果只是檢查狀態
    if [ "$show_status" = true ]; then
        quick_connection_test
        show_service_status
        exit 0
    fi

    # 如果跳過可選服務
    if [ "$skip_optional" = true ]; then
        OPTIONAL_SERVICES=()
    fi

    # 執行完整檢查
    quick_connection_test
    echo

    if wait_for_all_services; then
        echo
        show_service_status
        echo -e "${GREEN}🎉 所有服務健康檢查通過！測試環境已就緒。${NC}"
        exit 0
    else
        echo
        show_service_status
        troubleshooting_tips
        echo -e "${RED}❌ 部分服務健康檢查失敗。${NC}"
        exit 1
    fi
}

# 執行主函數
main "$@"