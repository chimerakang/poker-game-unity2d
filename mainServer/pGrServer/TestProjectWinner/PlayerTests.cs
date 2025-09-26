using NUnit.Framework;
using PokerGameClasses;
using System;
using System.IO;
using System.Net.Sockets;

namespace TestProjectWinner
{
    [TestFixture]
    public class PlayerTests
    {
        private Player player;
        private GameTable gameTable;

        [SetUp]
        public void Setup()
        {
            player = new Player("TestPlayer", PlayerType.Human);
            var owner = new HumanPlayer("Owner", PlayerType.Human);
            gameTable = new GameTable("TestTable", owner);
        }

        [TearDown]
        public void TearDown()
        {
            player?.GameRequestsTcp?.Close();
            player?.MenuRequestsTcp?.Close();
        }

        #region Constructor and Initialization Tests
        [Test]
        public void Constructor_ValidParameters_InitializesPlayerCorrectly()
        {
            // Arrange
            string nick = "TestPlayer";
            PlayerType type = PlayerType.Human;

            // Act
            var testPlayer = new Player(nick, type);

            // Assert
            Assert.AreEqual(nick, testPlayer.Nick);
            Assert.AreEqual(type, testPlayer.Type);
            Assert.AreEqual(0, testPlayer.XP);
            Assert.AreEqual(1000, testPlayer.TokensCount);
            Assert.AreEqual("Newbie", testPlayer.Rank);
            Assert.IsNull(testPlayer.Table);
            Assert.IsFalse(testPlayer.Folded);
            Assert.IsFalse(testPlayer.AllInMade);
            Assert.AreEqual(0, testPlayer.PlayersCurrentBet);
            Assert.AreEqual(0, testPlayer.SeatNr);
            Assert.IsNull(testPlayer.LastMove);
            Assert.IsNotNull(testPlayer.PlayerHand);
            Assert.AreEqual(0, testPlayer.PlayerHand.Cards.Count);
        }

        [Test]
        public void Constructor_NullNick_SetsDefaultNick()
        {
            // Act
            var testPlayer = new Player(null, PlayerType.Human);

            // Assert
            Assert.AreEqual("Player", testPlayer.Nick);
        }

        [Test]
        public void Constructor_BotType_InitializesCorrectly()
        {
            // Act
            var testPlayer = new Player("BotPlayer", PlayerType.Bot);

            // Assert
            Assert.AreEqual("BotPlayer", testPlayer.Nick);
            Assert.AreEqual(PlayerType.Bot, testPlayer.Type);
        }
        #endregion

        #region Nick Change Tests
        [Test]
        public void ChangeNick_ValidNick_ReturnsTrue()
        {
            // Arrange
            string newNick = "NewPlayerName";

            // Act
            bool result = player.ChangeNick(newNick);

            // Assert
            Assert.IsTrue(result);
            Assert.AreEqual(newNick, player.Nick);
        }

        [Test]
        public void ChangeNick_NullNickWhenCurrentNickExists_ReturnsFalse()
        {
            // Arrange
            string originalNick = player.Nick;

            // Act
            bool result = player.ChangeNick(null);

            // Assert
            Assert.IsFalse(result);
            Assert.AreEqual(originalNick, player.Nick);
        }

        [Test]
        public void ChangeNick_NullNickWhenCurrentNickIsNull_SetsDefaultNick()
        {
            // Arrange
            var testPlayer = new Player(null, PlayerType.Human);
            testPlayer.Nick = null; // Force null nick

            // Act
            bool result = testPlayer.ChangeNick(null);

            // Assert
            Assert.IsTrue(result);
            Assert.AreEqual("Player", testPlayer.Nick);
        }
        #endregion

        #region Data Update Tests
        [Test]
        public void UpdateData_ValidData_UpdatesPlayerData()
        {
            // Arrange
            int xp = 500;
            int coins = 2000;
            string login = "testuser@example.com";

            // Act
            player.UpdateData(xp, coins, login);

            // Assert
            Assert.AreEqual(xp, player.XP);
            Assert.AreEqual(coins, player.TokensCount);
            Assert.AreEqual(login, player.Login);
        }
        #endregion

        #region Token and XP Management Tests
        [Test]
        public void BuyTokens_ValidAmount_IncreasesTokenCount()
        {
            // Arrange
            int initialTokens = player.TokensCount;
            int tokensToAdd = 500;

            // Act
            player.BuyTokens(tokensToAdd);

            // Assert
            Assert.AreEqual(initialTokens + tokensToAdd, player.TokensCount);
        }

        [Test]
        public void BuyTokens_ZeroAmount_NoChange()
        {
            // Arrange
            int initialTokens = player.TokensCount;

            // Act
            player.BuyTokens(0);

            // Assert
            Assert.AreEqual(initialTokens, player.TokensCount);
        }

