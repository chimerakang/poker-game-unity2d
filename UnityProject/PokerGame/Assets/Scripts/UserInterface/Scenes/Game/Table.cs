using System.Collections;
using System.Collections.Generic;
using UnityEngine;
using UnityEngine.UI;
using UnityEngine.SceneManagement;

using PokerGameClasses;
using pGrServer;
using System.Threading;

using TMPro;
using System;
using System.Net.Sockets;


using static System.Net.Mime.MediaTypeNames;
using System.Linq;
using System.Text;

// G��wny ekran gry - widok stolika, kart i graczy
public class Table : MonoBehaviour
{
    // Przyciski ruch�w gracza (menu w lewym dolnym rogu ekranu)
    [SerializeField] private Button checkButton;
    [SerializeField] private Button allInButton;
    [SerializeField] private Button passButton;
    [SerializeField] private Button bidButton;
    [SerializeField] private Button changeSettingsButton;

    // Dane pobrane z pola input 'Bid' (menu w lewym dolnym rogu ekranu)
    private string betFieldText;

    // Wy�wietlanie informacji o g��wnym graczu
    /*
     * - Nick
     * - Ile ma �eton�w
     * - Ile postawi� �eton�w w tym rozdaniu
     * - Jego ikona (GameObject)
     * - Jego karty (GameObject'y)
     */
    [SerializeField] private TMP_Text InfoMainPlayerName;
    [SerializeField] private TMP_Text InfoMainPlayerChips;
    [SerializeField] private TMP_Text InfoMainPlayerBid;
    [SerializeField] private GameObject InfoMainPlayerIcon;
    [SerializeField] private GameObject[] MainPlayerCards;
    [SerializeField] private GameObject InfoTurnPointer;


    // Obiekt menu ruch�w gracza, u�ywamy go do chowania lub pokazywania tego menu
    [SerializeField]
    private CanvasRenderer menuCanvas;

    // Lista sprite'�w kart, z kt�rej wybieramy odpowiedni
    // sprite do przypisania do GameObject'u karty gracza
    [SerializeField]
    private CardsSprites collection;

    // Lista sprite'�w �eton�w, z kt�rej wybieramy odpowiedni
    // sprite, �eby zwizualizowa� �etony
    [SerializeField]
    private ChipsSprites chipsSprites;

    // przyciski 'start game' i 'next hand', 'quit table'
    [SerializeField] private Button startGameButton;
    [SerializeField] private Button nextHandButton;
    [SerializeField] private Button quitTableButton;

    // tekst na g�rze ekranu kt�ra runda trwa
    [SerializeField] private TMP_Text InfoRound;

    // Prze��cznik ustawiany na 'true', kiedy serwer przy�le do klienta zapytanie o wykonanie ruchu
    private bool readyToSendMove = false;

    // Stan stolika, odebrany od serwera (wysy�a po ka�dym ruchu kogokolwiek)
    private GameTableState gameTableState;
    // Stany wszystkich graczy, odebrane od serwera (wysy�a po ka�dym ruchu kogokolwiek).
    // S�ownik: klucz - Nick danego gracza (odczytywany z PlayerState), warto�� - PlayerState
    private IDictionary<string, PlayerState> playersStates;
    // informacja o numerze rundy odebrana z serwera
    private int round;

    // informacje o b��dach, komunikaty dla gracza
    // m.in. komunikat o tym czyj ruch jest teraz
    public GameObject PopupWindow;

    // GameObject'y na ekranie (update'ujemy je, �eby wy�wietla�y info z gry na ekranie)
    // GameObject'y kart stolika (TYLKO te 5 kart, kt�re le�� na stoliku!)
    private GameObject[] CardsObject;
    // GameObject'y graczy (w nich s� te� GameObject'y ich kart)
    private GameObject[] Players
    {get; set;}

    // Prze��czniki, kt�re wykorzystujemy w Update'owaniu sceny, �eby wiedzie�,
    // kiedy mamy wy�wietli� dany tekst informacyjny
    bool displayPlayerTurnPopup = false;
    bool displayWinnerPopup = false;

    // Nick zwyci�zcy gry, od serwera (wysy�a pod koniec gry)
    string winnerNick = null;

    // Security: Track if game is in showdown phase (cards can be revealed)
    // During normal gameplay, other players' cards should NOT be visible
    private bool isShowdownPhase = false;

    // Zmienne od komunikacji z serwerem na kanale od zapyta� MENU
    bool gameStartedOnServer = false;

    // Z kana�u GAME
    bool isGameOn = false;
    bool showStartGameButton = true;
    bool resetScene = false;

    // kt�rego gracza ruch (nick)
    string whichPlayerTurn = null;

    // odpowied� od serwera, czy uda�o si� odej�� od stolika
    bool leftTableSuccess = false;
    bool isChangingSettingsOnClick = false;
    bool isChangingSettings = false;

    // Thread management is now handled by NetworkManager

    private GameMode mode = GameMode.No_Bots;

    // Manager References
    private GameStateManager gameStateManager;
    private UIController uiController;
    private PlayerActionHandler playerActionHandler;
    private BetManager betManager;
    private InfoMessageManager infoMessageManager;
    private RoundInfoUI roundInfoUI;

    // Start is called before the first frame update
    void Start()
    {

        ShowMenu(false); //zakrycie MENU na start
        //ShowMenu(true);
        if (MyGameManager.Instance.MainPlayer == null)
            return;

        //Pobranie GameObject'�w przygotowanych na graczy i na karty stolika ze sceny
        //(Graczy mamy na sztywno utworzonych na scenie, a nie spawn'owanych po doj�ciu kogo� do stolika,

        //wi�c tutaj pobieramy wszystkie te puste szablony przygotowane na wy�wietlanie informacji o danym graczu)
        this.Players = InitPlayers();
        this.CardsObject = GameObject.FindGameObjectsWithTag("Card");
        // posortowanie kart po ich numerkach
        for (int i=0; i<this.CardsObject.Length; i++)
        {
            for (int j = 0; j < this.CardsObject.Length-1; j++)
            {
                if(String.Compare(this.CardsObject[j].name, this.CardsObject[j+1].name) > 0)
                {
                    GameObject cardTemp = this.CardsObject[j];
                    this.CardsObject[j] = this.CardsObject[j + 1];
                    this.CardsObject[j + 1] = cardTemp;
                }
            }
        }
        //TestHidingCards();

        //Inicjalizacja stanu stolika i s�ownika stan�w graczy w grze
        this.gameTableState = new GameTableState();
        this.playersStates = new Dictionary<string, PlayerState>();
        HideAllPlayers();
        // inicjalizacja numeru rundy
        this.round = -1;

        // Initialize managers
        InitializeManagers();

        // Use NetworkManager for all network communication
        // Subscribe to network events
        NetworkManager.Instance.OnPlayerTurnReceived += HandlePlayerTurn;
        NetworkManager.Instance.OnMoveRequestReceived += HandleMoveRequest;
        NetworkManager.Instance.OnTableStateReceived += HandleTableState;
        NetworkManager.Instance.OnPlayerStateReceived += HandlePlayerState;
        NetworkManager.Instance.OnWinnerAnnounced += HandleWinner;
        NetworkManager.Instance.OnGameStatusChanged += HandleGameStatus;
        NetworkManager.Instance.OnRoundChanged += HandleRoundChanged;
        NetworkManager.Instance.OnInfoMessageReceived += HandleInfoMessage;
        NetworkManager.Instance.OnPlayerListReceived += HandlePlayerList;

        // Start network communication
        NetworkManager.Instance.StartGameCommunication();
        NetworkManager.Instance.StartMenuCommunication();
    }

