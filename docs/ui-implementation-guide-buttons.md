# Unity UI組件實現指南 - StandardButton.prefab
*作者：UI/UX設計師 | 支援Unity開發者第二階段任務*

## 📋 實現目標

基於第一階段制定的設計系統規範，實現標準化的按鈕組件系統，包含：
- **3種按鈕樣式**：Primary（主要）、Secondary（次要）、Danger（危險）
- **3種尺寸規格**：Large（大）、Medium（中）、Small（小）
- **完整狀態系統**：Normal、Hover、Pressed、Disabled
- **動畫過渡效果**：流暢的狀態切換

## 🎨 設計規範回顧

### 按鈕樣式定義
```css
/* Primary Button - 主要動作按鈕 */
.btn-primary {
  background: linear-gradient(135deg, #ffd700, #ffed4e);
  border: 2px solid #d4af37;
  border-radius: 8px;
  color: #1a1a1a;
  font-weight: 600;
  box-shadow: 0 2px 8px rgba(255, 215, 0, 0.2);
}

/* Secondary Button - 次要動作按鈕 */
.btn-secondary {
  background: linear-gradient(135deg, #2d2d2d, #404040);
  border: 2px solid #555555;
  color: #ffffff;
  font-weight: 500;
}

/* Danger Button - 危險動作按鈕 */
.btn-danger {
  background: linear-gradient(135deg, #dc3545, #e74c3c);
  border: 2px solid #c82333;
  color: #ffffff;
  font-weight: 600;
}
```

### 尺寸規格
```css
/* Large - 大尺寸按鈕 */
.btn-large {
  min-width: 160px;
  min-height: 54px;
  font-size: 16px;
  padding: 16px 32px;
  border-radius: 10px;
}

/* Medium - 中尺寸按鈕 */
.btn-medium {
  min-width: 120px;
  min-height: 44px;
  font-size: 14px;
  padding: 12px 24px;
  border-radius: 8px;
}

/* Small - 小尺寸按鈕 */
.btn-small {
  min-width: 80px;
  min-height: 36px;
  font-size: 12px;
  padding: 8px 16px;
  border-radius: 6px;
}
```

## 🔧 Unity實現步驟

### 第一步：建立BaseUIComponent架構

在 `Assets/Scripts/UserInterface/Core/` 創建基礎組件類：

```csharp
// BaseUIComponent.cs
using UnityEngine;
using UnityEngine.UI;
using DG.Tweening; // 使用DOTween進行動畫

public abstract class BaseUIComponent : MonoBehaviour
{
    [Header("Animation Settings")]
    [SerializeField] protected float animationDuration = 0.3f;
    [SerializeField] protected AnimationCurve animationCurve = AnimationCurve.EaseInOut(0, 0, 1, 1);
    [SerializeField] protected bool useAnimations = true;

    [Header("Debug Settings")]
    [SerializeField] protected bool debugMode = false;

    protected virtual void Awake()
    {
        Initialize();
    }

    protected virtual void Start()
    {
        SetupComponent();
    }

    protected abstract void Initialize();
    protected abstract void SetupComponent();

    public virtual void Show(bool animated = true)
    {
        if (animated && useAnimations)
        {
            transform.DOScale(Vector3.one, animationDuration)
                     .SetEase(animationCurve)
                     .From(Vector3.zero);
        }
        gameObject.SetActive(true);
    }

    public virtual void Hide(bool animated = true)
    {
        if (animated && useAnimations)
        {
            transform.DOScale(Vector3.zero, animationDuration)
                     .SetEase(animationCurve)
                     .OnComplete(() => gameObject.SetActive(false));
        }
        else
        {
            gameObject.SetActive(false);
        }
    }

    public virtual void SetInteractable(bool interactable) { }

    protected void Log(string message)
    {
        if (debugMode)
        {
            Debug.Log($"[{GetType().Name}] {message}");
        }
    }
}
```

### 第二步：實現StandardButton組件

