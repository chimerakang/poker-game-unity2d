# 階段一任務完成指南

## ✅ 已完成任務 (1.1 - 1.6)

### 任務 1.1: 執行緒管理改善 ✓
- **位置**: `Table.cs:183-208`
- **完成內容**:
  - 實作 `OnDestroy()` 方法
  - 使用 `volatile bool isServerCommunicationRunning` 標誌
  - 正確終止兩個執行緒
  - 加入執行緒終止日誌

### 任務 1.2: Thread.Sleep 移除 ✓
- **位置**: `Table.cs:210-222`, Line 1318
- **完成內容**:
  - 移除所有 `Thread.Sleep()`
  - 使用 `IEnumerator ShowWinnerPopupWithDelay()` Coroutine
  - 遊戲不再凍結

### 任務 1.3: 投注金額驗證 ✓
- **位置**: `Table.cs:1218-1277`
- **完成內容**:
  - `OnBidButton()` 加入完整驗證
  - 檢查空值、數字格式、籌碼數量
  - 正確判斷 bet/call/raise
  - 顯示錯誤提示

### 任務 1.4: 異常處理改善 ✓
- **位置**: `Table.cs:436-440`
- **完成內容**:
  - 所有 catch 區塊都加入日誌
  - 使用 `Debug.LogWarning()` 和 `Debug.LogError()`
  - 錯誤訊息清楚明確

### 任務 1.5: 卡片資訊安全性 ✓
- **後端**: Commit `10d0a60` - 完整實作卡片過濾
- **前端**: `Table.cs:786-817`
- **完成內容**:
  - 只在 Showdown 階段顯示對手卡片
  - 使用 `isShowdownPhase` 控制
  - 網路封包不包含對手卡片

### 任務 1.6: NetworkManager 建立 ✓
- **位置**: `Assets/Scripts/Network/NetworkManager.cs` (新檔案)
- **完成內容**:
  - Singleton 模式
  - 統一執行緒管理
  - C# event 事件系統
  - 完整的訊息處理

---

## 🔧 待完成任務

### 任務 1.6(續): 更新 Table.cs 使用 NetworkManager

#### 步驟 1: 在 Start() 中訂閱事件

```csharp
private void Start()
{
    // ... 現有的初始化代碼 ...

    // 訂閱 NetworkManager 事件
    NetworkManager.Instance.OnPlayerTurnReceived += HandlePlayerTurn;
    NetworkManager.Instance.OnMoveRequestReceived += HandleMoveRequest;
    NetworkManager.Instance.OnTableStateReceived += HandleTableState;
    NetworkManager.Instance.OnPlayerStateReceived += HandlePlayerState;
    NetworkManager.Instance.OnWinnerAnnounced += HandleWinner;
    NetworkManager.Instance.OnGameStatusChanged += HandleGameStatus;
    NetworkManager.Instance.OnRoundChanged += HandleRoundChanged;
    NetworkManager.Instance.OnInfoMessageReceived += HandleInfoMessage;

    // 啟動網路通訊
    NetworkManager.Instance.StartGameCommunication();
    NetworkManager.Instance.StartMenuCommunication();
}
```

#### 步驟 2: 實作事件處理方法

```csharp
private void HandlePlayerTurn(string playerNick)
{
    if (!this.displayPlayerTurnPopup)
    {
        CommunicatePlayersTurn(playerNick);
        this.whichPlayerTurn = playerNick;
    }
}

private void HandleMoveRequest(string[] splitted)
{
    MoveRequestResponse(splitted);
}

private void HandleTableState(GameTableState tableState)
{
    this.gameTableState = tableState;
    Debug.Log(this.gameTableState);
}

private void HandlePlayerState(PlayerState playerState)
{
    Debug.Log(playerState);
    this.playersStates[playerState.Nick] = playerState;
    Debug.Log("Player state count: " + this.playersStates.Count);
}

private void HandleWinner(string winnerNick)
{
    this.winnerNick = winnerNick;
    Debug.Log("Winner: " + this.winnerNick);

    if (this.winnerNick == MyGameManager.Instance.MainPlayer.Nick)
    {
        // MyGameManager.Instance.MainPlayer.Xp += 100;
    }

    this.displayWinnerPopup = true;
    this.isShowdownPhase = true;
    Debug.Log("Showdown phase activated - cards can now be revealed");
}

private void HandleGameStatus(bool gameStarted)
{
    if (gameStarted)
    {
        playersStates.Clear();
        this.isGameOn = true;
        this.showStartGameButton = false;
        this.resetScene = true;
        this.isShowdownPhase = false;
        Debug.Log("New game started - showdown phase reset, cards hidden");
    }
    else
    {
        this.isGameOn = false;
        this.isShowdownPhase = false;
    }
}

private void HandleRoundChanged(int roundNumber)
{
    this.round = roundNumber;
    // TODO: Update UI to show round number
}

private void HandleInfoMessage(string message)
{
    // TODO: Display info message in toast/notification system
    ShowPopup(message);
}
```