        [Test]
        public void BuyXP_ValidAmount_IncreasesXP()
        {
            // Arrange
            int initialXP = player.XP;
            int xpToAdd = 100;

            // Act
            player.BuyXP(xpToAdd);

            // Assert
            Assert.AreEqual(initialXP + xpToAdd, player.XP);
        }
        #endregion

        #region Move Tests
        [Test]
        public void Fold_WhenCalled_SetsFoldedTrue()
        {
            // Act
            bool result = player.Fold();

            // Assert
            Assert.IsTrue(result);
            Assert.IsTrue(player.Folded);
        }

        [Test]
        public void AllIn_WithSufficientTokens_ExecutesAllInMove()
        {
            // Arrange
            player.Table = gameTable;
            player.TokensCount = 500;
            int initialTableTokens = gameTable.TokensInGame;

            // Act
            bool result = player.AllIn();

            // Assert
            Assert.IsTrue(result);
            Assert.IsTrue(player.AllInMade);
            Assert.AreEqual(0, player.TokensCount);
            Assert.AreEqual(500, player.PlayersCurrentBet);
            Assert.AreEqual(initialTableTokens + 500, gameTable.TokensInGame);
        }

        [Test]
        public void SmallBlindFirstMove_WithSufficientTokens_ExecutesSmallBlind()
        {
            // Arrange
            player.Table = gameTable;
            player.TokensCount = 1000;
            gameTable.Settings = new GameTableSettings { BigBlind = 100 };
            int expectedSmallBlind = 50;

            // Act
            bool result = player.SmallBlindFirstMove();

            // Assert
            Assert.IsTrue(result);
            Assert.AreEqual(1000 - expectedSmallBlind, player.TokensCount);
            Assert.AreEqual(expectedSmallBlind, player.PlayersCurrentBet);
        }

        [Test]
        public void BigBlindFirstMove_WithSufficientTokens_ExecutesBigBlind()
        {
            // Arrange
            player.Table = gameTable;
            player.TokensCount = 1000;
            gameTable.Settings = new GameTableSettings { BigBlind = 100 };

            // Act
            bool result = player.BigBlindFirstMove();

            // Assert
            Assert.IsTrue(result);
            Assert.AreEqual(1000 - 100, player.TokensCount);
            Assert.AreEqual(100, player.PlayersCurrentBet);
        }

        [Test]
        public void SmallBlindFirstMove_InsufficientTokens_ReturnsFalse()
        {
            // Arrange
            player.Table = gameTable;
            player.TokensCount = 25; // Less than small blind of 50
            gameTable.Settings = new GameTableSettings { BigBlind = 100 };

            // Act
            bool result = player.SmallBlindFirstMove();

            // Assert
            Assert.IsFalse(result);
            Assert.AreEqual(25, player.TokensCount); // No change
            Assert.AreEqual(0, player.PlayersCurrentBet); // No bet made
        }

        [Test]
        public void Check_WithMatchingBet_ExecutesCheck()
        {
            // Arrange
            player.Table = gameTable;
            player.TokensCount = 1000;
            player.PlayersCurrentBet = 50;
            gameTable.CurrentBid = 100;

            // Act
            bool result = player.Check();

            // Assert
            Assert.IsTrue(result);
            Assert.AreEqual(950, player.TokensCount); // 1000 - (100-50)
            Assert.AreEqual(100, player.PlayersCurrentBet);
        }

        [Test]
        public void Raise_WithSufficientTokens_ExecutesRaise()
        {
            // Arrange
            player.Table = gameTable;
            player.TokensCount = 1000;
            player.PlayersCurrentBet = 50;
            gameTable.CurrentBid = 100;
            int raiseAmount = 100;

            // Act
            bool result = player.Raise(raiseAmount);

            // Assert
            Assert.IsTrue(result);
            Assert.AreEqual(850, player.TokensCount); // 1000 - (100-50) - 100
            Assert.AreEqual(200, player.PlayersCurrentBet); // 50 + (100-50) + 100
        }

        [Test]
        public void MakeMove_WithoutTable_ReturnsFalse()
        {
            // Arrange
            player.Table = null;

            // Act
            bool result = player.MakeMove();

            // Assert
            Assert.IsFalse(result);
        }
        #endregion

        #region Game State Tests
        [Test]
        public void ResetPlayerGameState_ResetsAllGameProperties()
        {
            // Arrange
            player.PlayerHand.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));
            player.Folded = true;
            player.AllInMade = true;
            player.PlayersCurrentBet = 100;
            player.LastMove = "2";

            // Act
            player.ResetPlayerGameState();

