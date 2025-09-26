#!/bin/bash
# 撲克遊戲測試環境設置腳本
# 版本: 1.0.0
# 更新日期: 2025-01-25

set -e

# 顏色定義
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置變數
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
TEST_DB_NAME="poker_test"
TEST_DB_USER="testuser"
TEST_DB_PASSWORD="testpass"
TEST_REDIS_PASSWORD="testpass"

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

# 錯誤處理
error_handler() {
    log_error "腳本執行失敗於第 $1 行"
    cleanup_on_error
    exit 1
}

trap 'error_handler $LINENO' ERR

# 錯誤時清理
cleanup_on_error() {
    log_warning "執行清理操作..."
    cd "$PROJECT_ROOT"
    docker-compose -f docker-compose.test.yml down --remove-orphans 2>/dev/null || true
}

# 檢查系統依賴
check_system_dependencies() {
    log_info "檢查系統依賴..."

    # 檢查必需的命令
    local required_commands=("docker" "docker-compose" "go")
    for cmd in "${required_commands[@]}"; do
        if ! command -v "$cmd" &> /dev/null; then
            log_error "$cmd 未安裝或不在 PATH 中"
            exit 1
        fi
    done

    # 檢查Docker是否運行
    if ! docker info &> /dev/null; then
        log_error "Docker 服務未運行，請啟動 Docker"
        exit 1
    fi

    # 檢查Go版本
    local go_version=$(go version | awk '{print $3}' | sed 's/go//')
    log_info "Go版本: $go_version"

    # 檢查Docker Compose版本
    local compose_version=$(docker-compose --version | awk '{print $3}' | sed 's/,//')
    log_info "Docker Compose版本: $compose_version"

    log_success "系統依賴檢查完成"
}

# 創建必要目錄
create_directories() {
    log_info "創建測試目錄結構..."

    local directories=(
        "test-results"
        "test-results/unit"
        "test-results/integration"
        "test-results/e2e"
        "test-results/coverage"
        "test-results/performance"
        "test-results/security"
        "test-results/unity"
        "test-results/reports"
        "test-scenarios"
        "configs"
        "migrations"
        "poker-backend/tests/unit"
        "poker-backend/tests/integration"
        "poker-backend/tests/e2e"
        "poker-backend/tests/performance"
        "poker-backend/pkg/testutil"
    )

    cd "$PROJECT_ROOT"
    for dir in "${directories[@]}"; do
        mkdir -p "$dir"
        log_info "創建目錄: $dir"
    done

    log_success "目錄結構創建完成"
}

