# 效能基準測試架構

## 效能測試策略概覽

### 效能目標定義
| 指標類型 | 目標值 | 監控方法 | 優先級 |
|---------|-------|---------|--------|
| **API 響應時間** | < 200ms (P95) | HTTP監控 | P0 |
| **資料庫查詢** | < 100ms (平均) | DB監控 | P0 |
| **遊戲狀態同步** | < 500ms (端到端) | WebSocket監控 | P0 |
| **併發用戶數** | 1000+ 同時在線 | 負載測試 | P1 |
| **記憶體使用** | < 512MB (Go服務) | 系統監控 | P1 |
| **CPU使用率** | < 70% (正常負載) | 系統監控 | P1 |
| **網路延遲** | < 50ms (區域網路) | 網路監控 | P2 |
| **Unity客戶端FPS** | > 60 FPS | Unity監控 | P2 |

## Go後端效能測試架構

### 1. 基準測試框架設計

**主要基準測試檔案結構**
```
poker-backend/
├── tests/
│   ├── benchmarks/
│   │   ├── api_bench_test.go
│   │   ├── game_logic_bench_test.go
│   │   ├── database_bench_test.go
│   │   ├── auth_bench_test.go
│   │   └── network_bench_test.go
│   ├── performance/
│   │   ├── load_test.go
│   │   ├── stress_test.go
│   │   └── endurance_test.go
│   └── fixtures/
│       ├── benchmark_data.json
│       └── performance_scenarios.json
```

**核心遊戲邏輯基準測試**
```go
// tests/benchmarks/game_logic_bench_test.go
package benchmarks

import (
    "testing"
    "context"
    "time"
    "math/rand"

    "poker-backend/internal/game/poker"
    "poker-backend/pkg/testutil"
)

// BenchmarkHandEvaluation 牌型評估效能測試
func BenchmarkHandEvaluation(b *testing.B) {
    evaluator := poker.NewHandEvaluator()

    benchmarks := []struct {
        name  string
        cards func() []poker.Card
    }{
        {
            name: "最佳情況-皇家同花順",
            cards: func() []poker.Card {
                return []poker.Card{
                    {Suit: poker.Hearts, Value: poker.Ace},
                    {Suit: poker.Hearts, Value: poker.King},
                    {Suit: poker.Hearts, Value: poker.Queen},
                    {Suit: poker.Hearts, Value: poker.Jack},
                    {Suit: poker.Hearts, Value: poker.Ten},
                }
            },
        },
        {
            name: "一般情況-隨機牌型",
            cards: func() []poker.Card {
                return generateRandomHand()
            },
        },
        {
            name: "最差情況-高牌",
            cards: func() []poker.Card {
                return []poker.Card{
                    {Suit: poker.Hearts, Value: poker.Two},
                    {Suit: poker.Spades, Value: poker.Four},
                    {Suit: poker.Clubs, Value: poker.Six},
                    {Suit: poker.Diamonds, Value: poker.Eight},
                    {Suit: poker.Hearts, Value: poker.Ten},
                }
            },
        },
    }

    for _, bm := range benchmarks {
        b.Run(bm.name, func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                cards := bm.cards()
                evaluator.EvaluateHand(cards)
            }
        })
    }
}

// BenchmarkHandComparison 牌型比較效能測試
func BenchmarkHandComparison(b *testing.B) {
    evaluator := poker.NewHandEvaluator()

    // 預生成測試資料以避免影響基準測試
    hands := make([][]*poker.Hand, b.N)
    for i := 0; i < b.N; i++ {
        hand1 := evaluator.EvaluateHand(generateRandomHand())
        hand2 := evaluator.EvaluateHand(generateRandomHand())
        hands[i] = []*poker.Hand{hand1, hand2}
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        poker.CompareHands(hands[i][0], hands[i][1])
    }
}

// BenchmarkGameTableOperations 遊戲桌操作效能測試
func BenchmarkGameTableOperations(b *testing.B) {
    table := poker.NewGameTable("benchmark-table", 6)

    // 添加玩家到桌子
    players := make([]*poker.Player, 6)
    for i := 0; i < 6; i++ {
        player := poker.NewPlayer(fmt.Sprintf("player_%d", i), 1000)
        players[i] = player
        table.AddPlayer(player)
    }

    benchmarks := []struct {
        name string
        op   func()
    }{
        {
            name: "發牌操作",
            op: func() {
                table.DealCards()
            },
        },
        {
            name: "玩家動作處理",
            op: func() {
                player := players[rand.Intn(6)]
                action := &poker.PlayerAction{
                    Type:   poker.ActionCall,
                    Amount: 20,
                }
                table.ProcessPlayerAction(player, action)
            },
        },
        {
            name: "遊戲狀態序列化",
            op: func() {
                table.SerializeGameState()
            },
        },
        {
            name: "獲勝者計算",
            op: func() {
                table.DetermineWinners()
            },
        },
    }

    for _, bm := range benchmarks {
        b.Run(bm.name, func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                bm.op()
            }
        })
    }
}

// 輔助函數
func generateRandomHand() []poker.Card {
    suits := []poker.Suit{poker.Hearts, poker.Diamonds, poker.Clubs, poker.Spades}
    values := []poker.Value{
        poker.Two, poker.Three, poker.Four, poker.Five, poker.Six,
        poker.Seven, poker.Eight, poker.Nine, poker.Ten,
        poker.Jack, poker.Queen, poker.King, poker.Ace,
    }

    cards := make([]poker.Card, 5)
    used := make(map[string]bool)

    for i := 0; i < 5; i++ {
        for {
            suit := suits[rand.Intn(len(suits))]
            value := values[rand.Intn(len(values))]
            key := fmt.Sprintf("%d-%d", suit, value)

            if !used[key] {
                cards[i] = poker.Card{Suit: suit, Value: value}
                used[key] = true
                break
            }
        }
    }

    return cards
}

// 記憶體分配基準測試
func BenchmarkMemoryAllocation(b *testing.B) {
    b.ReportAllocs()

    for i := 0; i < b.N; i++ {
        // 測試遊戲物件創建的記憶體分配
        table := poker.NewGameTable("memory-test", 6)
        for j := 0; j < 6; j++ {
            player := poker.NewPlayer(fmt.Sprintf("player_%d", j), 1000)
            table.AddPlayer(player)
        }
        table.DealCards()
    }
}
```

