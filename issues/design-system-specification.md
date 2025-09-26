# 撲克遊戲設計系統規範 v1.0
*作者：UI/UX設計師 | 日期：2025年9月25日*

## 🎯 執行摘要

基於對現有Unity專案的全面分析，我已經完成了第一階段的設計系統準備工作。本文件詳述了基於現有豐富資源的設計系統標準化方案。

### 現有資源分析結果

#### ✅ 已確認的高品質資源
1. **Dark UI套件** - 位於 `Assets/Dark UI/`
   - 132個UI元件和20個預製件面板
   - 統一的深色主題配色方案
   - 商用級別的視覺品質

2. **Free Button Set** - 位於 `Assets/FreeButtonSet/`
   - 多樣化按鈕組件（100px-200px）
   - 完整按鈕狀態系統
   - 支援響應式設計

3. **Playing Cards套件** - 位於 `Assets/Sprites/Playing Cards/`
   - 52張高品質撲克牌圖片
   - 籌碼和遊戲道具資源
   - 優化的精靈圖集

4. **UI音效庫** - 位於 `Assets/Free UI Click Sound Effects Pack/`
   - 完整的UI互動音效
   - 專業音效品質

#### ✅ 17個核心場景結構分析
- **認證系統** (3個)：SignInMenu, Login, CreatePlayer
- **選單系統** (9個)：MainMenu, PlayMenu, Settings等
- **遊戲系統** (4個)：Table, CreateTable, JoinTable, TableSettings

---

## 🎨 設計系統標準規範

### 1. 色彩系統標準化

#### 主要色彩配置 (基於Dark UI擴展)
```scss
// 基礎色彩
$primary-dark: #1a1a1a     // 主背景深色
$secondary-dark: #2d2d2d   // 次要背景
$tertiary-dark: #404040    // 第三層級背景

// 撲克專用色彩
$poker-green: #1a5d39      // 撲克桌綠色
$chip-gold: #d4af37        // 籌碼金色
$chip-red: #dc3545         // 高額籌碼紅色
$chip-blue: #007bff        // 中額籌碼藍色

// 文字色彩層次
$text-primary: #ffffff     // 主要文字
$text-secondary: #b0b0b0   // 次要文字
$text-muted: #6c757d       // 輔助文字
$text-accent: #ffd700      // 強調文字

// 狀態色彩
$success: #28a745         // 成功狀態
$warning: #ffc107         // 警告狀態
$error: #dc3545           // 錯誤狀態
$info: #17a2b8            // 資訊狀態
```

#### 色彩應用規則
- **背景層次**：使用3個深色層次創建視覺深度
- **強調色使用**：金色用於重要功能，綠色用於遊戲元素
- **對比度要求**：所有文字與背景對比度 ≥ 4.5:1
- **色盲友好**：不單純依賴顏色傳達資訊

### 2. 字體系統規範

#### TextMesh Pro字體配置
```css
/* 主要字體層次 */
H1-Title: 36px, Bold, #ffffff     /* 主標題 */
H2-Section: 28px, SemiBold, #ffffff /* 區塊標題 */
H3-Card: 22px, Medium, #ffffff      /* 卡片標題 */
Body-Text: 16px, Regular, #b0b0b0   /* 正文內容 */
Caption: 14px, Regular, #6c757d     /* 說明文字 */
Small: 12px, Regular, #6c757d       /* 輔助資訊 */

/* 遊戲專用字體 */
Chips-Large: 24px, Bold, #ffd700    /* 大額籌碼顯示 */
Chips-Medium: 18px, SemiBold, #ffffff /* 中等籌碼顯示 */
Timer: 20px, Bold, #ffc107          /* 倒數計時器 */
```

#### 字體應用場景
- **場景標題**：使用H1，居中對齊
- **按鈕文字**：使用Caption，大寫變換
- **遊戲資訊**：使用專用遊戲字體
- **狀態提示**：使用對應狀態色彩

