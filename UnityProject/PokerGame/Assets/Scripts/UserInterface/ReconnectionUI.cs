using System;
using UnityEngine;
using UnityEngine.UI;
using TMPro;

/// <summary>
/// UI controller for displaying reconnection status and progress.
/// Shows connection lost, reconnection attempts, and success/failure states.
/// </summary>
public class ReconnectionUI : MonoBehaviour
{
    [Header("UI References")]
    [SerializeField] private GameObject reconnectionPanel;
    [SerializeField] private TextMeshProUGUI statusText;
    [SerializeField] private TextMeshProUGUI attemptText;
    [SerializeField] private Slider progressSlider;
    [SerializeField] private Button cancelButton;

    [Header("Messages")]
    [SerializeField] private string connectionLostMessage = "Connection lost...";
    [SerializeField] private string reconnectingMessage = "Reconnecting";
    [SerializeField] private string successMessage = "Connection restored!";
    [SerializeField] private string failedMessage = "Reconnection failed";

    private ReconnectionManager reconnectionManager;

    private void Start()
    {
        // Find or create ReconnectionManager
        reconnectionManager = FindObjectOfType<ReconnectionManager>();
        if (reconnectionManager == null)
        {
            GameObject go = new GameObject("ReconnectionManager");
            reconnectionManager = go.AddComponent<ReconnectionManager>();
        }

        // Subscribe to events
        reconnectionManager.OnConnectionLost += HandleConnectionLost;
        reconnectionManager.OnReconnectionAttempt += HandleReconnectionAttempt;
        reconnectionManager.OnReconnectionSuccess += HandleReconnectionSuccess;
        reconnectionManager.OnReconnectionFailed += HandleReconnectionFailed;

        // Setup cancel button
        if (cancelButton != null)
        {
            cancelButton.onClick.AddListener(OnCancelButtonClicked);
        }

        // Hide panel initially
        if (reconnectionPanel != null)
        {
            reconnectionPanel.SetActive(false);
        }
    }

    private void OnDestroy()
    {
        // Unsubscribe from events
        if (reconnectionManager != null)
        {
            reconnectionManager.OnConnectionLost -= HandleConnectionLost;
            reconnectionManager.OnReconnectionAttempt -= HandleReconnectionAttempt;
            reconnectionManager.OnReconnectionSuccess -= HandleReconnectionSuccess;
            reconnectionManager.OnReconnectionFailed -= HandleReconnectionFailed;
        }

        // Unsubscribe cancel button
        if (cancelButton != null)
        {
            cancelButton.onClick.RemoveListener(OnCancelButtonClicked);
        }
    }

    /// <summary>
    /// Handle connection lost event.
    /// </summary>
    private void HandleConnectionLost()
    {
        ShowReconnectionPanel(true);
        UpdateStatusText(connectionLostMessage);
        UpdateAttemptText("");
        UpdateProgress(0f);
    }

    /// <summary>
    /// Handle reconnection attempt event.
    /// </summary>
    private void HandleReconnectionAttempt(int attemptNumber)
    {
        int maxAttempts = reconnectionManager.MaxAttempts;
        float progress = (float)attemptNumber / maxAttempts;

        UpdateStatusText($"{reconnectingMessage}...");
        UpdateAttemptText($"Attempt {attemptNumber}/{maxAttempts}");
        UpdateProgress(progress);
    }

    /// <summary>
    /// Handle successful reconnection.
    /// </summary>
    private void HandleReconnectionSuccess()
    {
        UpdateStatusText(successMessage);
        UpdateAttemptText("");
        UpdateProgress(1f);

        // Hide panel after short delay
        Invoke(nameof(HideReconnectionPanel), 2f);
    }

    /// <summary>
    /// Handle failed reconnection (all attempts exhausted).
    /// </summary>
    private void HandleReconnectionFailed()
    {
        UpdateStatusText(failedMessage);
        UpdateAttemptText("Please check your connection");
        UpdateProgress(0f);

        // Show message for longer
        Invoke(nameof(ShowReturnToMenuOption), 3f);
    }

    /// <summary>
    /// Show option to return to main menu after failure.
    /// </summary>
    private void ShowReturnToMenuOption()
    {
        if (cancelButton != null)
        {
            // Change button text to "Return to Menu"
            TextMeshProUGUI buttonText = cancelButton.GetComponentInChildren<TextMeshProUGUI>();
            if (buttonText != null)
            {
                buttonText.text = "Return to Menu";
            }
            cancelButton.gameObject.SetActive(true);
        }
    }

    /// <summary>
    /// Show or hide the reconnection panel.
    /// </summary>
    private void ShowReconnectionPanel(bool show)
    {
        if (reconnectionPanel != null)
        {
            reconnectionPanel.SetActive(show);
        }
    }

    /// <summary>
    /// Hide the reconnection panel.
    /// </summary>
    private void HideReconnectionPanel()
    {
        ShowReconnectionPanel(false);
    }

    /// <summary>
    /// Update status text.
    /// </summary>
    private void UpdateStatusText(string text)
    {
        if (statusText != null)
        {
            statusText.text = text;
        }
    }

    /// <summary>
    /// Update attempt text.
    /// </summary>
    private void UpdateAttemptText(string text)
    {
        if (attemptText != null)
        {
            attemptText.text = text;
        }
    }

    /// <summary>
    /// Update progress slider.
    /// </summary>
    private void UpdateProgress(float progress)
    {
        if (progressSlider != null)
        {
            progressSlider.value = progress;
        }
    }

    /// <summary>
    /// Handle cancel button click.
    /// </summary>
    private void OnCancelButtonClicked()
    {
        // Stop reconnection
        if (reconnectionManager != null)
        {
            reconnectionManager.StopReconnection();
        }

        // Return to main menu
        UnityEngine.SceneManagement.SceneManager.LoadScene("Menu");
    }
}