### 2. API效能基準測試

```go
// tests/benchmarks/api_bench_test.go
package benchmarks

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "poker-backend/internal/api"
    "poker-backend/pkg/testutil"
)

type APIBenchmarkSuite struct {
    server *httptest.Server
    client *http.Client
    tokens []string
}

func BenchmarkAPIEndpoints(b *testing.B) {
    suite := setupAPIBenchmark()
    defer suite.teardown()

    benchmarks := []struct {
        name     string
        method   string
        endpoint string
        body     interface{}
        setup    func() string // 返回認證token
    }{
        {
            name:     "用戶註冊",
            method:   "POST",
            endpoint: "/auth/register",
            body: map[string]string{
                "username": "benchuser",
                "email":    "bench@example.com",
                "password": "password123",
            },
        },
        {
            name:     "用戶登入",
            method:   "POST",
            endpoint: "/auth/login",
            body: map[string]string{
                "username": "benchuser",
                "password": "password123",
            },
        },
        {
            name:     "創建遊戲桌",
            method:   "POST",
            endpoint: "/game/tables",
            body: map[string]interface{}{
                "name":        "Benchmark Table",
                "max_players": 6,
                "min_tokens":  100,
            },
            setup: func() string {
                return suite.tokens[0]
            },
        },
        {
            name:     "獲取遊戲桌列表",
            method:   "GET",
            endpoint: "/game/tables",
            setup: func() string {
                return suite.tokens[0]
            },
        },
        {
            name:     "獲取遊戲狀態",
            method:   "GET",
            endpoint: "/game/tables/table123/state",
            setup: func() string {
                return suite.tokens[0]
            },
        },
    }

    for _, bm := range benchmarks {
        b.Run(bm.name, func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                b.StopTimer()

                // 準備請求
                var reqBody []byte
                if bm.body != nil {
                    body, _ := json.Marshal(bm.body)
                    reqBody = body
                }

                req, _ := http.NewRequest(bm.method, suite.server.URL+bm.endpoint, bytes.NewBuffer(reqBody))
                req.Header.Set("Content-Type", "application/json")

                if bm.setup != nil {
                    token := bm.setup()
                    req.Header.Set("Authorization", "Bearer "+token)
                }

                b.StartTimer()

                // 執行請求
                resp, err := suite.client.Do(req)
                if err != nil {
                    b.Fatalf("Request failed: %v", err)
                }
                resp.Body.Close()

                if resp.StatusCode >= 400 && resp.StatusCode != 409 { // 409是重複用戶名，預期錯誤
                    b.Fatalf("Unexpected status code: %d", resp.StatusCode)
                }
            }
        })
    }
}

// 併發API請求基準測試
func BenchmarkConcurrentAPIRequests(b *testing.B) {
    suite := setupAPIBenchmark()
    defer suite.teardown()

    concurrencyLevels := []int{1, 10, 50, 100}

    for _, concurrency := range concurrencyLevels {
        b.Run(fmt.Sprintf("Concurrency-%d", concurrency), func(b *testing.B) {
            b.SetParallelism(concurrency)

            b.RunParallel(func(pb *testing.PB) {
                client := &http.Client{Timeout: 10 * time.Second}

                for pb.Next() {
                    // 執行登入請求
                    body, _ := json.Marshal(map[string]string{
                        "username": fmt.Sprintf("user_%d", time.Now().UnixNano()),
                        "email":    fmt.Sprintf("user_%d@example.com", time.Now().UnixNano()),
                        "password": "password123",
                    })

                    req, _ := http.NewRequest("POST", suite.server.URL+"/auth/register", bytes.NewBuffer(body))
                    req.Header.Set("Content-Type", "application/json")

                    resp, err := client.Do(req)
                    if err != nil {
                        b.Errorf("Request failed: %v", err)
                        continue
                    }
                    resp.Body.Close()
                }
            })
        })
    }
}

func setupAPIBenchmark() *APIBenchmarkSuite {
    // 設置測試伺服器
    server := httptest.NewServer(api.NewRouter())

    suite := &APIBenchmarkSuite{
        server: server,
        client: &http.Client{Timeout: 30 * time.Second},
        tokens: make([]string, 0),
    }

    // 創建一些測試用戶和token
    for i := 0; i < 10; i++ {
        token := suite.createTestUser(fmt.Sprintf("benchuser_%d", i))
        suite.tokens = append(suite.tokens, token)
    }

    return suite
}

func (suite *APIBenchmarkSuite) createTestUser(username string) string {
    body, _ := json.Marshal(map[string]string{
        "username": username,
        "email":    username + "@example.com",
        "password": "password123",
    })

    req, _ := http.NewRequest("POST", suite.server.URL+"/auth/register", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")

    resp, _ := suite.client.Do(req)
    defer resp.Body.Close()

    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)

    if token, ok := result["token"].(string); ok {
        return token
    }

    return ""
}

func (suite *APIBenchmarkSuite) teardown() {
    suite.server.Close()
}
```

