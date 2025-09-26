# Unity UI實現指導手冊 v1.0
*目標對象：Unity開發者 | 作者：UI/UX設計師 | 日期：2025年9月25日*

## 🎯 實現概覽

本指導手冊為Unity開發者提供詳細的UI組件庫實現和場景重構指導，基於已完成的設計系統規範。

### 優先級工作順序
1. **P1 - 關鍵** (本週)：核心UI組件Prefab製作
2. **P2 - 高** (下週)：遊戲專用組件實現
3. **P3 - 中** (第3週)：場景重構和整合
4. **P4 - 低** (第4週)：優化和打磨

---

## 🏗️ 專案結構組織

### 1. 新增資料夾結構
請在Assets中建立以下結構：

```
Assets/
├── UI System/                    # 新增：統一UI系統
│   ├── Core Components/          # 核心UI組件
│   │   ├── Buttons/
│   │   ├── Cards/
│   │   ├── Inputs/
│   │   └── Layouts/
│   ├── Game Components/          # 遊戲專用組件
│   │   ├── Poker/
│   │   ├── Player/
│   │   └── Table/
│   ├── Scripts/                  # UI系統腳本
│   │   ├── Core/
│   │   ├── Components/
│   │   └── Managers/
│   ├── Resources/                # UI資源
│   │   ├── Colors/
│   │   ├── Fonts/
│   │   └── Animations/
│   └── Examples/                 # 使用範例
│       ├── Scenes/
│       └── Prefabs/
```

### 2. 整合現有資源
保留並整合現有的優質資源：
- `Assets/Dark UI/` → 作為基礎UI元素來源
- `Assets/FreeButtonSet/` → 按鈕組件基礎
- `Assets/Sprites/Playing Cards/` → 遊戲視覺資源
- `Assets/Free UI Click Sound Effects Pack/` → 音效資源

---

## 🔧 核心組件實現

### 1. 基礎UI組件腳本

#### BaseUIComponent.cs - UI組件基礎類別
```csharp
using UnityEngine;
using UnityEngine.UI;
using DG.Tweening;
using TMPro;

namespace PokerGame.UI
{
    /// <summary>
    /// 所有UI組件的基礎類別，提供統一的動畫和狀態管理
    /// </summary>
    public abstract class BaseUIComponent : MonoBehaviour
    {
        [Header("Base Animation Settings")]
        [SerializeField] protected float animationDuration = 0.3f;
        [SerializeField] protected Ease animationEase = Ease.OutCubic;
        [SerializeField] protected bool animateOnEnable = true;

        protected RectTransform rectTransform;
        protected CanvasGroup canvasGroup;

        protected virtual void Awake()
        {
            rectTransform = GetComponent<RectTransform>();
            canvasGroup = GetComponent<CanvasGroup>() ?? gameObject.AddComponent<CanvasGroup>();
        }

        protected virtual void OnEnable()
        {
            if (animateOnEnable)
                Show(true);
        }

        /// <summary>
        /// 顯示UI組件
        /// </summary>
        /// <param name="animated">是否使用動畫</param>
        public virtual void Show(bool animated = true)
        {
            gameObject.SetActive(true);

            if (animated)
            {
                canvasGroup.alpha = 0f;
                transform.localScale = Vector3.one * 0.8f;

                canvasGroup.DOFade(1f, animationDuration).SetEase(animationEase);
                transform.DOScale(Vector3.one, animationDuration).SetEase(animationEase);
            }
            else
            {
                canvasGroup.alpha = 1f;
                transform.localScale = Vector3.one;
            }
        }

        /// <summary>
        /// 隱藏UI組件
        /// </summary>
        /// <param name="animated">是否使用動畫</param>
        public virtual void Hide(bool animated = true)
        {
            if (animated)
            {
                canvasGroup.DOFade(0f, animationDuration).SetEase(animationEase)
                    .OnComplete(() => gameObject.SetActive(false));
                transform.DOScale(Vector3.one * 0.8f, animationDuration).SetEase(animationEase);
            }
            else
            {
                gameObject.SetActive(false);
            }
        }

        /// <summary>
        /// 設置組件互動性
        /// </summary>
        /// <param name="interactable">是否可互動</param>
        public virtual void SetInteractable(bool interactable)
        {
            canvasGroup.interactable = interactable;
            canvasGroup.blocksRaycasts = interactable;
            canvasGroup.alpha = interactable ? 1f : 0.6f;
        }
    }
}
```