    /// <summary>
    /// Initialize all manager components.
    /// </summary>
    private void InitializeManagers()
    {
        // Create GameStateManager
        GameObject gameStateObj = new GameObject("GameStateManager");
        gameStateObj.transform.SetParent(this.transform);
        gameStateManager = gameStateObj.AddComponent<GameStateManager>();

        // Create UIController
        GameObject uiControllerObj = new GameObject("UIController");
        uiControllerObj.transform.SetParent(this.transform);
        uiController = uiControllerObj.AddComponent<UIController>();
        // Initialize with UI references
        uiController.InfoMainPlayerName = this.InfoMainPlayerName;
        uiController.InfoMainPlayerChips = this.InfoMainPlayerChips;
        uiController.InfoMainPlayerBid = this.InfoMainPlayerBid;
        uiController.Initialize(this.Players, this.CardsObject);

        // Create PlayerActionHandler
        GameObject actionHandlerObj = new GameObject("PlayerActionHandler");
        actionHandlerObj.transform.SetParent(this.transform);
        playerActionHandler = actionHandlerObj.AddComponent<PlayerActionHandler>();

        // Create BetManager
        GameObject betManagerObj = new GameObject("BetManager");
        betManagerObj.transform.SetParent(this.transform);
        betManager = betManagerObj.AddComponent<BetManager>();
        // Initialize with blinds from table settings
        betManager.Initialize(MyGameManager.Instance.Table.SmallBlind, MyGameManager.Instance.Table.BigBlind);

        // Create InfoMessageManager
        GameObject infoMessageObj = new GameObject("InfoMessageManager");
        infoMessageObj.transform.SetParent(this.transform);
        infoMessageManager = infoMessageObj.AddComponent<InfoMessageManager>();
        // Note: UI references (infoPanel, infoText) need to be assigned in Unity Editor

        // Create RoundInfoUI
        GameObject roundInfoObj = new GameObject("RoundInfoUI");
        roundInfoObj.transform.SetParent(this.transform);
        roundInfoUI = roundInfoObj.AddComponent<RoundInfoUI>();
        // Initialize with blinds from table settings
        roundInfoUI.Initialize(MyGameManager.Instance.Table.SmallBlind, MyGameManager.Instance.Table.BigBlind);
        // Note: UI references need to be assigned in Unity Editor

        // Subscribe to manager events
        gameStateManager.OnGameActiveChanged += OnGameActiveChanged;
        gameStateManager.OnPhaseChanged += OnPhaseChanged;
        gameStateManager.OnRoundChanged += OnRoundChangedByManager;
        gameStateManager.OnShowdownPhaseChanged += OnShowdownPhaseChanged;
        betManager.OnMainPotChanged += OnMainPotChanged;
        betManager.OnCurrentBetChanged += OnCurrentBetChanged;
        betManager.OnPlayerBet += OnPlayerBet;
        playerActionHandler.OnActionSent += OnPlayerActionSent;

        // Initialize main player UI
        if (MyGameManager.Instance.MainPlayer != null)
        {
            uiController.UpdateMainPlayerInfo(
                MyGameManager.Instance.MainPlayer.Nick,
                MyGameManager.Instance.MainPlayer.TokensCount,
                0
            );
        }

        Debug.Log("All managers initialized successfully");
    }

    // Clean up when leaving the scene to prevent resource leaks
    private void OnDestroy()
    {
        // Unsubscribe from NetworkManager events
        if (NetworkManager.Instance != null)
        {
            NetworkManager.Instance.OnPlayerTurnReceived -= HandlePlayerTurn;
            NetworkManager.Instance.OnMoveRequestReceived -= HandleMoveRequest;
            NetworkManager.Instance.OnTableStateReceived -= HandleTableState;
            NetworkManager.Instance.OnPlayerStateReceived -= HandlePlayerState;
            NetworkManager.Instance.OnWinnerAnnounced -= HandleWinner;
            NetworkManager.Instance.OnGameStatusChanged -= HandleGameStatus;
            NetworkManager.Instance.OnRoundChanged -= HandleRoundChanged;
            NetworkManager.Instance.OnInfoMessageReceived -= HandleInfoMessage;
            NetworkManager.Instance.OnPlayerListReceived -= HandlePlayerList;
        }

        // Unsubscribe from manager events
        if (gameStateManager != null)
        {
            gameStateManager.OnGameActiveChanged -= OnGameActiveChanged;
            gameStateManager.OnPhaseChanged -= OnPhaseChanged;
            gameStateManager.OnRoundChanged -= OnRoundChangedByManager;
            gameStateManager.OnShowdownPhaseChanged -= OnShowdownPhaseChanged;
        }

        if (playerActionHandler != null)
        {
            playerActionHandler.OnActionSent -= OnPlayerActionSent;
        }

        if (betManager != null)
        {
            betManager.OnMainPotChanged -= OnMainPotChanged;
            betManager.OnCurrentBetChanged -= OnCurrentBetChanged;
            betManager.OnPlayerBet -= OnPlayerBet;
        }

        Debug.Log("Table scene cleanup completed - all events unsubscribed");
    }

    // Coroutine to show winner popup with delay (replaces Thread.Sleep to prevent freezing)
    private IEnumerator ShowWinnerPopupWithDelay()
    {
        Vector3 position = new Vector3(625.0f, 700.0f, 0.0f);
        var popup = Instantiate(PopupWindow, transform.position, Quaternion.identity, transform);
        popup.GetComponent<TextMeshProUGUI>().text = "And the winner is:\n" + this.winnerNick + "\nCongrats!";
        popup.GetComponent<TextMeshProUGUI>().color = new Color32(255, 255, 255, 255);

        yield return new WaitForSeconds(3f);

        if (popup != null)
        {
            Destroy(popup);
        }
    }

    // ========== NetworkManager Event Handlers ==========
    // These methods are called by NetworkManager when network events occur

    private void HandlePlayerTurn(string playerNick)
    {
        if (!this.displayPlayerTurnPopup)
        {
            CommunicatePlayersTurn(playerNick);
            // Use GameStateManager to track player turn
            gameStateManager.SetPlayerTurn(playerNick);
            this.whichPlayerTurn = playerNick;
        }
    }

    private void HandleMoveRequest(string[] splitted)
    {
        MoveRequestResponse(splitted);
    }

