# Phase Two - Task 2.1: Disconnect/Reconnect Mechanism Design

**Created**: 2025-10-06
**Priority**: 🔴 High
**Estimated Time**: 10-12 hours

---

## 📋 Overview

Implement a robust disconnect detection and reconnection mechanism to handle network interruptions gracefully, allowing players to rejoin ongoing games without losing their state.

---

## 🎯 Goals

### Primary Goals
1. **Detect Disconnections**: Identify when a player loses connection (TCP socket errors, timeouts, etc.)
2. **Preserve State**: Save player and game state when disconnect occurs
3. **Enable Reconnection**: Allow players to reconnect and resume their game
4. **Timeout Management**: Handle cases where players don't reconnect within a reasonable timeframe

### Secondary Goals
5. **User Feedback**: Show connection status and reconnection progress to users
6. **Graceful Degradation**: Handle partial disconnects (game server vs menu server)
7. **Testing Tools**: Provide ability to simulate disconnects for testing

---

## 🏗️ Architecture Design

### Component Overview

```
┌─────────────────────────────────────────────────────────┐
│  Unity Client                                            │
│  ┌────────────────────────────────────────────────────┐ │
│  │  ConnectionStateManager (NEW)                      │ │
│  │  - Connection state tracking                       │ │
│  │  - Heartbeat mechanism                             │ │
│  │  - Reconnection logic                              │ │
│  │  - State: Connected/Disconnected/Reconnecting      │ │
│  └─────────────────┬──────────────────────────────────┘ │
│                    │                                     │
│  ┌─────────────────┴──────────────────────────────────┐ │
│  │  NetworkManager (ENHANCED)                         │ │
│  │  - Add OnConnectionLost event                      │ │
│  │  - Add OnConnectionRestored event                  │ │
│  │  - Add ReconnectAsync() method                     │ │
│  │  - Socket exception handling                       │ │
│  └─────────────────┬──────────────────────────────────┘ │
│                    │                                     │
│  ┌─────────────────┴──────────────────────────────────┐ │
│  │  ReconnectionUI (NEW)                              │ │
│  │  - Show reconnecting modal                         │ │
│  │  - Display countdown timer                         │ │
│  │  - Allow manual retry/cancel                       │ │
│  └────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
                           │
                           │ TCP Connection
                           ↓
┌─────────────────────────────────────────────────────────┐
│  Go Backend Server                                       │
│  ┌────────────────────────────────────────────────────┐ │
│  │  Connection Manager (ENHANCED)                     │ │
│  │  - Track active connections by session ID         │ │
│  │  - Preserve player state on disconnect            │ │
│  │  - Handle reconnection requests                    │ │
│  │  - Timeout disconnected players (configurable)    │ │
│  └────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
```

---

## 🔧 Implementation Plan

### 1. ConnectionStateManager.cs (NEW)

**Location**: `UnityProject/PokerGame/Assets/Scripts/Network/ConnectionStateManager.cs`

**Responsibilities**:
- Track connection state (Connected, Disconnected, Reconnecting)
- Implement heartbeat/ping mechanism
- Manage reconnection attempts with exponential backoff
- Emit connection state change events

**Key Methods**:
```csharp
public class ConnectionStateManager : MonoBehaviour
{
    // States
    public enum ConnectionState
    {
        Connected,
        Disconnected,
        Reconnecting,
        Failed
    }

    // Events
    public event Action<ConnectionState> OnConnectionStateChanged;
    public event Action<int> OnReconnectAttempt; // attempt number
    public event Action OnReconnectSuccess;
    public event Action OnReconnectFailed;

    // Properties
    public ConnectionState CurrentState { get; private set; }
    public int ReconnectAttempts { get; private set; }
    public float LastHeartbeatTime { get; private set; }

    // Configuration
    [SerializeField] private float heartbeatInterval = 5f; // Send heartbeat every 5s
    [SerializeField] private float heartbeatTimeout = 15f; // Timeout after 15s no response
    [SerializeField] private int maxReconnectAttempts = 5;
    [SerializeField] private float reconnectDelayBase = 2f; // Exponential backoff base

    // Methods
    public void StartHeartbeat();
    public void StopHeartbeat();
    public void OnHeartbeatReceived();
    public IEnumerator AttemptReconnection();
    private float GetReconnectDelay(int attemptNumber);
}
```