#### StandardButton.cs - 標準化按鈕組件
```csharp
using UnityEngine;
using UnityEngine.UI;
using UnityEngine.Events;
using TMPro;
using DG.Tweening;

namespace PokerGame.UI
{
    /// <summary>
    /// 標準化按鈕組件，支援多種樣式和狀態
    /// </summary>
    public class StandardButton : BaseUIComponent
    {
        [Header("Button Settings")]
        [SerializeField] private Button button;
        [SerializeField] private TextMeshProUGUI buttonText;
        [SerializeField] private Image buttonImage;
        [SerializeField] private Image iconImage;

        [Header("Button Style")]
        [SerializeField] private ButtonStyle buttonStyle = ButtonStyle.Primary;
        [SerializeField] private ButtonSize buttonSize = ButtonSize.Medium;

        [Header("Visual States")]
        [SerializeField] private ButtonStyleConfig[] styleConfigs;

        [Header("Audio")]
        [SerializeField] private AudioClip clickSound;
        [SerializeField] private AudioClip hoverSound;

        public UnityEvent OnClick => button.onClick;
        public Button Button => button;

        protected override void Awake()
        {
            base.Awake();
            SetupButton();
        }

        private void SetupButton()
        {
            if (button == null) button = GetComponent<Button>();
            if (buttonText == null) buttonText = GetComponentInChildren<TextMeshProUGUI>();
            if (buttonImage == null) buttonImage = GetComponent<Image>();

            // 設置按鈕事件
            button.onClick.AddListener(OnButtonClick);

            // 設置hover效果
            var trigger = gameObject.GetComponent<UnityEngine.EventSystems.EventTrigger>();
            if (trigger == null) trigger = gameObject.AddComponent<UnityEngine.EventSystems.EventTrigger>();

            AddEventTrigger(trigger, UnityEngine.EventSystems.EventTriggerType.PointerEnter, OnPointerEnter);
            AddEventTrigger(trigger, UnityEngine.EventSystems.EventTriggerType.PointerExit, OnPointerExit);

            ApplyButtonStyle();
            ApplyButtonSize();
        }

        /// <summary>
        /// 設置按鈕文字
        /// </summary>
        public void SetButtonText(string text)
        {
            if (buttonText != null)
                buttonText.text = text;
        }

        /// <summary>
        /// 設置按鈕圖標
        /// </summary>
        public void SetButtonIcon(Sprite icon)
        {
            if (iconImage != null)
            {
                iconImage.sprite = icon;
                iconImage.gameObject.SetActive(icon != null);
            }
        }

        /// <summary>
        /// 設置按鈕樣式
        /// </summary>
        public void SetButtonStyle(ButtonStyle style)
        {
            buttonStyle = style;
            ApplyButtonStyle();
        }

        private void ApplyButtonStyle()
        {
            var config = GetStyleConfig(buttonStyle);
            if (config == null) return;

            if (buttonImage != null)
            {
                buttonImage.color = config.backgroundColor;
                buttonImage.sprite = config.backgroundSprite;
            }

            if (buttonText != null)
            {
                buttonText.color = config.textColor;
                buttonText.fontSize = config.fontSize;
            }

            // 設置按鈕導航色彩
            var colors = button.colors;
            colors.normalColor = config.backgroundColor;
            colors.highlightedColor = config.hoverColor;
            colors.pressedColor = config.pressedColor;
            colors.disabledColor = config.disabledColor;
            button.colors = colors;
        }

        private void ApplyButtonSize()
        {
            var sizeConfig = GetSizeConfig(buttonSize);
            if (sizeConfig == null) return;

            rectTransform.sizeDelta = sizeConfig.size;

            if (buttonText != null)
                buttonText.fontSize = sizeConfig.fontSize;
        }

        private void OnButtonClick()
        {
            // 播放點擊音效
            if (clickSound != null && AudioManager.Instance != null)
                AudioManager.Instance.PlaySFX(clickSound);

            // 按鈕點擊動畫
            transform.DOScale(0.95f, 0.1f).SetEase(Ease.OutCubic)
                .OnComplete(() => transform.DOScale(1f, 0.1f).SetEase(Ease.OutCubic));
        }

        private void OnPointerEnter()
        {
            // 播放hover音效
            if (hoverSound != null && AudioManager.Instance != null)
                AudioManager.Instance.PlaySFX(hoverSound);

            // hover動畫
            transform.DOScale(1.05f, 0.15f).SetEase(Ease.OutCubic);
        }

        private void OnPointerExit()
        {
            transform.DOScale(1f, 0.15f).SetEase(Ease.OutCubic);
        }

        // Helper methods...
        private ButtonStyleConfig GetStyleConfig(ButtonStyle style) { /* 實現 */ }
        private ButtonSizeConfig GetSizeConfig(ButtonSize size) { /* 實現 */ }
        private void AddEventTrigger(UnityEngine.EventSystems.EventTrigger trigger,
            UnityEngine.EventSystems.EventTriggerType eventType,
            System.Action action) { /* 實現 */ }
    }

    [System.Serializable]
    public class ButtonStyleConfig
    {
        public ButtonStyle style;
        public Color backgroundColor = Color.white;
        public Color textColor = Color.black;
        public Color hoverColor = Color.gray;
        public Color pressedColor = Color.darkGray;
        public Color disabledColor = Color.gray;
        public Sprite backgroundSprite;
        public float fontSize = 14f;
    }

    [System.Serializable]
    public class ButtonSizeConfig
    {
        public ButtonSize size;
        public Vector2 sizeValue = new Vector2(120, 44);
        public float fontSize = 14f;
    }

    public enum ButtonStyle
    {
        Primary,    // 主要按鈕 - 金色
        Secondary,  // 次要按鈕 - 灰色
        Danger,     // 危險按鈕 - 紅色
        Success,    // 成功按鈕 - 綠色
        Info,       // 資訊按鈕 - 藍色
        Ghost       // 透明按鈕
    }

    public enum ButtonSize
    {
        Small,      // 小按鈕 - 32px高度
        Medium,     // 中等按鈕 - 44px高度
        Large       // 大按鈕 - 56px高度
    }
}
```