    private void HandleTableState(GameTableState tableState)
    {
        this.gameTableState = tableState;
        Debug.Log(this.gameTableState);
    }

    private void HandlePlayerState(PlayerState playerState)
    {
        Debug.Log(playerState);
        this.playersStates[playerState.Nick] = playerState;
        Debug.Log("Player state count: " + this.playersStates.Count);
    }

    private void HandleWinner(string winnerNick)
    {
        this.winnerNick = winnerNick;
        Debug.Log("Winner: " + this.winnerNick);

        if (this.winnerNick == MyGameManager.Instance.MainPlayer.Nick)
        {
            // MyGameManager.Instance.MainPlayer.Xp += 100;
        }

        this.displayWinnerPopup = true;
        // Use GameStateManager to manage showdown phase
        gameStateManager.EnableShowdown();
    }

    private void HandleGameStatus(bool gameStarted)
    {
        if (gameStarted)
        {
            playersStates.Clear();
            this.showStartGameButton = false;
            this.resetScene = true;
            // Use GameStateManager to manage game state
            gameStateManager.StartGame();
            gameStateManager.DisableShowdown();
        }
        else
        {
            // Use GameStateManager to manage game state
            gameStateManager.EndGame();
        }
    }

    private void HandleRoundChanged(int roundNumber)
    {
        // Use GameStateManager to manage round state
        gameStateManager.SetRound(roundNumber);
        // TODO: Update UI to display round number via UIController
    }

    private void HandleInfoMessage(string message)
    {
        // Display info message as popup
        ShowPopup(message);
    }

    private void HandlePlayerList(string[] splitted)
    {
        // Handle menu messages about player list changes
        // This is called from the menu communication thread

        if (splitted[1] == "4") // Response to leave table request
        {
            if (splitted[2] == "0") // OK
                this.leftTableSuccess = true;
        }
        else if (splitted[1] == "add")
        {
            if (!this.playersStates.ContainsKey(MyGameManager.Instance.MainPlayer.Nick))
            {
                Debug.Log("You weren't in the dictionary, let's add you now!");
                this.playersStates.Add(MyGameManager.Instance.MainPlayer.Nick, MyGameManager.Instance.MainPlayer);
            }
            Debug.Log("Added player " + splitted[2]);
            string nick = splitted[2];
            int tokens = int.Parse(splitted[3]);
            int xp = int.Parse(splitted[4]);
            int seat = int.Parse(splitted[5]);
            PlayerState newPlayer = new PlayerState(nick, null, tokens, 0, xp, seat);
            Debug.Log("Dictionary size: " + this.playersStates.Count);
            this.playersStates.Add(newPlayer.Nick, newPlayer);
            Debug.Log("Dictionary size: " + this.playersStates.Count);
        }
        else if (splitted[1] == "rem")
        {
            this.playersStates.Remove(splitted[2]);
            this.resetScene = true;
            Debug.Log("Dictionary size: " + this.playersStates.Count);
        }
    }

    // Przestawiene prze��cznika, �eby metoda Update w g��wnym w�tku wiedzia�a, �e ma pokaza� Popup
    // (inne w�tki ni� g��wny nie mog� zmienia� wygl�du sceny w Unity)
    void CommunicatePlayersTurn(string currentPlayer)
    {
        if (currentPlayer == MyGameManager.Instance.MainPlayer.Nick)
        {
            this.displayPlayerTurnPopup = true;
        }
    }

    // Kiedy przyjdzie zapytanie od serwera o ruch gracza, ustawiamy prze��cznik,
    // �e gracz mo�e teraz wys�a� jeden ruch (prze��cznik si� przestawia ponownie na 'false'
    // w trakcie wysy�ania ruchu przez gracza (po klikni�ciu przez niego kt�rego� z przycisk�w od ruch�w)
    void MoveRequestResponse(string[] splitted)
    {
        Debug.Log(splitted[0]);
        Debug.Log(splitted[1]);
        this.readyToSendMove = true;
        // Enable player actions through PlayerActionHandler
        playerActionHandler.EnableActions();
        //Czekamy teraz na klikniecie ktoregos z przyciskow. wyslanie kolejnego requesta do serwera jest wykonywane w metodach przyciskow
    }

    void UpdateChipsBidInGame(int amount)
    {
        DeleteChipsBitInGame();
        if(isGameOn == true)
            ShowChipsBidInGame(amount);
    }
    //Usuwanie �eton�w ze �rodka 
    void DeleteChipsBitInGame()
    {
        GameObject chips = GameObject.FindGameObjectWithTag("Chips");
        GameObject chipsContainer;
        try
        {
            chipsContainer = chips.transform.Find("Chips").gameObject;
            if (chipsContainer != null)
            {
                Destroy(chipsContainer);
                Debug.Log("Chips container destroyed successfully");
            }
        }
        catch(Exception e)
        {
            // Log the error but continue execution - chips container might not exist
            Debug.LogWarning($"Failed to delete chips container: {e.Message}");
        }

        GameObject chipsText = chips.transform.Find("Bet/BetText").gameObject;
        if (chipsText != null)
        {
            chipsText.GetComponent<TMP_Text>().enabled = false;
        }
    }
    //Utworzenie GameObject pojedynczego �etonu i przypisanie mu sprite'a oraz pozycji
    void CreateChip(GameObject chipsContainer, Vector3 position, Sprite chipSprite)
    {
        GameObject chipsCanvas = GameObject.FindGameObjectWithTag("Chips");
        GameObject chip = new("Chip");
        chip.transform.parent = chipsContainer.transform;
        UnityEngine.UI.Image imageOfChipComponent = chip.AddComponent<UnityEngine.UI.Image>();
        imageOfChipComponent.sprite = chipSprite;
        chip.transform.localScale = new Vector3(0.5f, 0.5f, 1.0f);
        chip.transform.localPosition = position;
    }

    //Podzial liczby zetonow na kupki o odpowiednich wartosciach
    Tuple<int,int[]> DivisionIntoChips(int amount)
    {
        int tempAmount = amount;

        int[] chipsValue = { 1, 2, 5, 10, 20, 25, 50, 100, 250, 500, 1000 };
        int[] amountOfChipsInStack = { 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0 };
        if (amount < 600)
        {
            for (int i = 8; i >= 0; i--)
            {
                while (tempAmount >= chipsValue[i])
                {
                    tempAmount = tempAmount - chipsValue[i];
                    amountOfChipsInStack[i] = amountOfChipsInStack[i] + 1;
                }
            }
        }
        else if (amount < 1200)
        {
            for (int i = 9; i >= 0; i--)
            {
                while (tempAmount >= chipsValue[i])
                {
                    tempAmount = tempAmount - chipsValue[i];
                    amountOfChipsInStack[i] = amountOfChipsInStack[i] + 1;
                }
            }
        }
        else
        {
            for (int i = 10; i >= 0; i--)
            {
                while (tempAmount >= chipsValue[i])
                {
                    tempAmount = tempAmount - chipsValue[i];
                    amountOfChipsInStack[i] = amountOfChipsInStack[i] + 1;
                }
            }
        }
        int numberOfStacks = 0;
        for (int i = 0; i < amountOfChipsInStack.Length; i++)
        {
            if (amountOfChipsInStack[i] != 0)
                numberOfStacks += 1;
        }
        return Tuple.Create(numberOfStacks, amountOfChipsInStack);
    }

