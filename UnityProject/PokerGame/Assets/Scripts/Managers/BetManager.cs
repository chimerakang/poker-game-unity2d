using System;
using System.Collections.Generic;
using UnityEngine;

/// <summary>
/// Centralized betting system manager.
/// Handles pot management, bet validation, side pot calculation, and bet history.
/// </summary>
public class BetManager : MonoBehaviour
{
    #region Singleton
    public static BetManager Instance { get; private set; }

    private void Awake()
    {
        if (Instance != null && Instance != this)
        {
            Destroy(gameObject);
            return;
        }
        Instance = this;
    }
    #endregion

    #region Events
    /// <summary>
    /// Fired when the main pot changes.
    /// </summary>
    public event Action<int> OnMainPotChanged;

    /// <summary>
    /// Fired when a side pot is created or updated.
    /// </summary>
    public event Action<List<SidePot>> OnSidePotsChanged;

    /// <summary>
    /// Fired when current bet changes.
    /// </summary>
    public event Action<int> OnCurrentBetChanged;

    /// <summary>
    /// Fired when a player places a bet.
    /// </summary>
    public event Action<string, int, string> OnPlayerBet; // playerNick, amount, actionType

    /// <summary>
    /// Fired when minimum raise changes.
    /// </summary>
    public event Action<int> OnMinRaiseChanged;
    #endregion

    #region Properties
    /// <summary>
    /// Total main pot amount.
    /// </summary>
    public int MainPot { get; private set; }

    /// <summary>
    /// Current highest bet in this betting round.
    /// </summary>
    public int CurrentBet { get; private set; }

    /// <summary>
    /// Minimum raise amount (usually last raise amount or big blind).
    /// </summary>
    public int MinRaise { get; private set; }

    /// <summary>
    /// Small blind amount.
    /// </summary>
    public int SmallBlind { get; private set; }

    /// <summary>
    /// Big blind amount.
    /// </summary>
    public int BigBlind { get; private set; }

    /// <summary>
    /// List of side pots (for all-in scenarios).
    /// </summary>
    public List<SidePot> SidePots { get; private set; }

    /// <summary>
    /// Bet history for current hand.
    /// </summary>
    public List<BetHistoryEntry> BetHistory { get; private set; }

    /// <summary>
    /// Player bets in current betting round (playerNick -> amount).
    /// </summary>
    private Dictionary<string, int> currentRoundBets;
    #endregion

    #region Initialization
    private void Start()
    {
        ResetBettingRound();
        SidePots = new List<SidePot>();
        BetHistory = new List<BetHistoryEntry>();
        currentRoundBets = new Dictionary<string, int>();
    }

    /// <summary>
    /// Initialize betting system with blind amounts.
    /// </summary>
    public void Initialize(int smallBlind, int bigBlind)
    {
        SmallBlind = smallBlind;
        BigBlind = bigBlind;
        MinRaise = bigBlind;

        Debug.Log($"BetManager: Initialized with SB={smallBlind}, BB={bigBlind}");
    }
    #endregion

    #region Pot Management
    /// <summary>
    /// Add chips to the main pot.
    /// </summary>
    public void AddToMainPot(int amount)
    {
        if (amount < 0)
        {
            Debug.LogError($"BetManager: Cannot add negative amount to pot: {amount}");
            return;
        }

        MainPot += amount;
        OnMainPotChanged?.Invoke(MainPot);

        Debug.Log($"BetManager: Main pot updated: {MainPot}");
    }

    /// <summary>
    /// Reset main pot (for new hand).
    /// </summary>
    public void ResetMainPot()
    {
        MainPot = 0;
        OnMainPotChanged?.Invoke(MainPot);

        Debug.Log("BetManager: Main pot reset");
    }

    /// <summary>
    /// Get total pot including side pots.
    /// </summary>
    public int GetTotalPot()
    {
        int total = MainPot;
        foreach (var sidePot in SidePots)
        {
            total += sidePot.Amount;
        }
        return total;
    }
    #endregion

