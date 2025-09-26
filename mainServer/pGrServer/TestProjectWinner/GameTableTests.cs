using NUnit.Framework;
using PokerGameClasses;
using System.Linq;

namespace TestProjectWinner
{
    [TestFixture]
    public class GameTableTests
    {
        private GameTable gameTable;
        private HumanPlayer owner;
        private Player player1, player2, player3;

        [SetUp]
        public void Setup()
        {
            owner = new HumanPlayer("Owner", PlayerType.Human);
            gameTable = new GameTable("TestTable", owner);

            player1 = new Player("Player1", PlayerType.Human);
            player2 = new Player("Player2", PlayerType.Human);
            player3 = new Player("Player3", PlayerType.Human);
        }

        #region Constructor Tests
        [Test]
        public void Constructor_ValidParameters_InitializesCorrectly()
        {
            // Arrange
            string tableName = "TestTable";
            var owner = new HumanPlayer("Owner", PlayerType.Human);

            // Act
            var table = new GameTable(tableName, owner);

            // Assert
            Assert.AreEqual(tableName, table.Name);
            Assert.AreEqual(owner, table.Owner);
            Assert.IsNotNull(table.Players);
            Assert.AreEqual(1, table.Players.Count); // Owner should be added
            Assert.AreEqual(owner, table.Players[0]);
            Assert.IsFalse(table.isGameActive);
            Assert.AreEqual(0, table.TokensInGame);
            Assert.AreEqual(0, table.CurrentBid);
            Assert.IsNotNull(table.shownHelpingCards);
            Assert.AreEqual(0, table.shownHelpingCards.Cards.Count);
            Assert.IsNotNull(table.Settings);
        }

        [Test]
        public void Constructor_OwnerIsAutomaticallyAdded()
        {
            // Act
            var table = new GameTable("TestTable", owner);

            // Assert
            Assert.Contains(owner, table.Players);
            Assert.AreEqual(owner.Table, table);
        }
        #endregion

        #region Player Management Tests
        [Test]
        public void AddPlayer_NewPlayer_AddsSuccessfully()
        {
            // Arrange
            int initialPlayerCount = gameTable.Players.Count;

            // Act
            gameTable.Players.Add(player1);
            player1.Table = gameTable;

            // Assert
            Assert.AreEqual(initialPlayerCount + 1, gameTable.Players.Count);
            Assert.Contains(player1, gameTable.Players);
            Assert.AreEqual(gameTable, player1.Table);
        }

        [Test]
        public void SortPlayersBySeats_MultiplePlayersWithSeats_SortsCorrectly()
        {
            // Arrange
            gameTable.Players.Add(player1);
            gameTable.Players.Add(player2);
            gameTable.Players.Add(player3);

            // Set seat numbers out of order
            owner.SeatNr = 3;
            player1.SeatNr = 1;
            player2.SeatNr = 4;
            player3.SeatNr = 2;

            // Act
            gameTable.SortPlayersBySeats();

            // Assert
            Assert.AreEqual(player1, gameTable.Players[0]); // Seat 1
            Assert.AreEqual(player3, gameTable.Players[1]); // Seat 2
            Assert.AreEqual(owner, gameTable.Players[2]);   // Seat 3
            Assert.AreEqual(player2, gameTable.Players[3]); // Seat 4
        }

        [Test]
        public void SortPlayersBySeats_SameSeats_MaintainsStableOrder()
        {
            // Arrange
            gameTable.Players.Add(player1);
            gameTable.Players.Add(player2);

            // All players have same seat number
            owner.SeatNr = 1;
            player1.SeatNr = 1;
            player2.SeatNr = 1;

            var originalOrder = gameTable.Players.ToList();

            // Act
            gameTable.SortPlayersBySeats();

            // Assert
            // Should maintain original order when seat numbers are equal
            for (int i = 0; i < originalOrder.Count; i++)
            {
                Assert.AreEqual(originalOrder[i], gameTable.Players[i]);
            }
        }
        #endregion

        #region Game State Tests
        [Test]
        public void ResetGameState_ResetsAllGameProperties()
        {
            // Arrange
            gameTable.TokensInGame = 500;
            gameTable.CurrentBid = 100;
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));
            gameTable.isGameActive = true;

            // Act
            gameTable.ResetGameState();