#### 步驟 3: 在 OnDestroy() 中取消訂閱

```csharp
private void OnDestroy()
{
    // 取消訂閱事件
    if (NetworkManager.Instance != null)
    {
        NetworkManager.Instance.OnPlayerTurnReceived -= HandlePlayerTurn;
        NetworkManager.Instance.OnMoveRequestReceived -= HandleMoveRequest;
        NetworkManager.Instance.OnTableStateReceived -= HandleTableState;
        NetworkManager.Instance.OnPlayerStateReceived -= HandlePlayerState;
        NetworkManager.Instance.OnWinnerAnnounced -= HandleWinner;
        NetworkManager.Instance.OnGameStatusChanged -= HandleGameStatus;
        NetworkManager.Instance.OnRoundChanged -= HandleRoundChanged;
        NetworkManager.Instance.OnInfoMessageReceived -= HandleInfoMessage;
    }

    // ... 現有的執行緒清理代碼 ...
}
```

#### 步驟 4: 移除舊的執行緒代碼

**移除以下代碼**:
- `CommunicateWithServer()` 方法 (Line 226-332)
- `CommunicateWithServerOnMenu()` 方法 (Line 335-380)
- `serverCommunicationGame` 執行緒建立 (Line 175-176)
- `serverCommunicationMenu` 執行緒建立 (Line 178-179)

**預期結果**:
- Table.cs 減少約 150-200 行代碼
- 網路邏輯完全分離
- 更容易測試和維護

---

### 任務 1.7: Table.cs 職責分離

建立以下新類別:

#### 1. GameStateManager.cs
```csharp
public class GameStateManager : MonoBehaviour
{
    public event Action<bool> OnGameActiveChanged;
    public event Action<string> OnPhaseChanged;

    private bool isGameActive;
    private string currentPhase;

    public void StartGame()
    {
        isGameActive = true;
        OnGameActiveChanged?.Invoke(true);
    }

    public void EndGame()
    {
        isGameActive = false;
        OnGameActiveChanged?.Invoke(false);
    }

    public void SetPhase(string phase)
    {
        currentPhase = phase;
        OnPhaseChanged?.Invoke(phase);
    }
}
```

#### 2. UIController.cs
```csharp
public class UIController : MonoBehaviour
{
    public void UpdatePlayerInfo(int seat, PlayerState state)
    {
        ShowPlayerOnTable(seat, state.Nick);
        ChangePlayerBet(state.CurrentBet, seat);
        ChangePlayerMoney(state.TokensCount, seat);
    }

    public void UpdateTableInfo(GameTableState state)
    {
        UpdatePot(state.Pot);
        UpdateCurrentBid(state.CurrentBid);
    }

    public void ShowCards(int seat, CardsCollection cards)
    {
        // Card display logic
    }
}
```

#### 3. PlayerActionHandler.cs
```csharp
public class PlayerActionHandler : MonoBehaviour
{
    public void HandleFold()
    {
        // Fold logic
    }

    public void HandleCheck()
    {
        // Check logic
    }

    public void HandleCall()
    {
        // Call logic
    }

    public void HandleRaise(int amount)
    {
        // Raise logic with validation
    }

    public void HandleAllIn()
    {
        // All-in logic
    }
}
```

**整合方式**:
```csharp
// Table.cs 變成協調器
public class Table : MonoBehaviour
{
    private NetworkManager networkManager;
    private GameStateManager gameStateManager;
    private UIController uiController;
    private PlayerActionHandler actionHandler;

    private void Start()
    {
        networkManager = NetworkManager.Instance;
        gameStateManager = GetComponent<GameStateManager>();
        uiController = GetComponent<UIController>();
        actionHandler = GetComponent<PlayerActionHandler>();

        // 訂閱事件
        networkManager.OnPlayerStateReceived += uiController.UpdatePlayerInfo;
        networkManager.OnTableStateReceived += uiController.UpdateTableInfo;
        // ...
    }
}
```

---

### 任務 1.8: ESC 鍵行為改善

#### 修改 GUIManager.cs

