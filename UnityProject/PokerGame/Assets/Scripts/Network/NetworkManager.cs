using System;
using System.Collections.Generic;
using System.IO;
using System.Net.Sockets;
using System.Threading;
using UnityEngine;

/// <summary>
/// Centralized network manager for handling all TCP communication with the poker game server.
/// Implements Singleton pattern to ensure single instance throughout the application.
/// </summary>
public class NetworkManager : MonoBehaviour
{
    private static NetworkManager instance;
    public static NetworkManager Instance
    {
        get
        {
            if (instance == null)
            {
                GameObject go = new GameObject("NetworkManager");
                instance = go.AddComponent<NetworkManager>();
                DontDestroyOnLoad(go);
            }
            return instance;
        }
    }

    // Thread control
    private Thread gameThread;
    private Thread menuThread;
    private volatile bool isRunning = true;

    // Reconnection management
    private ReconnectionManager reconnectionManager;
    private volatile bool isReconnecting = false;

    // Network events
    public event Action<string> OnPlayerTurnReceived;
    public event Action<string[]> OnMoveRequestReceived;
    public event Action<GameTableState> OnTableStateReceived;
    public event Action<PlayerState> OnPlayerStateReceived;
    public event Action<string> OnWinnerAnnounced;
    public event Action<bool> OnGameStatusChanged; // true = started, false = ended
    public event Action<int> OnRoundChanged;
    public event Action<string> OnInfoMessageReceived;

    // Menu events
    public event Action<string> OnMenuMessageReceived;
    public event Action<string[]> OnPlayerListReceived;

    private void Awake()
    {
        if (instance != null && instance != this)
        {
            Destroy(gameObject);
            return;
        }
        instance = this;
        DontDestroyOnLoad(gameObject);

        // Initialize ReconnectionManager
        InitializeReconnectionManager();
    }

    /// <summary>
    /// Initialize or find ReconnectionManager.
    /// </summary>
    private void InitializeReconnectionManager()
    {
        reconnectionManager = FindObjectOfType<ReconnectionManager>();
        if (reconnectionManager == null)
        {
            GameObject go = new GameObject("ReconnectionManager");
            reconnectionManager = go.AddComponent<ReconnectionManager>();
            DontDestroyOnLoad(go);
        }

        // Subscribe to reconnection events
        reconnectionManager.OnReconnectionSuccess += OnReconnectionSuccess;
        reconnectionManager.OnReconnectionFailed += OnReconnectionFailed;
    }

    /// <summary>
    /// Start listening to game server communication.
    /// </summary>
    public void StartGameCommunication()
    {
        if (gameThread == null || !gameThread.IsAlive)
        {
            isRunning = true;
            gameThread = new Thread(GameCommunicationLoop);
            gameThread.Start();
            Debug.Log("NetworkManager: Game communication thread started");

            // Start heartbeat mechanism
            reconnectionManager?.StartHeartbeat();
        }
    }

    /// <summary>
    /// Start listening to menu server communication.
    /// </summary>
    public void StartMenuCommunication()
    {
        if (menuThread == null || !menuThread.IsAlive)
        {
            isRunning = true;
            menuThread = new Thread(MenuCommunicationLoop);
            menuThread.Start();
            Debug.Log("NetworkManager: Menu communication thread started");
        }
    }

    /// <summary>
    /// Stop all network communication and clean up threads.
    /// </summary>
    public void StopCommunication()
    {
        isRunning = false;

        if (gameThread != null && gameThread.IsAlive)
        {
            gameThread.Join(100);
            if (gameThread.IsAlive)
            {
                Debug.LogWarning("NetworkManager: Game thread did not stop gracefully");
            }
        }

        if (menuThread != null && menuThread.IsAlive)
        {
            menuThread.Join(100);
            if (menuThread.IsAlive)
            {
                Debug.LogWarning("NetworkManager: Menu thread did not stop gracefully");
            }
        }

        Debug.Log("NetworkManager: All communication threads stopped");
    }

