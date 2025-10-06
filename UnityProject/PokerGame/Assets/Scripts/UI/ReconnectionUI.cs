using System.Collections;
using UnityEngine;
using UnityEngine.UI;

/// <summary>
/// UI component that displays reconnection status and allows manual retry/cancel.
/// Shows connection lost modal with attempt counter and countdown timer.
/// </summary>
public class ReconnectionUI : MonoBehaviour
{
    [Header("UI References")]
    [SerializeField, Tooltip("Main reconnection panel")]
    private GameObject reconnectPanel;

    [SerializeField, Tooltip("Status message text (e.g., 'Attempting to reconnect...')")]
    private Text statusText;

    [SerializeField, Tooltip("Attempt counter text (e.g., 'Attempt 2/5')")]
    private Text attemptText;

    [SerializeField, Tooltip("Countdown timer text (e.g., 'Next attempt in: 4s')")]
    private Text countdownText;

    [SerializeField, Tooltip("Manual retry button")]
    private Button retryButton;

    [SerializeField, Tooltip("Cancel reconnection button")]
    private Button cancelButton;

    [Header("Configuration")]
    [SerializeField, Tooltip("Enable automatic UI positioning")]
    private bool centerOnScreen = true;

    // State
    private ReconnectionManager reconnectionManager;
    private Coroutine countdownCoroutine;

    private void Start()
    {
        // Find ReconnectionManager
        reconnectionManager = FindObjectOfType<ReconnectionManager>();
        if (reconnectionManager == null)
        {
            Debug.LogError("ReconnectionUI: ReconnectionManager not found!");
            return;
        }

        // Subscribe to reconnection events
        reconnectionManager.OnConnectionLost += OnConnectionLost;
        reconnectionManager.OnReconnectionAttempt += OnReconnectionAttempt;
        reconnectionManager.OnReconnectionSuccess += OnReconnectionSuccess;
        reconnectionManager.OnReconnectionFailed += OnReconnectionFailed;

        // Setup button listeners
        if (retryButton != null)
        {
            retryButton.onClick.AddListener(OnRetryButtonClicked);
        }
        if (cancelButton != null)
        {
            cancelButton.onClick.AddListener(OnCancelButtonClicked);
        }

        // Hide panel initially
        Hide();
    }

    private void OnDestroy()
    {
        // Unsubscribe from events
        if (reconnectionManager != null)
        {
            reconnectionManager.OnConnectionLost -= OnConnectionLost;
            reconnectionManager.OnReconnectionAttempt -= OnReconnectionAttempt;
            reconnectionManager.OnReconnectionSuccess -= OnReconnectionSuccess;
            reconnectionManager.OnReconnectionFailed -= OnReconnectionFailed;
        }

        // Remove button listeners
        if (retryButton != null)
        {
            retryButton.onClick.RemoveListener(OnRetryButtonClicked);
        }
        if (cancelButton != null)
        {
            cancelButton.onClick.RemoveListener(OnCancelButtonClicked);
        }
    }

    /// <summary>
    /// Show the reconnection UI panel.
    /// </summary>
    /// <param name="attemptNumber">Current reconnection attempt number</param>
    /// <param name="nextRetryIn">Seconds until next retry attempt</param>
    public void Show(int attemptNumber, float nextRetryIn)
    {
        if (reconnectPanel != null)
        {
            reconnectPanel.SetActive(true);

            // Center on screen if enabled
            if (centerOnScreen)
            {
                CenterPanel();
            }
        }

        // Update UI texts
        if (statusText != null)
        {
            statusText.text = "Connection Lost\n\nAttempting to reconnect...";
        }

        UpdateAttemptText(attemptNumber);
        StartCountdown(nextRetryIn);

        Debug.Log("ReconnectionUI: Panel shown");
    }

    /// <summary>
    /// Hide the reconnection UI panel.
    /// </summary>
    public void Hide()
    {
        if (reconnectPanel != null)
        {
            reconnectPanel.SetActive(false);
        }

        // Stop countdown
        if (countdownCoroutine != null)
        {
            StopCoroutine(countdownCoroutine);
            countdownCoroutine = null;
        }

        Debug.Log("ReconnectionUI: Panel hidden");
    }

    /// <summary>
    /// Update the attempt counter text.
    /// </summary>
    public void UpdateAttemptText(int attemptNumber)
    {
        if (attemptText != null && reconnectionManager != null)
        {
            attemptText.text = $"Attempt {attemptNumber}/{reconnectionManager.MaxAttempts}";
        }
    }

    /// <summary>
    /// Start countdown timer display.
    /// </summary>
    public void StartCountdown(float seconds)
    {
        if (countdownCoroutine != null)
        {
            StopCoroutine(countdownCoroutine);
        }
        countdownCoroutine = StartCoroutine(CountdownCoroutine(seconds));
    }

