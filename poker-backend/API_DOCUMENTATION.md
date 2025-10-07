# Poker Game Backend API Documentation

## 概覽

這是一個多人德州撲克遊戲的後端服務，提供 REST API 和 gRPC 接口，支援即時遊戲事件推送。

### 版本
- **Version**: v1.0.0
- **Base URL**: `http://localhost:8080/api/v1`
- **gRPC Port**: `50051`

## 功能特性

- ✅ **遊戲桌管理** - 創建、加入、離開遊戲桌
- ✅ **玩家動作** - 支援所有德州撲克動作（fold, check, call, raise, all-in）
- ✅ **即時事件** - gRPC streaming 實現即時遊戲狀態同步
- ✅ **德州撲克引擎** - 完整的牌力評估和遊戲邏輯
- ✅ **彩池管理系統** - 主彩池和邊池計算與分配（支援多個 All-in 場景）
- ✅ **多桌併發** - 支援同時運行多個遊戲桌

## REST API 端點

### 健康檢查

#### GET /health
檢查服務狀態

**響應**:
```json
{
    "status": "healthy",
    "timestamp": "2024-01-XX T12:00:00Z",
    "service": "poker-game-backend"
}
```

### 測試端點

#### GET /api/v1/test
測試 API 連通性

**響應**:
```json
{
    "message": "Poker Game API is running!",
    "version": "v1.0.0",
    "features": [
        "Table Management",
        "Player Actions",
        "Real-time Game Events",
        "Texas Hold'em Rules Engine"
    ]
}
```

### 遊戲桌管理

#### POST /api/v1/tables
創建新遊戲桌

**請求體**:
```json
{
    "table_name": "High Stakes Table",
    "max_players": 6,
    "small_blind": 10,
    "big_blind": 20,
    "creator_id": "user123"
}
```

**響應**:
```json
{
    "table_id": "uuid-generated",
    "message": "Table created successfully"
}
```

#### GET /api/v1/tables
列出所有可用遊戲桌

**查詢參數**:
- `maxPlayers` (int, optional): 最大玩家數過濾
- `minBlind` (int, optional): 最小盲注過濾
- `maxBlind` (int, optional): 最大盲注過濾
- `onlyAvailable` (boolean, optional): 只顯示可加入的桌子

**響應**:
```json
{
    "tables": [
        {
            "table_id": "uuid-1",
            "name": "High Stakes Table",
            "max_players": 6,
            "current_players": 3,
            "small_blind": 10,
            "big_blind": 20,
            "is_active": true,
            "can_join": true
        }
    ],
    "total": 1
}
```

#### GET /api/v1/tables/{tableId}
獲取特定桌子的詳細信息

**路徑參數**:
- `tableId`: 桌子ID

**查詢參數**:
- `userId` (optional): 用戶ID（用於權限檢查）

**響應**:
```json
{
    "table": {
        "table_id": "uuid-1",
        "name": "High Stakes Table",
        "max_players": 6,
        "current_players": 3,
        "small_blind": 10,
        "big_blind": 20,
        "phase": "PRE_FLOP",
        "is_active": true,
        "players": [...]
    },
    "game_state": {
        "table_id": "uuid-1",
        "players": [...],
        "community_cards": [],
        "pot": 30,
        "current_bet": 20,
        "current_player_id": "user456",
        "phase": "PRE_FLOP",
        "dealer_position": 0,
        "small_blind_position": 1,
        "big_blind_position": 2,
        "is_game_active": true
    }
}
```

### 玩家操作

#### POST /api/v1/tables/join
加入遊戲桌

**請求體**:
```json
{
    "table_id": "uuid-1",
    "user_id": "user123",
    "nickname": "Player1",
    "buy_in_amount": 1000
}
```

**響應**:
```json
{
    "success": true,
    "seat_index": 3,
    "message": "Successfully joined table",
    "game_state": {...}
}
```

