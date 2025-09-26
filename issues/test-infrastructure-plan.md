# 撲克遊戲測試基礎設施實施計畫

## 現有測試架構分析

### 1. 當前測試架構狀況
經過研究，目前專案的測試架構如下：

#### **現有測試專案**
- **ClientTests** (.NET 6.0): 手動客戶端測試，主要用於網路連線測試
- **ClientMenuTests** (.NET 6.0): 選單功能手動測試
- **TestProjectWinner** (.NET 5.0): NUnit單元測試，主要測試撲克牌型比較邏輯
- **Unity Tests**: Unity專案中尚無正式的測試架構

#### **架構評估**
✅ **優點**：
- 已有基本的單元測試框架 (NUnit)
- 具備撲克核心邏輯測試
- 有簡單的客戶端整合測試

❌ **不足**：
- 缺乏系統性測試架構
- 測試覆蓋率低 (估計<30%)
- 缺乏自動化CI/CD管線
- Unity客戶端無測試框架
- 缺乏整合測試和端到端測試
- 測試資料管理不完善

### 2. 遷移挑戰
- **舊架構**: .NET 6.0 單體應用
- **新架構**: Golang gRPC微服務 + Unity客戶端
- **需求**: 保持向後相容性的同時建立新測試架構

## 測試基礎設施設計

### 1. 測試環境架構

```
┌─────────────────────────────────────────────────┐
│                 測試環境架構                      │
├─────────────────────────────────────────────────┤
│                                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────┐ │
│  │ CI/CD 管線  │  │  測試資料庫  │  │ 監控系統 │ │
│  │(GitHub      │  │(PostgreSQL  │  │(測試指標 │ │
│  │ Actions)    │  │ + Redis)    │  │ 收集)   │ │
│  └─────────────┘  └─────────────┘  └─────────┘ │
│                                                 │
│  ┌─────────────────────────────────────────────┐│
│  │            測試執行層                        ││
│  ├─────────────┬─────────────┬─────────────────┤│
│  │ Go後端測試   │Unity客戶端   │  整合測試       ││
│  │- 單元測試    │測試          │- API契約測試    ││
│  │- 整合測試    │- 編輯模式    │- 端到端測試     ││
│  │- API測試     │- 播放模式    │- 效能測試       ││
│  └─────────────┴─────────────┴─────────────────┘│
│                                                 │
│  ┌─────────────────────────────────────────────┐│
│  │           服務容器化層                       ││
│  ├─────────────┬─────────────┬─────────────────┤│
│  │Auth Service │Game Service │ User Service    ││
│  │(Docker)     │(Docker)     │ (Docker)        ││
│  └─────────────┴─────────────┴─────────────────┘│
└─────────────────────────────────────────────────┘
```

### 2. CI/CD管線設計

