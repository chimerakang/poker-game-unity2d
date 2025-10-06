using System;
using System.Collections;
using UnityEngine;

/// <summary>
/// Manages connection state, heartbeat mechanism, and reconnection logic.
/// Implements state tracking (Connected/Disconnected/Reconnecting/Failed) and
/// exponential backoff reconnection strategy.
/// </summary>
public class ConnectionStateManager : MonoBehaviour
{
    // Singleton instance
    private static ConnectionStateManager instance;
    public static ConnectionStateManager Instance
    {
        get
        {
            if (instance == null)
            {
                GameObject go = new GameObject("ConnectionStateManager");
                instance = go.AddComponent<ConnectionStateManager>();
                DontDestroyOnLoad(go);
            }
            return instance;
        }
    }

    // Connection states
    public enum ConnectionState
    {
        Connected,
        Disconnected,
        Reconnecting,
        Failed
    }

    // Events
    public event Action<ConnectionState> OnConnectionStateChanged;
    public event Action<int> OnReconnectAttempt; // Invoked with attempt number
    public event Action OnReconnectSuccess;
    public event Action OnReconnectFailed;
    public event Action OnHeartbeatTimeout;

    // State properties
    private ConnectionState currentState = ConnectionState.Disconnected;
    private int reconnectAttempts = 0;
    private float lastHeartbeatTime = 0f;
    private Coroutine heartbeatCoroutine;
    private Coroutine reconnectionCoroutine;

    // Configuration
    [SerializeField, Tooltip("发送心跳的间隔时间（秒）")]
    private float heartbeatInterval = 5f;

    [SerializeField, Tooltip("心跳超时时间（秒）")]
    private float heartbeatTimeout = 15f;

    [SerializeField, Tooltip("最大重连尝试次数")]
    private int maxReconnectAttempts = 5;

    [SerializeField, Tooltip("重连延迟基数（用于指数退避）")]
    private float reconnectDelayBase = 2f;

    // Properties
    public ConnectionState CurrentState => currentState;
    public int ReconnectAttempts => reconnectAttempts;
    public float LastHeartbeatTime => lastHeartbeatTime;
    public bool IsConnected => currentState == ConnectionState.Connected;
    public bool IsReconnecting => currentState == ConnectionState.Reconnecting;

    private void Awake()
    {
        if (instance != null && instance != this)
        {
            Destroy(gameObject);
            return;
        }
        instance = this;
        DontDestroyOnLoad(gameObject);
    }

    /// <summary>
    /// Set connection state and notify listeners.
    /// </summary>
    public void SetConnectionState(ConnectionState newState)
    {
        if (currentState == newState) return;

        ConnectionState oldState = currentState;
        currentState = newState;

        Debug.Log($"ConnectionStateManager: State changed from {oldState} to {newState}");
        OnConnectionStateChanged?.Invoke(newState);

        // Reset reconnect attempts when successfully connected
        if (newState == ConnectionState.Connected)
        {
            reconnectAttempts = 0;
        }
    }

    /// <summary>
    /// Start heartbeat mechanism.
    /// Sends PING every heartbeatInterval seconds and checks for timeout.
    /// </summary>
    public void StartHeartbeat()
    {
        StopHeartbeat(); // Stop any existing heartbeat

        lastHeartbeatTime = Time.time;
        heartbeatCoroutine = StartCoroutine(HeartbeatLoop());
        Debug.Log("ConnectionStateManager: Heartbeat started");
    }

    /// <summary>
    /// Stop heartbeat mechanism.
    /// </summary>
    public void StopHeartbeat()
    {
        if (heartbeatCoroutine != null)
        {
            StopCoroutine(heartbeatCoroutine);
            heartbeatCoroutine = null;
            Debug.Log("ConnectionStateManager: Heartbeat stopped");
        }
    }

    /// <summary>
    /// Called when PONG response is received from server.
    /// Resets the heartbeat timeout timer.
    /// </summary>
    public void OnHeartbeatReceived()
    {
        lastHeartbeatTime = Time.time;
        Debug.Log("ConnectionStateManager: Heartbeat received (PONG)");
    }

    /// <summary>
    /// Main heartbeat loop - sends PING and checks for timeout.
    /// </summary>
    private IEnumerator HeartbeatLoop()
    {
        while (currentState == ConnectionState.Connected)
        {
            // Send PING to server
            SendHeartbeatPing();

            // Wait for interval
            yield return new WaitForSeconds(heartbeatInterval);

            // Check if heartbeat timed out
            float timeSinceLastHeartbeat = Time.time - lastHeartbeatTime;
            if (timeSinceLastHeartbeat > heartbeatTimeout)
            {
                Debug.LogWarning($"ConnectionStateManager: Heartbeat timeout ({timeSinceLastHeartbeat:F1}s > {heartbeatTimeout}s)");
                OnHeartbeatTimeout?.Invoke();
                SetConnectionState(ConnectionState.Disconnected);
                yield break; // Exit coroutine
            }
        }
    }

