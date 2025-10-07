using System.Collections;
using System.Collections.Generic;
using UnityEngine;
using TMPro;

namespace PokerGameClasses
{
    /// <summary>
    /// Info message priority levels.
    /// </summary>
    public enum MessagePriority
    {
        Low = 0,      // Can be overwritten
        Normal = 1,   // Add to queue end
        High = 2,     // Add to queue front
        Critical = 3  // Interrupt current message
    }

    /// <summary>
    /// Info message data structure.
    /// </summary>
    public class InfoMessage
    {
        public string Text { get; set; }
        public MessagePriority Priority { get; set; }
        public float Duration { get; set; }

        public InfoMessage(string text, MessagePriority priority = MessagePriority.Normal, float duration = 2.5f)
        {
            Text = text;
            Priority = priority;
            Duration = duration;
        }
    }

    /// <summary>
    /// Manages info messages displayed to the player.
    /// Supports message queue, priority system, and fade animations.
    /// </summary>
    public class InfoMessageManager : MonoBehaviour
    {
        #region Singleton
        public static InfoMessageManager Instance { get; private set; }
        #endregion

        #region Inspector Fields
        [Header("UI References")]
        [SerializeField, Tooltip("Info panel container")]
        private GameObject infoPanel;

        [SerializeField, Tooltip("Info text component")]
        private TextMeshProUGUI infoText;

        [Header("Settings")]
        [SerializeField, Tooltip("Default message duration in seconds")]
        private float defaultDuration = 2.5f;

        [SerializeField, Tooltip("Fade in duration")]
        private float fadeInDuration = 0.3f;

        [SerializeField, Tooltip("Fade out duration")]
        private float fadeOutDuration = 0.3f;

        [SerializeField, Tooltip("Maximum queue size")]
        private int maxQueueSize = 10;
        #endregion

        #region Private Fields
        private Queue<InfoMessage> messageQueue;
        private InfoMessage currentMessage;
        private Coroutine displayCoroutine;
        private CanvasGroup canvasGroup;
        private bool isDisplaying = false;
        #endregion

        #region Unity Lifecycle
        private void Awake()
        {
            // Singleton setup
            if (Instance != null && Instance != this)
            {
                Destroy(this.gameObject);
                return;
            }
            Instance = this;

            // Initialize
            messageQueue = new Queue<InfoMessage>();

            // Get or add CanvasGroup for fade effect
            if (infoPanel != null)
            {
                canvasGroup = infoPanel.GetComponent<CanvasGroup>();
                if (canvasGroup == null)
                {
                    canvasGroup = infoPanel.AddComponent<CanvasGroup>();
                }
                canvasGroup.alpha = 0f;
                infoPanel.SetActive(false);
            }
            else
            {
                Debug.LogWarning("InfoMessageManager: InfoPanel not assigned!");
            }
        }

        private void OnDestroy()
        {
            if (Instance == this)
            {
                Instance = null;
            }

            // Stop coroutine
            if (displayCoroutine != null)
            {
                StopCoroutine(displayCoroutine);
            }
        }
        #endregion

        #region Public Methods
        /// <summary>
        /// Show a message with specified priority.
        /// </summary>
        public void ShowMessage(string text, MessagePriority priority = MessagePriority.Normal)
        {
            ShowMessage(text, priority, defaultDuration);
        }

        /// <summary>
        /// Show a message with specified priority and duration.
        /// </summary>
        public void ShowMessage(string text, MessagePriority priority, float duration)
        {
            if (string.IsNullOrEmpty(text))
            {
                Debug.LogWarning("InfoMessageManager: Cannot show empty message");
                return;
            }

            var message = new InfoMessage(text, priority, duration);

            switch (priority)
            {
                case MessagePriority.Critical:
                    ShowMessageImmediate(message);
                    break;

                case MessagePriority.High:
                    // Add to front of queue
                    if (messageQueue.Count < maxQueueSize)
                    {
                        var tempQueue = new Queue<InfoMessage>();
                        tempQueue.Enqueue(message);
                        while (messageQueue.Count > 0)
                        {
                            tempQueue.Enqueue(messageQueue.Dequeue());
                        }
                        messageQueue = tempQueue;
                    }
                    ProcessQueue();
                    break;

                case MessagePriority.Normal:
                    // Add to end of queue
                    if (messageQueue.Count < maxQueueSize)
                    {
                        messageQueue.Enqueue(message);
                    }
                    else
                    {
                        Debug.LogWarning($"InfoMessageManager: Queue full, dropping message: {text}");
                    }
                    ProcessQueue();
                    break;

                case MessagePriority.Low:
                    // Only show if not currently displaying
                    if (!isDisplaying && messageQueue.Count == 0)
                    {
                        ShowMessageImmediate(message);
                    }
                    break;
            }

            Debug.Log($"InfoMessageManager: Queued [{priority}] {text}");
        }