#### **GitHub Actions 工作流程**
```yaml
# .github/workflows/test-pipeline.yml
name: Comprehensive Test Pipeline

on:
  push:
    branches: [ main, develop, feature/* ]
  pull_request:
    branches: [ main ]

jobs:
  # 階段1: 靜態分析和快速驗證
  static-analysis:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v3

      - name: Go Lint and Format Check
        run: |
          go fmt ./...
          golangci-lint run ./...

      - name: Unity C# Analysis
        uses: game-ci/unity-builder@v2
        with:
          unityVersion: 2022.3.55f1
          targetPlatform: StandaloneLinux64
          buildMethod: BuildScript.RunStaticAnalysis

  # 階段2: 單元測試並行執行
  unit-tests:
    needs: static-analysis
    strategy:
      matrix:
        platform: [ubuntu-latest, windows-latest, macos-latest]
    runs-on: ${{ matrix.platform }}

    services:
      postgres:
        image: postgres:13
        env:
          POSTGRES_PASSWORD: testpass
          POSTGRES_DB: poker_test
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    steps:
      - name: Setup Test Dependencies
        run: |
          # 安裝Go測試依賴
          go mod download
          go install github.com/golang/mock/mockgen@latest

      - name: Run Go Unit Tests
        run: |
          go test -v -race -coverprofile=coverage.out ./...
          go tool cover -html=coverage.out -o coverage.html

      - name: Run Unity Tests
        uses: game-ci/unity-test-runner@v2
        with:
          unityVersion: 2022.3.55f1
          testMode: EditMode
          artifactsPath: test-results

      - name: Upload Coverage
        uses: codecov/codecov-action@v3
        with:
          file: ./coverage.out

  # 階段3: 整合測試
  integration-tests:
    needs: unit-tests
    runs-on: ubuntu-latest

    steps:
      - name: Start Test Environment
        run: |
          docker-compose -f docker-compose.test.yml up -d
          ./scripts/wait-for-services.sh

      - name: Run Integration Tests
        run: |
          go test -v -tags=integration ./tests/integration/...

      - name: Run Unity Integration Tests
        uses: game-ci/unity-test-runner@v2
        with:
          unityVersion: 2022.3.55f1
          testMode: PlayMode

  # 階段4: 端到端測試
  e2e-tests:
    needs: integration-tests
    runs-on: ubuntu-latest

    steps:
      - name: Deploy Test Environment
        run: |
          docker-compose -f docker-compose.e2e.yml up -d

      - name: Run E2E Test Suite
        run: |
          ./scripts/run-e2e-tests.sh

      - name: Performance Baseline Tests
        run: |
          go test -v -tags=performance ./tests/performance/...

  # 階段5: 安全性和合規檢查
  security-compliance:
    needs: [unit-tests]
    runs-on: ubuntu-latest

    steps:
      - name: Security Vulnerability Scan
        run: |
          # Go 安全掃描
          go install golang.org/x/vuln/cmd/govulncheck@latest
          govulncheck ./...

      - name: SAST Analysis
        uses: github/super-linter@v4
        env:
          DEFAULT_BRANCH: main
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

### 3. Docker測試環境配置

#### **docker-compose.test.yml**
```yaml
version: '3.8'

services:
  # 測試資料庫
  postgres-test:
    image: postgres:13
    environment:
      POSTGRES_DB: poker_test
      POSTGRES_USER: testuser
      POSTGRES_PASSWORD: testpass
    ports:
      - "5433:5432"
    volumes:
      - ./migrations:/docker-entrypoint-initdb.d/

  redis-test:
    image: redis:6-alpine
    ports:
      - "6380:6379"
    command: redis-server --requirepass testpass

  # 微服務容器
  auth-service-test:
    build:
      context: ./poker-backend
      dockerfile: cmd/auth/Dockerfile.test
    environment:
      DB_HOST: postgres-test
      DB_PORT: 5432
      DB_NAME: poker_test
      DB_USER: testuser
      DB_PASSWORD: testpass
      REDIS_HOST: redis-test
      REDIS_PORT: 6379
      REDIS_PASSWORD: testpass
    depends_on:
      - postgres-test
      - redis-test
    ports:
      - "9001:9001"

  game-service-test:
    build:
      context: ./poker-backend
      dockerfile: cmd/game/Dockerfile.test
    environment:
      DB_HOST: postgres-test
      REDIS_HOST: redis-test
      AUTH_SERVICE_URL: auth-service-test:9001
    depends_on:
      - postgres-test
      - redis-test
      - auth-service-test
    ports:
      - "9002:9002"

  user-service-test:
    build:
      context: ./poker-backend
      dockerfile: cmd/user/Dockerfile.test
    environment:
      DB_HOST: postgres-test
      AUTH_SERVICE_URL: auth-service-test:9001
    depends_on:
      - postgres-test
      - auth-service-test
    ports:
      - "9003:9003"

  # 測試協調器
  test-orchestrator:
    build:
      context: ./
      dockerfile: Dockerfile.test-orchestrator
    depends_on:
      - auth-service-test
      - game-service-test
      - user-service-test
    volumes:
      - ./test-results:/app/results
    command: ["./scripts/run-comprehensive-tests.sh"]
```

## 測試資料庫配置方案

### 1. 測試資料庫架構

#### **PostgreSQL測試資料庫**
```sql
-- test-db-schema.sql
CREATE SCHEMA IF NOT EXISTS test_data;

-- 用戶測試資料表
CREATE TABLE test_data.test_users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    tokens BIGINT DEFAULT 1000,
    xp INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    test_scenario VARCHAR(100) -- 測試場景標識
);

-- 遊戲桌測試資料表
CREATE TABLE test_data.test_game_tables (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    max_players INTEGER DEFAULT 6,
    min_tokens BIGINT DEFAULT 100,
    status VARCHAR(20) DEFAULT 'waiting',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    test_scenario VARCHAR(100)
);