    /// <summary>
    /// Show success message and hide panel after delay.
    /// </summary>
    public void ShowSuccess()
    {
        if (statusText != null)
        {
            statusText.text = "Reconnection Successful!";
            statusText.color = Color.green;
        }

        if (countdownText != null)
        {
            countdownText.text = "";
        }

        Debug.Log("ReconnectionUI: Showing success message");

        // Hide panel after 2 seconds
        StartCoroutine(HideAfterDelay(2f));
    }

    /// <summary>
    /// Show failure message.
    /// </summary>
    public void ShowFailure()
    {
        if (statusText != null)
        {
            statusText.text = "Reconnection Failed\n\nReturning to main menu...";
            statusText.color = Color.red;
        }

        if (countdownText != null)
        {
            countdownText.text = "";
        }

        if (attemptText != null)
        {
            attemptText.text = "All attempts exhausted";
        }

        Debug.Log("ReconnectionUI: Showing failure message");

        // Hide panel and return to menu after 3 seconds
        StartCoroutine(ReturnToMenuAfterDelay(3f));
    }

    /// <summary>
    /// Center the reconnection panel on screen.
    /// </summary>
    private void CenterPanel()
    {
        if (reconnectPanel != null)
        {
            RectTransform rectTransform = reconnectPanel.GetComponent<RectTransform>();
            if (rectTransform != null)
            {
                rectTransform.anchoredPosition = Vector2.zero;
            }
        }
    }

    /// <summary>
    /// Countdown coroutine that updates the countdown text every second.
    /// </summary>
    private IEnumerator CountdownCoroutine(float seconds)
    {
        float remaining = seconds;

        while (remaining > 0)
        {
            if (countdownText != null)
            {
                countdownText.text = $"Next attempt in: {Mathf.CeilToInt(remaining)}s";
            }

            yield return new WaitForSeconds(1f);
            remaining -= 1f;
        }

        if (countdownText != null)
        {
            countdownText.text = "Reconnecting now...";
        }
    }

    /// <summary>
    /// Hide panel after specified delay.
    /// </summary>
    private IEnumerator HideAfterDelay(float delay)
    {
        yield return new WaitForSeconds(delay);
        Hide();

        // Reset text color
        if (statusText != null)
        {
            statusText.color = Color.white;
        }
    }

    /// <summary>
    /// Return to main menu after specified delay.
    /// </summary>
    private IEnumerator ReturnToMenuAfterDelay(float delay)
    {
        yield return new WaitForSeconds(delay);
        Hide();

        // Return to main menu
        GUIManager guiManager = FindObjectOfType<GUIManager>();
        if (guiManager != null)
        {
            guiManager.ShowMenuScene();
        }
        else
        {
            Debug.LogError("ReconnectionUI: GUIManager not found, cannot return to menu");
        }
    }

    // Event Handlers

    private void OnConnectionLost()
    {
        Debug.Log("ReconnectionUI: Connection lost event received");
        // UI will be shown when OnReconnectionAttempt is triggered
    }

    private void OnReconnectionAttempt(int attemptNumber)
    {
        Debug.Log($"ReconnectionUI: Reconnection attempt {attemptNumber}");

        // Calculate next retry delay (exponential backoff)
        float nextRetryDelay = CalculateNextRetryDelay(attemptNumber);

        // Show UI
        Show(attemptNumber, nextRetryDelay);
    }

    private void OnReconnectionSuccess()
    {
        Debug.Log("ReconnectionUI: Reconnection successful");
        ShowSuccess();
    }

    private void OnReconnectionFailed()
    {
        Debug.Log("ReconnectionUI: Reconnection failed");
        ShowFailure();
    }

    // Button Handlers

    private void OnRetryButtonClicked()
    {
        Debug.Log("ReconnectionUI: Manual retry requested");

        if (reconnectionManager != null)
        {
            // Stop current reconnection
            reconnectionManager.StopReconnection();

            // Start fresh reconnection
            reconnectionManager.StartReconnection();
        }
    }

    private void OnCancelButtonClicked()
    {
        Debug.Log("ReconnectionUI: Cancel requested");

        if (reconnectionManager != null)
        {
            // Stop reconnection
            reconnectionManager.StopReconnection();
        }

        // Hide UI
        Hide();

        // Return to main menu
        GUIManager guiManager = FindObjectOfType<GUIManager>();
        if (guiManager != null)
        {
            guiManager.ShowMenuScene();
        }
    }

    // Utility Methods

    /// <summary>
    /// Calculate the next retry delay based on attempt number.
    /// Matches the exponential backoff formula in ReconnectionManager.
    /// </summary>
    private float CalculateNextRetryDelay(int attemptNumber)
    {
        // Use same formula as ReconnectionManager
        // delay = initial * (backoff ^ attempt)
        // Default: 1 * (2 ^ attemptNumber) with max 30s
        float initialDelay = 1f;
        float backoffMultiplier = 2f;
        float maxDelay = 30f;

        float delay = Mathf.Min(
            initialDelay * Mathf.Pow(backoffMultiplier, attemptNumber - 1),
            maxDelay
        );

        return delay;
    }
}
