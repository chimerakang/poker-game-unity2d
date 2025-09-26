# Unity UI組件實現指南 - PokerCard.prefab
*作者：UI/UX設計師 | 撲克遊戲核心組件實現*

## 📋 實現目標

基於現有的 `CardsSprites.cs` 和撲克牌資源，實現完整的PokerCard組件系統：
- **5種顯示狀態**：Hidden（背面）、Revealed（正面）、Highlighted（高亮）、Discarded（棄用）、Winning（獲勝）
- **完整動畫系統**：發牌、翻牌、移動、收牌動畫
- **互動功能**：點擊、懸停、拖拽支援
- **效能優化**：Object Pool支援，記憶體友好

## 🎨 設計規範回顧

### 撲克牌視覺狀態
```css
/* 標準撲克牌 */
.poker-card {
  width: 80px;
  height: 112px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.3);
  transition: all 0.3s ease;
  background: white;
  border: 1px solid #ddd;
}

/* 高亮狀態 */
.poker-card.highlighted {
  transform: translateY(-8px);
  box-shadow: 0 0 20px rgba(255, 215, 0, 0.6);
  border: 2px solid #ffd700;
}

/* 獲勝狀態 */
.poker-card.winner {
  animation: winnerGlow 1s ease-in-out infinite alternate;
  border: 2px solid #ffd700;
}

@keyframes winnerGlow {
  from { box-shadow: 0 0 20px rgba(255, 215, 0, 0.6); }
  to { box-shadow: 0 0 30px rgba(255, 215, 0, 0.9); }
}

/* 棄牌狀態 */
.poker-card.discarded {
  opacity: 0.5;
  filter: grayscale(100%);
  transform: rotate(-5deg);
}

/* 背面狀態 */
.poker-card.hidden {
  background: linear-gradient(135deg, #1a1a1a, #2d2d2d);
  border: 1px solid #555;
}
```

## 🃏 卡牌數據結構

首先，讓我們改進現有的Card數據結構：

```csharp
// Card.cs (增強現有類別)
using UnityEngine;

[System.Serializable]
public enum Suit
{
    Hearts = 0,    // 紅心 ♥
    Spades = 1,    // 黑桃 ♠
    Diamonds = 2,  // 方塊 ♦
    Clubs = 3      // 梅花 ♣
}

[System.Serializable]
public enum CardRank
{
    Two = 2, Three = 3, Four = 4, Five = 5, Six = 6, Seven = 7, Eight = 8,
    Nine = 9, Ten = 10, Jack = 11, Queen = 12, King = 13, Ace = 14
}

[System.Serializable]
public enum CardDisplayState
{
    Hidden,       // 背面向上
    Revealed,     // 正面顯示
    Highlighted,  // 高亮選中
    Discarded,    // 已棄用
    Winning       // 獲勝組合
}

[System.Serializable]
public class Card
{
    public Suit suit;
    public CardRank rank;

    public Card(Suit suit, CardRank rank)
    {
        this.suit = suit;
        this.rank = rank;
    }

    public int GetSpriteIndex()
    {
        // 根據CardsSprites.cs的註釋計算sprite索引
        // 1. 紅心: 2-13, Ace (索引 0-12)
        // 2. 黑桃: 2-13, Ace (索引 13-25)
        // 3. 方塊: 2-13, Ace (索引 26-38)
        // 4. 梅花: 2-13, Ace (索引 39-51)

        int suitOffset = (int)suit * 13;
        int rankOffset;

        if (rank == CardRank.Ace)
            rankOffset = 12; // Ace在最後
        else
            rankOffset = (int)rank - 2; // 2-King

        return suitOffset + rankOffset;
    }

    public int GetBackSpriteIndex()
    {
        return 52; // 背面sprite索引
    }

    public Color GetSuitColor()
    {
        switch (suit)
        {
            case Suit.Hearts:
            case Suit.Diamonds:
                return new Color(0.8f, 0.2f, 0.2f, 1f); // 紅色
            case Suit.Spades:
            case Suit.Clubs:
                return new Color(0.1f, 0.1f, 0.1f, 1f); // 黑色
            default:
                return Color.black;
        }
    }

    public string GetDisplayText()
    {
        string rankStr = rank == CardRank.Jack ? "J" :
                        rank == CardRank.Queen ? "Q" :
                        rank == CardRank.King ? "K" :
                        rank == CardRank.Ace ? "A" :
                        ((int)rank).ToString();

        string suitStr = suit == Suit.Hearts ? "♥" :
                        suit == Suit.Spades ? "♠" :
                        suit == Suit.Diamonds ? "♦" :
                        suit == Suit.Clubs ? "♣" : "";

        return rankStr + suitStr;
    }

    public override string ToString()
    {
        return GetDisplayText();
    }
}
```

