using System;
using System.Collections.Generic;
using UnityEngine;

/// <summary>
/// Manages game state and logic for poker game.
/// Handles game phases, player turns, and game flow.
/// </summary>
public class GameStateManager : MonoBehaviour
{
    // Events
    public event Action<bool> OnGameActiveChanged;
    public event Action<string> OnPhaseChanged;
    public event Action<int> OnRoundChanged;
    public event Action<bool> OnShowdownPhaseChanged;
    public event Action<bool> OnGamePausedChanged;

    // State
    private bool isGameActive = false;
    private bool isShowdownPhase = false;
    private bool isGamePaused = false;
    private int currentRound = -1;
    private string currentPhase = "";
    private string currentPlayerTurn = "";

    // Properties
    public bool IsGameActive => isGameActive;
    public bool IsShowdownPhase => isShowdownPhase;
    public bool IsGamePaused => isGamePaused;
    public int CurrentRound => currentRound;
    public string CurrentPhase => currentPhase;
    public string CurrentPlayerTurn => currentPlayerTurn;

    /// <summary>
    /// Start a new game.
    /// </summary>
    public void StartGame()
    {
        isGameActive = true;
        isShowdownPhase = false;
        Debug.Log("GameStateManager: Game started");
        OnGameActiveChanged?.Invoke(true);
        OnShowdownPhaseChanged?.Invoke(false);
    }

    /// <summary>
    /// End the current game.
    /// </summary>
    public void EndGame()
    {
        isGameActive = false;
        isShowdownPhase = false;
        Debug.Log("GameStateManager: Game ended");
        OnGameActiveChanged?.Invoke(false);
        OnShowdownPhaseChanged?.Invoke(false);
    }

    /// <summary>
    /// Set the current game phase (pre-flop, flop, turn, river, showdown).
    /// </summary>
    public void SetPhase(string phase)
    {
        currentPhase = phase;
        Debug.Log($"GameStateManager: Phase changed to {phase}");
        OnPhaseChanged?.Invoke(phase);
    }

    /// <summary>
    /// Set the current round number.
    /// </summary>
    public void SetRound(int round)
    {
        currentRound = round;
        Debug.Log($"GameStateManager: Round changed to {round}");
        OnRoundChanged?.Invoke(round);
    }

    /// <summary>
    /// Enable showdown phase - all cards can now be revealed.
    /// </summary>
    public void EnableShowdown()
    {
        isShowdownPhase = true;
        Debug.Log("GameStateManager: Showdown phase enabled");
        OnShowdownPhaseChanged?.Invoke(true);
    }

    /// <summary>
    /// Disable showdown phase - hide opponent cards.
    /// </summary>
    public void DisableShowdown()
    {
        isShowdownPhase = false;
        Debug.Log("GameStateManager: Showdown phase disabled");
        OnShowdownPhaseChanged?.Invoke(false);
    }

    /// <summary>
    /// Set whose turn it is.
    /// </summary>
    public void SetPlayerTurn(string playerNick)
    {
        currentPlayerTurn = playerNick;
        Debug.Log($"GameStateManager: Current turn - {playerNick}");
    }

    /// <summary>
    /// Check if it's a specific player's turn.
    /// </summary>
    public bool IsPlayerTurn(string playerNick)
    {
        return currentPlayerTurn == playerNick;
    }

    /// <summary>
    /// Pause the game (e.g., during reconnection).
    /// </summary>
    public void PauseGame()
    {
        isGamePaused = true;
        Debug.Log("GameStateManager: Game paused");
        OnGamePausedChanged?.Invoke(true);
    }

    /// <summary>
    /// Resume the game after pause.
    /// </summary>
    public void ResumeGame()
    {
        isGamePaused = false;
        Debug.Log("GameStateManager: Game resumed");
        OnGamePausedChanged?.Invoke(false);
    }

    /// <summary>
    /// Reset all game state.
    /// </summary>
    public void ResetState()
    {
        isGameActive = false;
        isShowdownPhase = false;
        isGamePaused = false;
        currentRound = -1;
        currentPhase = "";
        currentPlayerTurn = "";
        Debug.Log("GameStateManager: State reset");
    }
}
