using System;
using System.Collections;
using System.Net.Sockets;
using UnityEngine;

/// <summary>
/// Manages automatic reconnection when network connection is lost.
/// Implements exponential backoff strategy for reconnection attempts.
/// </summary>
public class ReconnectionManager : MonoBehaviour
{
    // Events
    public event Action OnConnectionLost;
    public event Action<int> OnReconnectionAttempt; // attempt number
    public event Action OnReconnectionSuccess;
    public event Action OnReconnectionFailed;
    public event Action OnHeartbeatTimeout;

    // Configuration
    [SerializeField, Tooltip("Maximum number of reconnection attempts")]
    private int maxReconnectionAttempts = 5;

    [SerializeField, Tooltip("Initial delay before first reconnection attempt (seconds)")]
    private float initialReconnectDelay = 1f;

    [SerializeField, Tooltip("Maximum delay between reconnection attempts (seconds)")]
    private float maxReconnectDelay = 30f;

    [SerializeField, Tooltip("Multiplier for exponential backoff")]
    private float backoffMultiplier = 2f;

    [SerializeField, Tooltip("Heartbeat interval - send PING every N seconds")]
    private float heartbeatInterval = 5f;

    [SerializeField, Tooltip("Heartbeat timeout - disconnect if no PONG within N seconds")]
    private float heartbeatTimeout = 15f;

    [SerializeField, Tooltip("Enable heartbeat mechanism")]
    private bool enableHeartbeat = true;

    // State
    private bool isReconnecting = false;
    private int currentAttempt = 0;
    private Coroutine reconnectionCoroutine;
    private Coroutine heartbeatCoroutine;
    private float lastHeartbeatTime = 0f;

    // Properties
    public bool IsReconnecting => isReconnecting;
    public int CurrentAttempt => currentAttempt;
    public int MaxAttempts => maxReconnectionAttempts;

    /// <summary>
    /// Detect if connection was lost by checking socket state.
    /// </summary>
    public bool IsConnectionLost(TcpClient client)
    {
        if (client == null || !client.Connected)
            return true;

        try
        {
            // Check if socket is still connected using Poll
            // SelectMode.SelectRead with 0 microsecond timeout
            // Returns true if connection is closed, reset, or terminated
            if (client.Client.Poll(0, SelectMode.SelectRead))
            {
                byte[] buffer = new byte[1];
                if (client.Client.Receive(buffer, SocketFlags.Peek) == 0)
                {
                    // Connection closed
                    return true;
                }
            }
            return false;
        }
        catch (SocketException)
        {
            // Socket error = connection lost
            return true;
        }
        catch (ObjectDisposedException)
        {
            // Socket disposed = connection lost
            return true;
        }
    }

    /// <summary>
    /// Start reconnection process with exponential backoff.
    /// </summary>
    public void StartReconnection()
    {
        if (isReconnecting)
        {
            Debug.LogWarning("ReconnectionManager: Already reconnecting");
            return;
        }

        isReconnecting = true;
        currentAttempt = 0;

        // Notify connection lost
        OnConnectionLost?.Invoke();
        Debug.Log("ReconnectionManager: Connection lost, starting reconnection...");

        // Start reconnection coroutine
        if (reconnectionCoroutine != null)
        {
            StopCoroutine(reconnectionCoroutine);
        }
        reconnectionCoroutine = StartCoroutine(ReconnectionCoroutine());
    }

    /// <summary>
    /// Stop reconnection process.
    /// </summary>
    public void StopReconnection()
    {
        if (reconnectionCoroutine != null)
        {
            StopCoroutine(reconnectionCoroutine);
            reconnectionCoroutine = null;
        }

        isReconnecting = false;
        currentAttempt = 0;
        Debug.Log("ReconnectionManager: Reconnection stopped");
    }

    /// <summary>
    /// Coroutine that implements exponential backoff reconnection strategy.
    /// </summary>
    private IEnumerator ReconnectionCoroutine()
    {
        while (currentAttempt < maxReconnectionAttempts)
        {
            currentAttempt++;

            // Calculate delay using exponential backoff: delay = initial * (backoff ^ attempt)
            float delay = Mathf.Min(
                initialReconnectDelay * Mathf.Pow(backoffMultiplier, currentAttempt - 1),
                maxReconnectDelay
            );

            Debug.Log($"ReconnectionManager: Attempt {currentAttempt}/{maxReconnectionAttempts} in {delay:F1}s");

            // Notify reconnection attempt
            OnReconnectionAttempt?.Invoke(currentAttempt);

            // Wait before attempting
            yield return new WaitForSeconds(delay);

            // Attempt to reconnect
            bool success = AttemptReconnection();

            if (success)
            {
                Debug.Log("ReconnectionManager: Reconnection successful!");
                isReconnecting = false;
                currentAttempt = 0;
                OnReconnectionSuccess?.Invoke();
                yield break;
            }
            else
            {
                Debug.LogWarning($"ReconnectionManager: Attempt {currentAttempt} failed");
            }
        }

        // All attempts failed
        Debug.LogError("ReconnectionManager: All reconnection attempts failed");
        isReconnecting = false;
        OnReconnectionFailed?.Invoke();
    }