        /// <summary>
        /// Show a critical message immediately, interrupting current message.
        /// </summary>
        public void ShowMessageImmediate(string text)
        {
            ShowMessageImmediate(new InfoMessage(text, MessagePriority.Critical, defaultDuration));
        }

        /// <summary>
        /// Clear all queued messages.
        /// </summary>
        public void ClearQueue()
        {
            messageQueue.Clear();
            Debug.Log("InfoMessageManager: Queue cleared");
        }

        /// <summary>
        /// Clear all messages including current.
        /// </summary>
        public void ClearAll()
        {
            ClearQueue();
            if (displayCoroutine != null)
            {
                StopCoroutine(displayCoroutine);
                displayCoroutine = null;
            }
            isDisplaying = false;
            currentMessage = null;
            if (infoPanel != null)
            {
                infoPanel.SetActive(false);
            }
            Debug.Log("InfoMessageManager: All messages cleared");
        }

        /// <summary>
        /// Get current queue size.
        /// </summary>
        public int GetQueueSize()
        {
            return messageQueue.Count;
        }
        #endregion

        #region Private Methods
        /// <summary>
        /// Show message immediately, interrupting current message if any.
        /// </summary>
        private void ShowMessageImmediate(InfoMessage message)
        {
            // Stop current display
            if (displayCoroutine != null)
            {
                StopCoroutine(displayCoroutine);
            }

            // Start new display
            currentMessage = message;
            displayCoroutine = StartCoroutine(MessageDisplayCoroutine(message));
        }

        /// <summary>
        /// Process message queue if not currently displaying.
        /// </summary>
        private void ProcessQueue()
        {
            if (!isDisplaying && messageQueue.Count > 0)
            {
                var message = messageQueue.Dequeue();
                ShowMessageImmediate(message);
            }
        }

        /// <summary>
        /// Coroutine to display message with fade in/out animation.
        /// </summary>
        private IEnumerator MessageDisplayCoroutine(InfoMessage message)
        {
            isDisplaying = true;

            // Update text
            if (infoText != null)
            {
                infoText.text = message.Text;
            }

            // Show panel
            if (infoPanel != null)
            {
                infoPanel.SetActive(true);
            }

            // Fade in
            yield return StartCoroutine(FadeCanvasGroup(canvasGroup, 0f, 1f, fadeInDuration));

            // Wait for duration
            yield return new WaitForSeconds(message.Duration);

            // Fade out
            yield return StartCoroutine(FadeCanvasGroup(canvasGroup, 1f, 0f, fadeOutDuration));

            // Hide panel
            if (infoPanel != null)
            {
                infoPanel.SetActive(false);
            }

            isDisplaying = false;
            currentMessage = null;
            displayCoroutine = null;

            // Process next message in queue
            if (messageQueue.Count > 0)
            {
                var nextMessage = messageQueue.Dequeue();
                ShowMessageImmediate(nextMessage);
            }
        }

        /// <summary>
        /// Fade CanvasGroup from one alpha to another.
        /// </summary>
        private IEnumerator FadeCanvasGroup(CanvasGroup cg, float startAlpha, float endAlpha, float duration)
        {
            if (cg == null)
            {
                yield break;
            }

            float elapsed = 0f;
            while (elapsed < duration)
            {
                elapsed += Time.deltaTime;
                float t = Mathf.Clamp01(elapsed / duration);
                cg.alpha = Mathf.Lerp(startAlpha, endAlpha, t);
                yield return null;
            }

            cg.alpha = endAlpha;
        }
        #endregion

        #region Event Handlers (for integration)
        /// <summary>
        /// Handle player action info (from BetManager or PlayerActionHandler).
        /// </summary>
        public void OnPlayerAction(string playerNick, string action, int amount = 0)
        {
            string message = amount > 0
                ? $"{playerNick} {action} ${amount}"
                : $"{playerNick} {action}";
            ShowMessage(message, MessagePriority.Normal);
        }

        /// <summary>
        /// Handle game phase change (from GameStateManager).
        /// </summary>
        public void OnPhaseChanged(string phaseName)
        {
            ShowMessage($"{phaseName} 階段開始", MessagePriority.High);
        }

        /// <summary>
        /// Handle system message.
        /// </summary>
        public void OnSystemMessage(string message)
        {
            ShowMessage(message, MessagePriority.Normal);
        }

        /// <summary>
        /// Handle error message.
        /// </summary>
        public void OnErrorMessage(string error)
        {
            ShowMessage($"❌ {error}", MessagePriority.High);
        }
        #endregion
    }
}