            // Assert
            Assert.AreEqual(0, player.PlayerHand.Cards.Count);
            Assert.IsFalse(player.Folded);
            Assert.IsFalse(player.AllInMade);
            Assert.AreEqual(0, player.PlayersCurrentBet);
            Assert.IsNull(player.LastMove);
        }

        [Test]
        public void MessageGameState_WithCards_IncludesHandInfo()
        {
            // Arrange
            player.PlayerHand.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));
            player.PlayerHand.Cards.Add(new Card(CardSign.Spade, CardValue.King));
            player.TokensCount = 1500;
            player.PlayersCurrentBet = 100;
            player.XP = 250;
            player.SeatNr = 3;
            player.LastMove = "1";

            // Act
            string result = player.MessageGameState(true);

            // Assert
            Assert.IsTrue(result.Contains(":Nick:" + player.Nick));
            Assert.IsTrue(result.Contains(":Hand:"));
            Assert.IsTrue(result.Contains(":Tokens:" + player.TokensCount));
            Assert.IsTrue(result.Contains(":Current bet:" + player.PlayersCurrentBet));
            Assert.IsTrue(result.Contains(":XP: " + player.XP));
            Assert.IsTrue(result.Contains(":SeatNr:" + player.SeatNr));
            Assert.IsTrue(result.Contains(":LastMove:" + player.LastMove));
        }

        [Test]
        public void MessageGameState_WithoutCards_ExcludesHandInfo()
        {
            // Arrange
            player.PlayerHand.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));

            // Act
            string result = player.MessageGameState(false);

            // Assert
            Assert.IsTrue(result.Contains(":Nick:" + player.Nick));
            Assert.IsTrue(result.Contains(":Hand:"));
            Assert.IsFalse(result.Contains("Ace"));
        }
        #endregion

        #region ToString Tests
        [Test]
        public void ToString_ReturnsFormattedPlayerInfo()
        {
            // Arrange
            player.Nick = "TestPlayer";
            player.Type = PlayerType.Human;
            player.Rank = "Expert";
            player.XP = 500;
            player.TokensCount = 2000;
            player.Table = gameTable;

            // Act
            string result = player.ToString();

            // Assert
            Assert.IsTrue(result.Contains("TestPlayer"));
            Assert.IsTrue(result.Contains("Human"));
            Assert.IsTrue(result.Contains("Expert"));
            Assert.IsTrue(result.Contains("500 XP"));
            Assert.IsTrue(result.Contains("2000 Tokens"));
            Assert.IsTrue(result.Contains(gameTable.Name));
        }

        [Test]
        public void ToString_WithoutTable_ShowsNoTable()
        {
            // Arrange
            player.Table = null;

            // Act
            string result = player.ToString();

            // Assert
            Assert.IsTrue(result.Contains("No table"));
        }
        #endregion

        #region Edge Cases and Error Handling
        [Test]
        public void SpendSomeMoneyOnHazard_InsufficientFunds_ReturnsFalse()
        {
            // Arrange
            player.TokensCount = 50;
            player.Table = gameTable;

            // Use reflection to test private method through public interface
            // We'll test through Check which calls SpendSomeMoneyOnHazard
            gameTable.CurrentBid = 100;
            player.PlayersCurrentBet = 0;

            // Act
            bool result = player.Check(); // This will need 100 tokens but player only has 50

            // Assert
            Assert.IsFalse(result);
            Assert.AreEqual(50, player.TokensCount); // Should remain unchanged
        }

        [Test]
        public void AllIn_WithZeroTokens_StillExecutes()
        {
            // Arrange
            player.Table = gameTable;
            player.TokensCount = 0;

            // Act
            bool result = player.AllIn();

            // Assert
            Assert.IsTrue(result);
            Assert.IsTrue(player.AllInMade);
            Assert.AreEqual(0, player.TokensCount);
            Assert.AreEqual(0, player.PlayersCurrentBet);
        }

        [Test]
        public void PlayerGameState_ReturnsCorrectFormat()
        {
            // Arrange
            player.Nick = "TestPlayer";
            player.PlayerHand.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));
            player.TokensCount = 1500;
            player.PlayersCurrentBet = 100;
            player.XP = 250;

            // Act
            string result = player.PlayerGameState();

            // Assert
            Assert.IsTrue(result.StartsWith("Player's 'TestPlayer' game state:"));
            Assert.IsTrue(result.Contains("Hand:"));
            Assert.IsTrue(result.Contains("Tokens: 1500"));
            Assert.IsTrue(result.Contains("Current bet: 100"));
            Assert.IsTrue(result.Contains("XP: 250"));
        }
        #endregion

        #region Property Tests
        [Test]
        public void Properties_SetAndGet_WorkCorrectly()
        {
            // Test all public properties
            player.Token = "test-token";
            player.Login = "test@example.com";
            player.Rank = "Professional";
            player.SeatNr = 5;

            Assert.AreEqual("test-token", player.Token);
            Assert.AreEqual("test@example.com", player.Login);
            Assert.AreEqual("Professional", player.Rank);
            Assert.AreEqual(5, player.SeatNr);
        }

        [Test]
        public void Table_Assignment_WorksCorrectly()
        {
            // Act
            player.Table = gameTable;

            // Assert
            Assert.AreEqual(gameTable, player.Table);
            Assert.AreEqual(gameTable.Name, player.Table.Name);
        }
        #endregion
    }
}