### 3. 資料庫效能基準測試

```go
// tests/benchmarks/database_bench_test.go
package benchmarks

import (
    "context"
    "database/sql"
    "fmt"
    "testing"
    "time"

    "poker-backend/internal/database"
    "poker-backend/pkg/testutil"
)

func BenchmarkDatabaseOperations(b *testing.B) {
    db := testutil.NewRealTestDB(b)
    defer db.Close()

    factory := testutil.NewFactory(db, "benchmark_test")
    defer factory.Cleanup()

    benchmarks := []struct {
        name string
        op   func(*testing.B, *sql.DB)
    }{
        {
            name: "用戶創建",
            op:   benchmarkUserCreation,
        },
        {
            name: "用戶查詢-按ID",
            op:   benchmarkUserQueryByID,
        },
        {
            name: "用戶查詢-按用戶名",
            op:   benchmarkUserQueryByUsername,
        },
        {
            name: "遊戲桌創建",
            op:   benchmarkTableCreation,
        },
        {
            name: "遊戲桌列表查詢",
            op:   benchmarkTableListQuery,
        },
        {
            name: "遊戲動作插入",
            op:   benchmarkGameActionInsert,
        },
        {
            name: "批量遊戲動作插入",
            op:   benchmarkBatchGameActionInsert,
        },
        {
            name: "複雜遊戲狀態查詢",
            op:   benchmarkComplexGameStateQuery,
        },
    }

    for _, bm := range benchmarks {
        b.Run(bm.name, func(b *testing.B) {
            bm.op(b, db)
        })
    }
}

func benchmarkUserCreation(b *testing.B, db *sql.DB) {
    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        username := fmt.Sprintf("benchuser_%d_%d", i, time.Now().UnixNano())
        query := `
            INSERT INTO test_data.test_users (username, email, password_hash, tokens, test_scenario)
            VALUES ($1, $2, $3, $4, $5)
        `

        _, err := db.ExecContext(context.Background(), query,
            username, username+"@example.com", "hash", 1000, "benchmark")

        if err != nil {
            b.Fatalf("User creation failed: %v", err)
        }
    }
}

func benchmarkUserQueryByID(b *testing.B, db *sql.DB) {
    // 預先創建測試用戶
    userIDs := make([]string, 1000)
    for i := 0; i < 1000; i++ {
        username := fmt.Sprintf("queryuser_%d", i)
        var userID string

        query := `
            INSERT INTO test_data.test_users (username, email, password_hash, tokens, test_scenario)
            VALUES ($1, $2, $3, $4, $5) RETURNING id
        `

        err := db.QueryRowContext(context.Background(), query,
            username, username+"@example.com", "hash", 1000, "benchmark").Scan(&userID)

        if err != nil {
            b.Fatalf("Setup failed: %v", err)
        }
        userIDs[i] = userID
    }

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        userID := userIDs[i%1000]
        query := `SELECT username, email, tokens FROM test_data.test_users WHERE id = $1`

        var username, email string
        var tokens int64

        err := db.QueryRowContext(context.Background(), query, userID).
            Scan(&username, &email, &tokens)

        if err != nil {
            b.Fatalf("User query failed: %v", err)
        }
    }
}

func benchmarkBatchGameActionInsert(b *testing.B, db *sql.DB) {
    // 創建測試桌和用戶
    tableID, userIDs := setupTestTableAndUsers(b, db, 6)

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        tx, err := db.BeginTx(context.Background(), nil)
        if err != nil {
            b.Fatalf("Begin transaction failed: %v", err)
        }

        // 批量插入遊戲動作
        query := `
            INSERT INTO test_data.test_game_actions
            (table_id, user_id, action_type, amount, phase, round_number, sequence_number, test_scenario)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        `

        for j, userID := range userIDs {
            _, err = tx.ExecContext(context.Background(), query,
                tableID, userID, "bet", 20, "preflop", 1, j, "benchmark")

            if err != nil {
                tx.Rollback()
                b.Fatalf("Batch insert failed: %v", err)
            }
        }

        err = tx.Commit()
        if err != nil {
            b.Fatalf("Commit failed: %v", err)
        }
    }
}

func benchmarkComplexGameStateQuery(b *testing.B, db *sql.DB) {
    // 創建複雜的測試資料
    tableID, _ := setupTestTableAndUsers(b, db, 6)

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        query := `
            SELECT
                t.id,
                t.name,
                t.status,
                COUNT(tp.user_id) as player_count,
                SUM(CASE WHEN ga.action_type = 'bet' THEN ga.amount ELSE 0 END) as total_pot
            FROM test_data.test_game_tables t
            LEFT JOIN test_data.test_table_players tp ON t.id = tp.table_id
            LEFT JOIN test_data.test_game_actions ga ON t.id = ga.table_id
            WHERE t.id = $1
            GROUP BY t.id, t.name, t.status
        `

        var id, name, status string
        var playerCount int
        var totalPot int64

        err := db.QueryRowContext(context.Background(), query, tableID).
            Scan(&id, &name, &status, &playerCount, &totalPot)

        if err != nil {
            b.Fatalf("Complex query failed: %v", err)
        }
    }
}

func setupTestTableAndUsers(b *testing.B, db *sql.DB, userCount int) (string, []string) {
    // 創建測試用戶
    userIDs := make([]string, userCount)
    for i := 0; i < userCount; i++ {
        username := fmt.Sprintf("testuser_%d", i)
        var userID string

        query := `
            INSERT INTO test_data.test_users (username, email, password_hash, tokens, test_scenario)
            VALUES ($1, $2, $3, $4, $5) RETURNING id
        `

        err := db.QueryRowContext(context.Background(), query,
            username, username+"@example.com", "hash", 1000, "benchmark").Scan(&userID)

        if err != nil {
            b.Fatalf("User creation failed: %v", err)
        }
        userIDs[i] = userID
    }

    // 創建測試桌
    var tableID string
    query := `
        INSERT INTO test_data.test_game_tables (name, creator_id, max_players, test_scenario)
        VALUES ($1, $2, $3, $4) RETURNING id
    `

    err := db.QueryRowContext(context.Background(), query,
        "Test Table", userIDs[0], userCount, "benchmark").Scan(&tableID)

    if err != nil {
        b.Fatalf("Table creation failed: %v", err)
    }

    // 將用戶加入桌子
    for i, userID := range userIDs {
        query := `
            INSERT INTO test_data.test_table_players (table_id, user_id, seat_position, tokens_at_table, test_scenario)
            VALUES ($1, $2, $3, $4, $5)
        `

        _, err := db.ExecContext(context.Background(), query,
            tableID, userID, i, 1000, "benchmark")

        if err != nil {
            b.Fatalf("Join table failed: %v", err)
        }
    }

    return tableID, userIDs
}
```