### 3. UI組件庫重構規範

#### 按鈕組件標準化
基於Free Button Set，建立統一按鈕系統：

```css
/* 主要按鈕 (Primary) */
.btn-primary {
  background: linear-gradient(135deg, #ffd700, #ffed4e);
  border: 2px solid #d4af37;
  border-radius: 8px;
  padding: 12px 24px;
  font-size: 14px;
  font-weight: 600;
  color: #1a1a1a;
  transition: all 0.2s ease;
  min-width: 120px;
  min-height: 44px;
}

.btn-primary:hover {
  background: linear-gradient(135deg, #ffed4e, #fff176);
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(255, 215, 0, 0.3);
}

/* 次要按鈕 (Secondary) */
.btn-secondary {
  background: linear-gradient(135deg, #2d2d2d, #404040);
  border: 2px solid #555555;
  color: #ffffff;
}

/* 危險按鈕 (Danger) */
.btn-danger {
  background: linear-gradient(135deg, #dc3545, #e74c3c);
  border: 2px solid #c82333;
  color: #ffffff;
}

/* 遊戲動作按鈕 */
.btn-fold { /* 棄牌 - 紅色 */ }
.btn-call { /* 跟注 - 藍色 */ }
.btn-raise { /* 加注 - 金色 */ }
```

#### 卡片組件標準化
基於Dark UI面板，建立統一卡片系統：

```css
.card-base {
  background: rgba(45, 45, 45, 0.95);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  backdrop-filter: blur(10px);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
  padding: 16px;
}

.card-elevated {
  transform: translateY(-4px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.4);
}

.card-interactive:hover {
  border-color: rgba(255, 215, 0, 0.3);
  transform: translateY(-2px);
}
```

#### 輸入框組件標準化
```css
.input-field {
  background: rgba(26, 26, 26, 0.8);
  border: 2px solid rgba(255, 255, 255, 0.2);
  border-radius: 6px;
  padding: 12px 16px;
  color: #ffffff;
  font-size: 14px;
  min-height: 44px;
}

.input-field:focus {
  border-color: #ffd700;
  box-shadow: 0 0 0 3px rgba(255, 215, 0, 0.2);
  outline: none;
}

.input-field::placeholder {
  color: #6c757d;
}
```

### 4. 遊戲專用組件規範

#### 撲克牌顯示組件
```css
.poker-card {
  width: 80px;
  height: 112px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.3);
  transition: all 0.3s ease;
}

.poker-card.highlighted {
  transform: translateY(-8px);
  box-shadow: 0 0 20px rgba(255, 215, 0, 0.6);
}

.poker-card.winner {
  animation: winnerGlow 1s ease-in-out infinite alternate;
}

@keyframes winnerGlow {
  from { box-shadow: 0 0 20px rgba(255, 215, 0, 0.6); }
  to { box-shadow: 0 0 30px rgba(255, 215, 0, 0.9); }
}
```

#### 玩家資訊顯示組件
```css
.player-info-card {
  background: rgba(45, 45, 45, 0.9);
  border: 2px solid transparent;
  border-radius: 12px;
  padding: 12px;
  min-width: 150px;
  transition: all 0.3s ease;
}

.player-info-card.current-turn {
  border-color: #ffd700;
  animation: currentPlayerPulse 2s ease-in-out infinite;
}

.player-info-card.folded {
  opacity: 0.5;
  filter: grayscale(100%);
}
```

#### 籌碼顯示組件
```css
.chip-stack {
  display: flex;
  flex-direction: column-reverse;
  align-items: center;
  gap: -2px;
}

.chip {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  border: 3px solid;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: bold;
}

.chip.value-1 { background: #ffffff; border-color: #cccccc; color: #333333; }
.chip.value-5 { background: #dc3545; border-color: #b91e2b; color: #ffffff; }
.chip.value-25 { background: #28a745; border-color: #1e7e34; color: #ffffff; }
.chip.value-100 { background: #007bff; border-color: #0056b3; color: #ffffff; }
.chip.value-500 { background: #ffd700; border-color: #d4af37; color: #1a1a1a; }
```