-- 測試會話追蹤表
CREATE TABLE test_data.test_sessions (
    id SERIAL PRIMARY KEY,
    session_name VARCHAR(100) UNIQUE NOT NULL,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    ended_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'running',
    test_results JSONB,
    metadata JSONB
);
```

#### **Redis測試快取配置**
```yaml
# redis-test-config.yml
databases: 16
test-database: 15  # 專用測試資料庫

# 測試鍵命名規範
key-patterns:
  user-session: "test:session:user:{user_id}"
  game-state: "test:game:{table_id}:state"
  test-data: "test:data:{scenario}:{entity_type}:{id}"

# 測試快取策略
cache-policies:
  test-user-data:
    ttl: 3600  # 1小時
    eviction: "allkeys-lru"
  game-test-state:
    ttl: 1800  # 30分鐘
    eviction: "volatile-ttl"
```

### 2. 測試資料管理

#### **測試資料工廠 (Go)**
```go
// pkg/testutil/factory.go
package testutil

import (
    "database/sql"
    "time"
    "github.com/google/uuid"
    "github.com/bxcodec/faker/v3"
)

type TestDataFactory struct {
    db       *sql.DB
    scenario string
}

func NewTestDataFactory(db *sql.DB, scenario string) *TestDataFactory {
    return &TestDataFactory{
        db:       db,
        scenario: scenario,
    }
}

// 創建測試用戶
func (f *TestDataFactory) CreateTestUser(overrides ...func(*TestUser)) *TestUser {
    user := &TestUser{
        ID:       uuid.New().String(),
        Username: faker.Username(),
        Email:    faker.Email(),
        Tokens:   1000,
        XP:       0,
        CreatedAt: time.Now(),
        TestScenario: f.scenario,
    }

    for _, override := range overrides {
        override(user)
    }

    f.insertTestUser(user)
    return user
}

// 創建測試遊戲桌
func (f *TestDataFactory) CreateTestGameTable(playerCount int) *TestGameTable {
    table := &TestGameTable{
        ID:          uuid.New().String(),
        Name:        faker.Name() + "'s Table",
        MaxPlayers:  6,
        MinTokens:   100,
        Status:      "waiting",
        TestScenario: f.scenario,
    }

    f.insertTestGameTable(table)

    // 創建指定數量的玩家
    for i := 0; i < playerCount; i++ {
        user := f.CreateTestUser()
        f.JoinUserToTable(user.ID, table.ID)
    }

    return table
}

// 創建完整遊戲場景
func (f *TestDataFactory) CreateGameScenario(scenario string) *GameScenario {
    f.scenario = scenario

    switch scenario {
    case "royal_flush_showdown":
        return f.createRoyalFlushScenario()
    case "high_stakes_tournament":
        return f.createTournamentScenario()
    case "beginner_table":
        return f.createBeginnerScenario()
    default:
        return f.createDefaultScenario()
    }
}

// 清理測試資料
func (f *TestDataFactory) Cleanup() error {
    queries := []string{
        "DELETE FROM test_data.test_sessions WHERE session_name LIKE ?",
        "DELETE FROM test_data.test_game_tables WHERE test_scenario = ?",
        "DELETE FROM test_data.test_users WHERE test_scenario = ?",
    }

    for _, query := range queries {
        if _, err := f.db.Exec(query, f.scenario); err != nil {
            return err
        }
    }

    return nil
}
```

#### **Unity測試資料管理**
```csharp
// Assets/Tests/TestUtils/TestDataManager.cs
using System;
using System.Collections.Generic;
using UnityEngine;

public class TestDataManager : MonoBehaviour
{
    private static TestDataManager _instance;
    public static TestDataManager Instance => _instance;

    [SerializeField]
    private TestScenarioConfig[] testScenarios;

    private Dictionary<string, TestScenarioData> loadedScenarios;

    void Awake()
    {
        if (_instance == null)
        {
            _instance = this;
            DontDestroyOnLoad(gameObject);
            LoadTestScenarios();
        }
        else
        {
            Destroy(gameObject);
        }
    }

    public TestScenarioData GetScenario(string scenarioName)
    {
        if (loadedScenarios.TryGetValue(scenarioName, out var scenario))
        {
            return scenario;
        }

        Debug.LogWarning($"Test scenario '{scenarioName}' not found");
        return null;
    }