    //Wyswietlanie tekstowe liczby zetonow oraz zarzadzanie wyswietlaniem zetonow
    void ShowChipsBidInGame(int amount)
    {
        GameObject chips = GameObject.FindGameObjectWithTag("Chips");
        GameObject chipsText = chips.transform.Find("Bet/BetText").gameObject;
        GameObject bet = chips.transform.Find("Bet").gameObject;
        chipsText.GetComponent<TMP_Text>().enabled = true;
        chipsText.GetComponent<TMP_Text>().text = amount.ToString() +"$";
        (int numberOfStacks, int[]amountOfChipsInStack) = DivisionIntoChips(amount);

        float positionX = 0 - 40 * (numberOfStacks / 2) - 50;
        float positionY = 0;
        GameObject chipsContainer = new("Chips");
        chipsContainer.transform.parent = chips.transform;
        chipsContainer.transform.position = chips.transform.position;
        for (int i = 0; i < amountOfChipsInStack.Length; i++)
        {
            positionY = -6;
            if (amountOfChipsInStack[i] != 0)
            {
                positionX += 50;
                Sprite chipSprite = chipsSprites.chipsSpriteSerialization[i]; //wybor sprite'a
                for (int j = 0; j < amountOfChipsInStack[i]; j++)
                {
                    positionY += 5;
                    CreateChip(chipsContainer,new Vector3(positionX, positionY, 0.0f), chipSprite);
                }
            }
        }
    }
    // Testowanie pokazywania i ukrywania odpowiednich kart u graczy
    // oraz chowania i pokazywania tak�e graczy
    //
    public void TestHidingCards()
    {
        
        HideAllPlayers();
        ShowPlayerOnTable(0, "Player1");
        ChangePlayerBet(100, 0);
        ChangePlayerMoney(200, 0);
        HidePlayerOnTable(2);

        Card card1 = new Card(CardSign.Heart, CardValue.Jack, 9);
        Card card2 = new Card(CardSign.Diamond, CardValue.Ace, 38);
        Card card3 = new Card(CardSign.Club, CardValue.Eight, 45);
        Card card4 = new Card(CardSign.Heart, CardValue.Four, 2);
        Card card5 = new Card(CardSign.Heart, CardValue.Five, 3);


        ShowCardOnDeck(card1, 0);
        ShowCardOnDeck(card2, 1);
        ShowCardOnDeck(card3, 2);
        ShowCardOnDeck(card4, 3);
        ShowCardOnDeck(card5, 4);
        List<Card> c = new List<Card>();
        c.Add(card1);
        c.Add(card2);

        CardsCollection cc = new CardsCollection(c);
        ShowPlayerCards(0, cc);
        ShowMainPlayerCards(cc);
        HidePlayerCards(0);
        HideMainPlayerCards();
        HideCardsOnDeck();

        ShowPlayerOnTable(1, "lala");
        ShowPlayerOnTable(2, "baba");
        HidePlayerCards(1);
        GraphicPass(true, true);
        GraphicPass(true, false, 1) ;
        GraphicWaitingForGame(true, true);
        GraphicWaitingForGame(true, false, 1);

        ShowChipsBidInGame(585);
        DeleteChipsBitInGame();
        ShowChipsBidInGame(1203);
    }
    void TestSetPlayers()
    {
        PlayerState p1 = new PlayerState("P1",null,10,10,10,0);
        PlayerState p2 = new PlayerState("P2",null,10,10,10,1);
        PlayerState p3 = new PlayerState("P3",null,10,10,10,2);
        PlayerState p4 = new PlayerState("P4",null,10,10,10,3);
        PlayerState p5 = new PlayerState("P5",null,10,10,10,4);
        PlayerState p6 = new PlayerState("P6",null,10,10,10,5);
        PlayerState p7 = new PlayerState("P7",null,10,10,10,6);
        PlayerState p8 = new PlayerState("P8",null,10,10,10,7);
        PlayerState p9 = new PlayerState("P9",null,10,10,10,8);
        List<PlayerState> players = new List<PlayerState>();
        players.Add(p1);
        players.Add(p2);
        players.Add(p3);
        players.Add(p4);
        players.Add(p5);
        players.Add(p6);
        players.Add(p7);
        players.Add(p8);
        players.Add(p9);
        IDictionary<string, PlayerState> playersStates = new Dictionary<string, PlayerState>();
        playersStates[p1.Nick] = p1;
        playersStates[p2.Nick] = p2;
        playersStates[p3.Nick] = p3;
        playersStates[p4.Nick] = p4;
        playersStates[p5.Nick] = p5;
        playersStates[p6.Nick] = p6;
        playersStates[p7.Nick] = p7;
        playersStates[p8.Nick] = p8;
        playersStates[p9.Nick] = p9;
        setPlayersOnTable(playersStates);
    }
    int CompareObNames(GameObject x, GameObject y) { return x.name.CompareTo(y.name); }
    GameObject[] InitPlayers()
    {
        GameObject[] Players = GameObject.FindGameObjectsWithTag("Player");
        Array.Sort(Players, CompareObNames);
        for(int i = 0; i < 8; i++)
        {
            Debug.Log(Players[i]);
        }
        
        return Players;
    }

    // Metody od pokazywania i chowania kart, graczy i menu ruch�w
    // TODO przenie�� to do jakiej� osobnej klasy?

    //Funkcja pomocnicza dla GraphicPass
    void ChangingPlayerVisibility(bool makeInvisible, GameObject avatar, GameObject nick, GameObject bet)
    {
        if (makeInvisible == true) //Pasowanie
        {
            avatar.GetComponent<UnityEngine.UI.Image>().color = new Color32(255, 255, 255, 100);
            nick.GetComponent<TMP_Text>().color = new Color32(255, 255, 255, 100);
            bet.GetComponent<TMP_Text>().color = new Color32(255, 255, 255, 100);
        }
        else //Odpasowywanie
        {
            avatar.GetComponent<UnityEngine.UI.Image>().color = new Color32(255, 255, 255, 255);
            nick.GetComponent<TMP_Text>().color = new Color32(255, 255, 255, 255);
            bet.GetComponent<TMP_Text>().color = new Color32(255, 255, 255, 255);
        }
    }

    //Funkcja pokazujaca pasowanie lub cofajaca pasowanie, (ukrywanie lub pokazanie gracza, zostawienie kart)
    //Dla glownego gracza
    void GraphicPass(bool isPassing, bool isMainPlayerPassing)
    {
        GameObject avatar = InfoMainPlayerIcon;
        GameObject nick = InfoMainPlayerName.gameObject;
        GameObject bet = InfoMainPlayerBid.gameObject;
        ChangingPlayerVisibility(isPassing, avatar, nick, bet);
    }