## 負載測試架構

### 1. 負載測試工具配置

**K6負載測試腳本**
```javascript
// tests/load/game_load_test.js
import http from 'k6/http';
import ws from 'k6/ws';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// 自定義指標
const errorRate = new Rate('errors');
const gameActionRate = new Rate('game_actions');

export let options = {
    stages: [
        { duration: '2m', target: 100 },   // 緩慢增加到100個用戶
        { duration: '5m', target: 100 },   // 維持100個用戶
        { duration: '2m', target: 200 },   // 增加到200個用戶
        { duration: '5m', target: 200 },   // 維持200個用戶
        { duration: '2m', target: 500 },   // 增加到500個用戶
        { duration: '10m', target: 500 },  // 維持500個用戶
        { duration: '2m', target: 0 },     // 逐漸減少到0
    ],
    thresholds: {
        'http_req_duration': ['p(95)<200'],  // 95%的請求在200ms內
        'http_req_failed': ['rate<0.02'],    // 錯誤率低於2%
        'errors': ['rate<0.05'],             // 自定義錯誤率低於5%
        'game_actions': ['rate>0.8'],        // 遊戲動作成功率高於80%
    },
};

const BASE_URL = 'http://localhost:9002';
let users = [];

export function setup() {
    // 預創建一些測試用戶
    const setupUsers = [];
    for (let i = 0; i < 100; i++) {
        const username = `loadtest_user_${i}`;
        const registerRes = http.post(`${BASE_URL}/auth/register`, {
            username: username,
            email: `${username}@example.com`,
            password: 'password123'
        });

        if (registerRes.status === 201) {
            const userData = registerRes.json();
            setupUsers.push({
                username: username,
                token: userData.token,
                userId: userData.user.id
            });
        }
    }

    return { users: setupUsers };
}

export default function(data) {
    const user = data.users[Math.floor(Math.random() * data.users.length)];

    if (!user) {
        console.log('No user available');
        return;
    }

    const headers = {
        'Authorization': `Bearer ${user.token}`,
        'Content-Type': 'application/json'
    };

    // 測試場景1: 獲取遊戲桌列表
    let res = http.get(`${BASE_URL}/game/tables`, { headers: headers });
    check(res, {
        'get tables status is 200': (r) => r.status === 200,
        'get tables response time < 200ms': (r) => r.timings.duration < 200,
    }) || errorRate.add(1);

    sleep(1);

    // 測試場景2: 創建遊戲桌
    if (Math.random() < 0.1) { // 10%的用戶創建桌子
        res = http.post(`${BASE_URL}/game/tables`, {
            name: `Load Test Table ${Date.now()}`,
            max_players: 6,
            min_tokens: 100
        }, { headers: headers });

        check(res, {
            'create table status is 201': (r) => r.status === 201,
            'create table response time < 300ms': (r) => r.timings.duration < 300,
        }) || errorRate.add(1);

        if (res.status === 201) {
            const tableData = res.json();
            performGameActions(tableData.id, user, headers);
        }
    }

    // 測試場景3: 加入現有遊戲桌
    if (Math.random() < 0.3) { // 30%的用戶嘗試加入桌子
        const tablesRes = http.get(`${BASE_URL}/game/tables`, { headers: headers });
        if (tablesRes.status === 200) {
            const tables = tablesRes.json();
            if (tables.length > 0) {
                const randomTable = tables[Math.floor(Math.random() * tables.length)];

                res = http.post(`${BASE_URL}/game/tables/${randomTable.id}/join`, {}, { headers: headers });
                check(res, {
                    'join table response time < 200ms': (r) => r.timings.duration < 200,
                }) || errorRate.add(1);

                if (res.status === 200) {
                    gameActionRate.add(1);
                    performGameActions(randomTable.id, user, headers);
                }
            }
        }
    }

    sleep(Math.random() * 3 + 1); // 1-4秒隨機等待
}

function performGameActions(tableId, user, headers) {
    // 模擬遊戲中的各種動作
    const actions = ['call', 'raise', 'fold', 'check'];
    const actionCount = Math.floor(Math.random() * 5) + 1;

    for (let i = 0; i < actionCount; i++) {
        const action = actions[Math.floor(Math.random() * actions.length)];
        const amount = action === 'raise' ? Math.floor(Math.random() * 100) + 20 : 0;

        const res = http.post(`${BASE_URL}/game/tables/${tableId}/action`, {
            action: action,
            amount: amount
        }, { headers: headers });

        check(res, {
            'game action response time < 150ms': (r) => r.timings.duration < 150,
        }) || errorRate.add(1);

        if (res.status === 200) {
            gameActionRate.add(1);
        }

        sleep(0.5);
    }
}

export function teardown(data) {
    console.log('Load test completed');
    console.log(`Total users created: ${data.users.length}`);
}
```