```csharp
// StandardButton.cs
using UnityEngine;
using UnityEngine.UI;
using UnityEngine.Events;
using TMPro;
using DG.Tweening;

[System.Serializable]
public enum ButtonStyle
{
    Primary,
    Secondary,
    Danger
}

[System.Serializable]
public enum ButtonSize
{
    Large,
    Medium,
    Small
}

[System.Serializable]
public class ButtonVisualState
{
    public Sprite backgroundSprite;
    public Color backgroundColor;
    public Color textColor;
    public Color borderColor;
    public Vector3 scale = Vector3.one;
    public float shadowIntensity = 1f;
}

public class StandardButton : BaseUIComponent
{
    [Header("Button Configuration")]
    [SerializeField] private ButtonStyle buttonStyle = ButtonStyle.Primary;
    [SerializeField] private ButtonSize buttonSize = ButtonSize.Medium;

    [Header("Component References")]
    [SerializeField] private Button button;
    [SerializeField] private TextMeshProUGUI buttonText;
    [SerializeField] private Image buttonImage;
    [SerializeField] private Image borderImage;
    [SerializeField] private Shadow buttonShadow;

    [Header("Visual States")]
    [SerializeField] private ButtonVisualState normalState;
    [SerializeField] private ButtonVisualState hoverState;
    [SerializeField] private ButtonVisualState pressedState;
    [SerializeField] private ButtonVisualState disabledState;

    [Header("Audio")]
    [SerializeField] private AudioClip hoverSound;
    [SerializeField] private AudioClip clickSound;

    // Public Events
    public UnityEvent OnClick { get => button.onClick; }
    public UnityEvent OnHover = new UnityEvent();
    public UnityEvent OnPress = new UnityEvent();

    // Private variables
    private AudioSource audioSource;
    private Vector3 originalScale;
    private bool isInteractable = true;

    protected override void Initialize()
    {
        // 獲取或創建組件引用
        if (button == null) button = GetComponent<Button>();
        if (buttonText == null) buttonText = GetComponentInChildren<TextMeshProUGUI>();
        if (buttonImage == null) buttonImage = GetComponent<Image>();

        audioSource = GetComponent<AudioSource>();
        if (audioSource == null)
        {
            audioSource = gameObject.AddComponent<AudioSource>();
            audioSource.playOnAwake = false;
        }

        originalScale = transform.localScale;
        SetupEventListeners();
    }

    protected override void SetupComponent()
    {
        ApplyButtonStyle();
        ApplyButtonSize();
        SetState(ButtonState.Normal);
    }

    private void SetupEventListeners()
    {
        // 按鈕點擊事件
        button.onClick.AddListener(OnButtonClick);

        // 鼠標/觸控事件
        var eventTrigger = gameObject.GetComponent<UnityEngine.EventSystems.EventTrigger>();
        if (eventTrigger == null)
            eventTrigger = gameObject.AddComponent<UnityEngine.EventSystems.EventTrigger>();

        // Hover Enter
        var hoverEnter = new UnityEngine.EventSystems.EventTrigger.Entry();
        hoverEnter.eventID = UnityEngine.EventSystems.EventTriggerType.PointerEnter;
        hoverEnter.callback.AddListener((data) => OnButtonHover());
        eventTrigger.triggers.Add(hoverEnter);

        // Hover Exit
        var hoverExit = new UnityEngine.EventSystems.EventTrigger.Entry();
        hoverExit.eventID = UnityEngine.EventSystems.EventTriggerType.PointerExit;
        hoverExit.callback.AddListener((data) => OnButtonHoverExit());
        eventTrigger.triggers.Add(hoverExit);

        // Press Down
        var pressDown = new UnityEngine.EventSystems.EventTrigger.Entry();
        pressDown.eventID = UnityEngine.EventSystems.EventTriggerType.PointerDown;
        pressDown.callback.AddListener((data) => OnButtonPress());
        eventTrigger.triggers.Add(pressDown);

        // Press Up
        var pressUp = new UnityEngine.EventSystems.EventTrigger.Entry();
        pressUp.eventID = UnityEngine.EventSystems.EventTriggerType.PointerUp;
        pressUp.callback.AddListener((data) => OnButtonRelease());
        eventTrigger.triggers.Add(pressUp);
    }

    private void ApplyButtonStyle()
    {
        switch (buttonStyle)
        {
            case ButtonStyle.Primary:
                SetupPrimaryStyle();
                break;
            case ButtonStyle.Secondary:
                SetupSecondaryStyle();
                break;
            case ButtonStyle.Danger:
                SetupDangerStyle();
                break;
        }
    }

    private void SetupPrimaryStyle()
    {
        // Primary按鈕樣式配置
        normalState.backgroundColor = new Color(1f, 0.843f, 0f, 1f); // Gold
        normalState.textColor = new Color(0.1f, 0.1f, 0.1f, 1f); // Dark text
        normalState.borderColor = new Color(0.831f, 0.686f, 0.216f, 1f); // Dark gold

        hoverState.backgroundColor = new Color(1f, 0.929f, 0.310f, 1f); // Lighter gold
        hoverState.textColor = normalState.textColor;
        hoverState.borderColor = normalState.borderColor;
        hoverState.scale = Vector3.one * 1.05f;

        pressedState.backgroundColor = new Color(0.831f, 0.686f, 0.216f, 1f); // Darker gold
        pressedState.textColor = normalState.textColor;
        pressedState.borderColor = normalState.borderColor;
        pressedState.scale = Vector3.one * 0.95f;

        disabledState.backgroundColor = new Color(0.5f, 0.5f, 0.5f, 0.5f);
        disabledState.textColor = new Color(0.7f, 0.7f, 0.7f, 1f);
        disabledState.borderColor = new Color(0.4f, 0.4f, 0.4f, 1f);
    }

    private void SetupSecondaryStyle()
    {
        // Secondary按鈕樣式配置
        normalState.backgroundColor = new Color(0.176f, 0.176f, 0.176f, 1f); // #2d2d2d
        normalState.textColor = Color.white;
        normalState.borderColor = new Color(0.333f, 0.333f, 0.333f, 1f); // #555555

        hoverState.backgroundColor = new Color(0.251f, 0.251f, 0.251f, 1f); // #404040
        hoverState.textColor = Color.white;
        hoverState.borderColor = new Color(0.4f, 0.4f, 0.4f, 1f);
        hoverState.scale = Vector3.one * 1.02f;

        pressedState.backgroundColor = new Color(0.137f, 0.137f, 0.137f, 1f); // Darker
        pressedState.textColor = Color.white;
        pressedState.borderColor = normalState.borderColor;
        pressedState.scale = Vector3.one * 0.98f;

        disabledState.backgroundColor = new Color(0.2f, 0.2f, 0.2f, 0.5f);
        disabledState.textColor = new Color(0.6f, 0.6f, 0.6f, 1f);
        disabledState.borderColor = new Color(0.3f, 0.3f, 0.3f, 1f);
    }

    private void SetupDangerStyle()
    {
        // Danger按鈕樣式配置
        normalState.backgroundColor = new Color(0.863f, 0.208f, 0.271f, 1f); // #dc3545
        normalState.textColor = Color.white;
        normalState.borderColor = new Color(0.784f, 0.118f, 0.200f, 1f); // #c82333

        hoverState.backgroundColor = new Color(0.906f, 0.298f, 0.235f, 1f); // #e74c3c
        hoverState.textColor = Color.white;
        hoverState.borderColor = normalState.borderColor;
        hoverState.scale = Vector3.one * 1.03f;

        pressedState.backgroundColor = new Color(0.722f, 0.149f, 0.200f, 1f); // Darker red
        pressedState.textColor = Color.white;
        pressedState.borderColor = normalState.borderColor;
        pressedState.scale = Vector3.one * 0.97f;

        disabledState.backgroundColor = new Color(0.5f, 0.3f, 0.3f, 0.5f);
        disabledState.textColor = new Color(0.8f, 0.6f, 0.6f, 1f);
        disabledState.borderColor = new Color(0.4f, 0.2f, 0.2f, 1f);
    }

    private void ApplyButtonSize()
    {
        RectTransform rectTransform = GetComponent<RectTransform>();

        switch (buttonSize)
        {
            case ButtonSize.Large:
                rectTransform.sizeDelta = new Vector2(160, 54);
                buttonText.fontSize = 16;
                break;
            case ButtonSize.Medium:
                rectTransform.sizeDelta = new Vector2(120, 44);
                buttonText.fontSize = 14;
                break;
            case ButtonSize.Small:
                rectTransform.sizeDelta = new Vector2(80, 36);
                buttonText.fontSize = 12;
                break;
        }
    }

    public void SetState(ButtonState state)
    {
        if (!isInteractable && state != ButtonState.Disabled) return;

        ButtonVisualState targetState = GetStateConfig(state);
        ApplyVisualState(targetState, state != ButtonState.Normal);
    }

    private ButtonVisualState GetStateConfig(ButtonState state)
    {
        switch (state)
        {
            case ButtonState.Hover: return hoverState;
            case ButtonState.Pressed: return pressedState;
            case ButtonState.Disabled: return disabledState;
            default: return normalState;
        }
    }

    private void ApplyVisualState(ButtonVisualState state, bool animate)
    {
        float duration = animate && useAnimations ? 0.15f : 0f;

        // 背景顏色動畫
        if (buttonImage != null)
        {
            buttonImage.DOColor(state.backgroundColor, duration);
        }

        // 文字顏色動畫
        if (buttonText != null)
        {
            buttonText.DOColor(state.textColor, duration);
        }

        // 邊框顏色動畫（如果有邊框圖片）
        if (borderImage != null)
        {
            borderImage.DOColor(state.borderColor, duration);
        }

        // 縮放動畫
        transform.DOScale(state.scale, duration).SetEase(Ease.OutCubic);

        // 陰影效果調整
        if (buttonShadow != null)
        {
            var shadowColor = buttonShadow.effectColor;
            shadowColor.a = state.shadowIntensity * 0.3f;
            buttonShadow.effectColor = shadowColor;
        }
    }

    // 事件處理方法
    private void OnButtonClick()
    {
        if (!isInteractable) return;

        PlaySound(clickSound);

        // 點擊動畫效果
        transform.DOScale(originalScale * 0.95f, 0.1f)
                .OnComplete(() => transform.DOScale(originalScale, 0.1f));

        Log($"Button '{gameObject.name}' clicked");
    }

    private void OnButtonHover()
    {
        if (!isInteractable) return;

        SetState(ButtonState.Hover);
        PlaySound(hoverSound);
        OnHover.Invoke();
    }

    private void OnButtonHoverExit()
    {
        if (!isInteractable) return;

        SetState(ButtonState.Normal);
    }

    private void OnButtonPress()
    {
        if (!isInteractable) return;

        SetState(ButtonState.Pressed);
        OnPress.Invoke();
    }

    private void OnButtonRelease()
    {
        if (!isInteractable) return;

        SetState(ButtonState.Hover);
    }

    private void PlaySound(AudioClip clip)
    {
        if (audioSource != null && clip != null)
        {
            audioSource.PlayOneShot(clip, 0.7f);
        }
    }

    // 公共介面方法
    public void SetButtonText(string text)
    {
        if (buttonText != null)
        {
            buttonText.text = text;
        }
    }

    public void SetButtonStyle(ButtonStyle style)
    {
        buttonStyle = style;
        ApplyButtonStyle();
        SetState(ButtonState.Normal);
    }

    public void SetButtonSize(ButtonSize size)
    {
        buttonSize = size;
        ApplyButtonSize();
    }

    public override void SetInteractable(bool interactable)
    {
        isInteractable = interactable;
        button.interactable = interactable;

        SetState(interactable ? ButtonState.Normal : ButtonState.Disabled);
    }

    // 便利方法
    public void SetAsPrimary() => SetButtonStyle(ButtonStyle.Primary);
    public void SetAsSecondary() => SetButtonStyle(ButtonStyle.Secondary);
    public void SetAsDanger() => SetButtonStyle(ButtonStyle.Danger);
}

public enum ButtonState
{
    Normal,
    Hover,
    Pressed,
    Disabled
}
```