    /// <summary>
    /// Main loop for game server communication.
    /// Receives and processes game events: player turns, game state, winners, etc.
    /// </summary>
    private void GameCommunicationLoop()
    {
        NetworkStream gameStream = MyGameManager.Instance.gameServerConnection.stream;

        while (isRunning)
        {
            try
            {
                // Check for connection loss using ReconnectionManager
                if (reconnectionManager.IsConnectionLost(MyGameManager.Instance.gameServerConnection))
                {
                    Debug.LogWarning("NetworkManager: Game connection lost detected");
                    HandleConnectionLost();

                    // Wait for reconnection to complete or fail
                    while (isReconnecting && isRunning)
                    {
                        Thread.Sleep(100);
                    }

                    // If still disconnected after reconnection attempts, exit loop
                    if (!MyGameManager.Instance.gameServerConnection.Connected)
                    {
                        Debug.LogError("NetworkManager: Failed to reconnect, exiting game loop");
                        break;
                    }

                    // Update stream reference after reconnection
                    gameStream = MyGameManager.Instance.gameServerConnection.stream;
                    continue;
                }

                if (gameStream.DataAvailable)
                {
                    string gameRequest = NetworkHelper.ReadNetworkStream(gameStream);
                    gameStream.Flush();

                    // Messages from server are separated by :G: marker
                    // Format: MessageType|Content
                    string[] splittedRequests = gameRequest.Split(new string[] { ":G:" }, StringSplitOptions.None);

                    foreach (string singleRequest in splittedRequests)
                    {
                        if (string.IsNullOrEmpty(singleRequest)) continue;

                        Debug.Log($"NetworkManager: Received game message: {singleRequest}");
                        ProcessGameMessage(singleRequest);
                    }
                }

                Thread.Sleep(10); // Small delay to prevent busy waiting
            }
            catch (SocketException e)
            {
                Debug.LogError($"NetworkManager: Socket error in game communication: {e.Message}");
                HandleConnectionLost();

                // Wait for reconnection
                while (isReconnecting && isRunning)
                {
                    Thread.Sleep(100);
                }

                if (!MyGameManager.Instance.gameServerConnection.Connected)
                {
                    break;
                }

                gameStream = MyGameManager.Instance.gameServerConnection.stream;
            }
            catch (IOException e)
            {
                Debug.LogError($"NetworkManager: IO error in game communication: {e.Message}");
                HandleConnectionLost();

                // Wait for reconnection
                while (isReconnecting && isRunning)
                {
                    Thread.Sleep(100);
                }

                if (!MyGameManager.Instance.gameServerConnection.Connected)
                {
                    break;
                }

                gameStream = MyGameManager.Instance.gameServerConnection.stream;
            }
            catch (Exception e)
            {
                Debug.LogError($"NetworkManager: Unexpected error in game communication: {e.Message}");
                break;
            }
        }

        gameStream.Flush();
        Debug.Log("NetworkManager: Game communication loop ended");
    }

    /// <summary>
    /// Main loop for menu server communication.
    /// </summary>
    private void MenuCommunicationLoop()
    {
        NetworkStream menuStream = MyGameManager.Instance.menuServerConnection.stream;

        while (isRunning)
        {
            try
            {
                // Check for connection loss using ReconnectionManager
                if (reconnectionManager.IsConnectionLost(MyGameManager.Instance.menuServerConnection))
                {
                    Debug.LogWarning("NetworkManager: Menu connection lost detected");
                    HandleConnectionLost();

                    // Wait for reconnection to complete or fail
                    while (isReconnecting && isRunning)
                    {
                        Thread.Sleep(100);
                    }

                    // If still disconnected after reconnection attempts, exit loop
                    if (!MyGameManager.Instance.menuServerConnection.Connected)
                    {
                        Debug.LogError("NetworkManager: Failed to reconnect, exiting menu loop");
                        break;
                    }

                    // Update stream reference after reconnection
                    menuStream = MyGameManager.Instance.menuServerConnection.stream;
                    continue;
                }

                if (menuStream.DataAvailable)
                {
                    string menuRequest = NetworkHelper.ReadNetworkStream(menuStream);
                    menuStream.Flush();

                    // Messages from menu server are separated by :M: marker
                    string[] splittedRequests = menuRequest.Split(new string[] { ":M:" }, StringSplitOptions.None);

                    foreach (string singleRequest in splittedRequests)
                    {
                        if (string.IsNullOrEmpty(singleRequest)) continue;

                        Debug.Log($"NetworkManager: Received menu message: {singleRequest}");
                        ProcessMenuMessage(singleRequest);
                    }
                }

                Thread.Sleep(10);
            }
            catch (SocketException e)
            {
                Debug.LogError($"NetworkManager: Socket error in menu communication: {e.Message}");
                HandleConnectionLost();

                // Wait for reconnection
                while (isReconnecting && isRunning)
                {
                    Thread.Sleep(100);
                }

                if (!MyGameManager.Instance.menuServerConnection.Connected)
                {
                    break;
                }

                menuStream = MyGameManager.Instance.menuServerConnection.stream;
            }
            catch (IOException e)
            {
                Debug.LogError($"NetworkManager: IO error in menu communication: {e.Message}");
                HandleConnectionLost();

                // Wait for reconnection
                while (isReconnecting && isRunning)
                {
                    Thread.Sleep(100);
                }

                if (!MyGameManager.Instance.menuServerConnection.Connected)
                {
                    break;
                }

                menuStream = MyGameManager.Instance.menuServerConnection.stream;
            }
            catch (Exception e)
            {
                Debug.LogError($"NetworkManager: Unexpected error in menu communication: {e.Message}");
                break;
            }
        }

        menuStream.Flush();
        Debug.Log("NetworkManager: Menu communication loop ended");
    }