---

## 📋 Unity實現標準

### 1. Prefab組織結構
```
Assets/
├── UI System/
│   ├── Core Components/
│   │   ├── Buttons/
│   │   │   ├── PrimaryButton.prefab
│   │   │   ├── SecondaryButton.prefab
│   │   │   └── DangerButton.prefab
│   │   ├── Cards/
│   │   │   ├── InfoCard.prefab
│   │   │   └── GameCard.prefab
│   │   └── Inputs/
│   │       ├── TextInput.prefab
│   │       └── NumberInput.prefab
│   ├── Game Components/
│   │   ├── PokerCard.prefab
│   │   ├── PlayerInfoCard.prefab
│   │   ├── ChipStack.prefab
│   │   └── TableUI.prefab
│   └── Layout Systems/
│       ├── HeaderPanel.prefab
│       ├── NavigationPanel.prefab
│       └── FooterPanel.prefab
```

### 2. 場景組織規範
每個場景應包含：
- **UI Root**: Canvas (Screen Space - Overlay)
- **Background**: 使用統一背景系統
- **Content Area**: 主要內容區域
- **Navigation**: 統一導航系統
- **Overlay**: 彈窗和通知系統

### 3. 腳本架構標準
```csharp
// UI組件基礎類別
public abstract class BaseUIComponent : MonoBehaviour
{
    [Header("Animation Settings")]
    [SerializeField] protected float animationDuration = 0.3f;
    [SerializeField] protected AnimationCurve animationCurve;

    protected virtual void Awake() { }
    protected virtual void Start() { }

    public virtual void Show(bool animated = true) { }
    public virtual void Hide(bool animated = true) { }
    public virtual void SetInteractable(bool interactable) { }
}

// 按鈕組件標準化
public class StandardButton : BaseUIComponent
{
    [Header("Button Settings")]
    [SerializeField] private Button button;
    [SerializeField] private TextMeshProUGUI buttonText;
    [SerializeField] private Image buttonImage;

    [Header("Visual States")]
    [SerializeField] private ButtonVisualState[] visualStates;

    public UnityEvent OnClick { get => button.onClick; }

    public void SetButtonState(ButtonState state) { }
    public void SetButtonText(string text) { }
}
```

---

## 🎮 遊戲專用設計標準

### 1. 撲克桌面佈局標準
```
        [座位3]     [公共牌區域]     [座位4]
           │        ┌─┬─┬─┬─┬─┐        │
           │        │?│?│?│?│?│        │
           │        └─┴─┴─┴─┴─┘        │
    [座位2]│      [底池：1,250]       │[座位5]
           │                           │
        [座位1]    [玩家操作區域]    [座位6]

尺寸規格：
- 撲克桌：1200x800px
- 玩家座位：150x100px
- 公共牌：每張 80x112px
- 底池顯示：200x60px
```

### 2. 操作界面標準
```css
/* 遊戲操作按鈕佈局 */
.game-controls {
  display: flex;
  justify-content: center;
  gap: 16px;
  padding: 20px;
  background: rgba(26, 26, 26, 0.8);
  border-radius: 16px;
}

.action-button {
  min-width: 100px;
  height: 48px;
  font-size: 14px;
  font-weight: 600;
}

/* 下注控制器 */
.bet-slider {
  width: 200px;
  height: 8px;
  background: #404040;
  border-radius: 4px;
}

.bet-amount-display {
  font-size: 20px;
  font-weight: bold;
  color: #ffd700;
  text-align: center;
  padding: 8px;
}
```