    /// <summary>
    /// Attempt to reconnect to the server.
    /// </summary>
    /// <returns>True if reconnection successful, false otherwise</returns>
    private bool AttemptReconnection()
    {
        try
        {
            // Get connection info from MyGameManager
            string serverIP = MyGameManager.Instance.serverIP;
            int gameServerPort = MyGameManager.Instance.gameServerPort;

            if (string.IsNullOrEmpty(serverIP))
            {
                Debug.LogError("ReconnectionManager: Server IP not configured");
                return false;
            }

            // Attempt to reconnect game server connection
            TcpClient newGameConnection = new TcpClient();
            newGameConnection.Connect(serverIP, gameServerPort);

            if (newGameConnection.Connected)
            {
                // Replace old connection with new one
                MyGameManager.Instance.gameServerConnection = newGameConnection;

                // Restart network communication
                NetworkManager.Instance.StopCommunication();
                NetworkManager.Instance.StartGameCommunication();
                NetworkManager.Instance.StartMenuCommunication();

                // Request state restoration from server
                RequestStateRestoration();

                return true;
            }

            return false;
        }
        catch (Exception e)
        {
            Debug.LogWarning($"ReconnectionManager: Reconnection attempt failed - {e.Message}");
            return false;
        }
    }

    /// <summary>
    /// Request the server to restore player's game state after reconnection.
    /// </summary>
    private void RequestStateRestoration()
    {
        try
        {
            NetworkStream stream = MyGameManager.Instance.gameServerConnection.stream;
            string token = MyGameManager.Instance.clientToken;

            // Send reconnection request to server
            // Format: token RECONNECT
            string message = $"{token} RECONNECT";
            NetworkHelper.SendMessage(stream, message);

            Debug.Log("ReconnectionManager: State restoration requested");
        }
        catch (Exception e)
        {
            Debug.LogError($"ReconnectionManager: Failed to request state restoration - {e.Message}");
        }
    }

    /// <summary>
    /// Handle successful reconnection - notify UI and restore state.
    /// </summary>
    public void OnReconnectionComplete()
    {
        Debug.Log("ReconnectionManager: Reconnection complete, game state restored");
    }

    /// <summary>
    /// Start heartbeat mechanism to detect connection issues proactively.
    /// Sends PING every heartbeatInterval seconds, expects PONG response.
    /// </summary>
    public void StartHeartbeat()
    {
        if (!enableHeartbeat)
        {
            Debug.Log("ReconnectionManager: Heartbeat disabled in configuration");
            return;
        }

        StopHeartbeat(); // Stop any existing heartbeat

        lastHeartbeatTime = Time.time;
        heartbeatCoroutine = StartCoroutine(HeartbeatCoroutine());
        Debug.Log($"ReconnectionManager: Heartbeat started (interval: {heartbeatInterval}s, timeout: {heartbeatTimeout}s)");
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
            Debug.Log("ReconnectionManager: Heartbeat stopped");
        }
    }

    /// <summary>
    /// Called when PONG response received from server.
    /// Resets the heartbeat timeout timer.
    /// </summary>
    public void OnHeartbeatReceived()
    {
        lastHeartbeatTime = Time.time;
        Debug.Log("ReconnectionManager: Heartbeat PONG received");
    }

    /// <summary>
    /// Coroutine that sends periodic PING and checks for timeout.
    /// </summary>
    private IEnumerator HeartbeatCoroutine()
    {
        while (true)
        {
            // Send PING to server
            SendHeartbeatPing();

            // Wait for interval
            yield return new WaitForSeconds(heartbeatInterval);

            // Check if heartbeat timed out
            float timeSinceLastHeartbeat = Time.time - lastHeartbeatTime;
            if (timeSinceLastHeartbeat > heartbeatTimeout)
            {
                Debug.LogWarning($"ReconnectionManager: Heartbeat timeout ({timeSinceLastHeartbeat:F1}s > {heartbeatTimeout}s)");
                OnHeartbeatTimeout?.Invoke();

                // Trigger reconnection
                StartReconnection();
                yield break; // Exit heartbeat coroutine
            }
        }
    }

    /// <summary>
    /// Send HEARTBEAT_PING message to game server.
    /// </summary>
    private void SendHeartbeatPing()
    {
        try
        {
            if (MyGameManager.Instance?.gameServerConnection?.GetStream() != null)
            {
                NetworkStream stream = MyGameManager.Instance.gameServerConnection.GetStream();
                NetworkHelper.WriteNetworkStream(stream, "HEARTBEAT_PING");
                Debug.Log("ReconnectionManager: Sent HEARTBEAT_PING");
            }
        }
        catch (Exception e)
        {
            Debug.LogError($"ReconnectionManager: Failed to send heartbeat - {e.Message}");
            // Heartbeat failure indicates connection problem
            StartReconnection();
        }
    }

    private void OnDestroy()
    {
        StopReconnection();
        StopHeartbeat();
    }
}