    public void SetupTestEnvironment(string scenarioName)
    {
        var scenario = GetScenario(scenarioName);
        if (scenario == null) return;

        // 設置測試用戶
        foreach (var user in scenario.TestUsers)
        {
            CreateTestUser(user);
        }

        // 設置測試遊戲桌
        foreach (var table in scenario.TestTables)
        {
            CreateTestGameTable(table);
        }

        // 設置測試遊戲狀態
        if (scenario.InitialGameState != null)
        {
            LoadGameState(scenario.InitialGameState);
        }
    }

    public void CleanupTestEnvironment(string scenarioName)
    {
        // 清理測試資料
        ClearTestUsers();
        ClearTestGameTables();
        ResetGameState();

        // 通知後端清理
        StartCoroutine(NotifyBackendCleanup(scenarioName));
    }

    private void CreateTestUser(TestUserData userData)
    {
        // 實作測試用戶創建邏輯
    }

    private void CreateTestGameTable(TestTableData tableData)
    {
        // 實作測試遊戲桌創建邏輯
    }
}

[Serializable]
public class TestScenarioConfig
{
    public string scenarioName;
    public string description;
    public TestScenarioData scenarioData;
}

[Serializable]
public class TestScenarioData
{
    public TestUserData[] TestUsers;
    public TestTableData[] TestTables;
    public GameStateData InitialGameState;
}
```

### 3. 測試環境自動化腳本

#### **環境設置腳本**
```bash
#!/bin/bash
# scripts/setup-test-environment.sh

set -e

echo "🚀 設置撲克遊戲測試環境..."

# 檢查依賴
check_dependencies() {
    echo "檢查系統依賴..."

    if ! command -v docker &> /dev/null; then
        echo "❌ Docker未安裝"
        exit 1
    fi

    if ! command -v docker-compose &> /dev/null; then
        echo "❌ Docker Compose未安裝"
        exit 1
    fi

    if ! command -v go &> /dev/null; then
        echo "❌ Go未安裝"
        exit 1
    fi

    echo "✅ 系統依賴檢查完成"
}

# 設置測試資料庫
setup_test_databases() {
    echo "設置測試資料庫..."

    # 啟動資料庫容器
    docker-compose -f docker-compose.test.yml up -d postgres-test redis-test

    # 等待資料庫就緒
    echo "等待資料庫啟動..."
    sleep 10

    # 執行遷移
    docker exec -i $(docker-compose -f docker-compose.test.yml ps -q postgres-test) \
        psql -U testuser -d poker_test < migrations/001_initial_schema.sql
    docker exec -i $(docker-compose -f docker-compose.test.yml ps -q postgres-test) \
        psql -U testuser -d poker_test < migrations/test_data_schema.sql

    echo "✅ 測試資料庫設置完成"
}

# 建置測試映像
build_test_images() {
    echo "建置測試Docker映像..."

    # 建置Go後端測試映像
    docker build -f cmd/auth/Dockerfile.test -t poker-auth-test ./poker-backend
    docker build -f cmd/game/Dockerfile.test -t poker-game-test ./poker-backend
    docker build -f cmd/user/Dockerfile.test -t poker-user-test ./poker-backend

    echo "✅ 測試映像建置完成"
}

# 啟動測試服務
start_test_services() {
    echo "啟動測試服務..."

    docker-compose -f docker-compose.test.yml up -d

    # 健康檢查
    ./scripts/wait-for-services.sh

    echo "✅ 測試服務啟動完成"
}

# 執行測試資料初始化
initialize_test_data() {
    echo "初始化測試資料..."

    # 執行測試資料腳本
    go run ./scripts/init-test-data/main.go \
        --db-host=localhost \
        --db-port=5433 \
        --db-name=poker_test \
        --db-user=testuser \
        --db-password=testpass

    echo "✅ 測試資料初始化完成"
}