**壓力測試配置**
```yaml
# tests/load/docker-compose.load.yml
version: '3.8'

services:
  k6:
    image: grafana/k6:latest
    networks:
      - test-network
    volumes:
      - ./tests/load:/scripts
      - ./test-results/load:/results
    command: run --out json=/results/load-test-results.json /scripts/game_load_test.js
    environment:
      K6_WEB_DASHBOARD: "true"
      K6_WEB_DASHBOARD_EXPORT: "/results/dashboard.html"

  grafana:
    image: grafana/grafana:latest
    networks:
      - test-network
    ports:
      - "3000:3000"
    volumes:
      - ./configs/grafana:/etc/grafana/provisioning
    environment:
      GF_SECURITY_ADMIN_PASSWORD: admin

  prometheus:
    image: prom/prometheus:latest
    networks:
      - test-network
    ports:
      - "9090:9090"
    volumes:
      - ./configs/prometheus-load.yml:/etc/prometheus/prometheus.yml

networks:
  test-network:
    external: true
```

## Unity客戶端效能測試

### 1. Unity效能分析框架

```csharp
// Assets/Tests/Performance/PerformanceBenchmark.cs
using System.Collections;
using System.Collections.Generic;
using UnityEngine;
using UnityEngine.TestTools;
using NUnit.Framework;
using Unity.Profiling;

[Category("Performance")]
public class PerformanceBenchmark
{
    private ProfilerRecorder systemMemoryRecorder;
    private ProfilerRecorder gcMemoryRecorder;
    private ProfilerRecorder mainThreadTimeRecorder;

    [SetUp]
    public void Setup()
    {
        systemMemoryRecorder = ProfilerRecorder.StartNew(ProfilerCategory.Memory, "System Used Memory");
        gcMemoryRecorder = ProfilerRecorder.StartNew(ProfilerCategory.Memory, "GC Reserved Memory");
        mainThreadTimeRecorder = ProfilerRecorder.StartNew(ProfilerCategory.Internal, "Main Thread", 15);
    }

    [TearDown]
    public void TearDown()
    {
        systemMemoryRecorder.Dispose();
        gcMemoryRecorder.Dispose();
        mainThreadTimeRecorder.Dispose();
    }

    [UnityTest]
    [Performance]
    public IEnumerator NetworkMessageProcessing_Performance()
    {
        // 設置測試場景
        var networkManager = new TestNetworkManager();
        var messageProcessor = new GameMessageProcessor();

        // 預熱
        for (int i = 0; i < 100; i++)
        {
            var testMessage = CreateTestGameMessage(i);
            messageProcessor.ProcessMessage(testMessage);
        }

        yield return null;

        // 記錄開始時的效能指標
        var startMemory = gcMemoryRecorder.LastValue;
        var startTime = Time.realtimeSinceStartup;

        using (Measure.Frames().MeasurementCount(1000).Run())
        {
            // 處理1000條遊戲消息
            for (int i = 0; i < 1000; i++)
            {
                var message = CreateTestGameMessage(i);
                messageProcessor.ProcessMessage(message);

                if (i % 10 == 0)
                {
                    yield return null; // 每10條消息後等待一幀
                }
            }
        }

        var endTime = Time.realtimeSinceStartup;
        var endMemory = gcMemoryRecorder.LastValue;

        // 驗證效能指標
        var processingTime = endTime - startTime;
        var memoryIncrease = endMemory - startMemory;

        Assert.Less(processingTime, 1.0f, "1000條消息處理應在1秒內完成");
        Assert.Less(memoryIncrease, 10 * 1024 * 1024, "記憶體增長應少於10MB");

        Debug.Log($"處理時間: {processingTime:F3}秒, 記憶體增長: {memoryIncrease / (1024 * 1024):F2}MB");
    }

    [UnityTest]
    [Performance]
    public IEnumerator UIUpdates_Performance()
    {
        // 創建測試UI
        var gameUI = CreateTestGameUI();

        using (Measure.Frames().MeasurementCount(300).Run())
        {
            for (int frame = 0; frame < 300; frame++)
            {
                // 模擬大量UI更新
                gameUI.UpdatePlayerInfo(CreateTestPlayerData(6));
                gameUI.UpdateGameState(CreateTestGameState());
                gameUI.UpdateCommunityCards(CreateTestCards(5));

                yield return null;
            }
        }

        // 檢查幀率
        var avgFrameTime = Time.smoothDeltaTime;
        var fps = 1.0f / avgFrameTime;

        Assert.Greater(fps, 30f, "UI大量更新時FPS應保持在30以上");
        Debug.Log($"平均FPS: {fps:F1}");
    }

    [Test]
    [Performance]
    public void CardEvaluation_Performance()
    {
        var handEvaluator = new HandEvaluator();

        using (Measure.Method(() =>
        {
            var cards = CreateRandomHand();
            handEvaluator.EvaluateHand(cards);
        })
        .MeasurementCount(10000)
        .IterationsPerMeasurement(10)
        .Run())
        {
            // 測試執行10000次牌型評估
        }
    }

    [Test]
    [Performance]
    public void GameStateDeserialization_Performance()
    {
        var serializer = new GameStateSerializer();
        var testData = CreateLargeGameStateJson();

        using (Measure.Method(() =>
        {
            serializer.DeserializeGameState(testData);
        })
        .MeasurementCount(1000)
        .Run())
        {
            // 測試1000次遊戲狀態反序列化
        }
    }

    [UnityTest]
    [Performance]
    public IEnumerator MemoryPressure_Test()
    {
        var initialMemory = gcMemoryRecorder.LastValue;
        var objects = new List<GameObject>();

        // 創建大量遊戲物件
        for (int i = 0; i < 1000; i++)
        {
            var obj = new GameObject($"TestObject_{i}");
            obj.AddComponent<TestGameComponent>();
            objects.Add(obj);

            if (i % 100 == 0)
            {
                yield return null;
            }
        }

        var peakMemory = gcMemoryRecorder.LastValue;

        // 清理物件
        foreach (var obj in objects)
        {
            Object.DestroyImmediate(obj);
        }

        objects.Clear();

        // 強制垃圾回收
        System.GC.Collect();
        System.GC.WaitForPendingFinalizers();
        System.GC.Collect();

        yield return new WaitForSeconds(0.1f);

        var finalMemory = gcMemoryRecorder.LastValue;
        var memoryLeak = finalMemory - initialMemory;

        Assert.Less(memoryLeak, 5 * 1024 * 1024, "記憶體洩漏應少於5MB");

        Debug.Log($"初始記憶體: {initialMemory / (1024 * 1024):F2}MB");
        Debug.Log($"峰值記憶體: {peakMemory / (1024 * 1024):F2}MB");
        Debug.Log($"最終記憶體: {finalMemory / (1024 * 1024):F2}MB");
        Debug.Log($"疑似洩漏: {memoryLeak / (1024 * 1024):F2}MB");
    }

    // 輔助方法
    private GameMessage CreateTestGameMessage(int id)
    {
        return new GameMessage
        {
            Type = MessageType.PlayerAction,
            Data = $"{{\"playerId\":\"player_{id}\",\"action\":\"call\",\"amount\":20}}"
        };
    }

    private TestGameUI CreateTestGameUI()
    {
        var uiGO = new GameObject("TestGameUI");
        return uiGO.AddComponent<TestGameUI>();
    }

    private List<PlayerData> CreateTestPlayerData(int count)
    {
        var players = new List<PlayerData>();
        for (int i = 0; i < count; i++)
        {
            players.Add(new PlayerData
            {
                Id = $"player_{i}",
                Name = $"Player {i}",
                Tokens = 1000 + i * 100,
                Status = PlayerStatus.Active
            });
        }
        return players;
    }

    private GameState CreateTestGameState()
    {
        return new GameState
        {
            Phase = GamePhase.Flop,
            PotAmount = 200,
            CurrentPlayer = "player_1",
            CallAmount = 20
        };
    }

    private List<Card> CreateTestCards(int count)
    {
        var cards = new List<Card>();
        for (int i = 0; i < count; i++)
        {
            cards.Add(new Card
            {
                Suit = (CardSuit)(i % 4),
                Value = (CardValue)(i % 13 + 2)
            });
        }
        return cards;
    }

    private List<Card> CreateRandomHand()
    {
        return CreateTestCards(5);
    }

    private string CreateLargeGameStateJson()
    {
        // 創建包含大量資料的JSON字串
        var gameState = new
        {
            players = CreateTestPlayerData(10),
            communityCards = CreateTestCards(5),
            gameHistory = new object[100], // 100個歷史動作
            tableId = "test_table_123",
            timestamp = System.DateTime.Now.ToString()
        };

        return JsonUtility.ToJson(gameState);
    }
}

// 測試用UI類
public class TestGameUI : MonoBehaviour
{
    public void UpdatePlayerInfo(List<PlayerData> players)
    {
        // 模擬UI更新
        foreach (var player in players)
        {
            // 更新玩家資訊顯示
        }
    }

    public void UpdateGameState(GameState state)
    {
        // 模擬遊戲狀態更新
    }

    public void UpdateCommunityCards(List<Card> cards)
    {
        // 模擬社區牌更新
    }
}

// 測試用組件
public class TestGameComponent : MonoBehaviour
{
    private float[] testData = new float[1000]; // 佔用一些記憶體

    void Start()
    {
        for (int i = 0; i < testData.Length; i++)
        {
            testData[i] = Random.value;
        }
    }
}
```