# 生成配置文件
generate_config_files() {
    log_info "生成測試配置文件..."

    # Redis測試配置
    cat > "$PROJECT_ROOT/configs/redis-test.conf" << 'EOF'
# Redis測試環境配置
port 6379
bind 0.0.0.0
protected-mode no
tcp-backlog 511
timeout 0
tcp-keepalive 300
daemonize no
supervised no
pidfile /var/run/redis_6379.pid
loglevel notice
logfile ""
databases 16
always-show-logo yes
save 900 1
save 300 10
save 60 10000
stop-writes-on-bgsave-error yes
rdbcompression yes
rdbchecksum yes
dbfilename dump.rdb
dir ./
replica-serve-stale-data yes
replica-read-only yes
repl-diskless-sync no
repl-diskless-sync-delay 5
repl-ping-replica-period 10
repl-timeout 60
repl-disable-tcp-nodelay no
repl-backlog-size 1mb
repl-backlog-ttl 3600
replica-priority 100
maxmemory-policy allkeys-lru
lazyfree-lazy-eviction no
lazyfree-lazy-expire no
lazyfree-lazy-server-del no
replica-lazy-flush no
appendonly no
appendfilename "appendonly.aof"
appendfsync everysec
no-appendfsync-on-rewrite no
auto-aof-rewrite-percentage 100
auto-aof-rewrite-min-size 64mb
aof-load-truncated yes
aof-use-rdb-preamble yes
lua-time-limit 5000
slowlog-log-slower-than 10000
slowlog-max-len 128
latency-monitor-threshold 0
notify-keyspace-events ""
hash-max-ziplist-entries 512
hash-max-ziplist-value 64
list-max-ziplist-size -2
list-compress-depth 0
set-max-intset-entries 512
zset-max-ziplist-entries 128
zset-max-ziplist-value 64
hll-sparse-max-bytes 3000
stream-node-max-bytes 4096
stream-node-max-entries 100
activerehashing yes
client-output-buffer-limit normal 0 0 0
client-output-buffer-limit replica 256mb 64mb 60
client-output-buffer-limit pubsub 32mb 8mb 60
hz 10
dynamic-hz yes
aof-rewrite-incremental-fsync yes
rdb-save-incremental-fsync yes
EOF

    # Prometheus測試配置
    cat > "$PROJECT_ROOT/configs/prometheus-test.yml" << 'EOF'
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:

scrape_configs:
  - job_name: 'auth-service'
    static_configs:
      - targets: ['auth-service-test:9001']
    metrics_path: '/metrics'

  - job_name: 'game-service'
    static_configs:
      - targets: ['game-service-test:9002']
    metrics_path: '/metrics'

  - job_name: 'user-service'
    static_configs:
      - targets: ['user-service-test:9003']
    metrics_path: '/metrics'

  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres-test:5432']

  - job_name: 'redis'
    static_configs:
      - targets: ['redis-test:6379']
EOF

    # 測試配置文件
    cat > "$PROJECT_ROOT/testconfig.json" << 'EOF'
{
  "environments": {
    "unit": {
      "database": {
        "host": "localhost",
        "port": 5433,
        "name": "poker_test_unit",
        "user": "testuser",
        "password": "testpass",
        "ssl_mode": "disable"
      },
      "redis": {
        "host": "localhost",
        "port": 6380,
        "password": "testpass",
        "database": 14
      },
      "timeouts": {
        "short": "5s",
        "medium": "30s",
        "long": "2m"
      }
    },
    "integration": {
      "database": {
        "host": "localhost",
        "port": 5433,
        "name": "poker_test_integration",
        "user": "testuser",
        "password": "testpass"
      },
      "services": {
        "auth": "localhost:9001",
        "game": "localhost:9002",
        "user": "localhost:9003"
      },
      "timeouts": {
        "short": "10s",
        "medium": "1m",
        "long": "5m"
      }
    },
    "e2e": {
      "unity_client": {
        "executable_path": "./builds/poker-game-test.exe",
        "headless": true,
        "screen_resolution": "1920x1080"
      },
      "load_testing": {
        "concurrent_users": 100,
        "test_duration": "10m",
        "ramp_up_time": "2m"
      }
    }
  },
  "coverage": {
    "targets": {
      "go_backend": 80,
      "unity_client": 70,
      "integration": 60
    },
    "exclude_patterns": [
      "*/mocks/*",
      "*/testutil/*",
      "*_test.go",
      "*/vendor/*"
    ]
  },
  "reporting": {
    "formats": ["html", "xml", "json"],
    "output_dir": "./test-results",
    "include_coverage": true,
    "include_performance": true
  }
}
EOF

    log_success "配置文件生成完成"
}

# 設置Go測試環境
setup_go_environment() {
    log_info "設置Go測試環境..."

    # 檢查是否存在Go後端目錄
    if [ ! -d "$PROJECT_ROOT/poker-backend" ]; then
        log_warning "poker-backend目錄不存在，創建基礎結構..."
        mkdir -p "$PROJECT_ROOT/poker-backend"
        cd "$PROJECT_ROOT/poker-backend"

        # 初始化Go模組
        if [ ! -f "go.mod" ]; then
            go mod init poker-backend
            log_info "初始化Go模組"
        fi

        # 創建基礎目錄結構
        mkdir -p cmd/auth cmd/game cmd/user
        mkdir -p internal/auth internal/game internal/user internal/common
        mkdir -p pkg/database pkg/redis pkg/grpc pkg/testutil
        mkdir -p tests/unit tests/integration tests/e2e tests/performance
        mkdir -p api/proto
    fi

    cd "$PROJECT_ROOT/poker-backend"

    # 安裝測試依賴
    log_info "安裝Go測試依賴..."

    # 基本依賴
    go get github.com/stretchr/testify
    go get github.com/golang/mock/gomock
    go get github.com/golang/mock/mockgen
    go get github.com/DATA-DOG/go-sqlmock
    go get github.com/alicebob/miniredis/v2

    # gRPC依賴
    go get google.golang.org/grpc
    go get google.golang.org/protobuf/proto

    # 資料庫依賴
    go get github.com/lib/pq
    go get github.com/go-redis/redis/v8

    # 配置和日誌
    go get github.com/spf13/viper
    go get github.com/sirupsen/logrus

    # 測試工具
    go get github.com/gavv/httpexpect/v2
    go get github.com/testcontainers/testcontainers-go

    go mod tidy

    log_success "Go測試環境設置完成"
}

