# ReconnectionUI Unity Editor Setup Guide

## 已完成的工作 ✅

### 0. ReconnectionUI.cs.meta 文件創建 ✅
- ✅ 已為 ReconnectionUI.cs 創建 .meta 文件
- ✅ GUID: 8ec06073e5134ba5b9e2167add425922
- ✅ Unity 已識別腳本文件

### 1. GameObject 層級結構
```
ReconnectionCanvas (Canvas)
└── ReconnectionPanel (Panel)
    ├── StatusText (TextMeshProUGUI)
    ├── AttemptText (TextMeshProUGUI)
    ├── ProgressSlider (Slider)
    └── CancelButton (Button)
```

### 2. UI 元件配置

#### ReconnectionPanel
- Size: 400x250
- Position: 螢幕中央
- 背景: Panel 預設樣式

#### StatusText
- Text: "Connection lost..."
- Font Size: 24
- Alignment: Center
- Position: Panel 上方 (60%-90% 高度)

#### AttemptText
- Text: "Attempt 1/5"
- Font Size: 18
- Alignment: Center
- Position: Panel 中間 (40%-60% 高度)

#### ProgressSlider
- Min Value: 0
- Max Value: 1
- Current Value: 0
- Interactable: false
- Position: Panel 中下方 (25%-35% 高度)

#### CancelButton
- Text: "Cancel"
- Font Size: 18
- Position: Panel 底部 (5%-20% 高度)

## 待完成的手動步驟 ⏳

### 步驟 1: 附加 ReconnectionUI 腳本 ⚠️ **必須手動完成**
由於 Unity MCP 限制，無法自動附加自定義腳本，需要手動操作：

1. 在 Unity Editor 中選擇 `ReconnectionCanvas` GameObject
2. 在 Inspector 中點擊 "Add Component"
3. 搜尋 "ReconnectionUI" 並選擇該腳本
4. 確認腳本已成功附加（Inspector 中會顯示 ReconnectionUI 組件）

**注意**: 如果找不到 ReconnectionUI，請確保：
- ReconnectionUI.cs 文件存在於 `Assets/Scripts/UserInterface/` 目錄
- ReconnectionUI.cs.meta 文件存在（GUID: 8ec06073e5134ba5b9e2167add425922）
- Unity 已完成腳本編譯（Console 無錯誤）

### 步驟 2: 配置 SerializeField 引用
在 ReconnectionUI 腳本的 Inspector 中設定以下引用：

```
UI References:
├── Reconnection Panel: ReconnectionPanel
├── Status Text: StatusText
├── Attempt Text: AttemptText
├── Progress Slider: ProgressSlider
└── Cancel Button: CancelButton

Messages:
├── Connection Lost Message: "Connection lost..."
├── Reconnecting Message: "Reconnecting"
├── Success Message: "Connection restored!"
└── Failed Message: "Reconnection failed"
```

### 步驟 3: 將 ReconnectionPanel 設為不活躍
1. 選擇 `ReconnectionPanel`
2. 在 Inspector 頂部取消勾選 checkbox（設為 inactive）
3. 這樣 UI 在遊戲開始時會隱藏

### 步驟 4: 創建 Prefab
1. 將 `ReconnectionCanvas` 拖曳到 `Assets/Prefabs/` 資料夾
2. 命名為 `ReconnectionCanvas.prefab`
3. 這樣可以在其他場景中重複使用

### 步驟 5: 整合到 Table Scene
1. 開啟 `Assets/Scenes/Game/Table.unity`
2. 將 `ReconnectionCanvas` prefab 拖曳到場景中
3. 確保它在 Canvas 層級的最上層（最後渲染）

## 測試步驟 🧪

### 測試 1: UI 顯示測試
1. 進入 Play Mode
2. 暫時將 `ReconnectionPanel` 設為 active
3. 檢查所有 UI 元素是否正確顯示

### 測試 2: 腳本功能測試
1. 在 Play Mode 中
2. 檢查 Console 是否有任何錯誤
3. 確認 ReconnectionManager 已正確連接

### 測試 3: 斷線重連測試
1. 啟動後端伺服器
2. 連線到遊戲
3. 中斷網路連線（關閉 WiFi）
4. 觀察 UI 是否正確顯示
5. 恢復網路連線
6. 確認重連是否成功

## 相關檔案

- 腳本: `Assets/Scripts/UserInterface/ReconnectionUI.cs`
- 相依: `Assets/Scripts/Managers/ReconnectionManager.cs`
- 場景: `Assets/Scenes/Game/Table.unity`

## 完成檢查清單

- [ ] ReconnectionUI 腳本已附加到 ReconnectionCanvas
- [ ] 所有 SerializeField 引用已正確配置
- [ ] ReconnectionPanel 預設為不活躍狀態
- [ ] Prefab 已創建並命名為 ReconnectionCanvas.prefab
- [ ] Prefab 已整合到 Table.unity 場景
- [ ] UI 顯示測試通過
- [ ] 腳本功能測試無錯誤
- [ ] 斷線重連測試成功

---

**創建日期**: 2025-10-07
**狀態**: UI 元件已建立，等待手動配置腳本引用
**下一步**: 在 Unity Editor 中完成步驟 1-5
