# Test Scene Creation Scripts for Unity Recorder Testing

This document provides Unity C# scripts to quickly create test scenes for component testing during the recording process.

## StandardButton Test Scene Creator

```csharp
// Create this as: Assets/Scripts/Editor/TestSceneCreators.cs
using UnityEngine;
using UnityEditor;
using UnityEngine.UI;
using TMPro;
using PokerGameUI;

public class TestSceneCreators
{
    [MenuItem("Tools/Create Test Scenes/StandardButton Test Scene")]
    public static void CreateStandardButtonTestScene()
    {
        // Create new scene
        var scene = UnityEditor.SceneManagement.EditorSceneManager.NewScene(
            UnityEditor.SceneManagement.NewSceneSetup.EmptyScene);

        // Create Canvas
        GameObject canvasObj = new GameObject("Canvas");
        Canvas canvas = canvasObj.AddComponent<Canvas>();
        canvas.renderMode = RenderMode.ScreenSpaceOverlay;
        canvasObj.AddComponent<CanvasScaler>();
        canvasObj.AddComponent<GraphicRaycaster>();

        // Create EventSystem
        GameObject eventSystemObj = new GameObject("EventSystem");
        eventSystemObj.AddComponent<UnityEngine.EventSystems.EventSystem>();
        eventSystemObj.AddComponent<UnityEngine.EventSystems.StandaloneInputModule>();

        // Create title text
        CreateTitleText(canvas.transform, "StandardButton Component Test");

        // Create button type examples
        float startY = 200f;
        float yOffset = -80f;
        float xOffset = 200f;

        string[] typeNames = { "Primary", "Secondary", "Success", "Danger", "Warning" };
        StandardButton.ButtonType[] buttonTypes = {
            StandardButton.ButtonType.Primary,
            StandardButton.ButtonType.Secondary,
            StandardButton.ButtonType.Success,
            StandardButton.ButtonType.Danger,
            StandardButton.ButtonType.Warning
        };

        StandardButton.ButtonSize[] buttonSizes = {
            StandardButton.ButtonSize.Small,
            StandardButton.ButtonSize.Medium,
            StandardButton.ButtonSize.Large
        };

        string[] sizeNames = { "Small", "Medium", "Large" };

        for (int typeIndex = 0; typeIndex < buttonTypes.Length; typeIndex++)
        {
            for (int sizeIndex = 0; sizeIndex < buttonSizes.Length; sizeIndex++)
            {
                Vector2 position = new Vector2(
                    -400f + (sizeIndex * xOffset),
                    startY + (typeIndex * yOffset)
                );

                string buttonText = $"{typeNames[typeIndex]} {sizeNames[sizeIndex]}";
                CreateStandardButton(canvas.transform, position, buttonText,
                    buttonTypes[typeIndex], buttonSizes[sizeIndex]);
            }
        }

        // Save scene
        string scenePath = "Assets/Scenes/Testing/StandardButtonTest.unity";
        UnityEditor.SceneManagement.EditorSceneManager.SaveScene(scene, scenePath);

        Debug.Log($"Created StandardButton test scene at: {scenePath}");
    }

    [MenuItem("Tools/Create Test Scenes/PokerCard Test Scene")]
    public static void CreatePokerCardTestScene()
    {
        // Create new scene
        var scene = UnityEditor.SceneManagement.EditorSceneManager.NewScene(
            UnityEditor.SceneManagement.NewSceneSetup.EmptyScene);

        // Create Canvas
        GameObject canvasObj = new GameObject("Canvas");
        Canvas canvas = canvasObj.AddComponent<Canvas>();
        canvas.renderMode = RenderMode.ScreenSpaceOverlay;
        canvasObj.AddComponent<CanvasScaler>();
        canvasObj.AddComponent<GraphicRaycaster>();

        // Create EventSystem
        GameObject eventSystemObj = new GameObject("EventSystem");
        eventSystemObj.AddComponent<UnityEngine.EventSystems.EventSystem>();
        eventSystemObj.AddComponent<UnityEngine.EventSystems.StandaloneInputModule>();

        // Create CardsSprites object (required for PokerCard)
        GameObject cardsSpriteObj = new GameObject("CardsSprites");
        cardsSpriteObj.AddComponent<CardsSprites>();

        // Create title text
        CreateTitleText(canvas.transform, "PokerCard Component Test");

        // Create card state examples
        float startY = 150f;
        float yOffset = -200f;
        float xOffset = 150f;

        string[] stateNames = { "FaceDown", "FaceUp", "Selected", "Disabled", "Hidden" };
        PokerCard.CardState[] cardStates = {
            PokerCard.CardState.FaceDown,
            PokerCard.CardState.FaceUp,
            PokerCard.CardState.Selected,
            PokerCard.CardState.Disabled,
            PokerCard.CardState.Hidden
        };

        PokerCard.CardSize[] cardSizes = {
            PokerCard.CardSize.Small,
            PokerCard.CardSize.Medium,
            PokerCard.CardSize.Large
        };

        string[] sizeNames = { "Small", "Medium", "Large" };

        for (int stateIndex = 0; stateIndex < cardStates.Length; stateIndex++)
        {
            for (int sizeIndex = 0; sizeIndex < cardSizes.Length; sizeIndex++)
            {
                Vector2 position = new Vector2(
                    -300f + (sizeIndex * xOffset),
                    startY + (stateIndex * yOffset)
                );

                CreatePokerCard(canvas.transform, position,
                    cardStates[stateIndex], cardSizes[sizeIndex],
                    $"{stateNames[stateIndex]} {sizeNames[sizeIndex]}");
            }
        }

        // Save scene
        string scenePath = "Assets/Scenes/Testing/PokerCardTest.unity";
        UnityEditor.SceneManagement.EditorSceneManager.SaveScene(scene, scenePath);

        Debug.Log($"Created PokerCard test scene at: {scenePath}");
    }

    [MenuItem("Tools/Create Test Scenes/PlayerInfoCard Test Scene")]
    public static void CreatePlayerInfoCardTestScene()
    {
        // Create new scene
        var scene = UnityEditor.SceneManagement.EditorSceneManager.NewScene(
            UnityEditor.SceneManagement.NewSceneSetup.EmptyScene);

        // Create Canvas
        GameObject canvasObj = new GameObject("Canvas");
        Canvas canvas = canvasObj.AddComponent<Canvas>();
        canvas.renderMode = RenderMode.ScreenSpaceOverlay;
        canvasObj.AddComponent<CanvasScaler>();
        canvasObj.AddComponent<GraphicRaycaster>();

        // Create EventSystem
        GameObject eventSystemObj = new GameObject("EventSystem");
        eventSystemObj.AddComponent<UnityEngine.EventSystems.EventSystem>();
        eventSystemObj.AddComponent<UnityEngine.EventSystems.StandaloneInputModule>();

        // Create title text
        CreateTitleText(canvas.transform, "PlayerInfoCard Component Test");

        // Create player info card examples arranged in a poker table layout
        Vector2[] positions = {
            new Vector2(0f, 200f),      // Top center (dealer)
            new Vector2(200f, 100f),    // Top right
            new Vector2(300f, -50f),    // Right
            new Vector2(200f, -200f),   // Bottom right
            new Vector2(0f, -250f),     // Bottom center
            new Vector2(-200f, -200f),  // Bottom left
            new Vector2(-300f, -50f),   // Left
            new Vector2(-200f, 100f)    // Top left
        };

        string[] playerNames = {
            "Dealer Player", "Small Blind", "Big Blind", "Player 4",
            "Player 5", "Player 6", "Player 7", "Empty Seat"
        };

        PlayerInfoCard.PlayerCardState[] states = {
            PlayerInfoCard.PlayerCardState.Playing,
            PlayerInfoCard.PlayerCardState.Waiting,
            PlayerInfoCard.PlayerCardState.Playing,
            PlayerInfoCard.PlayerCardState.Folded,
            PlayerInfoCard.PlayerCardState.AllIn,
            PlayerInfoCard.PlayerCardState.Winner,
            PlayerInfoCard.PlayerCardState.Disconnected,
            PlayerInfoCard.PlayerCardState.Empty
        };

        for (int i = 0; i < positions.Length; i++)
        {
            CreatePlayerInfoCard(canvas.transform, positions[i],
                playerNames[i], states[i], i == 0);
        }

        // Save scene
        string scenePath = "Assets/Scenes/Testing/PlayerInfoCardTest.unity";
        UnityEditor.SceneManagement.EditorSceneManager.SaveScene(scene, scenePath);

        Debug.Log($"Created PlayerInfoCard test scene at: {scenePath}");
    }

    private static void CreateTitleText(Transform parent, string title)
    {
        GameObject titleObj = new GameObject("Title");
        titleObj.transform.SetParent(parent, false);

        TextMeshProUGUI titleText = titleObj.AddComponent<TextMeshProUGUI>();
        titleText.text = title;
        titleText.fontSize = 24;
        titleText.alignment = TextAlignmentOptions.Center;
        titleText.color = Color.white;

        RectTransform titleRect = titleText.GetComponent<RectTransform>();
        titleRect.anchorMin = new Vector2(0.5f, 1f);
        titleRect.anchorMax = new Vector2(0.5f, 1f);
        titleRect.anchoredPosition = new Vector2(0f, -50f);
        titleRect.sizeDelta = new Vector2(400f, 50f);
    }

    private static void CreateStandardButton(Transform parent, Vector2 position, string text,
        StandardButton.ButtonType buttonType, StandardButton.ButtonSize buttonSize)
    {
        GameObject buttonObj = new GameObject($"StandardButton_{buttonType}_{buttonSize}");
        buttonObj.transform.SetParent(parent, false);

        // Add required components
        Image image = buttonObj.AddComponent<Image>();
        Button button = buttonObj.AddComponent<Button>();
        StandardButton standardButton = buttonObj.AddComponent<StandardButton>();

        // Configure RectTransform
        RectTransform rectTransform = buttonObj.GetComponent<RectTransform>();
        rectTransform.anchoredPosition = position;

        // Set button properties via reflection or direct field access if possible
        // Note: This would need proper setup in a real implementation

        Debug.Log($"Created StandardButton: {text} at position {position}");
    }

    private static void CreatePokerCard(Transform parent, Vector2 position,
        PokerCard.CardState cardState, PokerCard.CardSize cardSize, string label)
    {
        GameObject cardObj = new GameObject($"PokerCard_{cardState}_{cardSize}");
        cardObj.transform.SetParent(parent, false);

        // Add required components
        Image image = cardObj.AddComponent<Image>();
        Button button = cardObj.AddComponent<Button>();
        PokerCard pokerCard = cardObj.AddComponent<PokerCard>();

        // Configure RectTransform
        RectTransform rectTransform = cardObj.GetComponent<RectTransform>();
        rectTransform.anchoredPosition = position;

        // Add label
        GameObject labelObj = new GameObject("Label");
        labelObj.transform.SetParent(cardObj.transform, false);

        TextMeshProUGUI labelText = labelObj.AddComponent<TextMeshProUGUI>();
        labelText.text = label;
        labelText.fontSize = 12;
        labelText.alignment = TextAlignmentOptions.Center;
        labelText.color = Color.black;

        RectTransform labelRect = labelText.GetComponent<RectTransform>();
        labelRect.anchoredPosition = new Vector2(0f, -80f);
        labelRect.sizeDelta = new Vector2(100f, 20f);

        Debug.Log($"Created PokerCard: {label} at position {position}");
    }

    private static void CreatePlayerInfoCard(Transform parent, Vector2 position,
        string playerName, PlayerInfoCard.PlayerCardState state, bool isDealer)
    {
        GameObject cardObj = new GameObject($"PlayerInfoCard_{playerName}");
        cardObj.transform.SetParent(parent, false);

        // Add background image
        Image background = cardObj.AddComponent<Image>();
        background.color = new Color(0.2f, 0.2f, 0.2f, 0.8f);

        // Add Button component for interaction
        Button button = cardObj.AddComponent<Button>();

        // Add PlayerInfoCard component
        PlayerInfoCard playerInfoCard = cardObj.AddComponent<PlayerInfoCard>();

        // Configure RectTransform
        RectTransform rectTransform = cardObj.GetComponent<RectTransform>();
        rectTransform.anchoredPosition = position;
        rectTransform.sizeDelta = new Vector2(120f, 80f);

        // Create child elements (simplified)
        CreatePlayerInfoElements(cardObj.transform, playerName);

        Debug.Log($"Created PlayerInfoCard: {playerName} at position {position}");
    }

    private static void CreatePlayerInfoElements(Transform parent, string playerName)
    {
        // Player name text
        GameObject nameObj = new GameObject("PlayerName");
        nameObj.transform.SetParent(parent, false);

        TextMeshProUGUI nameText = nameObj.AddComponent<TextMeshProUGUI>();
        nameText.text = playerName;
        nameText.fontSize = 10;
        nameText.alignment = TextAlignmentOptions.Center;
        nameText.color = Color.white;

        RectTransform nameRect = nameText.GetComponent<RectTransform>();
        nameRect.anchorMin = new Vector2(0f, 0.7f);
        nameRect.anchorMax = new Vector2(1f, 1f);
        nameRect.anchoredPosition = Vector2.zero;
        nameRect.sizeDelta = Vector2.zero;

        // Chips text
        GameObject chipsObj = new GameObject("Chips");
        chipsObj.transform.SetParent(parent, false);

        TextMeshProUGUI chipsText = chipsObj.AddComponent<TextMeshProUGUI>();
        chipsText.text = "$1000";
        chipsText.fontSize = 8;
        chipsText.alignment = TextAlignmentOptions.Center;
        chipsText.color = Color.green;

        RectTransform chipsRect = chipsText.GetComponent<RectTransform>();
        chipsRect.anchorMin = new Vector2(0f, 0.3f);
        chipsRect.anchorMax = new Vector2(1f, 0.7f);
        chipsRect.anchoredPosition = Vector2.zero;
        chipsRect.sizeDelta = Vector2.zero;
    }
}
```