    #region Betting Round Management
    /// <summary>
    /// Reset betting round (called after each phase: pre-flop, flop, turn, river).
    /// </summary>
    public void ResetBettingRound()
    {
        CurrentBet = 0;
        currentRoundBets?.Clear();
        OnCurrentBetChanged?.Invoke(CurrentBet);

        Debug.Log("BetManager: Betting round reset");
    }

    /// <summary>
    /// Process player bet.
    /// </summary>
    public void ProcessPlayerBet(string playerNick, int amount, string actionType)
    {
        // Update current round bets
        if (!currentRoundBets.ContainsKey(playerNick))
        {
            currentRoundBets[playerNick] = 0;
        }

        currentRoundBets[playerNick] += amount;
        int playerTotalBet = currentRoundBets[playerNick];

        // Update current bet if needed
        if (playerTotalBet > CurrentBet)
        {
            int raiseAmount = playerTotalBet - CurrentBet;
            CurrentBet = playerTotalBet;
            MinRaise = raiseAmount; // Update minimum raise to last raise amount

            OnCurrentBetChanged?.Invoke(CurrentBet);
            OnMinRaiseChanged?.Invoke(MinRaise);
        }

        // Add to main pot
        AddToMainPot(amount);

        // Record in history
        RecordBet(playerNick, amount, actionType);

        // Fire event
        OnPlayerBet?.Invoke(playerNick, amount, actionType);

        Debug.Log($"BetManager: {playerNick} {actionType} {amount}. Total bet: {playerTotalBet}, Current bet: {CurrentBet}");
    }

    /// <summary>
    /// Reset all betting state for new hand.
    /// </summary>
    public void ResetForNewHand()
    {
        ResetMainPot();
        ResetBettingRound();
        SidePots.Clear();
        BetHistory.Clear();
        MinRaise = BigBlind;

        OnSidePotsChanged?.Invoke(SidePots);

        Debug.Log("BetManager: Reset for new hand");
    }
    #endregion

    #region Bet Validation
    /// <summary>
    /// Validate if player can check.
    /// </summary>
    public bool CanCheck(string playerNick)
    {
        if (!currentRoundBets.ContainsKey(playerNick))
        {
            return CurrentBet == 0;
        }

        return currentRoundBets[playerNick] == CurrentBet;
    }

    /// <summary>
    /// Calculate call amount for player.
    /// </summary>
    public int GetCallAmount(string playerNick)
    {
        int playerCurrentBet = currentRoundBets.ContainsKey(playerNick) ? currentRoundBets[playerNick] : 0;
        return Math.Max(0, CurrentBet - playerCurrentBet);
    }

    /// <summary>
    /// Validate bet/raise amount with detailed error messages.
    /// </summary>
    public BetValidationResult ValidateBet(string playerNick, int amount, int playerChips)
    {
        var result = new BetValidationResult();

        // Check positive amount
        if (amount <= 0)
        {
            result.IsValid = false;
            result.ErrorMessage = "Bet amount must be positive";
            return result;
        }

        // Check sufficient chips
        if (amount > playerChips)
        {
            result.IsValid = false;
            result.ErrorMessage = $"Insufficient chips. You have {playerChips} chips.";
            result.SuggestedAmount = playerChips; // Suggest all-in
            return result;
        }

        int playerCurrentBet = currentRoundBets.ContainsKey(playerNick) ? currentRoundBets[playerNick] : 0;
        int callAmount = CurrentBet - playerCurrentBet;

        // Check minimum call amount
        if (callAmount > 0 && amount < callAmount)
        {
            result.IsValid = false;
            result.ErrorMessage = $"Must at least call {callAmount} chips";
            result.SuggestedAmount = callAmount;
            return result;
        }

        // Check minimum raise amount
        if (amount > callAmount)
        {
            int raiseAmount = amount - callAmount;
            if (raiseAmount < MinRaise && amount < playerChips) // Allow smaller raise if all-in
            {
                result.IsValid = false;
                result.ErrorMessage = $"Minimum raise is {MinRaise} chips";
                result.SuggestedAmount = callAmount + MinRaise;
                return result;
            }
        }

        result.IsValid = true;
        result.ActionType = (CurrentBet == 0) ? "bet" : "raise";
        result.CallAmount = callAmount;
        result.RaiseAmount = amount - callAmount;

        return result;
    }
    #endregion