# 主執行流程
main() {
    check_dependencies
    setup_test_databases
    build_test_images
    start_test_services
    initialize_test_data

    echo ""
    echo "🎉 測試環境設置完成！"
    echo ""
    echo "測試服務地址："
    echo "  - Auth Service: http://localhost:9001"
    echo "  - Game Service: http://localhost:9002"
    echo "  - User Service: http://localhost:9003"
    echo "  - PostgreSQL: localhost:5433"
    echo "  - Redis: localhost:6380"
    echo ""
    echo "執行測試："
    echo "  - 單元測試: make test-unit"
    echo "  - 整合測試: make test-integration"
    echo "  - 端到端測試: make test-e2e"
    echo "  - 全部測試: make test-all"
    echo ""
}

main "$@"
```

#### **健康檢查腳本**
```bash
#!/bin/bash
# scripts/wait-for-services.sh

set -e

# 服務健康檢查
services=(
    "localhost:9001/health|Auth Service"
    "localhost:9002/health|Game Service"
    "localhost:9003/health|User Service"
    "localhost:5433|PostgreSQL"
    "localhost:6380|Redis"
)

echo "🔍 等待服務就緒..."

for service_info in "${services[@]}"; do
    IFS='|' read -r endpoint name <<< "$service_info"

    echo "檢查 $name ($endpoint)..."

    max_attempts=30
    attempt=1

    while [ $attempt -le $max_attempts ]; do
        if [[ "$endpoint" == *"5433" ]]; then
            # PostgreSQL檢查
            if pg_isready -h localhost -p 5433 -U testuser &>/dev/null; then
                echo "✅ $name 就緒"
                break
            fi
        elif [[ "$endpoint" == *"6380" ]]; then
            # Redis檢查
            if redis-cli -h localhost -p 6380 -a testpass ping &>/dev/null; then
                echo "✅ $name 就緒"
                break
            fi
        else
            # HTTP服務檢查
            if curl -f -s "$endpoint" &>/dev/null; then
                echo "✅ $name 就緒"
                break
            fi
        fi

        if [ $attempt -eq $max_attempts ]; then
            echo "❌ $name 健康檢查失敗"
            exit 1
        fi

        echo "⏳ $name 尚未就緒，等待中... (嘗試 $attempt/$max_attempts)"
        sleep 2
        ((attempt++))
    done
done

echo "🎉 所有服務已就緒！"
```

## 基礎測試套件架構設計

### 1. Go後端測試架構

#### **專案結構**
```
poker-backend/
├── tests/
│   ├── unit/                 # 單元測試
│   │   ├── auth/
│   │   ├── game/
│   │   └── user/
│   ├── integration/          # 整合測試
│   │   ├── api/
│   │   ├── database/
│   │   └── grpc/
│   ├── e2e/                  # 端到端測試
│   │   ├── scenarios/
│   │   └── performance/
│   ├── testutil/            # 測試工具
│   │   ├── factory.go
│   │   ├── mock.go
│   │   └── helper.go
│   └── fixtures/            # 測試夾具
│       ├── users.json
│       └── games.json
└── Makefile                 # 測試指令
```

#### **Makefile測試指令**
```makefile
# Makefile

.PHONY: test test-unit test-integration test-e2e test-coverage clean-test

# 執行所有測試
test: test-unit test-integration test-e2e

# 單元測試
test-unit:
	@echo "執行單元測試..."
	go test -v -race ./internal/... ./pkg/...

# 整合測試
test-integration:
	@echo "執行整合測試..."
	go test -v -tags=integration ./tests/integration/...

# 端到端測試
test-e2e:
	@echo "執行端到端測試..."
	docker-compose -f docker-compose.test.yml up -d
	./scripts/wait-for-services.sh
	go test -v -tags=e2e ./tests/e2e/...
	docker-compose -f docker-compose.test.yml down

# 測試覆蓋率
test-coverage:
	@echo "生成測試覆蓋率報告..."
	go test -coverprofile=coverage.out -coverpkg=./... ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "覆蓋率報告已生成: coverage.html"

# 效能測試
test-performance:
	@echo "執行效能測試..."
	go test -v -tags=performance -benchmem -bench=. ./tests/performance/...

# 清理測試環境
clean-test:
	docker-compose -f docker-compose.test.yml down -v
	docker image prune -f --filter label=test=true