### 2. 遊戲專用組件實現

#### PokerCard.cs - 撲克牌組件
```csharp
using UnityEngine;
using UnityEngine.UI;
using DG.Tweening;
using PokerGameClasses;

namespace PokerGame.UI
{
    /// <summary>
    /// 撲克牌UI組件，支援翻牌動畫和狀態顯示
    /// </summary>
    public class PokerCard : BaseUIComponent
    {
        [Header("Card Settings")]
        [SerializeField] private Image cardImage;
        [SerializeField] private Image cardBack;
        [SerializeField] private Image highlightBorder;
        [SerializeField] private ParticleSystem winnerEffect;

        [Header("Card Resources")]
        [SerializeField] private Sprite[] cardSprites; // 52張牌的圖片
        [SerializeField] private Sprite cardBackSprite;
        [SerializeField] private Color highlightColor = Color.yellow;

        private Card cardData;
        private bool isRevealed = false;
        private CardDisplayState currentState = CardDisplayState.Hidden;

        public Card CardData => cardData;
        public bool IsRevealed => isRevealed;
        public CardDisplayState CurrentState => currentState;

        /// <summary>
        /// 設置撲克牌數據
        /// </summary>
        public void SetCard(Card card)
        {
            cardData = card;
            UpdateCardVisual();
        }

        /// <summary>
        /// 翻牌動畫
        /// </summary>
        public void FlipCard(bool reveal, bool animated = true)
        {
            isRevealed = reveal;

            if (animated)
            {
                // Y軸旋轉180度翻牌動畫
                transform.DORotateY(90f, animationDuration * 0.5f)
                    .SetEase(Ease.InCubic)
                    .OnComplete(() =>
                    {
                        UpdateCardVisual();
                        transform.DORotateY(reveal ? 180f : 0f, animationDuration * 0.5f)
                            .SetEase(Ease.OutCubic);
                    });
            }
            else
            {
                UpdateCardVisual();
                transform.rotation = Quaternion.Euler(0, reveal ? 180f : 0f, 0);
            }
        }

        /// <summary>
        /// 設置卡牌顯示狀態
        /// </summary>
        public void SetCardState(CardDisplayState state)
        {
            currentState = state;
            ApplyCardState();
        }

        /// <summary>
        /// 播放獲勝動畫
        /// </summary>
        public void PlayWinnerAnimation()
        {
            SetCardState(CardDisplayState.Winning);

            if (winnerEffect != null)
                winnerEffect.Play();

            // 閃爍動畫
            var sequence = DOTween.Sequence();
            sequence.Append(highlightBorder.DOFade(1f, 0.3f))
                   .Append(highlightBorder.DOFade(0.3f, 0.3f))
                   .SetLoops(-1, LoopType.Yoyo);
        }

        private void UpdateCardVisual()
        {
            if (cardData == null) return;

            if (isRevealed)
            {
                cardImage.gameObject.SetActive(true);
                cardBack.gameObject.SetActive(false);

                // 根據牌的花色和點數設置對應圖片
                int spriteIndex = GetCardSpriteIndex(cardData);
                if (spriteIndex >= 0 && spriteIndex < cardSprites.Length)
                {
                    cardImage.sprite = cardSprites[spriteIndex];
                }
            }
            else
            {
                cardImage.gameObject.SetActive(false);
                cardBack.gameObject.SetActive(true);
                cardBack.sprite = cardBackSprite;
            }
        }

        private void ApplyCardState()
        {
            switch (currentState)
            {
                case CardDisplayState.Hidden:
                    canvasGroup.alpha = 1f;
                    highlightBorder.gameObject.SetActive(false);
                    break;

                case CardDisplayState.Revealed:
                    canvasGroup.alpha = 1f;
                    highlightBorder.gameObject.SetActive(false);
                    break;

                case CardDisplayState.Highlighted:
                    highlightBorder.gameObject.SetActive(true);
                    highlightBorder.color = highlightColor;
                    transform.DOScale(1.1f, 0.2f).SetEase(Ease.OutCubic);
                    break;

                case CardDisplayState.Discarded:
                    canvasGroup.alpha = 0.5f;
                    highlightBorder.gameObject.SetActive(false);
                    break;

                case CardDisplayState.Winning:
                    highlightBorder.gameObject.SetActive(true);
                    highlightBorder.color = Color.gold;
                    break;
            }
        }

        private int GetCardSpriteIndex(Card card)
        {
            // 將Card對象轉換為精靈索引
            // A=1, 2=2, ..., K=13, 每個花色13張
            int suitOffset = (int)card.Suit * 13;
            int rankIndex = (int)card.Rank - 1;
            return suitOffset + rankIndex;
        }
    }

    public enum CardDisplayState
    {
        Hidden,      // 背面朝上
        Revealed,    // 正面顯示
        Highlighted, // 高亮選中
        Discarded,   // 已棄用
        Winning      // 獲勝組合
    }
}
```