**Heartbeat Logic**:
- Client sends "PING" message every 5 seconds
- Server responds with "PONG"
- If no PONG received within 15 seconds → trigger disconnect detection
- Use Coroutine instead of Thread for heartbeat timing

**Reconnection Logic (Exponential Backoff)**:
```
Attempt 1: 2s delay
Attempt 2: 4s delay (2^2)
Attempt 3: 8s delay (2^3)
Attempt 4: 16s delay (2^4)
Attempt 5: 32s delay (2^5)
Max attempts: 5 (configurable)
```

---

### 2. Enhance NetworkManager.cs

**Changes**:
```csharp
// Add new events
public event Action OnConnectionLost;
public event Action OnConnectionRestored;

// Add reconnection method
public IEnumerator ReconnectAsync()
{
    StopCommunication();

    // Wait for connection to be re-established
    yield return new WaitForSeconds(1f);

    // Attempt to reconnect TCP sockets
    bool success = TryReconnect();

    if (success)
    {
        StartGameCommunication();
        StartMenuCommunication();
        OnConnectionRestored?.Invoke();
    }
    else
    {
        OnConnectionLost?.Invoke();
    }
}

// Enhance communication loops to detect socket errors
private void GameCommunicationLoop()
{
    try
    {
        // ... existing code ...
    }
    catch (SocketException se)
    {
        Debug.LogError($"NetworkManager: Socket error - {se.Message}");
        OnConnectionLost?.Invoke();
        break;
    }
    catch (IOException ioe)
    {
        Debug.LogError($"NetworkManager: IO error - {ioe.Message}");
        OnConnectionLost?.Invoke();
        break;
    }
}
```

---

### 3. Server-Side Changes (Go Backend)

**Location**: `poker-backend/internal/connection/manager.go` (NEW)

**Key Structures**:
```go
type PlayerConnection struct {
    SessionID       string
    PlayerID        string
    Conn            net.Conn
    LastSeenTime    time.Time
    IsConnected     bool
    SavedGameState  *GameState // Preserved state for reconnection
}

type ConnectionManager struct {
    mu                 sync.RWMutex
    connections        map[string]*PlayerConnection // key: sessionID
    disconnectTimeout  time.Duration // e.g., 60 seconds
}

func (cm *ConnectionManager) HandleDisconnect(sessionID string) {
    // Mark as disconnected but preserve state
    // Start timeout timer
}

func (cm *ConnectionManager) HandleReconnect(sessionID string, newConn net.Conn) error {
    // Restore player state
    // Resume game
    return nil
}

func (cm *ConnectionManager) CleanupDisconnected() {
    // Periodically remove players who didn't reconnect in time
}
```

**Protocol Changes**:
```
// New message types
HEARTBEAT_PING   - Client → Server
HEARTBEAT_PONG   - Server → Client
RECONNECT_REQUEST - Client → Server (includes sessionID)
RECONNECT_SUCCESS - Server → Client (includes restored state)
RECONNECT_FAILED  - Server → Client (timeout or invalid session)
```

---

### 4. ReconnectionUI.cs (NEW)

**Location**: `UnityProject/PokerGame/Assets/Scripts/UI/ReconnectionUI.cs`

**UI Elements**:
```
┌────────────────────────────────────────┐
│  Connection Lost                       │
│                                        │
│  Attempting to reconnect...            │
│  Attempt 2/5                           │
│                                        │
│  [Retry Now]  [Cancel]                 │
│                                        │
│  Next attempt in: 4s                   │
└────────────────────────────────────────┘
```