    //Funkcja pokazujaca pasowanie lub cofajaca pasowanie, (ukrywanie lub pokazanie gracza, zostawienie kart)
    //Dla gracza o konkretnym numerze siedzenia
    void GraphicPass(bool isPassing, bool isMainPlayerPassing, int seatNumber) 
    {
        GameObject avatar = Players[seatNumber].transform.Find("Icon").gameObject;
        GameObject nick = Players[seatNumber].transform.Find("Informations/Name/NickText").gameObject;
        GameObject bet = Players[seatNumber].transform.Find("Informations/Bet/BetText").gameObject;
        ChangingPlayerVisibility(isPassing, avatar, nick, bet);
    }

    //Funkcja pomocnicza dla GraphicWaitingForGame
    void ChangingCardsVisibility(bool makeInvisible, GameObject card1, GameObject card2, GameObject bet)
    {
        if (makeInvisible == true) //Czekanie na gre - wylaczenie widocznosci kart
        {
            card1.GetComponent<UnityEngine.UI.Image>().enabled = false;
            card2.GetComponent<UnityEngine.UI.Image>().enabled = false;
            bet.GetComponent<TMP_Text>().enabled = false;
        }
        else //Odczekowywanie na gre - pokazanie widocznosci kart
        {
            card1.GetComponent<UnityEngine.UI.Image>().enabled = true;
            card2.GetComponent<UnityEngine.UI.Image>().enabled = true;
            bet.GetComponent<TMP_Text>().enabled = true;
        }
    }
    //Funcja pokazujaca lub cofajaca pokazywanie czekania gracza na kolejna gre
    //Dla gracza glownego
    void GraphicWaitingForGame(bool isWaiting, bool isMainPlayerWaiting)
    {
        if (isMainPlayerWaiting == true)
        {
            GameObject card1 = MainPlayerCards[0];
            GameObject card2 = MainPlayerCards[1];
            GameObject bet = InfoMainPlayerBid.gameObject;
            ChangingCardsVisibility(isWaiting, card1, card2, bet);
        }
    }
    //Funcja pokazujaca lub cofajaca pokazywanie czekania gracza na kolejna gre
    //Dla gracza o konkretnym numerze siedzenia
    void GraphicWaitingForGame(bool isWaiting, bool isMainPlayerWaiting, int seatNumber)
    {
        if (isMainPlayerWaiting == false)
        {
            GameObject card1 = Players[seatNumber].transform.Find("Cards/Card 1").gameObject;
            GameObject card2 = Players[seatNumber].transform.Find("Cards/Card 2").gameObject;
            GameObject bet = Players[seatNumber].transform.Find("Informations/Bet/BetText").gameObject;
            ChangingCardsVisibility(isWaiting, card1, card2, bet);
        } 
    }

    void setPlayersOnTable(IDictionary<string, PlayerState> playersStates)
    {
        if (playersStates == null || playersStates.Count == 0)
            return;

        List<PlayerState> players = new List<PlayerState>(); // Lista playerow
        int amountOfPlayers = 0; //Liczba bez gracza glownego
        int mainPlayerSeat = -1;
        foreach (KeyValuePair<string, PlayerState> state in playersStates)
        {
            PlayerState player = state.Value;
            if (player.Nick == MyGameManager.Instance.MainPlayer.Nick)
            {
                // Use UIController to update main player info
                uiController.UpdateMainPlayerInfo(player.Nick, player.TokensCount, player.CurrentBet);
                MyGameManager.Instance.MainPlayer.TokensCount = player.TokensCount;
                this.ShowMainPlayerCards(state.Value.Hand); // karty g��wnego gracza
                mainPlayerSeat = player.SeatNr;
                players.Add(player);
                if (player.LastMove == "0")
                    this.GraphicPass(true, true);
                else
                    this.GraphicPass(false, false);
                continue;
            }
            players.Add(player);
            amountOfPlayers++;
        }
        List<PlayerState> sortedPlayersState = players.OrderBy(o=>o.SeatNr).ToList(); //sorted by seat number 
        int mainPlayerTemp = amountOfPlayers / 2;
        List<PlayerState> leftSide = new List<PlayerState>();
        List<PlayerState> rightSide = new List<PlayerState>();
        int i = 0;
      
        foreach(PlayerState state in sortedPlayersState.ToList())
        {
            if (state.SeatNr!=mainPlayerSeat)
            {
                PlayerState temp = state;
                sortedPlayersState.Add(temp); // Przeniesienie poczatku na koniec listy
                sortedPlayersState.RemoveAt(0); // Usuniecie z poczatku
            }
            else
            {
                break; //Glowny gracz
            }
            i++;
        }
        sortedPlayersState.RemoveAt(0); //Usiniecie main playera z listy
        int amountOnRight = 0;
        foreach(PlayerState state in sortedPlayersState)
        {
            if(amountOnRight< mainPlayerTemp)
            {
                leftSide.Add(state);
                amountOnRight++;
            }
            else
            {
                rightSide.Add(state);
            }
        }
        rightSide.Reverse();
        i = 4;
        foreach ( PlayerState state in rightSide)
        {
            this.ShowPlayerOnTable(i, state.Nick);
            this.ChangePlayerBet(state.CurrentBet, i);
            this.ChangePlayerMoney(state.TokensCount, i);

            // Security: Only show opponent cards during showdown phase
            // During normal gameplay, show card backs to prevent cheating
            if (this.isShowdownPhase)
            {
                this.ShowPlayerCards(i, state.Hand); // Show actual cards in showdown
            }
            else
            {
                this.ShowPlayerCards(i, null); // Show card backs (null = backs)
            }

            if (state.LastMove == "0")
                this.GraphicPass(true, false, i);
            else
                this.GraphicPass(false, false, i);
            i++;
        }
        i = 0;
        foreach (PlayerState state in leftSide)
        {
            this.ShowPlayerOnTable(i, state.Nick);
            this.ChangePlayerBet(state.CurrentBet, i);
            this.ChangePlayerMoney(state.TokensCount, i);

            // Security: Only show opponent cards during showdown phase
            // During normal gameplay, show card backs to prevent cheating
            if (this.isShowdownPhase)
            {
                this.ShowPlayerCards(i, state.Hand); // Show actual cards in showdown
            }
            else
            {
                this.ShowPlayerCards(i, null); // Show card backs (null = backs)
            }

            if (state.LastMove == "0")
                this.GraphicPass(true, false, i);
            else
                this.GraphicPass(false, false, i);
            i++;
        }

        
    }

    void ShowCard(Card card, GameObject cardObject)
    {
        cardObject.GetComponent<UnityEngine.UI.Image>().sprite = collection.cardsSpriteSerialization[card.Id];
    }