# 創建基礎測試文件
create_basic_test_files() {
    log_info "創建基礎測試文件..."

    # Go測試工具包
    cat > "$PROJECT_ROOT/poker-backend/pkg/testutil/database.go" << 'EOF'
package testutil

import (
    "database/sql"
    "fmt"
    "testing"

    "github.com/DATA-DOG/go-sqlmock"
    _ "github.com/lib/pq"
)

// TestDB 測試資料庫包裝器
type TestDB struct {
    DB   *sql.DB
    Mock sqlmock.Sqlmock
}

// NewTestDB 創建測試資料庫連接
func NewTestDB(t *testing.T) *TestDB {
    db, mock, err := sqlmock.New()
    if err != nil {
        t.Fatalf("創建模擬資料庫失敗: %v", err)
    }

    return &TestDB{
        DB:   db,
        Mock: mock,
    }
}

// Close 關閉測試資料庫連接
func (tdb *TestDB) Close() {
    tdb.DB.Close()
}

// NewRealTestDB 創建真實測試資料庫連接
func NewRealTestDB(t *testing.T) *sql.DB {
    dsn := "host=localhost port=5433 user=testuser password=testpass dbname=poker_test sslmode=disable"
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        t.Fatalf("連接測試資料庫失敗: %v", err)
    }

    if err := db.Ping(); err != nil {
        t.Fatalf("測試資料庫連接失敗: %v", err)
    }

    return db
}
EOF

    # Go測試工具助手
    cat > "$PROJECT_ROOT/poker-backend/pkg/testutil/helpers.go" << 'EOF'
package testutil

import (
    "encoding/json"
    "io"
    "net/http"
    "strings"
    "testing"
)

// AssertEqual 斷言相等
func AssertEqual(t *testing.T, expected, actual interface{}, message string) {
    if expected != actual {
        t.Errorf("%s: expected %v, got %v", message, expected, actual)
    }
}

// AssertNotNil 斷言不為空
func AssertNotNil(t *testing.T, value interface{}, message string) {
    if value == nil {
        t.Errorf("%s: expected non-nil value", message)
    }
}

// AssertNil 斷言為空
func AssertNil(t *testing.T, value interface{}, message string) {
    if value != nil {
        t.Errorf("%s: expected nil value, got %v", message, value)
    }
}

// ParseJSONResponse 解析JSON響應
func ParseJSONResponse(t *testing.T, resp *http.Response, target interface{}) {
    defer resp.Body.Close()
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        t.Fatalf("讀取響應失敗: %v", err)
    }

    if err := json.Unmarshal(body, target); err != nil {
        t.Fatalf("解析JSON失敗: %v", err)
    }
}

// CreateJSONRequest 創建JSON請求
func CreateJSONRequest(t *testing.T, method, url string, payload interface{}) *http.Request {
    var body io.Reader
    if payload != nil {
        jsonBytes, err := json.Marshal(payload)
        if err != nil {
            t.Fatalf("序列化JSON失敗: %v", err)
        }
        body = strings.NewReader(string(jsonBytes))
    }

    req, err := http.NewRequest(method, url, body)
    if err != nil {
        t.Fatalf("創建請求失敗: %v", err)
    }

    req.Header.Set("Content-Type", "application/json")
    return req
}
EOF

    # 基礎單元測試樣板
    mkdir -p "$PROJECT_ROOT/poker-backend/internal/common"
    cat > "$PROJECT_ROOT/poker-backend/internal/common/card_test.go" << 'EOF'
package common