## 📁 Prefab創建步驟

### 第三步：在Unity中創建Prefab

1. **創建基礎GameObject**
   - 在Scene中創建空的GameObject，命名為"StandardButton"
   - 添加Canvas Renderer和Image組件（作為背景）

2. **設置RectTransform**
   ```
   Width: 120px (Medium size default)
   Height: 44px
   Anchor: Center
   Pivot: Center (0.5, 0.5)
   ```

3. **添加子物件**
   ```
   StandardButton (Root)
   ├── Background (Image - 按鈕背景)
   ├── Border (Image - 按鈕邊框，可選)
   ├── Text (TextMeshPro - 按鈕文字)
   └── Shadow (Shadow組件)
   ```

4. **組件配置**
   - 在Root添加：StandardButton script, Button, AudioSource
   - 在Text添加：TextMeshProUGUI
   - 在Background添加：Image, Shadow

5. **連接Inspector引用**
   ```
   Button -> 連接到Button組件
   Button Text -> 連接到Text物件的TextMeshProUGUI
   Button Image -> 連接到Background的Image
   Border Image -> 連接到Border的Image（如果有）
   Button Shadow -> 連接到Shadow組件
   ```

### 第四步：建立變體Prefab

基於StandardButton創建三個變體：
1. **PrimaryButton.prefab** - ButtonStyle = Primary, ButtonSize = Medium
2. **SecondaryButton.prefab** - ButtonStyle = Secondary, ButtonSize = Medium
3. **DangerButton.prefab** - ButtonStyle = Danger, ButtonSize = Medium