    void ShowPlayerCards(int seatNumber, CardsCollection cards)
    {
        if (cards == null)
        {
            Card cardBackSprite = new Card(0, 0, 52);
            for (int i = 0; i < MainPlayerCards.Length; i++)
                ShowCard(cardBackSprite, Players[seatNumber].transform.Find("Cards/Card " + (i + 1)).gameObject);
            return;
        }

        for (int i = 0; i < cards.Cards.Count; i++)
        {
            if (i >= 2)
                break;

            ShowCard(cards.Cards[i], Players[seatNumber].transform.Find("Cards/Card "+(i+1)).gameObject);
        }
    }
    void ShowMainPlayerCards(CardsCollection cards)
    {
        if (cards == null)
        {
            Card cardBackSprite = new Card(0, 0, 52);
            for (int i = 0; i < MainPlayerCards.Length; i++)
                ShowCard(cardBackSprite, MainPlayerCards[i]);
            return;
        }

        for (int i = 0; i < cards.Cards.Count; i++)
        {
            if (i >= 2)
                break;

            ShowCard(cards.Cards[i], MainPlayerCards[i]);
        }
    }

    void ShowCardOnDeck(Card card, int cardIdToShow)
    {
        ShowCard(card, CardsObject[cardIdToShow]);
    }
    void HideCard(GameObject cardObject) //Funkcja pomocnicza, ukrywa karte
    {
        cardObject.GetComponent<UnityEngine.UI.Image>().sprite = collection.cardsSpriteSerialization[52];
    }
    void HidePlayerCards(int seatNumber) //Ukrywanie kart gracza
    {
        HideCard(Players[seatNumber].transform.Find("Cards/Card 1").gameObject);
        HideCard(Players[seatNumber].transform.Find("Cards/Card 2").gameObject);
    }
    public void HidePlayerOnTable(int seatNumber) //Ukrywanie gracza i jego kart 
    {
        Players[seatNumber].transform.localScale = Vector3.zero;
    }
    void HideMainPlayerCards()//Ukrywanie kart glownego gracza (tego na srodku)
    {
        HideCard(MainPlayerCards[0]);
        HideCard(MainPlayerCards[1]);
    }
    void HideCardsOnDeck() //Karty na stole wylozone
    {
        for(int i = 0; i < CardsObject.Length; i++)
        {
            HideCard(CardsObject[i]);
        }
    }

    void HideAllPlayers() //Ukrywanie wszystkich graczy i ich kart
    { 
        foreach (GameObject player in Players)
        {
            player.transform.localScale = Vector3.zero;
        }

    }

    public void ShowPlayerOnTable(int seatNumber, string playerNick)
    {
        GameObject nick = Players[seatNumber].transform.Find("Informations/Name/NickText").gameObject;
        if (nick != null)
        {
            nick.GetComponent<TMP_Text>().text = playerNick;
            nick.GetComponent<TMP_Text>().fontSize = 21.75f;    //nie dziala, bo autosize w unity
        }
        Players[seatNumber].transform.localScale = Vector3.one;
    }

    public void ShowMenu(bool isMenuToShow)
    {
        if(isMenuToShow == true)
            menuCanvas.transform.localScale = Vector3.one;
        else
            menuCanvas.transform.localScale = Vector3.zero;
    }
    
    // Aktualizacja info danego gracza o jego zak�adzie i ile mu zosta�o �eton�w
    public void ChangePlayerBet(int amount, int seatNumber)
    {
        GameObject bet = Players[seatNumber].transform.Find("Informations/Bet/BetText").gameObject;
        if (bet != null)
        {
            bet.GetComponent<TMP_Text>().text = "Bet\n"+amount.ToString()+" $";
        }
    }
    public void ChangePlayerMoney(int amount, int seatNumber) 
    {
        GameObject money = Players[seatNumber].transform.Find("Informations/Name/Money/MoneyText").gameObject;
        if (money != null)
        {
            money.GetComponent<TMP_Text>().text = amount.ToString() +" $";
            
        }
    }

    public void UpdateRoundInfo(int round)
    {
        string roundName = "";
        switch (round)
        {
            case 0:
                roundName = "Preflop";
                break;
            case 1:
                roundName = "Flop";
                break;
            case 2:
                roundName = "Turn";
                break;
            case 3:
                roundName = "River";
                break;
            default:
                roundName = "-";
                break;
        }
        string roundText = "Round:";
        if (round >= 0 && round <= 3)
            roundText = roundText + " " + (round + 1);

        roundText = roundText + " " + "(" + roundName + ")";
        this.InfoRound.text = roundText;
    }

    public void ShowTurnPointer(int seatNumber)
    {
        GameObject pointer = Players[seatNumber].transform.Find("Turn pointer").gameObject;
        if (pointer != null)
            pointer.transform.localScale = Vector3.one;
    }

    public void HideAllTurnPointers()
    {
        for (int i=0; i<Players.Length; i++)
        {
            GameObject pointer = Players[i].transform.Find("Turn pointer").gameObject;
            if (pointer != null)
                pointer.transform.localScale = Vector3.zero;
        }
        if(this.InfoTurnPointer != null)
            this.InfoTurnPointer.transform.localScale = Vector3.zero;
    }

    public void ResetScene()
    {
        HideCardsOnDeck();
        DeleteChipsBitInGame();
        HideAllPlayers();
        HideMainPlayerCards();
        HideAllTurnPointers();
        for (int i=0; i<this.Players.Length; i++)
        {
            this.GraphicPass(false, false, i);
        }
        this.GraphicPass(false, false);
        
    }

