using System.Collections;
using UnityEngine;
using UnityEngine.UI;
using TMPro;

namespace PokerGameClasses
{
    /// <summary>
    /// Game phase enumeration for poker game.
    /// </summary>
    public enum GamePhase
    {
        PreFlop = 0,
        Flop = 1,
        Turn = 2,
        River = 3,
        Showdown = 4
    }

    /// <summary>
    /// Manages the round information UI display.
    /// Shows round number, game phase, blinds, and pot amount.
    /// </summary>
    public class RoundInfoUI : MonoBehaviour
    {
        #region Singleton
        public static RoundInfoUI Instance { get; private set; }
        #endregion

        #region Inspector Fields
        [Header("UI Text References")]
        [SerializeField, Tooltip("Round number text")]
        private TextMeshProUGUI roundText;

        [SerializeField, Tooltip("Game phase text (Pre-flop, Flop, etc.)")]
        private TextMeshProUGUI phaseText;

        [SerializeField, Tooltip("Pot amount text")]
        private TextMeshProUGUI potText;

        [SerializeField, Tooltip("Small blind text")]
        private TextMeshProUGUI smallBlindText;

        [SerializeField, Tooltip("Big blind text")]
        private TextMeshProUGUI bigBlindText;

        [Header("Progress Bar")]
        [SerializeField, Tooltip("Phase progress bar slider")]
        private Slider phaseProgressBar;

        [Header("Animation Settings")]
        [SerializeField, Tooltip("Phase change animation duration")]
        private float phaseChangeDuration = 0.5f;

        [SerializeField, Tooltip("Pot update animation duration")]
        private float potUpdateDuration = 0.3f;

        [SerializeField, Tooltip("Enable scale animation on phase change")]
        private bool useScaleAnimation = true;

        [Header("Phase Colors")]
        [SerializeField] private Color preFlopColor = new Color(0.8f, 0.8f, 0.8f);
        [SerializeField] private Color flopColor = new Color(0.3f, 0.7f, 1f);
        [SerializeField] private Color turnColor = new Color(1f, 0.7f, 0.3f);
        [SerializeField] private Color riverColor = new Color(1f, 0.3f, 0.3f);
        [SerializeField] private Color showdownColor = new Color(0.3f, 1f, 0.3f);
        #endregion

        #region Private Fields
        private int currentRound = 1;
        private GamePhase currentPhase = GamePhase.PreFlop;
        private int currentPot = 0;
        private Coroutine phaseAnimationCoroutine;
        private Coroutine potAnimationCoroutine;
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
        }

        private void OnDestroy()
        {
            if (Instance == this)
            {
                Instance = null;
            }

            // Stop coroutines
            if (phaseAnimationCoroutine != null)
            {
                StopCoroutine(phaseAnimationCoroutine);
            }
            if (potAnimationCoroutine != null)
            {
                StopCoroutine(potAnimationCoroutine);
            }
        }
        #endregion

        #region Public Methods
        /// <summary>
        /// Initialize round info with blinds.
        /// </summary>
        public void Initialize(int smallBlind, int bigBlind)
        {
            if (smallBlindText != null)
            {
                smallBlindText.text = $"Small Blind: ${smallBlind}";
            }
            if (bigBlindText != null)
            {
                bigBlindText.text = $"Big Blind: ${bigBlind}";
            }

            UpdateRound(1);
            UpdatePhase(GamePhase.PreFlop);
            UpdatePot(0);

            Debug.Log($"RoundInfoUI: Initialized with SB=${smallBlind}, BB=${bigBlind}");
        }

        /// <summary>
        /// Update round number display.
        /// </summary>
        public void UpdateRound(int roundNumber)
        {
            currentRound = roundNumber;
            if (roundText != null)
            {
                roundText.text = $"Round {roundNumber}";
            }
            Debug.Log($"RoundInfoUI: Round updated to {roundNumber}");
        }

        /// <summary>
        /// Update game phase display with animation.
        /// </summary>
        public void UpdatePhase(GamePhase phase)
        {
            if (phase == currentPhase)
                return;

            currentPhase = phase;
            AnimatePhaseChange(phase);
        }

        /// <summary>
        /// Update game phase from string.
        /// </summary>
        public void UpdatePhase(string phaseName)
        {
            GamePhase phase = ParsePhase(phaseName);
            UpdatePhase(phase);
        }

        /// <summary>
        /// Update pot amount with animation.
        /// </summary>
        public void UpdatePot(int amount)
        {
            if (amount == currentPot)
                return;

            int previousPot = currentPot;
            currentPot = amount;

            // Animate pot update
            if (potAnimationCoroutine != null)
            {
                StopCoroutine(potAnimationCoroutine);
            }
            potAnimationCoroutine = StartCoroutine(AnimatePotUpdate(previousPot, amount));

            Debug.Log($"RoundInfoUI: Pot updated from ${previousPot} to ${amount}");
        }

        /// <summary>
        /// Reset round info for new game.
        /// </summary>
        public void ResetRoundInfo()
        {
            UpdateRound(1);
            UpdatePhase(GamePhase.PreFlop);
            UpdatePot(0);
            Debug.Log("RoundInfoUI: Reset to initial state");
        }
        #endregion

        #region Private Methods
        /// <summary>
        /// Animate phase change with color and progress bar.
        /// </summary>
        private void AnimatePhaseChange(GamePhase phase)
        {
            if (phaseAnimationCoroutine != null)
            {
                StopCoroutine(phaseAnimationCoroutine);
            }
            phaseAnimationCoroutine = StartCoroutine(PhaseChangeAnimation(phase));
        }