            // Assert
            Assert.AreEqual(0, gameTable.TokensInGame);
            Assert.AreEqual(0, gameTable.CurrentBid);
            Assert.AreEqual(0, gameTable.shownHelpingCards.Cards.Count);
            // Note: isGameActive is not reset by ResetGameState method
        }

        [Test]
        public void MessageGameState_ReturnsCorrectFormat()
        {
            // Arrange
            gameTable.TokensInGame = 500;
            gameTable.CurrentBid = 100;
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Spade, CardValue.King));

            // Act
            string result = gameTable.MessageGameState();

            // Assert
            Assert.IsTrue(result.Contains("TableName:" + gameTable.Name));
            Assert.IsTrue(result.Contains("TokensInGame:" + gameTable.TokensInGame));
            Assert.IsTrue(result.Contains("CurrentBid:" + gameTable.CurrentBid));
            Assert.IsTrue(result.Contains("HelpingCards:"));
            Assert.IsTrue(result.Contains("Ace"));
            Assert.IsTrue(result.Contains("King"));
        }

        [Test]
        public void MessageGameState_EmptyHelpingCards_HandlesCorrectly()
        {
            // Arrange - no helping cards

            // Act
            string result = gameTable.MessageGameState();

            // Assert
            Assert.IsTrue(result.Contains("TableName:" + gameTable.Name));
            Assert.IsTrue(result.Contains("HelpingCards:"));
        }
        #endregion

        #region Game Settings Tests
        [Test]
        public void Settings_DefaultInitialization()
        {
            // Assert
            Assert.IsNotNull(gameTable.Settings);
            Assert.IsInstanceOf<GameTableSettings>(gameTable.Settings);
        }

        [Test]
        public void Settings_CanBeModified()
        {
            // Arrange
            var newSettings = new GameTableSettings
            {
                BigBlind = 200,
                // Add other settings properties as needed
            };

            // Act
            gameTable.Settings = newSettings;

            // Assert
            Assert.AreEqual(newSettings, gameTable.Settings);
            Assert.AreEqual(200, gameTable.Settings.BigBlind);
        }
        #endregion

        #region Token Management Tests
        [Test]
        public void TokensInGame_Accumulation_WorksCorrectly()
        {
            // Arrange
            int initialTokens = gameTable.TokensInGame;
            int addedTokens = 250;

            // Act
            gameTable.TokensInGame += addedTokens;

            // Assert
            Assert.AreEqual(initialTokens + addedTokens, gameTable.TokensInGame);
        }

        [Test]
        public void CurrentBid_Updates_WorkCorrectly()
        {
            // Arrange
            int newBid = 150;

            // Act
            gameTable.CurrentBid = newBid;

            // Assert
            Assert.AreEqual(newBid, gameTable.CurrentBid);
        }
        #endregion

        #region Helping Cards Tests
        [Test]
        public void ShownHelpingCards_AddCards_WorksCorrectly()
        {
            // Arrange
            var card1 = new Card(CardSign.Heart, CardValue.Ace);
            var card2 = new Card(CardSign.Spade, CardValue.King);

            // Act
            gameTable.shownHelpingCards.Cards.Add(card1);
            gameTable.shownHelpingCards.Cards.Add(card2);

            // Assert
            Assert.AreEqual(2, gameTable.shownHelpingCards.Cards.Count);
            Assert.Contains(card1, gameTable.shownHelpingCards.Cards);
            Assert.Contains(card2, gameTable.shownHelpingCards.Cards);
        }

        [Test]
        public void ShownHelpingCards_ClearCards_WorksCorrectly()
        {
            // Arrange
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Spade, CardValue.King));

            // Act
            gameTable.shownHelpingCards.Cards.Clear();

            // Assert
            Assert.AreEqual(0, gameTable.shownHelpingCards.Cards.Count);
        }
        #endregion

        #region Game Activity Tests
        [Test]
        public void IsGameActive_SetAndGet_WorksCorrectly()
        {
            // Arrange
            Assert.IsFalse(gameTable.isGameActive); // Default should be false

            // Act
            gameTable.isGameActive = true;

            // Assert
            Assert.IsTrue(gameTable.isGameActive);

            // Act
            gameTable.isGameActive = false;

            // Assert
            Assert.IsFalse(gameTable.isGameActive);
        }
        #endregion

        #region Complex Scenarios Tests
        [Test]
        public void CompleteGameScenario_SetupAndReset_WorksCorrectly()
        {
            // Arrange - Setup a complete game scenario
            gameTable.Players.Add(player1);
            gameTable.Players.Add(player2);

            player1.Table = gameTable;
            player2.Table = gameTable;

            owner.SeatNr = 1;
            player1.SeatNr = 2;
            player2.SeatNr = 3;

            gameTable.isGameActive = true;
            gameTable.TokensInGame = 500;
            gameTable.CurrentBid = 100;
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Spade, CardValue.King));
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Club, CardValue.Queen));

            // Act - Sort players and reset game
            gameTable.SortPlayersBySeats();
            string gameStateMessage = gameTable.MessageGameState();
            gameTable.ResetGameState();

            // Assert - Verify sorted order
            Assert.AreEqual(owner, gameTable.Players[0]);    // Seat 1
            Assert.AreEqual(player1, gameTable.Players[1]);  // Seat 2
            Assert.AreEqual(player2, gameTable.Players[2]);  // Seat 3

            // Assert - Verify game state message contains expected data
            Assert.IsTrue(gameStateMessage.Contains("TestTable"));
            Assert.IsTrue(gameStateMessage.Contains("500"));
            Assert.IsTrue(gameStateMessage.Contains("100"));
            Assert.IsTrue(gameStateMessage.Contains("Ace"));

            // Assert - Verify reset worked
            Assert.AreEqual(0, gameTable.TokensInGame);
            Assert.AreEqual(0, gameTable.CurrentBid);
            Assert.AreEqual(0, gameTable.shownHelpingCards.Cards.Count);
        }

        [Test]
        public void MultiplePlayersWithComplexSeating_SortsCorrectly()
        {
            // Arrange - Create more players
            var player4 = new Player("Player4", PlayerType.Human);
            var player5 = new Player("Player5", PlayerType.Human);

            gameTable.Players.Add(player1);
            gameTable.Players.Add(player2);
            gameTable.Players.Add(player3);
            gameTable.Players.Add(player4);
            gameTable.Players.Add(player5);

            // Set seats in random order
            owner.SeatNr = 5;
            player1.SeatNr = 2;
            player2.SeatNr = 1;
            player3.SeatNr = 4;
            player4.SeatNr = 3;
            player5.SeatNr = 6;

            // Act
            gameTable.SortPlayersBySeats();

            // Assert - Should be sorted by seat number
            Assert.AreEqual(player2, gameTable.Players[0]);  // Seat 1
            Assert.AreEqual(player1, gameTable.Players[1]);  // Seat 2
            Assert.AreEqual(player4, gameTable.Players[2]);  // Seat 3
            Assert.AreEqual(player3, gameTable.Players[3]);  // Seat 4
            Assert.AreEqual(owner, gameTable.Players[4]);    // Seat 5
            Assert.AreEqual(player5, gameTable.Players[5]);  // Seat 6
        }

        [Test]
        public void GameTable_WithBotPlayers_HandlesCorrectly()
        {
            // Arrange
            var botPlayer1 = new Player("Bot1", PlayerType.Bot);
            var botPlayer2 = new Player("Bot2", PlayerType.Bot);

            gameTable.Players.Add(botPlayer1);
            gameTable.Players.Add(botPlayer2);

            botPlayer1.Table = gameTable;
            botPlayer2.Table = gameTable;
            botPlayer1.SeatNr = 1;
            botPlayer2.SeatNr = 2;
            owner.SeatNr = 3;

            // Act
            gameTable.SortPlayersBySeats();
            string gameState = gameTable.MessageGameState();

            // Assert
            Assert.AreEqual(3, gameTable.Players.Count);
            Assert.AreEqual(botPlayer1, gameTable.Players[0]);
            Assert.AreEqual(botPlayer2, gameTable.Players[1]);
            Assert.AreEqual(owner, gameTable.Players[2]);
            Assert.IsTrue(gameState.Contains("TestTable"));
        }
        #endregion

        #region Edge Cases
        [Test]
        public void SortPlayersBySeats_EmptyPlayersList_DoesNotThrow()
        {
            // Arrange - Remove all players including owner
            gameTable.Players.Clear();

            // Act & Assert - Should not throw exception
            Assert.DoesNotThrow(() => gameTable.SortPlayersBySeats());
        }

        [Test]
        public void MessageGameState_WithLongTableName_HandlesCorrectly()
        {
            // Arrange
            var longNameTable = new GameTable("ThisIsAVeryLongTableNameThatShouldBeHandledCorrectly", owner);

            // Act
            string result = longNameTable.MessageGameState();

            // Assert
            Assert.IsTrue(result.Contains("ThisIsAVeryLongTableNameThatShouldBeHandledCorrectly"));
        }

        [Test]
        public void ResetGameState_MultipleResets_WorksConsistently()
        {
            // Arrange
            gameTable.TokensInGame = 1000;
            gameTable.CurrentBid = 200;
            gameTable.shownHelpingCards.Cards.Add(new Card(CardSign.Heart, CardValue.Ace));

            // Act - Multiple resets
            gameTable.ResetGameState();
            gameTable.ResetGameState();
            gameTable.ResetGameState();

            // Assert - Should still be reset after multiple calls
            Assert.AreEqual(0, gameTable.TokensInGame);
            Assert.AreEqual(0, gameTable.CurrentBid);
            Assert.AreEqual(0, gameTable.shownHelpingCards.Cards.Count);
        }
        #endregion
    }
}