#### PlayerInfoCard.cs - 玩家資訊卡片組件
```csharp
using UnityEngine;
using UnityEngine.UI;
using TMPro;
using DG.Tweening;
using PokerGameClasses;

namespace PokerGame.UI
{
    /// <summary>
    /// 玩家資訊顯示卡片
    /// </summary>
    public class PlayerInfoCard : BaseUIComponent
    {
        [Header("Player Info UI")]
        [SerializeField] private Image avatarImage;
        [SerializeField] private TextMeshProUGUI playerNameText;
        [SerializeField] private TextMeshProUGUI chipsAmountText;
        [SerializeField] private TextMeshProUGUI currentBetText;
        [SerializeField] private TextMeshProUGUI timerText;
        [SerializeField] private Image statusIndicator;
        [SerializeField] private Image dealerButton;

        [Header("Visual States")]
        [SerializeField] private Image cardBorder;
        [SerializeField] private Color normalBorderColor = Color.clear;
        [SerializeField] private Color currentTurnColor = Color.yellow;
        [SerializeField] private Color foldedColor = Color.gray;

        [Header("Timer Settings")]
        [SerializeField] private Image timerFillImage;
        [SerializeField] private float timerDuration = 30f;

        private PlayerState playerData;
        private Coroutine timerCoroutine;

        /// <summary>
        /// 更新玩家資訊
        /// </summary>
        public void UpdatePlayerInfo(PlayerState player)
        {
            playerData = player;

            if (playerNameText != null)
                playerNameText.text = player.Nick;

            if (chipsAmountText != null)
                chipsAmountText.text = $"💰 {player.Chips:N0}";

            if (currentBetText != null)
                currentBetText.text = player.CurrentBet > 0 ? $"🎯 {player.CurrentBet:N0}" : "";

            // 更新頭像（如果有的話）
            if (avatarImage != null && !string.IsNullOrEmpty(player.AvatarUrl))
            {
                // 載入頭像的邏輯
                LoadPlayerAvatar(player.AvatarUrl);
            }
        }

        /// <summary>
        /// 設置玩家狀態
        /// </summary>
        public void SetPlayerState(PlayerTurnState state)
        {
            switch (state)
            {
                case PlayerTurnState.WaitingForTurn:
                    SetBorderColor(normalBorderColor);
                    SetCardAlpha(1f);
                    StopTimer();
                    break;

                case PlayerTurnState.CurrentTurn:
                    SetBorderColor(currentTurnColor);
                    SetCardAlpha(1f);
                    StartTimer();
                    PlayCurrentTurnAnimation();
                    break;

                case PlayerTurnState.Folded:
                    SetBorderColor(foldedColor);
                    SetCardAlpha(0.5f);
                    StopTimer();
                    PlayFoldAnimation();
                    break;

                case PlayerTurnState.AllIn:
                    SetBorderColor(Color.red);
                    SetCardAlpha(1f);
                    StopTimer();
                    PlayAllInAnimation();
                    break;
            }
        }

        /// <summary>
        /// 設置莊家按鈕
        /// </summary>
        public void SetDealerButton(bool isDealer)
        {
            if (dealerButton != null)
                dealerButton.gameObject.SetActive(isDealer);
        }

        /// <summary>
        /// 開始倒數計時器
        /// </summary>
        public void StartTimer()
        {
            if (timerCoroutine != null)
                StopCoroutine(timerCoroutine);

            timerCoroutine = StartCoroutine(TimerCountdown());
        }

        /// <summary>
        /// 停止計時器
        /// </summary>
        public void StopTimer()
        {
            if (timerCoroutine != null)
            {
                StopCoroutine(timerCoroutine);
                timerCoroutine = null;
            }

            if (timerText != null)
                timerText.gameObject.SetActive(false);

            if (timerFillImage != null)
                timerFillImage.gameObject.SetActive(false);
        }

        private void SetBorderColor(Color color)
        {
            if (cardBorder != null)
            {
                cardBorder.color = color;
                cardBorder.gameObject.SetActive(color != Color.clear);
            }
        }

        private void SetCardAlpha(float alpha)
        {
            canvasGroup.alpha = alpha;
        }

        private void PlayCurrentTurnAnimation()
        {
            // 脈衝動畫表示輪到該玩家
            transform.DOScale(1.05f, 0.8f)
                .SetEase(Ease.InOutSine)
                .SetLoops(-1, LoopType.Yoyo);
        }

        private void PlayFoldAnimation()
        {
            // 停止脈衝動畫
            transform.DOKill();
            transform.localScale = Vector3.one;

            // 灰化效果
            var images = GetComponentsInChildren<Image>();
            foreach (var img in images)
            {
                img.DOColor(Color.gray, 0.3f);
            }
        }

        private void PlayAllInAnimation()
        {
            // 停止其他動畫
            transform.DOKill();
            transform.localScale = Vector3.one;

            // All-in閃爍效果
            var sequence = DOTween.Sequence();
            sequence.Append(cardBorder.DOColor(Color.red, 0.3f))
                   .Append(cardBorder.DOColor(Color.white, 0.3f))
                   .SetLoops(3, LoopType.Yoyo);
        }

        private System.Collections.IEnumerator TimerCountdown()
        {
            float timeLeft = timerDuration;

            if (timerText != null)
                timerText.gameObject.SetActive(true);

            if (timerFillImage != null)
                timerFillImage.gameObject.SetActive(true);

            while (timeLeft > 0)
            {
                if (timerText != null)
                    timerText.text = $"⏱ {Mathf.Ceil(timeLeft)}s";

                if (timerFillImage != null)
                    timerFillImage.fillAmount = timeLeft / timerDuration;

                // 時間緊急時變紅
                if (timeLeft <= 10f)
                {
                    if (timerText != null)
                        timerText.color = Color.red;
                }

                timeLeft -= Time.deltaTime;
                yield return null;
            }

            // 時間到
            StopTimer();
        }

        private void LoadPlayerAvatar(string avatarUrl)
        {
            // 實現頭像載入邏輯
            // 可以使用UnityWebRequest載入網路圖片
        }
    }

    public enum PlayerTurnState
    {
        WaitingForTurn,
        CurrentTurn,
        Folded,
        AllIn
    }
}
```