    // Update is called once per frame
    void Update()
    {
        if(this.resetScene)
        {
            this.ResetScene();
            this.resetScene = false;
        }

        // P�tla po wszystkich graczach, �eby zaktualizowa� ich wy�wietlane informacje
        // (na razie tylko o zak�adach i posiadanych �etonach)
        // TODO doda� tu aktualizowanie wy�wietlania kart na stoliku i u graczy
        setPlayersOnTable(this.playersStates);

        //foreach (KeyValuePair<string, PlayerState> state in this.playersStates)
        //{
        //    PlayerState playerState = state.Value;

        //    // Je�li to g��wny gracz, to mamy od tego osobne zmienne
        //    // TODO mo�na by to zmieni�, ale nwm, mo�e tak w sumie wygodniej?
        //    if (playerState.Nick == MyGameManager.Instance.MainPlayer.Nick)
        //    {
        //        this.InfoMainPlayerName.text = playerState.Nick;
        //        this.InfoMainPlayerChips.text = Convert.ToString(playerState.TokensCount) + " $";
        //        this.InfoMainPlayerBid.text = "Bet\n" + Convert.ToString(playerState.CurrentBet) + " $";
        //        this.ShowMainPlayerCards(playerState.Hand); // karty g��wnego gracza
        //        continue;
        //    }

        //    this.ShowPlayerOnTable(i, playerState.Nick);
        //    this.ChangePlayerBet(playerState.CurrentBet, i);
        //    this.ChangePlayerMoney(playerState.TokensCount, i);
        //    this.ShowPlayerCards(i, playerState.Hand); // karty wsp�graczy
        //    i++;
        //}

        // Wy�wietlanie kart na stoliku
        if (this.gameTableState.Cards != null)
        {
            for (int j = 0; j < this.gameTableState.Cards.Cards.Count; j++)
                ShowCardOnDeck(this.gameTableState.Cards.Cards[j], j);

            //  Ustawianie pozosta�ych kart ty�em do g�ry - �eby mie� pewno��, �e nie wy�wietlamy jakiej� starej karty,
            // je�li wcze�niej np. mieli�my 4 karty, a teraz mamy 3 i nigdzie nie ukryli�my tej czwartej
            int cardsOnTableLeft = CardsObject.Length - this.gameTableState.Cards.Cards.Count;
            for (int k = 0; k < cardsOnTableLeft; k++)
                HideCard(CardsObject[this.gameTableState.Cards.Cards.Count + k]);
        }
        else
            HideCardsOnDeck();

        if (this.gameTableState.TokensInGame == 0)
            DeleteChipsBitInGame();
        else
            UpdateChipsBidInGame(this.gameTableState.TokensInGame);

        // Updatowanie tekstu na g�rze ekranu z numerem rundy
        this.UpdateRoundInfo(this.round);

        // Pokazywanie czyj ruch
        HideAllTurnPointers();
        for (int i=0; i<Players.Length; i++)
        {
            GameObject nickText = Players[i].transform.Find("Informations/Name/NickText").gameObject;
            if (nickText != null)
            {
                if(this.whichPlayerTurn == nickText.GetComponent<TMP_Text>().text)
                {
                    this.ShowTurnPointer(i);
                }
            }
        }
        if (this.whichPlayerTurn == this.InfoMainPlayerName.text)
            this.InfoTurnPointer.transform.localScale = Vector3.one;

        // Wy�wietlanie Popupu o kolejno�ci ruchu
        if (this.displayPlayerTurnPopup && PopupWindow)
        {
            ShowMenu(true);
            /*Vector3 position = new Vector3(660.0f, 490.0f, 0.0f);
            var popup = Instantiate(PopupWindow, position, Quaternion.identity, transform);
            popup.GetComponent<TextMeshProUGUI>().text = "It's your turn, make a move";
            */
            this.displayPlayerTurnPopup = false;
        }
        // Wy�wietlanie Popupu o zwyci�zcy gry
        if (this.displayWinnerPopup && PopupWindow)
        {
            StartCoroutine(ShowWinnerPopupWithDelay());
            this.displayWinnerPopup = false;
        }

        // Pokazywanie/chowanie przycisku 'start game', 'next hand', 'quit Table' i 'Table settings' 
        if (this.isGameOn)
        {
            this.nextHandButton.transform.localScale = Vector3.zero;
            this.startGameButton.transform.localScale = Vector3.zero;
            this.quitTableButton.transform.localScale = Vector3.zero;
            this.changeSettingsButton.transform.localScale = Vector3.zero;
        }
        else
        {
            this.changeSettingsButton.transform.localScale = Vector3.zero;
            if (this.showStartGameButton)
            {
                this.startGameButton.transform.localScale = new Vector3(1.5f, 1.5f, 1.0f);
                this.nextHandButton.transform.localScale = Vector3.zero;
                if(MyGameManager.Instance.clientToken == MyGameManager.Instance.owner)
                    this.changeSettingsButton.transform.localScale = Vector3.one;
            }
            else
            {
                this.nextHandButton.transform.localScale = new Vector3(1.5f, 1.5f, 1.0f);
                this.startGameButton.transform.localScale = Vector3.zero;
                this.changeSettingsButton.transform.localScale = Vector3.zero;
            }
            this.quitTableButton.transform.localScale = new Vector3(1.5f, 1.5f, 1.0f);
        }
        
        // sprawdzanie, czy na klikni�cie przycisku 'quit table' dostali�my odpowied� OK
        // i wyj�cie, je�li tak
        if (this.leftTableSuccess)
        {
            this.leftTableSuccess = false;
            // Network threads are managed by NetworkManager and will be cleaned up automatically
            SceneManager.LoadScene("PlayMenu");
        }
        else if(this.isChangingSettings){
            this.isChangingSettings = false;
            this.isChangingSettingsOnClick = false;
            // Network threads are managed by NetworkManager and will be cleaned up automatically
            SceneManager.LoadScene("TableSettings");
        }

    }

    // Wczytanie stawki z pola input 'Bid'
    public void ReadInputBet(string inputBet)
    {
        if (inputBet.Length == 0)
        {
            this.betFieldText = null;
            return;
        }

        // Validate input is a valid positive integer
        if (!int.TryParse(inputBet, out int betAmount))
        {
            ShowPopup("Invalid bet amount. Please enter a valid number.");
            this.betFieldText = null;
            return;
        }

        if (betAmount <= 0)
        {
            ShowPopup("Bet amount must be greater than 0.");
            this.betFieldText = null;
            return;
        }

        this.betFieldText = inputBet;
        Debug.Log("Bet amount validated: " + this.betFieldText);
    }

    // Obs�uga przycisk�w z menu ruch�w,
    // wysy�anie odpowiednich zapyta� do serwera w ka�dym z nich
    // TODO wysy�anie ��da� mo�na ewentualnie przenie�� do osobnej klasy
    public void OnCheckButton()
    {
        if(this.readyToSendMove)
        {
            playerActionHandler.Check();
            this.readyToSendMove = false;
            ShowMenu(false);
        }
    }

    public void OnAllInButton()
    {
        if (this.readyToSendMove)
        {
            int playerChips = MyGameManager.Instance.MainPlayer.TokensCount;
            playerActionHandler.AllIn(playerChips);
            this.readyToSendMove = false;
            ShowMenu(false);
        }
    }

    public void OnPassButton()
    {
        if (this.readyToSendMove)
        {
            playerActionHandler.Fold();
            this.readyToSendMove = false;
            ShowMenu(false);
        }
    }
    // Bet/Raise button with validation
    public void OnBidButton()
    {
        if (!this.readyToSendMove)
            return;

        // Check if bet amount is provided
        if (string.IsNullOrEmpty(this.betFieldText))
        {
            ShowPopup("Please enter a bet amount.");
            return;
        }

        // Parse and validate bet amount
        if (!int.TryParse(this.betFieldText, out int betAmount))
        {
            ShowPopup("Invalid bet amount. Please enter a valid number.");
            return;
        }

        // Get player and table information
        int playerChips = MyGameManager.Instance.MainPlayer.TokensCount;
        int currentTableBid = this.gameTableState.CurrentBid;
        int playerCurrentBet = MyGameManager.Instance.MainPlayer.CurrentBet;

        // Validate bet amount using PlayerActionHandler
        if (!playerActionHandler.ValidateBetAmount(betAmount, playerChips, currentTableBid,
            playerCurrentBet, out string errorMessage))
        {
            ShowPopup(errorMessage);
            return;
        }

        // Use PlayerActionHandler to handle raise/bet
        if (playerActionHandler.Raise(betAmount, playerChips, currentTableBid, playerCurrentBet))
        {
            this.readyToSendMove = false;
            ShowMenu(false);
        }
    }