```csharp
public class GUIManager : MonoBehaviour
{
    private Stack<string> sceneStack = new Stack<string>();

    void Update()
    {
        if (Input.GetKeyDown(KeyCode.Escape))
        {
            HandleEscapeKey();
        }
    }

    private void HandleEscapeKey()
    {
        string currentScene = SceneManager.GetActiveScene().name;

        switch (currentScene)
        {
            case "Game":
                ShowPauseMenu();
                break;

            case "Menu":
                if (sceneStack.Count > 0)
                {
                    string previousScene = sceneStack.Pop();
                    SceneManager.LoadScene(previousScene);
                }
                else
                {
                    ShowExitConfirmation();
                }
                break;

            case "MainMenu":
                ShowExitConfirmation();
                break;

            default:
                // Return to previous scene if available
                if (sceneStack.Count > 0)
                {
                    string previousScene = sceneStack.Pop();
                    SceneManager.LoadScene(previousScene);
                }
                break;
        }
    }

    private void ShowPauseMenu()
    {
        // Display pause menu UI
        // Options: Resume, Settings, Leave Table
    }

    private void ShowExitConfirmation()
    {
        // Display confirmation dialog
        // "Are you sure you want to quit?"
    }

    public void PushScene(string sceneName)
    {
        sceneStack.Push(SceneManager.GetActiveScene().name);
        SceneManager.LoadScene(sceneName);
    }
}
```

---

## 📊 完成進度

### 階段一總覽
- ✅ 任務 1.1: 執行緒管理改善 (已完成)
- ✅ 任務 1.2: Thread.Sleep 移除 (已完成)
- ✅ 任務 1.3: 投注金額驗證 (已完成)
- ✅ 任務 1.4: 異常處理改善 (已完成)
- ✅ 任務 1.5: 卡片資訊安全性 (已完成)
- ✅ 任務 1.6: NetworkManager 建立 (已完成)
- 🔄 任務 1.6: Table.cs 整合 (進行中)
- ⏳ 任務 1.7: Table.cs 職責分離 (待處理)
- ⏳ 任務 1.8: ESC 鍵行為改善 (待處理)

### 預估剩餘時間
- 任務 1.6 整合: 2-3 小時
- 任務 1.7 職責分離: 6-8 小時
- 任務 1.8 ESC 鍵: 2-3 小時
- **總計**: 10-14 小時

---

## 🎯 下一步行動

### 優先順序
1. **完成 NetworkManager 整合** (任務 1.6)
   - 更新 Table.cs 使用事件系統
   - 移除舊的執行緒代碼
   - 測試網路通訊正常運作

2. **Table.cs 職責分離** (任務 1.7)
   - 建立 GameStateManager
   - 建立 UIController
   - 建立 PlayerActionHandler
   - 重構 Table.cs 成為協調器

3. **ESC 鍵行為** (任務 1.8)
   - 實作場景堆疊
   - 加入暫停選單
   - 加入退出確認

### 測試計畫
1. **網路通訊測試**
   - 測試連線/斷線
   - 測試訊息接收
   - 測試執行緒清理

2. **遊戲邏輯測試**
   - 測試玩家行動
   - 測試遊戲狀態更新
   - 測試卡片顯示邏輯

3. **UI/UX 測試**
   - 測試場景切換
   - 測試ESC鍵行為
   - 測試錯誤提示

---

## 📝 Commit 建議

### 任務 1.6 完成後
```
refactor(network): integrate NetworkManager with Table.cs

- Replaced direct thread management with NetworkManager events
- Removed CommunicateWithServer() and CommunicateWithServerOnMenu()
- Implemented event-driven network message handling
- Table.cs reduced from 1380 to ~1200 lines

Benefits:
- ✅ Network logic completely separated from UI
- ✅ Easier to test and maintain
- ✅ Thread management centralized
- ✅ Follows Single Responsibility Principle

Ref: poker-project-tasks-breakdown.md Task 1.6
```

### 任務 1.7 完成後
```
refactor(table): separate responsibilities into dedicated managers

- Created GameStateManager for game logic
- Created UIController for UI updates
- Created PlayerActionHandler for player actions
- Table.cs now acts as coordinator only

Code Quality:
- ✅ Table.cs reduced from 1200 to ~400 lines
- ✅ Each class has single responsibility
- ✅ Easy to unit test
- ✅ Improved code maintainability

Ref: poker-project-tasks-breakdown.md Task 1.7
```

### 任務 1.8 完成後
```
feat(ui): improve ESC key behavior with scene stack

- Implemented scene stack in GUIManager
- ESC in game shows pause menu
- ESC in menu returns to previous scene
- ESC in main menu shows exit confirmation

UX Improvements:
- ✅ No accidental game exits
- ✅ Clear navigation flow
- ✅ User-friendly confirmation dialogs

Ref: poker-project-tasks-breakdown.md Task 1.8
```

---

**最後更新**: 2025-10-06
**當前狀態**: 階段一 62.5% 完成 (5/8 任務)
**預計完成**: 階段一所有任務 ~2-3 天內完成
