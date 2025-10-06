using System;
using System.Collections.Generic;
using UnityEngine;
using UnityEngine.UI;

/// <summary>
/// Manages all UI updates for the poker game table.
/// Handles player info display, card display, chip display, etc.
/// </summary>
public class UIController : MonoBehaviour
{
    [Header("Main Player Info")]
    public Text InfoMainPlayerName;
    public Text InfoMainPlayerChips;
    public Text InfoMainPlayerBid;

    [Header("Table Info")]
    public Text PotText;
    public Text CurrentBidText;
    public Text RoundText;

    [Header("References")]
    private GameObject[] Players;
    private GameObject[] CardsObject;

    /// <summary>
    /// Initialize UI controller with player and card game objects.
    /// </summary>
    public void Initialize(GameObject[] players, GameObject[] cards)
    {
        Players = players;
        CardsObject = cards;
    }

    /// <summary>
    /// Update main player information display.
    /// </summary>
    public void UpdateMainPlayerInfo(string nick, int chips, int currentBet)
    {
        if (InfoMainPlayerName != null)
            InfoMainPlayerName.text = nick;

        if (InfoMainPlayerChips != null)
            InfoMainPlayerChips.text = chips + " $";

        if (InfoMainPlayerBid != null)
            InfoMainPlayerBid.text = "Bet\n" + currentBet + " $";
    }

    /// <summary>
    /// Update player information at specific seat.
    /// </summary>
    public void UpdatePlayerInfo(int seat, string nick, int chips, int currentBet)
    {
        if (Players == null || seat < 0 || seat >= Players.Length)
            return;

        GameObject player = Players[seat];
        if (player == null) return;

        // Show player
        player.SetActive(true);

        // Update nick
        Text nickText = player.transform.Find("Nick")?.GetComponent<Text>();
        if (nickText != null)
            nickText.text = nick;

        // Update chips
        Text chipsText = player.transform.Find("Tokens")?.GetComponent<Text>();
        if (chipsText != null)
            chipsText.text = chips + " $";

        // Update bet
        Text betText = player.transform.Find("Bet/BetText")?.GetComponent<Text>();
        if (betText != null)
            betText.text = currentBet + " $";
    }

    /// <summary>
    /// Hide player at specific seat.
    /// </summary>
    public void HidePlayer(int seat)
    {
        if (Players == null || seat < 0 || seat >= Players.Length)
            return;

        if (Players[seat] != null)
            Players[seat].SetActive(false);
    }

    /// <summary>
    /// Hide all players.
    /// </summary>
    public void HideAllPlayers()
    {
        if (Players == null) return;

        foreach (GameObject player in Players)
        {
            if (player != null)
                player.SetActive(false);
        }
    }

    /// <summary>
    /// Update table pot amount.
    /// </summary>
    public void UpdatePot(int potAmount)
    {
        if (PotText != null)
            PotText.text = "Pot: " + potAmount + " $";
    }

    /// <summary>
    /// Update current bid amount.
    /// </summary>
    public void UpdateCurrentBid(int bidAmount)
    {
        if (CurrentBidText != null)
            CurrentBidText.text = "Current Bid: " + bidAmount + " $";
    }

    /// <summary>
    /// Update round number display.
    /// </summary>
    public void UpdateRound(int round)
    {
        if (RoundText != null)
            RoundText.text = "Round: " + round;
    }

    /// <summary>
    /// Show cards for a player at specific seat.
    /// </summary>
    /// <param name="seat">Seat number (0-7)</param>
    /// <param name="cards">Cards to show, or null to show card backs</param>
    public void ShowPlayerCards(int seat, CardsCollection cards)
    {
        if (CardsObject == null || seat < 0 || seat >= Players.Length)
            return;

        // Calculate card indices for this seat (2 cards per player)
        int cardIndex1 = seat * 2;
        int cardIndex2 = seat * 2 + 1;

        if (cardIndex1 >= CardsObject.Length || cardIndex2 >= CardsObject.Length)
            return;

        GameObject card1 = CardsObject[cardIndex1];
        GameObject card2 = CardsObject[cardIndex2];

        if (cards == null || cards.Count < 2)
        {
            // Show card backs
            SetCardBack(card1);
            SetCardBack(card2);
        }
        else
        {
            // Show actual cards
            SetCard(card1, cards.GetCard(0));
            SetCard(card2, cards.GetCard(1));
        }
    }

    /// <summary>
    /// Set card to show its back.
    /// </summary>
    private void SetCardBack(GameObject cardObject)
    {
        if (cardObject == null) return;

        SpriteRenderer sprite = cardObject.GetComponent<SpriteRenderer>();
        if (sprite != null)
        {
            // Load card back sprite
            sprite.sprite = Resources.Load<Sprite>("Sprites/Cards/card_back");
        }
    }

    /// <summary>
    /// Set card to show specific card face.
    /// </summary>
    private void SetCard(GameObject cardObject, Card card)
    {
        if (cardObject == null || card == null) return;

        SpriteRenderer sprite = cardObject.GetComponent<SpriteRenderer>();
        if (sprite != null)
        {
            string spritePath = $"Sprites/Cards/{card.Suit}_{card.Value}";
            sprite.sprite = Resources.Load<Sprite>(spritePath);
        }
    }

    /// <summary>
    /// Show table community cards.
    /// </summary>
    public void ShowTableCards(CardsCollection cards)
    {
        if (cards == null || CardsObject == null) return;

        // Table cards are after player cards (8 players * 2 cards = 16)
        int tableCardStartIndex = 16;

        for (int i = 0; i < cards.Count && i < 5; i++)
        {
            int cardIndex = tableCardStartIndex + i;
            if (cardIndex < CardsObject.Length)
            {
                SetCard(CardsObject[cardIndex], cards.GetCard(i));
            }
        }
    }

    /// <summary>
    /// Hide all table cards.
    /// </summary>
    public void HideTableCards()
    {
        if (CardsObject == null) return;

        int tableCardStartIndex = 16;

        for (int i = 0; i < 5; i++)
        {
            int cardIndex = tableCardStartIndex + i;
            if (cardIndex < CardsObject.Length && CardsObject[cardIndex] != null)
            {
                CardsObject[cardIndex].SetActive(false);
            }
        }
    }
}
