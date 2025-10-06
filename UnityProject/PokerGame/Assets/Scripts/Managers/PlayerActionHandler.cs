using System;
using System.Net.Sockets;
using UnityEngine;

/// <summary>
/// Handles all player actions (fold, check, call, raise, all-in).
/// Validates actions and sends them to server.
/// </summary>
public class PlayerActionHandler : MonoBehaviour
{
    // Events
    public event Action<string, int> OnActionSent; // action type, amount

    private bool canAct = false;

    /// <summary>
    /// Enable player to take action.
    /// </summary>
    public void EnableActions()
    {
        canAct = true;
        Debug.Log("PlayerActionHandler: Actions enabled");
    }

    /// <summary>
    /// Disable player from taking action.
    /// </summary>
    public void DisableActions()
    {
        canAct = false;
        Debug.Log("PlayerActionHandler: Actions disabled");
    }

    /// <summary>
    /// Handle fold action.
    /// </summary>
    public void Fold()
    {
        if (!canAct)
        {
            Debug.LogWarning("PlayerActionHandler: Cannot fold - not player's turn");
            return;
        }

        SendAction("fold", 0);
        DisableActions();
    }

    /// <summary>
    /// Handle check action.
    /// </summary>
    public void Check()
    {
        if (!canAct)
        {
            Debug.LogWarning("PlayerActionHandler: Cannot check - not player's turn");
            return;
        }

        SendAction("check", 0);
        DisableActions();
    }

    /// <summary>
    /// Handle call action.
    /// </summary>
    /// <param name="callAmount">Amount to call</param>
    public void Call(int callAmount)
    {
        if (!canAct)
        {
            Debug.LogWarning("PlayerActionHandler: Cannot call - not player's turn");
            return;
        }

        if (callAmount < 0)
        {
            Debug.LogError("PlayerActionHandler: Invalid call amount");
            return;
        }

        SendAction("call", callAmount);
        DisableActions();
    }

    /// <summary>
    /// Handle raise action with validation.
    /// </summary>
    /// <param name="raiseAmount">Amount to raise</param>
    /// <param name="playerChips">Player's available chips</param>
    /// <param name="currentBid">Current table bid</param>
    /// <param name="playerCurrentBet">Player's current bet</param>
    /// <returns>True if raise is valid, false otherwise</returns>
    public bool Raise(int raiseAmount, int playerChips, int currentBid, int playerCurrentBet)
    {
        if (!canAct)
        {
            Debug.LogWarning("PlayerActionHandler: Cannot raise - not player's turn");
            return false;
        }

        // Validation
        if (raiseAmount <= 0)
        {
            Debug.LogWarning("PlayerActionHandler: Raise amount must be positive");
            return false;
        }

        if (raiseAmount > playerChips)
        {
            Debug.LogWarning($"PlayerActionHandler: Insufficient chips. Have {playerChips}, need {raiseAmount}");
            return false;
        }

        int callAmount = currentBid - playerCurrentBet;
        if (raiseAmount < callAmount)
        {
            Debug.LogWarning($"PlayerActionHandler: Raise amount must be at least {callAmount} to call");
            return false;
        }

        // Determine action type
        string actionType = currentBid == 0 ? "bet" : "raise";
        SendAction(actionType, raiseAmount);
        DisableActions();
        return true;
    }

    /// <summary>
    /// Handle all-in action.
    /// </summary>
    /// <param name="playerChips">All player's chips</param>
    public void AllIn(int playerChips)
    {
        if (!canAct)
        {
            Debug.LogWarning("PlayerActionHandler: Cannot all-in - not player's turn");
            return;
        }

        SendAction("all_in", playerChips);
        DisableActions();
    }

    /// <summary>
    /// Send action to server.
    /// </summary>
    private void SendAction(string actionType, int amount)
    {
        try
        {
            NetworkStream gameStream = MyGameManager.Instance.gameServerConnection.stream;
            NetworkHelper.SendPlayerAction(gameStream, actionType, amount);

            Debug.Log($"PlayerActionHandler: Sent {actionType} action with amount {amount}");
            OnActionSent?.Invoke(actionType, amount);
        }
        catch (Exception e)
        {
            Debug.LogError($"PlayerActionHandler: Failed to send action - {e.Message}");
        }
    }

    /// <summary>
    /// Validate bet/raise amount.
    /// </summary>
    /// <param name="amount">Amount to validate</param>
    /// <param name="playerChips">Player's chips</param>
    /// <param name="currentBid">Current table bid</param>
    /// <param name="playerCurrentBet">Player's current bet</param>
    /// <param name="errorMessage">Error message if invalid</param>
    /// <returns>True if valid, false otherwise</returns>
    public bool ValidateBetAmount(int amount, int playerChips, int currentBid, int playerCurrentBet, out string errorMessage)
    {
        errorMessage = "";

        if (amount <= 0)
        {
            errorMessage = "Bet amount must be positive";
            return false;
        }

        if (amount > playerChips)
        {
            errorMessage = $"Insufficient chips. You have {playerChips} chips.";
            return false;
        }

        int callAmount = currentBid - playerCurrentBet;
        if (callAmount > 0 && amount < callAmount)
        {
            errorMessage = $"Bet amount must be at least {callAmount} to call.";
            return false;
        }

        return true;
    }
}