---

## 📋 Prefab製作檢查清單

### 核心UI組件 Prefabs（本週完成）
- [ ] **StandardButton.prefab**
  - [ ] Primary樣式（金色）
  - [ ] Secondary樣式（灰色）
  - [ ] Danger樣式（紅色）
  - [ ] 所有尺寸變體（Small/Medium/Large）
  - [ ] 音效整合
  - [ ] 動畫效果

- [ ] **InfoCard.prefab**
  - [ ] 基於Dark UI的卡片樣式
  - [ ] 響應式佈局
  - [ ] 淡入淡出動畫

- [ ] **TextInput.prefab**
  - [ ] 統一輸入框樣式
  - [ ] Focus狀態視覺回饋
  - [ ] 驗證錯誤提示

### 遊戲專用組件 Prefabs（下週完成）
- [ ] **PokerCard.prefab**
  - [ ] 翻牌動畫系統
  - [ ] 5種顯示狀態支援
  - [ ] 獲勝特效整合

- [ ] **PlayerInfoCard.prefab**
  - [ ] 玩家資訊顯示
  - [ ] 狀態指示器
  - [ ] 倒數計時器

- [ ] **ChipStack.prefab**
  - [ ] 3D視覺效果
  - [ ] 動態堆疊動畫
  - [ ] 不同面額樣式