## 🎯 使用範例

### 在程式碼中使用
```csharp
// 獲取按鈕引用
StandardButton playButton = GameObject.Find("PlayButton").GetComponent<StandardButton>();

// 設置按鈕文字
playButton.SetButtonText("開始遊戲");

// 添加點擊事件
playButton.OnClick.AddListener(() => {
    Debug.Log("開始新遊戲");
    // 遊戲邏輯...
});

// 動態改變樣式
playButton.SetButtonStyle(ButtonStyle.Primary);
playButton.SetButtonSize(ButtonSize.Large);

// 禁用/啟用按鈕
playButton.SetInteractable(false);
```

### 在Scene中配置
1. 拖拽對應的Prefab到Scene中
2. 在Inspector中設置按鈕文字
3. 在Button組件的OnClick()中添加方法引用
4. 根據需要調整尺寸和樣式

## 🔊 音效整合

### 音效檔案準備
在 `Assets/Audio/UI/` 目錄中準備：
- `button-hover.wav` - 鼠標懸停音效
- `button-click.wav` - 按鈕點擊音效

### AudioMixer設置
```
UI Audio Group
├── Master Volume: 0dB
├── UI SFX Volume: -10dB
└── UI Music Volume: -20dB
```

## ✨ 動畫效果詳細