    /// <summary>
    /// Send heartbeat PING message to server.
    /// </summary>
    private void SendHeartbeatPing()
    {
        try
        {
            // Send PING through NetworkManager
            if (MyGameManager.Instance?.gameServerConnection?.stream != null)
            {
                NetworkHelper.WriteNetworkStream(MyGameManager.Instance.gameServerConnection.stream, "HEARTBEAT_PING");
                Debug.Log("ConnectionStateManager: Sent HEARTBEAT_PING");
            }
        }
        catch (Exception e)
        {
            Debug.LogError($"ConnectionStateManager: Failed to send heartbeat - {e.Message}");
            SetConnectionState(ConnectionState.Disconnected);
        }
    }

    /// <summary>
    /// Attempt reconnection with exponential backoff strategy.
    /// </summary>
    public void StartReconnection()
    {
        if (currentState == ConnectionState.Reconnecting)
        {
            Debug.LogWarning("ConnectionStateManager: Reconnection already in progress");
            return;
        }

        SetConnectionState(ConnectionState.Reconnecting);
        reconnectAttempts = 0;

        if (reconnectionCoroutine != null)
        {
            StopCoroutine(reconnectionCoroutine);
        }
        reconnectionCoroutine = StartCoroutine(ReconnectionLoop());
    }

    /// <summary>
    /// Stop ongoing reconnection attempts.
    /// </summary>
    public void StopReconnection()
    {
        if (reconnectionCoroutine != null)
        {
            StopCoroutine(reconnectionCoroutine);
            reconnectionCoroutine = null;
            Debug.Log("ConnectionStateManager: Reconnection stopped");
        }
    }

    /// <summary>
    /// Main reconnection loop with exponential backoff.
    /// </summary>
    private IEnumerator ReconnectionLoop()
    {
        while (reconnectAttempts < maxReconnectAttempts)
        {
            reconnectAttempts++;
            Debug.Log($"ConnectionStateManager: Reconnection attempt {reconnectAttempts}/{maxReconnectAttempts}");
            OnReconnectAttempt?.Invoke(reconnectAttempts);

            // Calculate delay using exponential backoff: 2^attempt seconds
            float delay = GetReconnectDelay(reconnectAttempts);
            Debug.Log($"ConnectionStateManager: Waiting {delay}s before reconnect attempt");
            yield return new WaitForSeconds(delay);

            // Attempt to reconnect through NetworkManager
            bool success = AttemptReconnect();

            if (success)
            {
                Debug.Log("ConnectionStateManager: Reconnection successful!");
                SetConnectionState(ConnectionState.Connected);
                OnReconnectSuccess?.Invoke();
                StartHeartbeat(); // Resume heartbeat
                yield break; // Exit coroutine
            }
            else
            {
                Debug.LogWarning($"ConnectionStateManager: Reconnection attempt {reconnectAttempts} failed");
            }
        }

        // Max attempts reached
        Debug.LogError($"ConnectionStateManager: Reconnection failed after {maxReconnectAttempts} attempts");
        SetConnectionState(ConnectionState.Failed);
        OnReconnectFailed?.Invoke();
    }

    /// <summary>
    /// Calculate reconnection delay using exponential backoff.
    /// Formula: base^attemptNumber seconds (e.g., 2^1=2s, 2^2=4s, 2^3=8s)
    /// </summary>
    private float GetReconnectDelay(int attemptNumber)
    {
        return Mathf.Pow(reconnectDelayBase, attemptNumber);
    }

    /// <summary>
    /// Attempt to reconnect to the server.
    /// Returns true if successful, false otherwise.
    /// </summary>
    private bool AttemptReconnect()
    {
        try
        {
            // Use NetworkManager to attempt reconnection
            // This will be implemented when we enhance NetworkManager
            Debug.Log("ConnectionStateManager: Attempting to reconnect...");

            // For now, delegate to NetworkManager's reconnection logic
            // TODO: Implement NetworkManager.ReconnectAsync() and call it here

            // Placeholder: Check if connections are alive
            bool gameServerAlive = MyGameManager.Instance?.gameServerConnection?.client?.Connected ?? false;
            bool menuServerAlive = MyGameManager.Instance?.menuServerConnection?.client?.Connected ?? false;

            return gameServerAlive && menuServerAlive;
        }
        catch (Exception e)
        {
            Debug.LogError($"ConnectionStateManager: Reconnection attempt failed - {e.Message}");
            return false;
        }
    }

    /// <summary>
    /// Manually trigger a reconnection attempt (e.g., from UI button).
    /// </summary>
    public void ManualReconnect()
    {
        Debug.Log("ConnectionStateManager: Manual reconnection requested");
        StopReconnection(); // Stop current attempts
        StartReconnection(); // Start fresh
    }

    /// <summary>
    /// Reset all state to initial values.
    /// </summary>
    public void Reset()
    {
        StopHeartbeat();
        StopReconnection();
        currentState = ConnectionState.Disconnected;
        reconnectAttempts = 0;
        lastHeartbeatTime = 0f;
        Debug.Log("ConnectionStateManager: Reset complete");
    }

    private void OnDestroy()
    {
        StopHeartbeat();
        StopReconnection();
    }

    // Configuration getters for UI display
    public float GetHeartbeatInterval() => heartbeatInterval;
    public float GetHeartbeatTimeout() => heartbeatTimeout;
    public int GetMaxReconnectAttempts() => maxReconnectAttempts;
    public float GetReconnectDelayBase() => reconnectDelayBase;
}