#### POST /api/v1/tables/leave
離開遊戲桌

**請求體**:
```json
{
    "table_id": "uuid-1",
    "user_id": "user123"
}
```

**響應**:
```json
{
    "success": true,
    "message": "Successfully left table"
}
```

#### POST /api/v1/tables/action
執行遊戲動作

**請求體**:
```json
{
    "table_id": "uuid-1",
    "user_id": "user123",
    "action": "raise",
    "amount": 50
}
```

**動作類型**:
- `fold`: 棄牌
- `check`: 過牌
- `call`: 跟注
- `raise`: 加注
- `bet`: 下注
- `all_in`: 全押

**響應**:
```json
{
    "success": true,
    "message": "Action raise processed successfully",
    "game_state": {...}
}
```

#### GET /api/v1/tables/{tableId}/state
獲取遊戲狀態

**路徑參數**:
- `tableId`: 桌子ID

**響應**:
```json
{
    "table_id": "uuid-1",
    "game_state": {...},
    "timestamp": "2024-01-XX T12:00:00Z"
}
```

## gRPC 服務

### GameService

#### 方法列表

1. **JoinTable** - 加入遊戲桌
2. **LeaveTable** - 離開遊戲桌
3. **MakeMove** - 執行遊戲動作
4. **GetGameState** - 獲取遊戲狀態
5. **StreamGameEvents** - 訂閱即時遊戲事件 (Server Streaming)

#### 即時事件流

```protobuf
rpc StreamGameEvents(StreamGameEventsRequest) returns (stream GameEvent);
```

**請求**:
```protobuf
message StreamGameEventsRequest {
    string user_id = 1;
    string table_id = 2;
}
```

**事件類型**:
- `connection_established`: 連接建立
- `player_joined`: 玩家加入
- `player_left`: 玩家離開
- `player_action`: 玩家行動
- `game_started`: 遊戲開始
- `game_ended`: 遊戲結束
- `phase_changed`: 階段變化
- `cards_dealt`: 發牌
- `community_cards`: 公共牌
- `winner_announced`: 獲勝者公告

## Unity 客戶端整合

### gRPC 客戶端設置

1. **安裝 Unity gRPC 包**
   ```
   - com.google.protobuf
   - io.grpc.grpc-csharp
   ```

2. **生成 C# 代碼**
   ```bash
   protoc --csharp_out=Assets/Scripts/Network/gRPC/Generated \
          --grpc_out=Assets/Scripts/Network/gRPC/Generated \
          --plugin=protoc-gen-grpc=grpc_csharp_plugin \
          api/proto/game/game.proto
   ```

3. **客戶端連接示例**
   ```csharp
   var channel = GrpcChannel.ForAddress("http://localhost:50051");
   var client = new GameService.GameServiceClient(channel);

   // 加入桌子
   var joinResponse = await client.JoinTableAsync(new JoinTableRequest
   {
       UserId = "player1",
       TableId = tableId,
       BuyIn = 1000
   });

   // 訂閱事件流
   using var call = client.StreamGameEvents(new StreamGameEventsRequest
   {
       UserId = "player1",
       TableId = tableId
   });

   await foreach (var gameEvent in call.ResponseStream.ReadAllAsync())
   {
       // 處理遊戲事件
       HandleGameEvent(gameEvent);
   }
   ```

### REST API 客戶端

使用 Unity 的 `UnityWebRequest` 或 `HttpClient`:

```csharp
// 創建桌子
var createTableRequest = new CreateTableRequest
{
    table_name = "My Table",
    max_players = 6,
    small_blind = 10,
    big_blind = 20,
    creator_id = playerId
};

var json = JsonUtility.ToJson(createTableRequest);
var request = UnityWebRequest.Post("http://localhost:8080/api/v1/tables", json, "application/json");
await request.SendWebRequest();
```

## 錯誤處理

### HTTP 錯誤代碼