import (
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestCard_String(t *testing.T) {
    tests := []struct {
        name     string
        card     Card
        expected string
    }{
        {
            name:     "Ace of Spades",
            card:     Card{Suit: Spades, Value: Ace},
            expected: "Ace of Spades",
        },
        {
            name:     "King of Hearts",
            card:     Card{Suit: Hearts, Value: King},
            expected: "King of Hearts",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := tt.card.String()
            assert.Equal(t, tt.expected, result)
        })
    }
}

func TestCard_Value(t *testing.T) {
    tests := []struct {
        name     string
        card     Card
        expected int
    }{
        {"Ace", Card{Value: Ace}, 14},
        {"King", Card{Value: King}, 13},
        {"Queen", Card{Value: Queen}, 12},
        {"Jack", Card{Value: Jack}, 11},
        {"Ten", Card{Value: Ten}, 10},
        {"Two", Card{Value: Two}, 2},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := tt.card.NumericValue()
            assert.Equal(t, tt.expected, result)
        })
    }
}

// 基礎卡牌結構體定義（需要實際實現）
type CardSuit int
type CardValue int

const (
    Spades CardSuit = iota
    Hearts
    Diamonds
    Clubs
)

const (
    Two CardValue = iota + 2
    Three
    Four
    Five
    Six
    Seven
    Eight
    Nine
    Ten
    Jack
    Queen
    King
    Ace
)

type Card struct {
    Suit  CardSuit
    Value CardValue
}

func (c Card) String() string {
    suits := map[CardSuit]string{
        Spades:   "Spades",
        Hearts:   "Hearts",
        Diamonds: "Diamonds",
        Clubs:    "Clubs",
    }

    values := map[CardValue]string{
        Two:   "Two",
        Three: "Three",
        Four:  "Four",
        Five:  "Five",
        Six:   "Six",
        Seven: "Seven",
        Eight: "Eight",
        Nine:  "Nine",
        Ten:   "Ten",
        Jack:  "Jack",
        Queen: "Queen",
        King:  "King",
        Ace:   "Ace",
    }

    return values[c.Value] + " of " + suits[c.Suit]
}

func (c Card) NumericValue() int {
    if c.Value == Ace {
        return 14
    }
    return int(c.Value)
}
EOF

    log_success "基礎測試文件創建完成"
}

# 設置測試資料庫
setup_test_database() {
    log_info "設置測試資料庫..."

    cd "$PROJECT_ROOT"

    # 啟動PostgreSQL測試容器
    log_info "啟動PostgreSQL測試容器..."
    docker-compose -f docker-compose.test.yml up -d postgres-test

    # 等待資料庫就緒
    log_info "等待資料庫就緒..."
    sleep 15

    # 檢查資料庫連接
    local max_attempts=10
    local attempt=1

    while [ $attempt -le $max_attempts ]; do
        if docker exec $(docker-compose -f docker-compose.test.yml ps -q postgres-test) \
            pg_isready -U $TEST_DB_USER -d $TEST_DB_NAME &>/dev/null; then
            log_success "資料庫連接成功"
            break
        fi

        if [ $attempt -eq $max_attempts ]; then
            log_error "資料庫連接失敗"
            exit 1
        fi

        log_info "等待資料庫就緒... (嘗試 $attempt/$max_attempts)"
        sleep 5
        ((attempt++))
    done

    # 執行資料庫初始化
    if [ -f "migrations/test_data_schema.sql" ]; then
        log_info "執行測試資料庫架構初始化..."
        docker exec -i $(docker-compose -f docker-compose.test.yml ps -q postgres-test) \
            psql -U $TEST_DB_USER -d $TEST_DB_NAME < migrations/test_data_schema.sql
        log_success "測試資料庫架構初始化完成"
    else
        log_warning "測試資料庫架構文件不存在，跳過初始化"
    fi

    log_success "測試資料庫設置完成"
}

# 設置Redis測試環境
setup_test_redis() {
    log_info "設置Redis測試環境..."

    cd "$PROJECT_ROOT"

    # 啟動Redis測試容器
    log_info "啟動Redis測試容器..."
    docker-compose -f docker-compose.test.yml up -d redis-test

    # 等待Redis就緒
    log_info "等待Redis就緒..."
    sleep 10

    # 檢查Redis連接
    local max_attempts=5
    local attempt=1

    while [ $attempt -le $max_attempts ]; do
        if docker exec $(docker-compose -f docker-compose.test.yml ps -q redis-test) \
            redis-cli -a $TEST_REDIS_PASSWORD ping &>/dev/null; then
            log_success "Redis連接成功"
            break
        fi

        if [ $attempt -eq $max_attempts ]; then
            log_error "Redis連接失敗"
            exit 1
        fi

        log_info "等待Redis就緒... (嘗試 $attempt/$max_attempts)"
        sleep 3
        ((attempt++))
    done

    log_success "Redis測試環境設置完成"
}