```

### 2. Unity客戶端測試架構

#### **Unity測試專案結構**
```
UnityProject/PokerGame/Assets/
├── Tests/
│   ├── EditMode/             # 編輯模式測試 (邏輯)
│   │   ├── GameLogic/
│   │   │   ├── CardTests.cs
│   │   │   ├── PlayerStateTests.cs
│   │   │   └── HandEvaluatorTests.cs
│   │   ├── Managers/
│   │   │   ├── GameManagerTests.cs
│   │   │   └── NetworkManagerTests.cs
│   │   ├── Network/
│   │   │   ├── GrpcClientTests.cs
│   │   │   └── MessageHandlerTests.cs
│   │   └── Utils/
│   │       ├── SerializationTests.cs
│   │       └── ValidationTests.cs
│   ├── PlayMode/             # 播放模式測試 (整合)
│   │   ├── Scenes/
│   │   │   ├── MenuSceneTests.cs
│   │   │   ├── GameSceneTests.cs
│   │   │   └── LoginSceneTests.cs
│   │   ├── UI/
│   │   │   ├── ButtonInteractionTests.cs
│   │   │   ├── PanelTransitionTests.cs
│   │   │   └── InputValidationTests.cs
│   │   └── Integration/
│   │       ├── ClientServerTests.cs
│   │       └── GameFlowTests.cs
│   ├── TestUtils/            # 測試工具
│   │   ├── TestDataManager.cs
│   │   ├── MockNetworkManager.cs
│   │   └── TestScenarioLoader.cs
│   └── TestData/             # 測試資料
│       ├── Scenarios/
│       │   ├── RoyalFlushScenario.asset
│       │   └── TournamentScenario.asset
│       └── MockData/
│           ├── TestUsers.json
│           └── TestGameStates.json
└── Scripts/
    └── TestBootstrap.cs      # 測試初始化
```

### 3. 測試配置檔案

#### **測試配置 (testconfig.json)**
```json
{
  "environments": {
    "unit": {
      "database": {
        "host": "localhost",
        "port": 5433,
        "name": "poker_test_unit",
        "user": "testuser",
        "password": "testpass"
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
```

## 實施時程規劃

### 第一週任務詳細分解

#### **Day 1-2: 基礎設施準備**
- [x] 研究現有測試架構
- [ ] 創建測試環境Docker配置
- [ ] 設置GitHub Actions工作流程
- [ ] 建立測試資料庫架構

#### **Day 3-4: 單元測試框架**
- [ ] Go後端單元測試框架設置
- [ ] Unity客戶端測試框架配置
- [ ] 測試資料工廠實現
- [ ] Mock工具整合

#### **Day 5-7: 整合測試準備**
- [ ] API契約測試框架
- [ ] 服務間通信測試設置
- [ ] 測試資料管理系統
- [ ] 初始測試覆蓋率基線

### 成功指標

#### **Week 1 交付成果**
- ✅ 完整的測試環境配置
- ✅ CI/CD管線正常運行
- ✅ 基礎測試框架建立
- ✅ 測試資料庫配置完成
- ✅ 初始測試覆蓋率報告

#### **品質門檻**
- 測試環境建置成功率: 100%
- CI/CD管線穩定性: >95%
- 測試資料庫連接成功率: 100%
- 基礎測試執行成功率: >90%

## 風險評估和緩解策略

### **高風險項目**
1. **Unity與Go後端整合複雜度**
   - 緩解: 建立簡化的測試協定，優先支援基本功能

2. **測試環境穩定性**
   - 緩解: 實施健康檢查機制，自動重啟故障服務

3. **CI/CD管線效能**
   - 緩解: 並行執行測試，實施智能測試選擇

### **技術挑戰**
1. **跨平台測試一致性**
   - 解決方案: 使用Docker容器化確保環境一致性

2. **測試資料管理**
   - 解決方案: 實施測試資料工廠模式，自動清理機制

## 後續發展計畫

### **第二階段 (Week 3-4): 核心功能測試**
- 撲克遊戲邏輯全面測試覆蓋
- gRPC服務API契約測試
- 資料庫事務性測試
- 基本效能基準建立

### **第三階段 (Week 5-6): 整合測試**
- 端到端遊戲流程測試
- 多玩家併發測試
- 網路容錯性測試
- Unity客戶端整合測試

### **第四階段 (Week 7-8): 專項測試**
- 安全性滲透測試
- 效能壓力測試
- 跨平台相容性測試
- 用戶體驗測試

---

**本計畫提供了完整的測試基礎設施實施路線圖，確保撲克遊戲專案在遷移過程中維持高品質標準，並建立可持續發展的測試文化。**