## 🔧 PokerCard組件實現

```csharp
// PokerCard.cs
using UnityEngine;
using UnityEngine.UI;
using UnityEngine.Events;
using TMPro;
using DG.Tweening;
using System.Collections;

public class PokerCard : BaseUIComponent
{
    [Header("Card Configuration")]
    [SerializeField] private Card cardData;
    [SerializeField] private CardDisplayState currentState = CardDisplayState.Hidden;
    [SerializeField] private bool isInteractable = true;

    [Header("Component References")]
    [SerializeField] private Image cardImage;
    [SerializeField] private Image cardBack;
    [SerializeField] private Image highlightBorder;
    [SerializeField] private Image glowEffect;
    [SerializeField] private TextMeshProUGUI cardText;
    [SerializeField] private ParticleSystem winParticles;

    [Header("Animation Settings")]
    [SerializeField] private float flipDuration = 0.3f;
    [SerializeField] private float moveDuration = 0.5f;
    [SerializeField] private float highlightDuration = 0.2f;
    [SerializeField] private AnimationCurve flipCurve = AnimationCurve.EaseInOut(0, 0, 1, 1);

    [Header("Audio")]
    [SerializeField] private AudioClip flipSound;
    [SerializeField] private AudioClip moveSound;
    [SerializeField] private AudioClip highlightSound;
    [SerializeField] private AudioClip winSound;

    [Header("Visual Effects")]
    [SerializeField] private Color highlightColor = new Color(1f, 0.84f, 0f, 1f); // Gold
    [SerializeField] private Color winGlowColor = new Color(1f, 0.84f, 0f, 0.8f);
    [SerializeField] private float glowIntensity = 2f;

    // Events
    [System.Serializable]
    public class CardEvent : UnityEvent<PokerCard> { }

    public CardEvent OnCardClick = new CardEvent();
    public CardEvent OnCardHover = new CardEvent();
    public CardEvent OnCardSelect = new CardEvent();
    public CardEvent OnCardDeselect = new CardEvent();

    // Private variables
    private CardsSprites cardSprites;
    private AudioSource audioSource;
    private Vector3 originalPosition;
    private Vector3 originalScale;
    private Quaternion originalRotation;
    private bool isFlipping = false;
    private bool isMoving = false;
    private Sequence currentAnimation;

    protected override void Initialize()
    {
        // 獲取組件引用
        cardSprites = FindObjectOfType<CardsSprites>();
        audioSource = GetComponent<AudioSource>();
        if (audioSource == null)
        {
            audioSource = gameObject.AddComponent<AudioSource>();
            audioSource.playOnAwake = false;
        }

        // 儲存原始變換
        originalPosition = transform.localPosition;
        originalScale = transform.localScale;
        originalRotation = transform.localRotation;

        SetupEventListeners();
        SetupVisualComponents();
    }

    protected override void SetupComponent()
    {
        UpdateCardVisual();
        SetDisplayState(currentState);
    }

    private void SetupEventListeners()
    {
        // 添加事件觸發器
        var eventTrigger = gameObject.GetComponent<UnityEngine.EventSystems.EventTrigger>();
        if (eventTrigger == null)
            eventTrigger = gameObject.AddComponent<UnityEngine.EventSystems.EventTrigger>();

        // 點擊事件
        var clickEntry = new UnityEngine.EventSystems.EventTrigger.Entry();
        clickEntry.eventID = UnityEngine.EventSystems.EventTriggerType.PointerClick;
        clickEntry.callback.AddListener((data) => OnCardClicked());
        eventTrigger.triggers.Add(clickEntry);

        // 懸停進入事件
        var hoverEnterEntry = new UnityEngine.EventSystems.EventTrigger.Entry();
        hoverEnterEntry.eventID = UnityEngine.EventSystems.EventTriggerType.PointerEnter;
        hoverEnterEntry.callback.AddListener((data) => OnCardHoverEnter());
        eventTrigger.triggers.Add(hoverEnterEntry);

        // 懸停離開事件
        var hoverExitEntry = new UnityEngine.EventSystems.EventTrigger.Entry();
        hoverExitEntry.eventID = UnityEngine.EventSystems.EventTriggerType.PointerExit;
        hoverExitEntry.callback.AddListener((data) => OnCardHoverExit());
        eventTrigger.triggers.Add(hoverExitEntry);
    }

    private void SetupVisualComponents()
    {
        // 確保所有視覺組件正確設置
        if (cardImage == null) cardImage = transform.Find("CardFront")?.GetComponent<Image>();
        if (cardBack == null) cardBack = transform.Find("CardBack")?.GetComponent<Image>();
        if (highlightBorder == null) highlightBorder = transform.Find("HighlightBorder")?.GetComponent<Image>();
        if (glowEffect == null) glowEffect = transform.Find("GlowEffect")?.GetComponent<Image>();
        if (cardText == null) cardText = GetComponentInChildren<TextMeshProUGUI>();
        if (winParticles == null) winParticles = GetComponentInChildren<ParticleSystem>();

        // 初始化視覺狀態
        if (highlightBorder != null)
        {
            highlightBorder.color = highlightColor;
            highlightBorder.gameObject.SetActive(false);
        }

        if (glowEffect != null)
        {
            glowEffect.color = winGlowColor;
            glowEffect.gameObject.SetActive(false);
        }

        if (winParticles != null)
        {
            winParticles.Stop();
        }
    }

    public void SetCard(Card card)
    {
        cardData = card;
        UpdateCardVisual();
        Log($"Card set to: {card}");
    }

    public void SetCard(Suit suit, CardRank rank)
    {
        SetCard(new Card(suit, rank));
    }

    private void UpdateCardVisual()
    {
        if (cardData == null || cardSprites == null) return;

        // 更新正面圖片
        if (cardImage != null && cardSprites.cardsSpriteSerialization != null)
        {
            int spriteIndex = cardData.GetSpriteIndex();
            if (spriteIndex < cardSprites.cardsSpriteSerialization.Length)
            {
                cardImage.sprite = cardSprites.cardsSpriteSerialization[spriteIndex];
            }
        }

        // 更新背面圖片
        if (cardBack != null && cardSprites.cardsSpriteSerialization != null)
        {
            int backIndex = cardData.GetBackSpriteIndex();
            if (backIndex < cardSprites.cardsSpriteSerialization.Length)
            {
                cardBack.sprite = cardSprites.cardsSpriteSerialization[backIndex];
            }
        }

        // 更新文字顯示
        if (cardText != null)
        {
            cardText.text = cardData.GetDisplayText();
            cardText.color = cardData.GetSuitColor();
        }
    }

    public void SetDisplayState(CardDisplayState state, bool animated = true)
    {
        if (currentState == state) return;

        CardDisplayState previousState = currentState;
        currentState = state;

        if (animated)
        {
            AnimateStateTransition(previousState, state);
        }
        else
        {
            ApplyStateImmediate(state);
        }

        Log($"Card state changed: {previousState} -> {state}");
    }

    private void AnimateStateTransition(CardDisplayState from, CardDisplayState to)
    {
        // 停止當前動畫
        if (currentAnimation != null)
        {
            currentAnimation.Kill();
        }

        currentAnimation = DOTween.Sequence();

        switch (to)
        {
            case CardDisplayState.Revealed:
                if (from == CardDisplayState.Hidden)
                {
                    AnimateFlip(true);
                }
                else
                {
                    AnimateReveal();
                }
                break;

            case CardDisplayState.Hidden:
                if (from == CardDisplayState.Revealed)
                {
                    AnimateFlip(false);
                }
                else
                {
                    AnimateHide();
                }
                break;

            case CardDisplayState.Highlighted:
                AnimateHighlight(true);
                break;

            case CardDisplayState.Discarded:
                AnimateDiscard();
                break;

            case CardDisplayState.Winning:
                AnimateWinning();
                break;
        }

        // 如果從非Highlighted狀態切換，取消高亮
        if (from == CardDisplayState.Highlighted && to != CardDisplayState.Highlighted)
        {
            AnimateHighlight(false);
        }
    }

    private void ApplyStateImmediate(CardDisplayState state)
    {
        switch (state)
        {
            case CardDisplayState.Hidden:
                ShowBack();
                ResetVisualEffects();
                break;

            case CardDisplayState.Revealed:
                ShowFront();
                ResetVisualEffects();
                break;

            case CardDisplayState.Highlighted:
                ShowFront();
                ShowHighlight(true);
                break;

            case CardDisplayState.Discarded:
                ShowFront();
                ApplyDiscardedEffect();
                break;

            case CardDisplayState.Winning:
                ShowFront();
                ShowWinningEffect(true);
                break;
        }
    }

    #region Animation Methods

    private void AnimateFlip(bool showFront)
    {
        isFlipping = true;
        PlaySound(flipSound);

        currentAnimation.Append(transform.DORotateY(90f, flipDuration * 0.5f)
            .SetEase(flipCurve))
            .AppendCallback(() =>
            {
                if (showFront) ShowFront();
                else ShowBack();
            })
            .Append(transform.DORotateY(0f, flipDuration * 0.5f)
            .SetEase(flipCurve))
            .OnComplete(() => isFlipping = false);
    }

    private void AnimateReveal()
    {
        ShowFront();
        currentAnimation.Append(transform.DOScale(originalScale * 1.1f, 0.1f))
            .Append(transform.DOScale(originalScale, 0.1f));
    }

    private void AnimateHide()
    {
        ShowBack();
        ResetVisualEffects();
    }

    private void AnimateHighlight(bool highlight)
    {
        PlaySound(highlightSound);

        if (highlight)
        {
            // 高亮動畫
            currentAnimation.Append(transform.DOLocalMoveY(originalPosition.y + 10f, highlightDuration))
                .Join(transform.DOScale(originalScale * 1.05f, highlightDuration))
                .AppendCallback(() => ShowHighlight(true));
        }
        else
        {
            // 取消高亮動畫
            ShowHighlight(false);
            currentAnimation.Append(transform.DOLocalMove(originalPosition, highlightDuration))
                .Join(transform.DOScale(originalScale, highlightDuration));
        }
    }

    private void AnimateDiscard()
    {
        currentAnimation.Append(transform.DOScale(originalScale * 0.9f, 0.2f))
            .Join(transform.DORotate(originalRotation.eulerAngles + new Vector3(0, 0, -5f), 0.2f))
            .AppendCallback(() => ApplyDiscardedEffect());
    }

    private void AnimateWinning()
    {
        PlaySound(winSound);

        // 獲勝動畫序列
        currentAnimation.Append(transform.DOScale(originalScale * 1.2f, 0.3f))
            .Append(transform.DOScale(originalScale * 1.1f, 0.2f))
            .AppendCallback(() => ShowWinningEffect(true))
            .Append(transform.DOPunchRotation(new Vector3(0, 0, 10f), 0.5f, 10, 1f));
    }

    public void AnimateMoveTo(Vector3 targetPosition, float duration = 0f, System.Action onComplete = null)
    {
        float actualDuration = duration > 0 ? duration : moveDuration;
        isMoving = true;
        PlaySound(moveSound);

        transform.DOLocalMove(targetPosition, actualDuration)
            .SetEase(Ease.OutCubic)
            .OnComplete(() =>
            {
                isMoving = false;
                originalPosition = targetPosition;
                onComplete?.Invoke();
            });
    }

    public void AnimateDeal(Vector3 fromPosition, Vector3 toPosition, float delay = 0f, System.Action onComplete = null)
    {
        transform.localPosition = fromPosition;
        transform.localScale = Vector3.zero;

        var sequence = DOTween.Sequence();

        if (delay > 0)
        {
            sequence.AppendInterval(delay);
        }

        sequence.Append(transform.DOScale(originalScale, 0.2f))
            .Join(transform.DOLocalMove(toPosition, moveDuration).SetEase(Ease.OutCubic))
            .OnComplete(() =>
            {
                originalPosition = toPosition;
                onComplete?.Invoke();
            });

        PlaySound(moveSound);
    }

    #endregion

    #region Visual Effect Methods

    private void ShowFront()
    {
        if (cardImage != null) cardImage.gameObject.SetActive(true);
        if (cardBack != null) cardBack.gameObject.SetActive(false);
        if (cardText != null) cardText.gameObject.SetActive(true);
    }

    private void ShowBack()
    {
        if (cardImage != null) cardImage.gameObject.SetActive(false);
        if (cardBack != null) cardBack.gameObject.SetActive(true);
        if (cardText != null) cardText.gameObject.SetActive(false);
    }

    private void ShowHighlight(bool show)
    {
        if (highlightBorder != null)
        {
            highlightBorder.gameObject.SetActive(show);
            if (show)
            {
                highlightBorder.DOFade(1f, 0.1f);
            }
        }
    }

    private void ShowWinningEffect(bool show)
    {
        if (glowEffect != null)
        {
            glowEffect.gameObject.SetActive(show);
            if (show)
            {
                // 發光脈衝效果
                glowEffect.DOFade(glowIntensity, 0.5f)
                    .SetLoops(-1, LoopType.Yoyo)
                    .SetEase(Ease.InOutSine);
            }
            else
            {
                glowEffect.DOKill();
                glowEffect.color = new Color(winGlowColor.r, winGlowColor.g, winGlowColor.b, 0f);
            }
        }

        if (winParticles != null)
        {
            if (show)
            {
                winParticles.Play();
            }
            else
            {
                winParticles.Stop();
            }
        }
    }

    private void ApplyDiscardedEffect()
    {
        // 變灰效果
        if (cardImage != null)
        {
            cardImage.color = new Color(0.5f, 0.5f, 0.5f, 0.7f);
        }

        if (cardText != null)
        {
            cardText.color = new Color(cardText.color.r, cardText.color.g, cardText.color.b, 0.5f);
        }
    }

    private void ResetVisualEffects()
    {
        // 重置所有視覺效果
        ShowHighlight(false);
        ShowWinningEffect(false);

        if (cardImage != null)
        {
            cardImage.color = Color.white;
        }

        if (cardText != null && cardData != null)
        {
            Color textColor = cardData.GetSuitColor();
            cardText.color = textColor;
        }

        transform.localPosition = originalPosition;
        transform.localScale = originalScale;
        transform.localRotation = originalRotation;
    }

    #endregion

    #region Event Handlers

    private void OnCardClicked()
    {
        if (!isInteractable || isFlipping || isMoving) return;

        Log($"Card clicked: {cardData}");

        // 點擊脈衝效果
        transform.DOScale(originalScale * 0.95f, 0.1f)
            .OnComplete(() => transform.DOScale(originalScale, 0.1f));

        OnCardClick.Invoke(this);
    }

    private void OnCardHoverEnter()
    {
        if (!isInteractable || isFlipping || isMoving) return;

        // 懸停效果
        if (currentState != CardDisplayState.Highlighted)
        {
            transform.DOScale(originalScale * 1.05f, 0.15f);
        }

        OnCardHover.Invoke(this);
    }

    private void OnCardHoverExit()
    {
        if (!isInteractable || isFlipping || isMoving) return;

        // 取消懸停效果
        if (currentState != CardDisplayState.Highlighted)
        {
            transform.DOScale(originalScale, 0.15f);
        }
    }

    #endregion

    #region Public Interface

    public Card GetCard() => cardData;
    public CardDisplayState GetDisplayState() => currentState;
    public bool IsRevealed() => currentState == CardDisplayState.Revealed || currentState == CardDisplayState.Highlighted || currentState == CardDisplayState.Winning;
    public bool IsInteractable() => isInteractable && !isFlipping && !isMoving;

    public void Reveal(bool animated = true)
    {
        SetDisplayState(CardDisplayState.Revealed, animated);
    }

    public void Hide(bool animated = true)
    {
        SetDisplayState(CardDisplayState.Hidden, animated);
    }

    public void Highlight(bool animated = true)
    {
        SetDisplayState(CardDisplayState.Highlighted, animated);
    }

    public void Discard(bool animated = true)
    {
        SetDisplayState(CardDisplayState.Discarded, animated);
    }

    public void SetAsWinner(bool animated = true)
    {
        SetDisplayState(CardDisplayState.Winning, animated);
    }

    public override void SetInteractable(bool interactable)
    {
        isInteractable = interactable;
    }

    public void ResetCard()
    {
        DOTween.Kill(transform);
        if (currentAnimation != null)
        {
            currentAnimation.Kill();
            currentAnimation = null;
        }

        isFlipping = false;
        isMoving = false;

        SetDisplayState(CardDisplayState.Hidden, false);
        ResetVisualEffects();
    }

    #endregion

    private void PlaySound(AudioClip clip)
    {
        if (audioSource != null && clip != null)
        {
            audioSource.PlayOneShot(clip, 0.5f);
        }
    }

    private void OnDestroy()
    {
        DOTween.Kill(transform);
        if (currentAnimation != null)
        {
            currentAnimation.Kill();
        }
    }
}
```