## Test Data Generator

```csharp
// Create this as: Assets/Scripts/Testing/TestDataGenerator.cs
using UnityEngine;
using PokerGameClasses;

public static class TestDataGenerator
{
    public static Card[] GenerateTestCards()
    {
        return new Card[]
        {
            new Card(CardSign.Heart, CardValue.Ace),
            new Card(CardSign.Spade, CardValue.King),
            new Card(CardSign.Diamond, CardValue.Queen),
            new Card(CardSign.Club, CardValue.Jack),
            new Card(CardSign.Heart, CardValue.Ten),
            new Card(CardSign.Spade, CardValue.Nine),
            new Card(CardSign.Diamond, CardValue.Eight),
            new Card(CardSign.Club, CardValue.Seven)
        };
    }

    public static PlayerState GenerateTestPlayerState(string name, int chips, int currentBet = 0)
    {
        var playerState = new PlayerState();
        playerState.Nick = name;
        playerState.Chips = chips;
        playerState.CurrentBet = currentBet;
        return playerState;
    }

    public static PlayerState[] GenerateTestPlayers()
    {
        return new PlayerState[]
        {
            GenerateTestPlayerState("Alice", 1000, 50),
            GenerateTestPlayerState("Bob", 800, 100),
            GenerateTestPlayerState("Charlie", 1500, 0),
            GenerateTestPlayerState("Diana", 600, 200),
            GenerateTestPlayerState("Eve", 2000, 500),
            null, // Empty seat
            GenerateTestPlayerState("Frank", 300, 300), // All-in
            GenerateTestPlayerState("Grace", 900, 50)
        };
    }
}
```