### 佈局系統 Prefabs（第3週完成）
- [ ] **SceneHeader.prefab**
  - [ ] 統一場景標題
  - [ ] 返回按鈕整合

- [ ] **NavigationPanel.prefab**
  - [ ] 底部導航列
  - [ ] 頁面指示器

---

## 🎮 場景重構優先順序

### 第1優先級：核心遊戲場景
1. **Table.unity**（遊戲主桌面）
   - 使用新的PokerCard和PlayerInfoCard組件
   - 整合統一的操作按鈕
   - 實現響應式佈局

2. **MainMenu.unity**（主選單）
   - 替換為StandardButton組件
   - 統一視覺風格
   - 新增場景轉換動畫

### 第2優先級：認證和選單場景
3. **SignInMenu.unity, Login.unity, CreatePlayer.unity**
   - 統一表單樣式
   - 整合TextInput組件
   - 新增載入狀態指示

4. **PlayMenu.unity, SettingsMenu.unity**
   - 重構為卡片式佈局
   - 統一按鈕樣式
   - 改善資訊架構

### 第3優先級：輔助場景
5. **其餘Menu場景**
   - 套用設計系統
   - 統一視覺語言
   - 優化用戶流程

---

## 🔊 音效整合指導

### AudioManager.cs - 音效管理系統
```csharp
using UnityEngine;

namespace PokerGame.Audio
{
    /// <summary>
    /// 統一音效管理系統
    /// </summary>
    public class AudioManager : MonoBehaviour
    {
        public static AudioManager Instance { get; private set; }

        [Header("Audio Sources")]
        [SerializeField] private AudioSource musicSource;
        [SerializeField] private AudioSource sfxSource;

        [Header("UI Sound Effects")]
        [SerializeField] private AudioClip buttonClick;
        [SerializeField] private AudioClip buttonHover;
        [SerializeField] private AudioClip sceneTransition;
        [SerializeField] private AudioClip notification;

        [Header("Game Sound Effects")]
        [SerializeField] private AudioClip cardDeal;
        [SerializeField] private AudioClip cardFlip;
        [SerializeField] private AudioClip chipPlace;
        [SerializeField] private AudioClip chipCollect;
        [SerializeField] private AudioClip timerTick;

        void Awake()
        {
            if (Instance != null && Instance != this)
            {
                Destroy(gameObject);
                return;
            }

            Instance = this;
            DontDestroyOnLoad(gameObject);
        }

        public void PlaySFX(AudioClip clip)
        {
            if (clip != null && sfxSource != null)
                sfxSource.PlayOneShot(clip);
        }

        public void PlayMusic(AudioClip clip)
        {
            if (clip != null && musicSource != null)
            {
                musicSource.clip = clip;
                musicSource.Play();
            }
        }

        // 預設音效播放方法
        public void PlayButtonClick() => PlaySFX(buttonClick);
        public void PlayButtonHover() => PlaySFX(buttonHover);
        public void PlayCardDeal() => PlaySFX(cardDeal);
        public void PlayCardFlip() => PlaySFX(cardFlip);
        public void PlayChipPlace() => PlaySFX(chipPlace);
    }
}
```