- `200`: 成功
- `201`: 資源創建成功
- `400`: 請求格式錯誤或驗證失敗
- `404`: 資源不存在
- `500`: 服務器內部錯誤

### 錯誤響應格式

```json
{
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": "小盲注必須大於0"
}
```

### gRPC 狀態碼

- `OK`: 成功
- `INVALID_ARGUMENT`: 無效參數
- `NOT_FOUND`: 桌子不存在
- `INTERNAL`: 內部錯誤

## 部署和配置

### 環境變量

- `HTTP_PORT`: HTTP 服務端口 (預設: 8080)
- `GRPC_PORT`: gRPC 服務端口 (預設: 50051)
- `DB_HOST`: 數據庫主機
- `DB_PORT`: 數據庫端口
- `DB_NAME`: 數據庫名稱
- `REDIS_URL`: Redis 連接URL

### Docker 部署

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN go build -o main cmd/api/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080 50051
CMD ["./main"]
```

### 運行服務

```bash
# 開發環境
go run cmd/api/main.go

# 生產環境
./poker-backend

# Docker
docker build -t poker-backend .
docker run -p 8080:8080 -p 50051:50051 poker-backend
```

## 測試

### 測試桌子創建和加入

```bash
# 創建桌子
curl -X POST http://localhost:8080/api/v1/tables \
  -H "Content-Type: application/json" \
  -d '{
    "table_name": "Test Table",
    "max_players": 6,
    "small_blind": 10,
    "big_blind": 20,
    "creator_id": "test-user"
  }'

# 列出桌子
curl http://localhost:8080/api/v1/tables

# 加入桌子
curl -X POST http://localhost:8080/api/v1/tables/join \
  -H "Content-Type: application/json" \
  -d '{
    "table_id": "generated-table-id",
    "user_id": "player1",
    "nickname": "Player One",
    "buy_in_amount": 1000
  }'
```

## 開發進度

### 已完成 ✅

- [x] 德州撲克遊戲邏輯引擎
- [x] 多桌遊戲管理系統
- [x] gRPC 即時事件推送
- [x] REST API 完整端點
- [x] 牌力評估系統
- [x] 玩家動作處理

### 規劃中 📋

- [ ] PostgreSQL 數據持久化
- [ ] Redis 狀態快取
- [ ] 用戶認證和會話管理
- [ ] 遊戲回放系統
- [ ] 統計數據分析
- [ ] 錦標賽模式

## 核心系統文檔

### 彩池管理系統 (Pot Manager)

詳細的彩池管理 API 文檔請參考：[POT_MANAGER_API.md](POT_MANAGER_API.md)

**主要功能:**
- 主彩池和邊池計算
- 多個 All-in 場景處理
- 彩池分配和驗證
- 平分彩池（Tie）處理

**快速示例:**
```go
// 創建彩池管理器
pm := NewPotManager()

// 計算彩池（處理 All-in）
contributions := []*PlayerContribution{
    {PlayerID: "A", TotalBet: 30, IsAllIn: true},
    {PlayerID: "B", TotalBet: 100, IsAllIn: false},
}
pm.CalculatePots(contributions)

// 分配彩池給獲勝者
distributions, _ := pm.DistributePots(playerMap, activePlayers)

// 驗證分配正確性
pm.ValidateDistribution(distributions)
```

## 支援

如有問題或需要協助，請聯繫開發團隊或查看源代碼。

**相關文檔:**
- [POT_MANAGER_API.md](POT_MANAGER_API.md) - 彩池管理系統完整 API
- [PRODUCTION_DEPLOYMENT_GUIDE.md](PRODUCTION_DEPLOYMENT_GUIDE.md) - 生產環境部署指南
- [SYSTEM_HEALTH_REPORT.md](SYSTEM_HEALTH_REPORT.md) - 系統健康報告

---
**Generated with Claude Code**
**Last Updated**: 2025-10-06