## 效能監控和報告系統

### 1. 自動化效能監控腳本

```bash
#!/bin/bash
# scripts/performance-monitor.sh

set -e

REPORT_DIR="test-results/performance"
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")

echo "🔍 開始效能基準測試..."

# 執行Go後端基準測試
run_go_benchmarks() {
    echo "📊 執行Go後端基準測試..."
    cd poker-backend

    go test -bench=. -benchmem -count=3 \
        -benchtime=10s \
        -timeout=30m \
        ./tests/benchmarks/... \
        > "../${REPORT_DIR}/go-benchmark-${TIMESTAMP}.txt" 2>&1

    # 生成基準測試比較報告
    if [ -f "../${REPORT_DIR}/go-benchmark-previous.txt" ]; then
        echo "比較效能基準變化..."
        benchcmp "../${REPORT_DIR}/go-benchmark-previous.txt" \
                 "../${REPORT_DIR}/go-benchmark-${TIMESTAMP}.txt" \
                 > "../${REPORT_DIR}/benchmark-comparison-${TIMESTAMP}.txt"
    fi

    # 保存當前結果作為下次比較的基準
    cp "../${REPORT_DIR}/go-benchmark-${TIMESTAMP}.txt" \
       "../${REPORT_DIR}/go-benchmark-previous.txt"

    cd ..
}

# 執行負載測試
run_load_tests() {
    echo "🚀 執行負載測試..."

    # 啟動測試環境
    docker-compose -f docker-compose.test.yml up -d
    ./scripts/wait-for-services.sh

    # 執行K6負載測試
    docker-compose -f tests/load/docker-compose.load.yml up --abort-on-container-exit

    # 複製負載測試結果
    cp tests/load/results/* "${REPORT_DIR}/load-test-${TIMESTAMP}/"

    echo "✅ 負載測試完成"
}

# 執行Unity效能測試
run_unity_performance_tests() {
    echo "🎮 執行Unity效能測試..."

    if command -v unity &> /dev/null; then
        unity -batchmode -quit \
            -projectPath ./UnityProject/PokerGame \
            -runTests -testPlatform playmode -testCategory Performance \
            -testResults "${REPORT_DIR}/unity-performance-${TIMESTAMP}.xml" \
            -logFile "${REPORT_DIR}/unity-performance-${TIMESTAMP}.log"
    else
        echo "⚠️ Unity未安裝，跳過Unity效能測試"
    fi
}

# 生成效能報告
generate_performance_report() {
    echo "📋 生成效能報告..."

    cat > "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md" << EOF
# 效能測試報告

**測試時間**: $(date)

## Go後端基準測試結果

EOF

    if [ -f "${REPORT_DIR}/go-benchmark-${TIMESTAMP}.txt" ]; then
        echo "### 主要基準測試結果" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
        echo "\`\`\`" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
        grep -E "Benchmark.*-[0-9]+" "${REPORT_DIR}/go-benchmark-${TIMESTAMP}.txt" | head -20 >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
        echo "\`\`\`" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
        echo "" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
    fi

    # 添加效能變化分析
    if [ -f "${REPORT_DIR}/benchmark-comparison-${TIMESTAMP}.txt" ]; then
        echo "### 效能變化分析" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
        echo "\`\`\`" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
        cat "${REPORT_DIR}/benchmark-comparison-${TIMESTAMP}.txt" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
        echo "\`\`\`" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
        echo "" >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
    fi

    cat >> "${REPORT_DIR}/performance-summary-${TIMESTAMP}.md" << EOF

## 負載測試結果

$(if [ -f "${REPORT_DIR}/load-test-${TIMESTAMP}/load-test-results.json" ]; then
    echo "負載測試已完成，詳細結果請查看 load-test-${TIMESTAMP}/ 目錄"
else
    echo "負載測試未執行或失敗"
fi)

## Unity效能測試結果

$(if [ -f "${REPORT_DIR}/unity-performance-${TIMESTAMP}.xml" ]; then
    echo "Unity效能測試已完成，詳細結果請查看 unity-performance-${TIMESTAMP}.xml"
else
    echo "Unity效能測試未執行或失敗"
fi)

## 效能目標達成情況

| 指標 | 目標 | 當前值 | 狀態 |
|------|------|--------|------|
| API響應時間 | <200ms | TODO | TODO |
| 資料庫查詢 | <100ms | TODO | TODO |
| 併發用戶數 | 1000+ | TODO | TODO |
| 記憶體使用 | <512MB | TODO | TODO |

EOF

    echo "✅ 效能報告已生成: ${REPORT_DIR}/performance-summary-${TIMESTAMP}.md"
}

# 分析效能趨勢
analyze_performance_trends() {
    echo "📈 分析效能趨勢..."

    # 收集最近5次的基準測試結果
    local recent_files=($(ls -t "${REPORT_DIR}"/go-benchmark-*.txt | head -5))

    if [ ${#recent_files[@]} -ge 2 ]; then
        echo "生成效能趨勢報告..."
        # 這裡可以添加更複雜的趨勢分析邏輯
        echo "最近5次測試文件: ${recent_files[@]}"
    fi
}

# 效能警報檢查
check_performance_alerts() {
    echo "⚠️ 檢查效能警報..."

    local alerts_found=false

    # 檢查基準測試是否有顯著退化
    if [ -f "${REPORT_DIR}/benchmark-comparison-${TIMESTAMP}.txt" ]; then
        if grep -q "slower" "${REPORT_DIR}/benchmark-comparison-${TIMESTAMP}.txt"; then
            echo "🚨 警報: 發現效能退化"
            alerts_found=true
        fi
    fi

    # 檢查負載測試是否有錯誤
    if [ -f "${REPORT_DIR}/load-test-${TIMESTAMP}/load-test-results.json" ]; then
        local error_rate=$(jq -r '.metrics.http_req_failed.values.rate' "${REPORT_DIR}/load-test-${TIMESTAMP}/load-test-results.json" 2>/dev/null || echo "0")
        if (( $(echo "$error_rate > 0.02" | bc -l) )); then
            echo "🚨 警報: 負載測試錯誤率過高 ($error_rate)"
            alerts_found=true
        fi
    fi

    if [ "$alerts_found" = true ]; then
        echo "發現效能問題，請檢查詳細報告"
        return 1
    else
        echo "✅ 未發現效能問題"
        return 0
    fi
}

# 主執行流程
main() {
    mkdir -p "${REPORT_DIR}"
    mkdir -p "${REPORT_DIR}/load-test-${TIMESTAMP}"

    run_go_benchmarks
    run_load_tests
    run_unity_performance_tests

    generate_performance_report
    analyze_performance_trends

    if ! check_performance_alerts; then
        echo "⚠️ 效能測試發現問題"
        exit 1
    fi

    echo "🎉 效能測試完成！"
    echo "📁 報告位置: ${REPORT_DIR}/"
}

main "$@"
```