### 音效資源配置
將現有的 `Assets/Free UI Click Sound Effects Pack/AUDIO/` 中的音效檔案對應到AudioManager：

1. **UI音效**
   - `click1.wav` → buttonClick
   - `hover1.wav` → buttonHover
   - `transition1.wav` → sceneTransition

2. **遊戲音效**（需要新增）
   - 發牌音效
   - 翻牌音效
   - 籌碼音效
   - 計時器音效

---

## ⚡ 效能優化指導

### 1. 物件池系統
```csharp
namespace PokerGame.UI
{
    /// <summary>
    /// UI物件池管理器，避免頻繁創建銷毀UI物件
    /// </summary>
    public class UIObjectPool : MonoBehaviour
    {
        [Header("Pool Settings")]
        [SerializeField] private int initialPoolSize = 10;
        [SerializeField] private GameObject prefab;

        private Queue<GameObject> pool = new Queue<GameObject>();

        void Start()
        {
            InitializePool();
        }

        private void InitializePool()
        {
            for (int i = 0; i < initialPoolSize; i++)
            {
                GameObject obj = Instantiate(prefab);
                obj.SetActive(false);
                pool.Enqueue(obj);
            }
        }

        public GameObject GetFromPool()
        {
            if (pool.Count > 0)
            {
                GameObject obj = pool.Dequeue();
                obj.SetActive(true);
                return obj;
            }
            else
            {
                return Instantiate(prefab);
            }
        }

        public void ReturnToPool(GameObject obj)
        {
            obj.SetActive(false);
            pool.Enqueue(obj);
        }
    }
}
```

### 2. 記憶體管理最佳實踐
- 使用 `ObjectPool` 管理撲克牌和籌碼物件
- 及時清理事件監聽器
- 避免在Update中進行重複的UI更新
- 使用 `LayoutGroup` 的時候設定適當的 `Child Controls Size`

### 3. 動畫效能優化
- 使用DOTween進行UI動畫（已整合）
- 避免同時播放過多動畫
- 在移動裝置上限制粒子效果數量

---

## 📱 響應式佈局實現