    /// <summary>
    /// Process game-related messages from server.
    /// </summary>
    private void ProcessGameMessage(string message)
    {
        string[] parts = message.Split(new char[] { '|' });
        if (parts.Length == 0) return;

        string messageType = parts[0];

        switch (messageType)
        {
            case "Which player turn":
                OnPlayerTurnReceived?.Invoke(parts[1]);
                break;

            case "Move request":
                OnMoveRequestReceived?.Invoke(parts);
                break;

            case "Table state":
                GameTableState tableState = new GameTableState();
                tableState.UnpackGameState(parts);
                OnTableStateReceived?.Invoke(tableState);
                break;

            case "Player state":
                PlayerState playerState = new PlayerState();
                playerState.UnpackGameState(parts);
                OnPlayerStateReceived?.Invoke(playerState);
                break;

            case "Winner":
                OnWinnerAnnounced?.Invoke(parts[1]);
                break;

            case "Status":
                bool gameStarted = parts[1] == "Game started";
                OnGameStatusChanged?.Invoke(gameStarted);
                break;

            case "Round":
                int roundNumber = Convert.ToInt32(parts[1]);
                OnRoundChanged?.Invoke(roundNumber);
                break;

            case "Info":
                OnInfoMessageReceived?.Invoke(parts[1]);
                break;

            case "HEARTBEAT_PONG":
                // Notify ReconnectionManager that heartbeat response received
                reconnectionManager?.OnHeartbeatReceived();
                break;

            default:
                Debug.LogWarning($"NetworkManager: Unknown game message type: {messageType}");
                break;
        }
    }

    /// <summary>
    /// Process menu-related messages from server.
    /// </summary>
    private void ProcessMenuMessage(string message)
    {
        string[] parts = message.Split(new char[] { '|' });
        if (parts.Length == 0) return;

        string messageType = parts[0];

        switch (messageType)
        {
            case "PlayersList":
                OnPlayerListReceived?.Invoke(parts);
                break;

            default:
                OnMenuMessageReceived?.Invoke(message);
                Debug.LogWarning($"NetworkManager: Unknown menu message type: {messageType}");
                break;
        }
    }

    /// <summary>
    /// Handle connection lost - trigger reconnection process.
    /// </summary>
    private void HandleConnectionLost()
    {
        if (!isReconnecting)
        {
            isReconnecting = true;
            reconnectionManager.StartReconnection();
        }
    }

    /// <summary>
    /// Callback when reconnection succeeds.
    /// </summary>
    private void OnReconnectionSuccess()
    {
        Debug.Log("NetworkManager: Reconnection successful, resuming communication");
        isReconnecting = false;

        // Restart heartbeat after successful reconnection
        reconnectionManager?.StartHeartbeat();
    }

    /// <summary>
    /// Callback when reconnection fails after all attempts.
    /// </summary>
    private void OnReconnectionFailed()
    {
        Debug.LogError("NetworkManager: All reconnection attempts failed");
        isReconnecting = false;
        // Communication loops will exit due to connection being closed
    }

    private void OnDestroy()
    {
        // Unsubscribe from reconnection events
        if (reconnectionManager != null)
        {
            reconnectionManager.OnReconnectionSuccess -= OnReconnectionSuccess;
            reconnectionManager.OnReconnectionFailed -= OnReconnectionFailed;
        }

        StopCommunication();
    }
}
