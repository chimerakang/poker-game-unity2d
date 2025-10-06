# Poker Game Unity 2D - Claude 開發協作指南

## 🔗 專案連結

**Notion 專案主頁**: [德州麻將遊戲 - Notion](https://www.notion.so/b330500a4fa54263951300d4cd89f706)

**相關文件**:
- [📋 任務拆分與規劃](https://www.notion.so/283f030bec8581ea9aadf86f26471fe7) - 完整任務清單與進度
- [✅ 階段一完成報告](https://www.notion.so/284f030bec85811d81b2dedd7e2b3830) - 架構重構總結
- [✅ 階段一整合完成](https://www.notion.so/284f030bec85817f9126ebe793ccafe0) - 管理器整合報告

---

## 📋 專案概述

這是一個**德州撲克多人遊戲專案**，採用前後端分離架構：
- **前端**：Unity 2022.3 LTS（C#）
- **後端**：Go 1.23+ 微服務（REST API + gRPC）
- **資料庫**：AWS PostgreSQL（計畫中）
- **快取**：Redis（計畫中）

### 核心特性
- ✅ 最多 8 名玩家同時遊戲
- ✅ 完整的德州撲克遊戲邏輯
- ✅ 即時遊戲狀態同步（gRPC Streaming）
- ✅ 多桌併發遊戲
- ✅ 本地網路和遠端遊戲支援
- 📋 持久化玩家帳號（AWS 資料庫）

## 🏗️ 系統架構

### 整體架構圖
```
┌─────────────────────────────────────────────────────┐
│           Unity 客戶端 (C#)                         │
│   - 遊戲 UI/UX                                      │
│   - 本地遊戲邏輯                                     │
│   - 網路通訊管理                                     │
└────────────┬────────────────────────────────────────┘
             │
             ├── TCP (傳統模式, Port 配置於 .env)
             ├── REST API (HTTP, Port 8080)
             └── gRPC (Port 50051, 即時事件流)
             │
┌────────────┴────────────────────────────────────────┐
│           Go 後端服務                               │
│   ┌─────────────────────────────────────────────┐  │
│   │ API Gateway (Port 8080)                     │  │
│   │ - REST API 端點                             │  │
│   │ - HTTP 請求處理                             │  │
│   └─────────────────────────────────────────────┘  │
│   ┌─────────────────────────────────────────────┐  │
│   │ gRPC Server (Port 50051)                    │  │
│   │ - 即時遊戲事件推送                           │  │
│   │ - 雙向流通訊                                 │  │
│   └─────────────────────────────────────────────┘  │
│   ┌─────────────────────────────────────────────┐  │
│   │ 遊戲邏輯引擎                                │  │
│   │ - 德州撲克規則                               │  │
│   │ - 牌力評估                                   │  │
│   │ - 遊戲狀態管理                               │  │
│   └─────────────────────────────────────────────┘  │
└────────────┬────────────────────────────────────────┘
             │
┌────────────┴────────────────────────────────────────┐
│   資料層（計畫中）                                   │
│   - PostgreSQL (AWS RDS)                           │
│   - Redis (快取和會話)                              │
└─────────────────────────────────────────────────────┘
```

### 專案結構

```
poker-game-unity2d/
├── UnityProject/PokerGame/              # Unity 前端專案
│   ├── Assets/
│   │   ├── Scripts/                     # 遊戲腳本
│   │   │   ├── GameClasses/            # 核心遊戲類別
│   │   │   │   ├── Card.cs             # 撲克牌類別
│   │   │   │   ├── CardsHelper.cs      # 牌力判斷輔助
│   │   │   │   ├── GameTableState.cs   # 桌面狀態
│   │   │   │   └── PlayerState.cs      # 玩家狀態
│   │   │   ├── Managers/               # 管理器
│   │   │   │   ├── GUIManager.cs       # UI 管理
│   │   │   │   └── MyGameManager.cs    # 遊戲狀態管理
│   │   │   ├── Network/                # 網路通訊
│   │   │   │   ├── TcpConnection.cs    # TCP 連接管理
│   │   │   │   └── NetworkHelper.cs    # 網路輔助
│   │   │   └── UserInterface/          # UI 場景控制
│   │   │       ├── Scenes/Game/        # 遊戲場景
│   │   │       │   ├── Table.cs        # 主遊戲桌（1200+ 行）⚠️
│   │   │       │   ├── CreateTable.cs
│   │   │       │   └── JoinTable.cs
│   │   │       ├── Scenes/Menu/        # 選單場景
│   │   │       └── Scenes/SignIn/      # 登入場景
│   │   ├── Scenes/                     # Unity 場景檔
│   │   └── Sprites/                    # 圖片資源
│   └── ProjectSettings/                # Unity 設定
│
├── poker-backend/                       # Go 後端服務
│   ├── cmd/                            # 主程式入口
│   │   ├── api-gateway/                # REST API 服務
│   │   └── grpc-server/                # gRPC 服務（計畫中）
│   ├── api/                            # API 定義
│   │   └── proto/                      # Protocol Buffers
│   ├── internal/                       # 內部套件
│   │   ├── game/                       # 遊戲邏輯
│   │   ├── table/                      # 桌面管理
│   │   └── player/                     # 玩家管理
│   ├── pkg/                            # 公開套件
│   ├── configs/                        # 配置檔
│   ├── docker/                         # Docker 配置
│   ├── go.mod                          # Go 依賴管理
│   └── *.go                            # 測試和工具腳本
│
├── docs/                               # 專案文件
├── poker-project-tasks-breakdown.md    # 任務拆分
└── CLAUDE.md                           # 本文件
```

## 🔴 已知技術債務與問題

### 緊急問題（立即修復）

#### 1. **執行緒管理問題**
**位置**: `Table.cs:168-174`
**問題**:
- 建立的兩個執行緒 `serverCommunicationMenu` 和 `serverCommunicationGame` 在場景切換時未正確關閉
- 可能導致資源洩漏和記憶體浪費

**修復方案**:
```csharp
// 在 OnDestroy() 或場景切換前加入
private void OnDestroy()
{
    // 1. 設定終止標誌
    isRunning = false;

    // 2. 關閉網路連線
    tcpConnection?.Close();

    // 3. 等待執行緒安全終止（使用 CancellationToken）
    cancellationTokenSource?.Cancel();

    // 4. 確保資源釋放
    Thread.Sleep(100); // 短暫等待
}
```

#### 2. **主執行緒阻塞問題**
**位置**: `Table.cs:1012`
**問題**:
- 使用 `Thread.Sleep(3000)` 會凍結遊戲畫面 3 秒

**修復方案**:
```csharp
// 替換為 Coroutine
IEnumerator ShowWinnerPopupWithDelay(string message)
{
    ShowPopup(message);
    yield return new WaitForSeconds(3f);
    // 後續處理...
}
```

#### 3. **投注金額驗證缺失**
**位置**: `Table.cs:1114-1126`
**問題**:
- `OnBidButton()` 未驗證輸入
- 沒有檢查籌碼是否足夠
- 存在安全漏洞

**修復方案**:
```csharp
private void ReadInputBet()
{
    string input = inputFieldBet.text;

    // 1. 驗證格式
    if (!int.TryParse(input, out int amount) || amount <= 0)
    {
        ShowPopup("請輸入有效的金額");
        return;
    }

    // 2. 檢查範圍
    if (amount < minBet)
    {
        ShowPopup($"最小投注額: {minBet}");
        return;
    }

    // 3. 檢查籌碼
    if (amount > playerChips)
    {
        ShowPopup($"籌碼不足（擁有: {playerChips}）");
        return;
    }

    // 4. 執行投注
    SendBetToServer(amount);
}
```

### 🟠 重要改善

#### 4. **卡片資訊安全性** (PGGP-54)
**位置**: `Table.cs:188`
**問題**:
- 客戶端接收所有玩家的卡片（安全漏洞）
- 應只接收自己的卡片

**修復方案**:
- **伺服器端**: 修改協議，遊戲中只發送當前玩家卡片
- **客戶端**: 遊戲結束時才顯示所有玩家卡片

#### 5. **程式碼職責分離** ⚠️
**位置**: `Table.cs` (1200+ 行)
**問題**:
- 違反單一職責原則
- 網路邏輯、UI 邏輯、遊戲邏輯混雜

**重構方案**:
1. 建立 `NetworkManager.cs` - 處理所有網路通訊
2. 建立 `GameStateManager.cs` - 管理遊戲狀態
3. `Table.cs` 只負責 UI 更新和用戶輸入

#### 6. **ESC 鍵行為**
**位置**: `GUIManager.cs:24-33`
**問題**: 直接退出應用程式

**改善方案**:
- 遊戲中：顯示暫停選單
- 選單中：返回上層
- 主選單：顯示確認對話框

### 🟡 次要優化

7. **魔術數字**: 4096, 600, 1200 等硬編碼數字應使用常數
8. **註解語言不一致**: 混用波蘭文、英文、中文
9. **空 catch 區塊**: 隱藏錯誤，應加入日誌
10. **物件池**: 卡片和籌碼 GameObject 需要物件池優化

## 🔧 後端 API 說明

### REST API 端點

#### 遊戲桌管理
```
POST   /api/v1/tables          - 創建遊戲桌
GET    /api/v1/tables          - 列出所有桌子
GET    /api/v1/tables/:id      - 獲取桌子詳情
POST   /api/v1/tables/join     - 加入桌子
POST   /api/v1/tables/leave    - 離開桌子
POST   /api/v1/tables/action   - 執行遊戲動作
GET    /api/v1/tables/:id/state - 獲取遊戲狀態
```

#### 玩家動作
- `fold` - 棄牌
- `check` - 過牌
- `call` - 跟注
- `raise` - 加注
- `all_in` - 全押

### gRPC 服務

#### GameService
```protobuf
rpc StreamGameEvents(StreamGameEventsRequest) returns (stream GameEvent);
```

**事件類型**:
- `player_joined` - 玩家加入
- `player_left` - 玩家離開
- `player_action` - 玩家行動
- `game_started` - 遊戲開始
- `phase_changed` - 階段變化（pre-flop, flop, turn, river）
- `cards_dealt` - 發牌
- `winner_announced` - 獲勝者公告

## 📝 開發規範

### Git Commit 訊息格式
```
<type>(<scope>): <subject>

<body>

<footer>
```

**類型 (type)**:
- `feat`: 新功能
- `fix`: Bug 修復
- `refactor`: 重構
- `docs`: 文件
- `test`: 測試
- `perf`: 效能優化
- `chore`: 雜項

**範例**:
```
fix(table): fix thread leak on scene exit

- Add OnDestroy() to clean up threads properly
- Implement CancellationToken for safe thread termination
- Close network connections before destroying

Resolves: #1 (Thread management issue)
Ref: Table.cs:168-174
```

### 分支策略
```
main (master)         - 生產版本
  ├── dev             - 開發主分支（當前）
  │   ├── feature/*   - 功能分支
  │   ├── fix/*       - Bug 修復
  │   └── refactor/*  - 重構分支
  └── release/*       - 發布分支
```

### C# 程式碼規範

#### 命名慣例
```csharp
// Public: PascalCase
public class GameTable { }
public void StartGame() { }

// Private: camelCase
private int playerCount;
private void updateUI() { }

// Constants: UPPER_CASE
private const int MAX_PLAYERS = 8;
private const float UPDATE_INTERVAL = 0.1f;
```

#### Unity 特定
```csharp
// Serialized Fields: PascalCase with tooltip
[SerializeField, Tooltip("最大玩家數")]
private int maxPlayers = 8;

// Coroutines: 使用 IEnumerator
private IEnumerator ShowWinnerAfterDelay()
{
    yield return new WaitForSeconds(3f);
    // ...
}

// Unity Messages: 避免空實作
private void Update()
{
    if (!isGameActive) return;
    // 實際邏輯...
}
```

### Go 程式碼規範

#### 簡潔原則
```go
// Good: 簡短直接
func (t *Table) AddPlayer(p *Player) error {
    if t.IsFull() {
        return ErrTableFull
    }
    t.players = append(t.players, p)
    return nil
}

// Bad: 過度冗長
func (table *GameTable) AddPlayerToTable(player *PlayerObject) error {
    if table.CheckIfTableIsFull() {
        return errors.New("the game table is currently full")
    }
    // ...
}
```

#### 錯誤處理
```go
// Good: 直接返回
if err := db.Save(player); err != nil {
    return err
}

// Good: 簡短包裝
if err := processAction(action); err != nil {
    return fmt.Errorf("action failed: %w", err)
}

// Bad: 冗長訊息
if err != nil {
    return fmt.Errorf("failed to process player action %s for table %s: %w",
        action.Type, table.ID, err)
}
```

## 🚀 開發工作流程

### 本地開發設置

#### Unity 前端
```bash
# 1. 開啟 Unity Hub
open -a "Unity Hub"

# 2. 開啟專案
# Unity Hub -> Projects -> Add -> 選擇 UnityProject/PokerGame

# 3. 執行測試（在 Unity Editor）
# Window > General > Test Runner
```

#### Go 後端
```bash
# 1. 進入後端目錄
cd poker-backend

# 2. 安裝依賴
go mod tidy

# 3. 啟動 API Gateway
go run cmd/api-gateway/main.go

# 4. 啟動 gRPC Server（另一個終端）
go run cmd/grpc-server/main.go

# 5. 測試 API
curl http://localhost:8080/api/v1/test
```

### 測試流程

#### 整合測試
```bash
# 執行完整的端對端測試
go run complete_e2e_game_flow_test.go

# 測試 Unity-Backend 整合
go run test_unity_backend_integration.go

# 測試資料同步
go run test_data_synchronization.go
```

#### 手動測試
```bash
# 1. 創建桌子
curl -X POST http://localhost:8080/api/v1/tables \
  -H "Content-Type: application/json" \
  -d '{
    "table_name": "Test Table",
    "max_players": 6,
    "small_blind": 10,
    "big_blind": 20,
    "creator_id": "test-user"
  }'

# 2. 加入桌子
curl -X POST http://localhost:8080/api/v1/tables/join \
  -H "Content-Type: application/json" \
  -d '{
    "table_id": "<table-id>",
    "user_id": "player1",
    "nickname": "Player One",
    "buy_in_amount": 1000
  }'
```

### 部署流程

#### Docker 部署
```bash
# 建構 Docker 映像
cd poker-backend
docker build -t poker-backend .

# 運行容器
docker run -d \
  -p 8080:8080 \
  -p 50051:50051 \
  --env-file .env \
  poker-backend

# 查看日誌
docker logs -f <container-id>
```

## 📋 優先任務清單

### 本週（緊急修復）
- [ ] 修復執行緒管理問題 (`Table.cs:168-174`)
- [ ] 移除 `Thread.Sleep`，改用 Coroutine (`Table.cs:1012`)
- [ ] 加入投注金額驗證 (`Table.cs:1114-1126`)
- [ ] 處理空 `catch` 區塊，加入錯誤日誌

### 下週（安全性與重構）
- [ ] 修復卡片資訊安全性問題（PGGP-54）
- [ ] 建立 `NetworkManager.cs` 抽離網路邏輯
- [ ] 建立 Unity 單元測試框架
- [ ] 統一程式碼註解語言（建議英文）

### 本月（功能完善）
- [ ] 實作 Info 訊息系統
- [ ] 改善 ESC 鍵行為（場景堆疊）
- [ ] 加入物件池系統（卡片、籌碼）
- [ ] 實作斷線重連機制
- [ ] 加入音效與動畫

### 長期（架構優化）
- [ ] PostgreSQL 資料持久化
- [ ] Redis 狀態快取
- [ ] 用戶認證系統
- [ ] 遊戲回放功能
- [ ] 多語言支援（i18n）

## 🔍 常用指令參考

### Unity 操作
```bash
# 搜尋 TODO 註解
grep -r "TODO" UnityProject/PokerGame/Assets/Scripts/

# 搜尋特定類別使用
grep -r "GameTableState" UnityProject/PokerGame/Assets/Scripts/

# 檢查場景檔案
find UnityProject/PokerGame/Assets/Scenes -name "*.unity"
```

### Go 開發
```bash
# 執行測試
go test ./...

# 程式碼檢查
go vet ./...
golangci-lint run

# 格式化程式碼
go fmt ./...

# 查看依賴
go mod graph
go mod why <package>
```

### Git 操作
```bash
# 建立新分支
git checkout -b fix/thread-leak dev

# 查看變更
git status
git diff

# 提交
git add .
git commit -m "fix(table): fix thread leak on scene exit"

# 推送
git push origin fix/thread-leak
```

## 🤖 Claude 協作注意事項

### 修改 Unity C# 程式碼時
1. **先讀取檔案**: 使用 Read 工具查看完整上下文
2. **檢查相依性**: 確認修改不會破壞其他功能
3. **Unity 限制**:
   - UI 操作必須在主執行緒
   - 避免在 `Update()` 中做大量運算
   - 優先使用 Coroutine 而非 `Thread.Sleep`
4. **序列化欄位**: 使用 `[SerializeField]` 而非 public

### 修改 Go 後端程式碼時
1. **簡潔原則**: 遵循 Linux Kernel Style
2. **錯誤處理**: 明確返回錯誤，避免 panic
3. **並發安全**: 注意 goroutine 和 channel 使用
4. **API 相容性**: 修改 API 時保持向下相容

### 安全性原則
- **客戶端不可信**: 所有驗證在伺服器端進行
- **敏感資訊**: 不在客戶端暴露其他玩家私密資訊
- **輸入驗證**: 客戶端和伺服器都要驗證

### 網路協議變更
- 修改客戶端邏輯時，檢查是否需要同步修改伺服器
- 更新 Protocol Buffers 定義後，重新生成程式碼
- 測試時確保版本相容性

## 📚 參考資源

### 內部文件
- [任務拆分](poker-project-tasks-breakdown.md) - 詳細開發任務
- [後端 API 文件](poker-backend/API_DOCUMENTATION.md) - API 規範
- [生產部署指南](poker-backend/PRODUCTION_DEPLOYMENT_GUIDE.md)
- [系統健康報告](poker-backend/SYSTEM_HEALTH_REPORT.md)

### Unity 文件
- [Unity Scripting Reference](https://docs.unity3d.com/ScriptReference/)
- [Unity Test Framework](https://docs.unity3d.com/Packages/com.unity.test-framework@latest)
- [Unity Networking](https://docs.unity3d.com/Manual/UNet.html)

### Go 文件
- [Go by Example](https://gobyexample.com/)
- [gRPC Go Tutorial](https://grpc.io/docs/languages/go/)
- [Go Best Practices](https://github.com/golang/go/wiki/CodeReviewComments)

### 德州撲克規則
- [德州撲克基本規則](https://www.pokerstars.com/poker/games/texas-holdem/)
- [牌型大小排序](https://www.cardschat.com/poker-hands/)

## 📞 支援與聯絡

- **GitHub Issues**: 回報 Bug 或功能請求
- **開發團隊**: [待補充]
- **專案維護者**: [待補充]

---

**最後更新**: 2025-10-06
**當前版本**: Unity 2022.3 LTS + Go 1.21+
**當前分支**: dev
**架構**: Unity (C#) + Go Backend (REST + gRPC)

🤖 Generated with [Claude Code](https://claude.com/claude-code)