        /// <summary>
        /// Coroutine for phase change animation.
        /// </summary>
        private IEnumerator PhaseChangeAnimation(GamePhase phase)
        {
            // Update text
            if (phaseText != null)
            {
                phaseText.text = GetPhaseDisplayName(phase);
            }

            // Get phase color
            Color phaseColor = GetPhaseColor(phase);

            // Animate color change
            if (phaseText != null)
            {
                Color startColor = phaseText.color;
                float elapsed = 0f;

                while (elapsed < phaseChangeDuration)
                {
                    elapsed += Time.deltaTime;
                    float t = Mathf.Clamp01(elapsed / phaseChangeDuration);
                    phaseText.color = Color.Lerp(startColor, phaseColor, t);
                    yield return null;
                }

                phaseText.color = phaseColor;
            }

            // Update progress bar
            if (phaseProgressBar != null)
            {
                float targetProgress = GetPhaseProgress(phase);
                float startProgress = phaseProgressBar.value;
                float elapsed = 0f;

                while (elapsed < phaseChangeDuration)
                {
                    elapsed += Time.deltaTime;
                    float t = Mathf.Clamp01(elapsed / phaseChangeDuration);
                    phaseProgressBar.value = Mathf.Lerp(startProgress, targetProgress, t);
                    yield return null;
                }

                phaseProgressBar.value = targetProgress;
            }

            // Scale animation (optional)
            if (useScaleAnimation && phaseText != null)
            {
                Vector3 originalScale = phaseText.transform.localScale;
                float scaleTime = 0.2f;
                float elapsed = 0f;

                // Scale up
                while (elapsed < scaleTime)
                {
                    elapsed += Time.deltaTime;
                    float t = Mathf.Clamp01(elapsed / scaleTime);
                    phaseText.transform.localScale = Vector3.Lerp(originalScale, originalScale * 1.2f, t);
                    yield return null;
                }

                // Scale down
                elapsed = 0f;
                while (elapsed < scaleTime)
                {
                    elapsed += Time.deltaTime;
                    float t = Mathf.Clamp01(elapsed / scaleTime);
                    phaseText.transform.localScale = Vector3.Lerp(originalScale * 1.2f, originalScale, t);
                    yield return null;
                }

                phaseText.transform.localScale = originalScale;
            }

            phaseAnimationCoroutine = null;
        }

        /// <summary>
        /// Animate pot amount update.
        /// </summary>
        private IEnumerator AnimatePotUpdate(int fromAmount, int toAmount)
        {
            if (potText == null)
            {
                yield break;
            }

            float elapsed = 0f;

            while (elapsed < potUpdateDuration)
            {
                elapsed += Time.deltaTime;
                float t = Mathf.Clamp01(elapsed / potUpdateDuration);
                int displayAmount = (int)Mathf.Lerp(fromAmount, toAmount, t);
                potText.text = $"Pot: ${displayAmount}";
                yield return null;
            }

            potText.text = $"Pot: ${toAmount}";
            potAnimationCoroutine = null;
        }

        /// <summary>
        /// Parse phase name string to GamePhase enum.
        /// </summary>
        private GamePhase ParsePhase(string phaseName)
        {
            if (string.IsNullOrEmpty(phaseName))
                return GamePhase.PreFlop;

            string lowerPhase = phaseName.ToLower().Replace("-", "").Replace(" ", "");

            switch (lowerPhase)
            {
                case "preflop":
                    return GamePhase.PreFlop;
                case "flop":
                    return GamePhase.Flop;
                case "turn":
                    return GamePhase.Turn;
                case "river":
                    return GamePhase.River;
                case "showdown":
                    return GamePhase.Showdown;
                default:
                    Debug.LogWarning($"RoundInfoUI: Unknown phase '{phaseName}', defaulting to PreFlop");
                    return GamePhase.PreFlop;
            }
        }

        /// <summary>
        /// Get display name for phase.
        /// </summary>
        private string GetPhaseDisplayName(GamePhase phase)
        {
            switch (phase)
            {
                case GamePhase.PreFlop:
                    return "Pre-Flop";
                case GamePhase.Flop:
                    return "Flop";
                case GamePhase.Turn:
                    return "Turn";
                case GamePhase.River:
                    return "River";
                case GamePhase.Showdown:
                    return "Showdown";
                default:
                    return "Unknown";
            }
        }

        /// <summary>
        /// Get color for phase.
        /// </summary>
        private Color GetPhaseColor(GamePhase phase)
        {
            switch (phase)
            {
                case GamePhase.PreFlop:
                    return preFlopColor;
                case GamePhase.Flop:
                    return flopColor;
                case GamePhase.Turn:
                    return turnColor;
                case GamePhase.River:
                    return riverColor;
                case GamePhase.Showdown:
                    return showdownColor;
                default:
                    return Color.white;
            }
        }

        /// <summary>
        /// Get progress value for phase (0-1).
        /// </summary>
        private float GetPhaseProgress(GamePhase phase)
        {
            switch (phase)
            {
                case GamePhase.PreFlop:
                    return 0f;
                case GamePhase.Flop:
                    return 0.25f;
                case GamePhase.Turn:
                    return 0.5f;
                case GamePhase.River:
                    return 0.75f;
                case GamePhase.Showdown:
                    return 1f;
                default:
                    return 0f;
            }
        }
        #endregion
    }
}