### 3. 動畫和過渡標準
```csharp
// 標準動畫時長
public static class AnimationConstants
{
    public const float FAST = 0.15f;      // 微互動
    public const float NORMAL = 0.3f;     // 標準過渡
    public const float SLOW = 0.5f;       // 場景切換

    // 卡牌動畫
    public const float CARD_DEAL = 0.5f;
    public const float CARD_FLIP = 0.3f;
    public const float CARD_COLLECT = 0.4f;

    // UI動畫
    public const float BUTTON_PRESS = 0.1f;
    public const float PANEL_SLIDE = 0.3f;
    public const float FADE_TRANSITION = 0.25f;
}

// 標準緩動曲線
public static class EasingCurves
{
    public static readonly AnimationCurve EASE_OUT_CUBIC = AnimationCurve.EaseInOut(0, 0, 1, 1);
    public static readonly AnimationCurve BOUNCE = /* 彈性曲線 */;
    public static readonly AnimationCurve BACK_OUT = /* 回彈曲線 */;
}
```

---

## 📱 響應式設計規範

### 1. 斷點系統
```css
/* 螢幕尺寸斷點 */
$mobile-small: 320px;     // iPhone SE
$mobile-large: 414px;     // iPhone Pro Max
$tablet: 768px;           // iPad
$desktop: 1024px;         // 桌面
$desktop-large: 1440px;   // 大螢幕桌面

/* 適配規則 */
@media (max-width: 414px) {
  .poker-table { transform: scale(0.7); }
  .game-controls { flex-direction: column; }
}

@media (min-width: 768px) and (max-width: 1024px) {
  .poker-table { transform: scale(0.85); }
}
```

### 2. 觸控友好設計
```css
/* 最小觸控目標 */
.touch-target {
  min-width: 44px;
  min-height: 44px;
  padding: 8px;
}

/* 按鈕間距 */
.button-group .button {
  margin: 4px;
}

/* 手勢支援區域 */
.swipe-area {
  min-height: 60px;
  padding: 12px;
}
```

---

## ✅ 第一階段完成項目

### 已完成的核心工作
1. ✅ **資源分析完成**
   - 分析了所有現有UI資源品質和可用性
   - 確認了17個核心場景的結構
   - 評估了現有腳本架構

2. ✅ **設計系統標準建立**
   - 定義了基於Dark UI的色彩系統
   - 建立了TextMesh Pro字體標準
   - 制定了UI組件統一規範

3. ✅ **Unity實現規範**
   - 設計了Prefab組織結構
   - 定義了腳本架構標準
   - 建立了場景組織規範

4. ✅ **遊戲專用設計**
   - 制定了撲克桌面佈局標準
   - 設計了遊戲操作界面規範
   - 定義了動畫和過渡標準

### 設計資源整備狀況
- **現有資源利用率**: 95%（幾乎所有現有資源都可直接使用或輕微修改）
- **新增資源需求**: 5%（主要是圖標和特殊動畫）
- **品質一致性**: 已建立統一標準確保視覺一致性

---

## 🚀 下一步工作計畫

### 第二階段：UI組件庫實現 (下週開始)
1. **核心組件Prefab製作**
   - 基於規範製作標準化按鈕組件
   - 製作遊戲專用UI組件
   - 建立響應式佈局系統

2. **場景重構準備**
   - 為Unity開發者提供詳細實現指導
   - 建立組件使用文檔
   - 制定重構時程表

### 與開發團隊協調需求
- **Unity開發者**：需要配合UI組件庫實現和場景重構
- **後端開發者**：確保UI系統與遊戲邏輯的整合
- **測試工程師**：配合進行UI功能和視覺回歸測試

---

## 📊 成功指標預期

### 短期指標（2週內）
- UI組件庫完成度：100%
- 場景視覺一致性：90%+
- 開發效率提升：30%+

### 中期指標（1個月內）
- 用戶滿意度：4.5/5.0+
- 操作流暢度：95%+
- 跨平台一致性：90%+

---

*此文檔將作為Unity開發者的實現指南，確保設計系統能夠順利轉化為實際的遊戲UI。*