### ResponsiveLayout.cs - 響應式佈局管理器
```csharp
using UnityEngine;
using UnityEngine.UI;

namespace PokerGame.UI
{
    /// <summary>
    /// 響應式佈局管理器，根據螢幕尺寸調整UI佈局
    /// </summary>
    public class ResponsiveLayout : MonoBehaviour
    {
        [Header("Breakpoints")]
        [SerializeField] private float mobileBreakpoint = 768f;
        [SerializeField] private float tabletBreakpoint = 1024f;

        [Header("Layout Configurations")]
        [SerializeField] private LayoutConfiguration mobileLayout;
        [SerializeField] private LayoutConfiguration tabletLayout;
        [SerializeField] private LayoutConfiguration desktopLayout;

        private RectTransform rectTransform;
        private DeviceType currentDeviceType;

        void Start()
        {
            rectTransform = GetComponent<RectTransform>();
            UpdateLayout();
        }

        void Update()
        {
            if (Screen.width != lastScreenWidth)
            {
                lastScreenWidth = Screen.width;
                UpdateLayout();
            }
        }

        private void UpdateLayout()
        {
            DeviceType newDeviceType = GetDeviceType();

            if (newDeviceType != currentDeviceType)
            {
                currentDeviceType = newDeviceType;
                ApplyLayoutConfiguration(GetCurrentLayoutConfiguration());
            }
        }

        private DeviceType GetDeviceType()
        {
            if (Screen.width <= mobileBreakpoint)
                return DeviceType.Mobile;
            else if (Screen.width <= tabletBreakpoint)
                return DeviceType.Tablet;
            else
                return DeviceType.Desktop;
        }

        private LayoutConfiguration GetCurrentLayoutConfiguration()
        {
            switch (currentDeviceType)
            {
                case DeviceType.Mobile: return mobileLayout;
                case DeviceType.Tablet: return tabletLayout;
                case DeviceType.Desktop: return desktopLayout;
                default: return desktopLayout;
            }
        }

        private void ApplyLayoutConfiguration(LayoutConfiguration config)
        {
            if (config == null) return;

            // 應用佈局配置
            var layoutGroup = GetComponent<LayoutGroup>();
            if (layoutGroup is HorizontalOrVerticalLayoutGroup hvlg)
            {
                hvlg.spacing = config.spacing;
                hvlg.padding = config.padding;
            }

            // 調整子物件大小
            foreach (Transform child in transform)
            {
                var childRect = child.GetComponent<RectTransform>();
                if (childRect != null)
                {
                    childRect.localScale = Vector3.one * config.scaleFactor;
                }
            }
        }

        private float lastScreenWidth;

        [System.Serializable]
        public class LayoutConfiguration
        {
            public float spacing = 10f;
            public RectOffset padding = new RectOffset(10, 10, 10, 10);
            public float scaleFactor = 1f;
        }

        private enum DeviceType
        {
            Mobile,
            Tablet,
            Desktop
        }
    }
}
```

---

## ✅ 驗收標準

### 組件品質檢查
每個完成的組件必須滿足：
1. **視覺一致性**：符合設計系統規範
2. **響應式支援**：在所有目標解析度正常顯示
3. **動畫流暢度**：60fps流暢動畫
4. **音效整合**：適當的音效回饋
5. **無障礙性**：支援基本無障礙功能

### 效能要求
- 場景載入時間 < 2秒
- UI動畫幀率 > 30fps（移動端）> 60fps（PC端）
- 記憶體使用 < 500MB（移動端）

### 程式碼品質
- 遵循C#編碼規範
- 適當的註解和文檔
- 單一職責原則
- 易於擴展和維護

---

## 🆘 支援和協調

### 設計師支援
如果在實現過程中遇到以下問題，請聯繫設計師：
- 視覺效果不確定
- 動畫細節需要調整
- 響應式佈局問題
- 新增組件需求

### 團隊協調點
- **每日站會**：報告實現進度和遇到的問題
- **週中審查**：展示完成的組件供設計師檢查
- **週末整合**：與其他開發者協調整合工作

### 預期時程
- **第1週**：核心UI組件實現（StandardButton, InfoCard, TextInput）
- **第2週**：遊戲專用組件實現（PokerCard, PlayerInfoCard, ChipStack）
- **第3週**：場景重構和整合
- **第4週**：優化、測試和修正

---

*此指導手冊將根據實現進度持續更新。有任何問題請及時與設計師溝通。*