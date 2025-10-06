using UnityEngine;

/// <summary>
/// Integration component that connects ReconnectionManager with GameStateManager.
/// Handles game pause/resume during reconnection.
/// </summary>
public class ReconnectionIntegration : MonoBehaviour
{
    private ReconnectionManager reconnectionManager;
    private GameStateManager gameStateManager;

    private void Start()
    {
        // Find managers
        reconnectionManager = FindObjectOfType<ReconnectionManager>();
        gameStateManager = FindObjectOfType<GameStateManager>();

        if (reconnectionManager == null)
        {
            Debug.LogWarning("ReconnectionIntegration: ReconnectionManager not found");
            return;
        }

        if (gameStateManager == null)
        {
            Debug.LogWarning("ReconnectionIntegration: GameStateManager not found");
            return;
        }

        // Subscribe to reconnection events
        reconnectionManager.OnConnectionLost += OnConnectionLost;
        reconnectionManager.OnReconnectionSuccess += OnReconnectionSuccess;
        reconnectionManager.OnReconnectionFailed += OnReconnectionFailed;

        Debug.Log("ReconnectionIntegration: Initialized");
    }

    private void OnDestroy()
    {
        // Unsubscribe from events
        if (reconnectionManager != null)
        {
            reconnectionManager.OnConnectionLost -= OnConnectionLost;
            reconnectionManager.OnReconnectionSuccess -= OnReconnectionSuccess;
            reconnectionManager.OnReconnectionFailed -= OnReconnectionFailed;
        }
    }

    /// <summary>
    /// Pause game when connection is lost.
    /// </summary>
    private void OnConnectionLost()
    {
        Debug.Log("ReconnectionIntegration: Connection lost, pausing game");

        if (gameStateManager != null && gameStateManager.IsGameActive)
        {
            gameStateManager.PauseGame();
        }
    }

    /// <summary>
    /// Resume game when reconnection succeeds.
    /// </summary>
    private void OnReconnectionSuccess()
    {
        Debug.Log("ReconnectionIntegration: Reconnection successful, resuming game");

        if (gameStateManager != null && gameStateManager.IsGamePaused)
        {
            gameStateManager.ResumeGame();
        }
    }

    /// <summary>
    /// Handle reconnection failure - end game and return to menu.
    /// </summary>
    private void OnReconnectionFailed()
    {
        Debug.Log("ReconnectionIntegration: Reconnection failed, ending game");

        if (gameStateManager != null)
        {
            gameStateManager.EndGame();
            gameStateManager.ResetState();
        }
    }
}