**Methods**:
```csharp
public class ReconnectionUI : MonoBehaviour
{
    [SerializeField] private GameObject reconnectPanel;
    [SerializeField] private Text statusText;
    [SerializeField] private Text attemptText;
    [SerializeField] private Text countdownText;
    [SerializeField] private Button retryButton;
    [SerializeField] private Button cancelButton;

    public void Show(int attemptNumber, float nextRetryIn);
    public void Hide();
    public void UpdateCountdown(float seconds);
    public void ShowSuccess();
    public void ShowFailure();
}
```

---

## 📝 Implementation Steps

### Step 1: Create ConnectionStateManager ✅
- [ ] Create new file `ConnectionStateManager.cs`
- [ ] Implement state enum and events
- [ ] Implement heartbeat mechanism (Coroutine-based)
- [ ] Implement reconnection logic with exponential backoff
- [ ] Add configuration fields

### Step 2: Enhance NetworkManager ✅
- [ ] Add `OnConnectionLost` and `OnConnectionRestored` events
- [ ] Enhance exception handling in communication loops
- [ ] Add `ReconnectAsync()` method
- [ ] Add `TryReconnect()` helper method

### Step 3: Create ReconnectionUI ✅
- [ ] Design UI prefab in Unity
- [ ] Create `ReconnectionUI.cs` script
- [ ] Implement show/hide/update methods
- [ ] Connect to ConnectionStateManager events

### Step 4: Integrate with Existing Code ✅
- [ ] Subscribe to ConnectionStateManager events in Table.cs
- [ ] Update GameStateManager to pause game on disconnect
- [ ] Handle reconnection in player flow
- [ ] Test integration

### Step 5: Backend Changes (if needed) ✅
- [ ] Design session management in Go backend
- [ ] Implement HEARTBEAT_PING/PONG protocol
- [ ] Implement RECONNECT_REQUEST handling
- [ ] Add timeout cleanup for disconnected players

### Step 6: Testing ✅
- [ ] Unit test ConnectionStateManager
- [ ] Test heartbeat mechanism
- [ ] Test reconnection with various scenarios:
  - Network cable unplug/replug
  - WiFi disconnect/reconnect
  - Timeout scenarios
  - Multiple reconnection attempts
  - Failed reconnection (exceeded max attempts)

---

## 🧪 Testing Scenarios

### 1. **Normal Disconnect/Reconnect**
- Player loses connection during game
- ConnectionStateManager detects disconnect
- Reconnection UI appears
- Auto-retry reconnects successfully
- Game resumes

### 2. **Failed Reconnection (Timeout)**
- Player loses connection
- Max reconnection attempts exceeded
- Player removed from game
- Other players notified

### 3. **Manual Retry**
- Player loses connection
- Player clicks "Retry Now" button
- Connection restored immediately
- Game resumes

### 4. **Cancel Reconnection**
- Player loses connection
- Player clicks "Cancel" button
- Player removed from game
- Return to main menu

### 5. **Partial Disconnect**
- Game server connection lost, menu server intact
- Or vice versa
- Handle gracefully

---

## 📊 Success Metrics

- ✅ Disconnect detected within 15 seconds
- ✅ Reconnection successful within 3 attempts (typical case)
- ✅ Player state preserved correctly
- ✅ Game resumes seamlessly
- ✅ Clear user feedback throughout process
- ✅ No crashes or memory leaks

---

## 🔄 Future Enhancements

### Phase Three (Optional)
- Implement server-side session persistence (Redis)
- Add offline mode with state sync on reconnect
- Implement reconnection during critical game moments (e.g., player's turn)
- Add reconnection analytics/telemetry

---

**Next Steps**: Begin implementation with ConnectionStateManager.cs

🤖 Generated with [Claude Code](https://claude.com/claude-code)