    // Wysy�anie zapytania do serwera o rozpocz�cie gry
    // TODO mo�e przenie�� kiedy� do osobnej klasy
    public void onStartGameButton()
    {
        string token = MyGameManager.Instance.clientToken;
        byte[] toSend = System.Text.Encoding.ASCII.GetBytes(token + ' ' + "6" + ' ');
        MyGameManager.Instance.mainServerConnection.stream.Write(toSend, 0, toSend.Length);
        MyGameManager.Instance.mainServerConnection.stream.Flush();

        byte[] readBuf = new byte[4096];
        StringBuilder menuRequestStr = new StringBuilder();
        int nrbyt = MyGameManager.Instance.mainServerConnection.stream.Read(readBuf, 0, readBuf.Length);
        MyGameManager.Instance.mainServerConnection.stream.Flush();
        menuRequestStr.AppendFormat("{0}", Encoding.ASCII.GetString(readBuf, 0, nrbyt));
        string[] response = menuRequestStr.ToString().Split(new string(":T:"));

        if (response[0] == "answer Z 1 ")
        {
            ShowPopup("Error: bad request");
        }
        else if (response[0] == "answer 6 1 ")
        {
            ShowPopup("The game has already started!");
            return;
        }
        else if (response[0] == "answer 6 2 ")
        {
            ShowPopup("There must be a minimum of 2 players to start the game");
            return;
        }
        else if (response[0] == "answer 6 A ")
        {
            ShowPopup("Something went wrong with sending information to the server, please try again later");
            return;
        }

        // Removed Thread.Sleep(1000) - it was blocking the main thread unnecessarily
        // The game start request is already sent and processed above
    }

    public void onNextGameButton()
    {
        NetworkHelper.WriteNetworkStream(MyGameManager.Instance.gameServerConnection.stream, "100 ");
         // na kanale od wiadomo�ci z gry, kiedy chcemy kolejn� tur� gry
        MyGameManager.Instance.gameServerConnection.stream.Flush();
    }

    public void onQuitTableButton()
    {
        //Debug.Log("Quit table button");
        string token = MyGameManager.Instance.clientToken;
        byte[] tosend = System.Text.Encoding.ASCII.GetBytes(token + ' ' + "4" + ' ');
        MyGameManager.Instance.mainServerConnection.stream.Write(tosend, 0, tosend.Length);
        MyGameManager.Instance.mainServerConnection.stream.Flush();

        byte[] readBuf = new byte[4096];
        StringBuilder menuRequestStr = new StringBuilder();
        int nrbyt = MyGameManager.Instance.mainServerConnection.stream.Read(readBuf, 0, readBuf.Length);
        MyGameManager.Instance.mainServerConnection.stream.Flush();
        menuRequestStr.AppendFormat("{0}", Encoding.ASCII.GetString(readBuf, 0, nrbyt));
        string[] response = menuRequestStr.ToString().Split(new string(":T:"));
        Debug.Log("response" + response[0]);
        if (response[0] == "answer Z 1 ")
        {
            ShowPopup("Error: bad request");
        }
        else if (response[0] == "answer 4 1 ")
        {
            ShowPopup("You can't leave the game while it's still ongoing!");
            return;
        }
        else if (response[0] == "answer 4 A ")
        {
            ShowPopup("Something went wrong with sending information to the server, please try again later");
            return;
        }
        else if (response[0] == "answer 4 0 ")
        {
            this.leftTableSuccess = true;
            SceneManager.LoadScene("PlayMenu");
        }
    }

    public void OnChangeSettingsButton()
    {
        isChangingSettingsOnClick = true;
        
        // TODO doda� nie wpuszczanie do tego ekranu, je�li nie siedzimy przy �adnym stoliku i odpowiedni Popup z info
        //SceneManager.LoadScene("TableSettings");
    }

    // ========== Manager Event Handlers ==========

    /// <summary>
    /// Handle game active state change from GameStateManager.
    /// </summary>
    private void OnGameActiveChanged(bool isActive)
    {
        this.isGameOn = isActive;
        Debug.Log($"Game active state changed: {isActive}");
    }

    /// <summary>
    /// Handle phase change from GameStateManager.
    /// </summary>
    private void OnPhaseChanged(string phaseName)
    {
        Debug.Log($"Phase changed to: {phaseName}");

        // Update RoundInfoUI
        if (roundInfoUI != null)
        {
            roundInfoUI.UpdatePhase(phaseName);
        }

        // Display phase change message
        if (infoMessageManager != null)
        {
            infoMessageManager.OnPhaseChanged(phaseName);
        }
    }

    /// <summary>
    /// Handle round change from GameStateManager.
    /// </summary>
    private void OnRoundChangedByManager(int roundNumber)
    {
        this.round = roundNumber;
        Debug.Log($"Round changed to: {roundNumber}");

        // Update RoundInfoUI
        if (roundInfoUI != null)
        {
            roundInfoUI.UpdateRound(roundNumber);
        }
    }

    /// <summary>
    /// Handle showdown phase change from GameStateManager.
    /// </summary>
    private void OnShowdownPhaseChanged(bool isShowdown)
    {
        this.isShowdownPhase = isShowdown;
        Debug.Log($"Showdown phase: {isShowdown}");
    }

    /// <summary>
    /// Handle player action sent from PlayerActionHandler.
    /// </summary>
    private void OnPlayerActionSent(string actionType, int amount)
    {
        Debug.Log($"Player action sent: {actionType}, amount: {amount}");
        // Network layer will handle sending to server
    }

    /// <summary>
    /// Handle main pot changed from BetManager.
    /// </summary>
    private void OnMainPotChanged(int newPot)
    {
        Debug.Log($"Main pot updated: {newPot}");

        // Update RoundInfoUI
        if (roundInfoUI != null)
        {
            roundInfoUI.UpdatePot(newPot);
        }

        // TODO: Update UI via UIController.UpdateMainPot(newPot)
    }

    /// <summary>
    /// Handle current bet changed from BetManager.
    /// </summary>
    private void OnCurrentBetChanged(int newBet)
    {
        Debug.Log($"Current bet updated: {newBet}");
        // TODO: Update UI via UIController.UpdateCurrentBet(newBet)
    }

    /// <summary>
    /// Handle player bet from BetManager.
    /// </summary>
    private void OnPlayerBet(string playerNick, int amount, string actionType)
    {
        Debug.Log($"{playerNick} {actionType} {amount}");

        // Display info message
        if (infoMessageManager != null)
        {
            infoMessageManager.OnPlayerAction(playerNick, actionType, amount);
        }
    }

    // TODO je�li dodamy tak� metod� do PopupText, wyrzuci�
    void ShowPopup(string text)
    {
        var popup = Instantiate(PopupWindow, transform.position, Quaternion.identity, transform);
        popup.GetComponent<TextMeshProUGUI>().text = text;
    }
}