## 📁 Prefab結構設計

### Unity Hierarchy結構
```
PokerCard (Root)
├── CardFront (Image - 撲克牌正面)
├── CardBack (Image - 撲克牌背面)
├── HighlightBorder (Image - 高亮邊框)
├── GlowEffect (Image - 發光效果)
├── CardText (TextMeshPro - 卡牌標記)
└── WinParticles (Particle System - 獲勝特效)
```

### 組件配置清單

**Root GameObject (PokerCard)**
- RectTransform: Width=80, Height=112
- PokerCard Script
- AudioSource
- EventTrigger
- Canvas Group (用於透明度控制)

**CardFront**
- Image: 顯示撲克牌正面
- 預設: Active=false

**CardBack**
- Image: 顯示撲克牌背面
- 預設: Active=true

**HighlightBorder**
- Image: 金色邊框效果
- Color: Gold (#FFD700)
- 預設: Active=false

**GlowEffect**
- Image: 發光效果
- 使用Glow材質
- 預設: Active=false

**CardText**
- TextMeshProUGUI: 顯示牌面值
- Font: 12pt, Bold
- Alignment: Center

**WinParticles**
- Particle System: 獲勝慶祝效果
- Max Particles: 20
- Shape: Circle
- 預設: Stopped

## 🎯 使用範例

### 基本使用
```csharp
// 創建和設置卡牌
PokerCard card = Instantiate(pokerCardPrefab).GetComponent<PokerCard>();
card.SetCard(Suit.Hearts, CardRank.Ace);

// 翻牌動畫
card.Reveal(true);

// 高亮卡牌
card.Highlight(true);

// 設為獲勝卡牌
card.SetAsWinner(true);

// 移動卡牌
card.AnimateMoveTo(targetPosition, 0.5f, () => {
    Debug.Log("卡牌移動完成");
});

// 添加事件監聽
card.OnCardClick.AddListener((clickedCard) => {
    Debug.Log($"點擊了卡牌: {clickedCard.GetCard()}");
});
```

### 發牌動畫
```csharp
public void DealCardsToPlayer(List<Card> cards, Transform playerHand)
{
    for (int i = 0; i < cards.Count; i++)
    {
        PokerCard cardObj = cardPool.GetCard();
        cardObj.SetCard(cards[i]);

        Vector3 dealerPos = dealerPosition.position;
        Vector3 targetPos = playerHand.position + Vector3.right * (i * cardSpacing);

        cardObj.AnimateDeal(dealerPos, targetPos, i * 0.2f, () => {
            // 發牌完成後翻牌
            cardObj.Reveal(true);
        });
    }
}
```

## 🎮 Object Pool支援

```csharp
// CardPool.cs
using System.Collections.Generic;
using UnityEngine;

public class CardPool : MonoBehaviour
{
    [Header("Pool Settings")]
    [SerializeField] private GameObject pokerCardPrefab;
    [SerializeField] private int poolSize = 52;
    [SerializeField] private Transform poolParent;

    private Queue<PokerCard> availableCards = new Queue<PokerCard>();
    private List<PokerCard> usedCards = new List<PokerCard>();

    private void Start()
    {
        InitializePool();
    }

    private void InitializePool()
    {
        for (int i = 0; i < poolSize; i++)
        {
            GameObject cardObj = Instantiate(pokerCardPrefab, poolParent);
            PokerCard card = cardObj.GetComponent<PokerCard>();

            cardObj.SetActive(false);
            availableCards.Enqueue(card);
        }
    }

    public PokerCard GetCard()
    {
        PokerCard card;

        if (availableCards.Count > 0)
        {
            card = availableCards.Dequeue();
        }
        else
        {
            // 如果池中沒有可用卡牌，創建新的
            GameObject cardObj = Instantiate(pokerCardPrefab, poolParent);
            card = cardObj.GetComponent<PokerCard>();
        }

        card.gameObject.SetActive(true);
        card.ResetCard();
        usedCards.Add(card);

        return card;
    }

    public void ReturnCard(PokerCard card)
    {
        if (usedCards.Contains(card))
        {
            usedCards.Remove(card);
            card.ResetCard();
            card.gameObject.SetActive(false);
            availableCards.Enqueue(card);
        }
    }

    public void ReturnAllCards()
    {
        for (int i = usedCards.Count - 1; i >= 0; i--)
        {
            ReturnCard(usedCards[i]);
        }
    }
}
```

## 🔊 音效和特效整合

### 所需音效檔案
```
Assets/Audio/Cards/
├── card-flip.wav      // 翻牌音效
├── card-move.wav      // 移動音效
├── card-highlight.wav // 高亮音效
├── card-win.wav       // 獲勝音效
└── card-deal.wav      // 發牌音效
```

### 粒子特效設置
```csharp
// 獲勝粒子效果配置
Main Module:
- Max Particles: 20
- Start Speed: 2-4
- Start Size: 0.1-0.3
- Start Color: Gold gradient

Emission:
- Rate over Time: 0
- Bursts: 1 burst of 10 particles

Shape:
- Shape: Circle
- Radius: 0.5

Velocity over Lifetime:
- Linear: Y axis 1-3
- Random: XZ axes ±1

Color over Lifetime:
- Alpha: 1 to 0 over lifetime
```

## 📝 測試檢查清單

### 功能測試
- [ ] 所有5種顯示狀態正確切換
- [ ] 翻牌動畫流暢自然
- [ ] 高亮效果明顯可見
- [ ] 獲勝動畫吸引注意
- [ ] 棄牌效果清楚表達狀態
- [ ] 音效正確觸發
- [ ] 事件回調正常工作

### 效能測試
- [ ] Object Pool正確回收卡牌
- [ ] 大量卡牌同時動畫不卡頓
- [ ] 記憶體使用穩定
- [ ] 在移動設備上運行順暢

### 視覺品質測試
- [ ] 卡牌圖片清晰銳利
- [ ] 顏色和對比度適當
- [ ] 動畫過渡自然流暢
- [ ] 特效不會過於分散注意力
- [ ] 在不同解析度下顯示正確

---

這個PokerCard.prefab實現指南提供了完整的撲克牌組件系統，支援所有必要的遊戲功能和視覺效果。Unity開發者可以按照這個指南實現功能完整、效能優化的撲克牌組件。

下一步我將為PlayerInfoCard.prefab提供實現指導。