# 驗證測試環境
verify_test_environment() {
    log_info "驗證測試環境..."

    # 檢查服務狀態
    log_info "檢查Docker服務狀態..."
    if ! docker-compose -f docker-compose.test.yml ps | grep -q "Up"; then
        log_warning "部分測試服務未正常啟動"
    else
        log_success "測試服務正常運行"
    fi

    # 測試Go環境
    if [ -d "$PROJECT_ROOT/poker-backend" ]; then
        cd "$PROJECT_ROOT/poker-backend"
        if go mod verify &>/dev/null; then
            log_success "Go模組驗證通過"
        else
            log_warning "Go模組驗證失敗"
        fi
    fi

    # 測試資料庫連接
    if command -v psql &>/dev/null; then
        if PGPASSWORD=$TEST_DB_PASSWORD psql -h localhost -p 5433 -U $TEST_DB_USER -d $TEST_DB_NAME -c "SELECT 1;" &>/dev/null; then
            log_success "資料庫連接測試通過"
        else
            log_warning "資料庫連接測試失敗"
        fi
    else
        log_warning "psql未安裝，跳過資料庫連接測試"
    fi

    log_success "測試環境驗證完成"
}

# 生成測試環境資訊
generate_environment_info() {
    log_info "生成測試環境資訊..."

    cat > "$PROJECT_ROOT/test-environment-info.txt" << EOF
# 撲克遊戲測試環境資訊
生成時間: $(date)

## 服務端點
- PostgreSQL: localhost:5433
- Redis: localhost:6380
- 資料庫名稱: $TEST_DB_NAME
- 資料庫用戶: $TEST_DB_USER

## Docker服務狀態
$(docker-compose -f docker-compose.test.yml ps 2>/dev/null || echo "服務未啟動")

## Go環境
- Go版本: $(go version 2>/dev/null || echo "未安裝")
- GOPATH: $GOPATH
- GOROOT: $GOROOT

## 測試目錄
- 測試結果: ./test-results/
- 測試場景: ./test-scenarios/
- 配置文件: ./configs/

## 常用指令
- 啟動測試服務: make start-services
- 執行單元測試: make test-unit
- 執行全部測試: make test-all
- 停止測試服務: make stop-services
- 清理環境: make cleanup-test-env

## 配置文件
- 主配置: ./testconfig.json
- Redis配置: ./configs/redis-test.conf
- Prometheus配置: ./configs/prometheus-test.yml
EOF

    log_success "環境資訊文件已生成: test-environment-info.txt"
}

# 主執行函數
main() {
    log_info "開始設置撲克遊戲測試環境..."
    echo

    check_system_dependencies
    echo

    create_directories
    echo

    generate_config_files
    echo

    setup_go_environment
    echo

    create_basic_test_files
    echo

    setup_test_database
    echo

    setup_test_redis
    echo

    verify_test_environment
    echo

    generate_environment_info
    echo

    log_success "測試環境設置完成！"
    echo

    echo -e "${GREEN}🎉 撲克遊戲測試環境已成功設置！${NC}"
    echo
    echo -e "${BLUE}下一步操作：${NC}"
    echo "  1. 執行基本測試: make test-unit"
    echo "  2. 查看環境狀態: make status"
    echo "  3. 開始開發測試: 編輯 poker-backend/tests/ 目錄下的文件"
    echo
    echo -e "${BLUE}測試服務端點：${NC}"
    echo "  - PostgreSQL: localhost:5433"
    echo "  - Redis: localhost:6380"
    echo
    echo -e "${BLUE}更多資訊：${NC}"
    echo "  - 環境資訊: test-environment-info.txt"
    echo "  - 配置文件: testconfig.json"
    echo "  - 幫助指令: make help"
    echo
}

# 執行主函數
main "$@"