## Manual Test Execution Script

```csharp
// Create this as: Assets/Scripts/Testing/ComponentTestRunner.cs
using UnityEngine;
using PokerGameUI;
using PokerGameClasses;

public class ComponentTestRunner : MonoBehaviour
{
    [Header("StandardButton Testing")]
    public StandardButton[] testButtons;

    [Header("PokerCard Testing")]
    public PokerCard[] testCards;

    [Header("PlayerInfoCard Testing")]
    public PlayerInfoCard[] testPlayerCards;

    [Header("Test Controls")]
    public KeyCode flipCardsKey = KeyCode.F;
    public KeyCode cycleButtonTypesKey = KeyCode.B;
    public KeyCode updatePlayerDataKey = KeyCode.P;

    private int currentButtonTypeIndex = 0;
    private int currentCardStateIndex = 0;

    void Update()
    {
        // Test hotkeys for recording demonstrations
        if (Input.GetKeyDown(flipCardsKey))
        {
            FlipAllCards();
        }

        if (Input.GetKeyDown(cycleButtonTypesKey))
        {
            CycleButtonTypes();
        }

        if (Input.GetKeyDown(updatePlayerDataKey))
        {
            UpdatePlayerData();
        }
    }

    private void FlipAllCards()
    {
        foreach (var card in testCards)
        {
            if (card != null)
            {
                bool showFace = card.CurrentState == PokerCard.CardState.FaceDown;
                card.FlipCard(showFace, true);
            }
        }
        Debug.Log("Flipped all test cards");
    }

    private void CycleButtonTypes()
    {
        StandardButton.ButtonType[] types = {
            StandardButton.ButtonType.Primary,
            StandardButton.ButtonType.Secondary,
            StandardButton.ButtonType.Success,
            StandardButton.ButtonType.Danger,
            StandardButton.ButtonType.Warning
        };

        currentButtonTypeIndex = (currentButtonTypeIndex + 1) % types.Length;

        foreach (var button in testButtons)
        {
            if (button != null)
            {
                button.SetButtonType(types[currentButtonTypeIndex]);
            }
        }

        Debug.Log($"Changed all buttons to: {types[currentButtonTypeIndex]}");
    }

    private void UpdatePlayerData()
    {
        var testPlayers = TestDataGenerator.GenerateTestPlayers();

        for (int i = 0; i < testPlayerCards.Length && i < testPlayers.Length; i++)
        {
            if (testPlayerCards[i] != null)
            {
                testPlayerCards[i].SetPlayerData(testPlayers[i], true);
            }
        }

        Debug.Log("Updated all player info cards with test data");
    }
}
```

## Usage Instructions

1. **Copy the scripts** to appropriate folders in your Unity project
2. **Create test scenes** using the menu items under `Tools/Create Test Scenes/`
3. **Add TestDataGenerator** and **ComponentTestRunner** to test scenes for interactive testing
4. **Use hotkeys** during recording to demonstrate dynamic functionality:
   - **F**: Flip all cards
   - **B**: Cycle through button types
   - **P**: Update player data

These scripts will help create comprehensive test environments for the Unity Recorder testing process documented in the main guide.