### 狀態轉換動畫
```csharp
// Hover效果
transform.DOScale(1.05f, 0.15f).SetEase(Ease.OutCubic);

// Press效果
transform.DOScale(0.95f, 0.1f).SetEase(Ease.OutCubic);

// 顏色過渡
buttonImage.DOColor(targetColor, 0.15f);
```

### 特殊效果
- **Ripple Effect**: 點擊時的漣漪擴散效果
- **Glow Effect**: Primary按鈕的發光效果
- **Shake Effect**: 錯誤操作時的震動效果

## 🧪 測試指南

### 功能測試
- [ ] 所有三種按鈕樣式正確顯示
- [ ] 三種尺寸規格正確應用
- [ ] 狀態轉換動畫流暢
- [ ] 音效正確播放
- [ ] 事件正確觸發

### 平台測試
- [ ] PC鼠標互動正常
- [ ] 移動端觸控響應
- [ ] 不同解析度下顯示正確
- [ ] 效能表現符合要求

### 可訪問性測試
- [ ] 色盲用戶能正確識別按鈕類型
- [ ] 按鈕大小符合觸控標準（44px+）
- [ ] 文字對比度符合WCAG標準

## 📝 常見問題解決

### Q: 按鈕在移動端顯示過小
**A**: 檢查Canvas Scaler設置，確保Reference Resolution正確設定

### Q: 動畫效果卡頓
**A**: 減少同時播放的動畫數量，使用Object Pool重用按鈕實例

### Q: 音效不播放
**A**: 檢查AudioSource組件設置和AudioMixer配置

---

## 🎯 下一步工作

完成StandardButton.prefab後，我們將繼續實現：
1. **PokerCard.prefab** - 撲克牌組件（5種狀態，完整動畫）
2. **PlayerInfoCard.prefab** - 玩家資訊卡片（狀態管理，倒數計時）
3. **InputField.prefab** - 標準化輸入框組件
4. **Modal.prefab** - 彈窗對話框組件

請Unity開發者按照此指南實現StandardButton.prefab，完成後我將進行設計品質審核並提供下一個組件的實現指導。

---

*此文檔將根據實現過程中的反饋持續更新和優化。*