    #region Side Pot Calculation
    /// <summary>
    /// Calculate side pots when players are all-in.
    /// Call this at the end of betting round if there are all-in players.
    /// </summary>
    public void CalculateSidePots(List<PlayerBetInfo> playerBets)
    {
        SidePots.Clear();

        // Sort players by bet amount (ascending)
        playerBets.Sort((a, b) => a.BetAmount.CompareTo(b.BetAmount));

        int previousLevel = 0;

        foreach (var player in playerBets)
        {
            if (player.BetAmount > previousLevel)
            {
                int potAmount = 0;
                var eligiblePlayers = new List<string>();

                // Calculate pot for this level
                foreach (var p in playerBets)
                {
                    int contribution = Math.Min(p.BetAmount, player.BetAmount) - previousLevel;
                    potAmount += contribution;

                    if (p.BetAmount >= player.BetAmount)
                    {
                        eligiblePlayers.Add(p.PlayerNick);
                    }
                }

                if (potAmount > 0)
                {
                    var sidePot = new SidePot
                    {
                        Amount = potAmount,
                        EligiblePlayers = eligiblePlayers,
                        Cap = player.BetAmount
                    };

                    SidePots.Add(sidePot);
                }

                previousLevel = player.BetAmount;
            }
        }

        OnSidePotsChanged?.Invoke(SidePots);

        Debug.Log($"BetManager: Calculated {SidePots.Count} side pots");
    }
    #endregion

    #region Bet History
    /// <summary>
    /// Record a bet in history.
    /// </summary>
    private void RecordBet(string playerNick, int amount, string actionType)
    {
        var entry = new BetHistoryEntry
        {
            PlayerNick = playerNick,
            Amount = amount,
            ActionType = actionType,
            Timestamp = DateTime.Now,
            PotAfter = MainPot
        };

        BetHistory.Add(entry);
    }

    /// <summary>
    /// Get bet history as formatted string.
    /// </summary>
    public string GetBetHistoryString()
    {
        var history = new System.Text.StringBuilder();
        history.AppendLine("=== Bet History ===");

        foreach (var entry in BetHistory)
        {
            history.AppendLine($"{entry.Timestamp:HH:mm:ss} - {entry.PlayerNick} {entry.ActionType} {entry.Amount} (Pot: {entry.PotAfter})");
        }

        return history.ToString();
    }
    #endregion
}

#region Data Structures
/// <summary>
/// Side pot information.
/// </summary>
[Serializable]
public class SidePot
{
    public int Amount;                    // Pot amount
    public List<string> EligiblePlayers;  // Players eligible for this pot
    public int Cap;                       // Maximum bet level for this pot

    public SidePot()
    {
        EligiblePlayers = new List<string>();
    }
}

/// <summary>
/// Player bet information for side pot calculation.
/// </summary>
public class PlayerBetInfo
{
    public string PlayerNick;
    public int BetAmount;
    public bool IsAllIn;
}

/// <summary>
/// Bet validation result.
/// </summary>
public class BetValidationResult
{
    public bool IsValid;
    public string ErrorMessage;
    public string ActionType;  // "bet", "raise", "call"
    public int CallAmount;     // Amount needed to call
    public int RaiseAmount;    // Amount raised above call
    public int SuggestedAmount; // Suggested correct amount (for errors)
}

/// <summary>
/// Bet history entry.
/// </summary>
[Serializable]
public class BetHistoryEntry
{
    public string PlayerNick;
    public int Amount;
    public string ActionType;
    public DateTime Timestamp;
    public int PotAfter;  // Pot amount after this bet
}
#endregion