<function_calls>
<invoke name="TodoWrite">
<parameter name="todos">[{"content": "\u7814\u7a76\u73fe\u6709\u6e2c\u8a66\u67b6\u69cb\u4e26\u5236\u5b9a\u6e2c\u8a66\u7b56\u7565\u5be6\u65bd\u8a08\u756b", "status": "completed", "activeForm": "\u7814\u7a76\u73fe\u6709\u6e2c\u8a66\u67b6\u69cb\u4e26\u5236\u5b9a\u6e2c\u8a66\u7b56\u7565\u5be6\u65bd\u8a08\u756b\u4e2d"}, {"content": "\u8a2d\u8a08\u6e2c\u8a66\u74b0\u5883\u67b6\u69cb\u4e26\u5efa\u7acbCI/CD\u7ba1\u7dda\u898f\u5283", "status": "completed", "activeForm": "\u8a2d\u8a08\u6e2c\u8a66\u74b0\u5883\u67b6\u69cb\u4e26\u5efa\u7acbCI/CD\u7ba1\u7dda\u898f\u5283\u4e2d"}, {"content": "\u914d\u7f6e\u6e2c\u8a66\u8cc7\u6599\u5eab\u65b9\u6848", "status": "completed", "activeForm": "\u914d\u7f6e\u6e2c\u8a66\u8cc7\u6599\u5eab\u65b9\u6848\u4e2d"}, {"content": "\u5efa\u7acb\u57fa\u790e\u6e2c\u8a66\u5957\u4ef6\u67b6\u69cb\u8a2d\u8a08", "status": "completed", "activeForm": "\u5efa\u7acb\u57fa\u790e\u6e2c\u8a66\u5957\u4ef6\u67b6\u69cb\u8a2d\u8a08\u4e2d"}, {"content": "\u5236\u5b9a80%+\u6e2c\u8a66\u8986\u84cb\u7387\u9054\u6210\u7b56\u7565", "status": "completed", "activeForm": "\u5236\u5b9a80%+\u6e2c\u8a66\u8986\u84cb\u7387\u9054\u6210\u7b56\u7565\u4e2d"}, {"content": "\u8a2d\u8a08\u81ea\u52d5\u5316\u6e2c\u8a66\u6bd4\u4f8b>70%\u5be6\u65bd\u65b9\u6848", "status": "completed", "activeForm": "\u8a2d\u8a08\u81ea\u52d5\u5316\u6e2c\u8a66\u6bd4\u4f8b>70%\u5be6\u65bd\u65b9\u6848\u4e2d"}, {"content": "\u8a2d\u5b9a\u6548\u80fd\u57fa\u6e96\u6e2c\u8a66\u67b6\u69cb", "status": "completed", "activeForm": "\u8a2d\u5b9a\u6548\u80fd\u57fa\u6e96\u6e2c\u8a66\u67b6\u69cb\u4e2d"}, {"content": "\u5411PM\u56de\u5831\u7b2c\u4e00\u968e\u6bb5\u5de5\u4f5c\u9032\u5ea6\u548c\u652f\u63f4\u9700\u6c42", "status": "in_progress", "activeForm": "\u5411PM\u56de\u5831\u7b2c\u4e00\u968e\u6bb5\u5de5\u4f5c\u9032\u5ea6\u548c\u652f\u63f4\u9700\u6c42\u4e2d"}]