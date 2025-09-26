# Unity Recorder測試指南 - MCP功能驗證

## 🎯 測試狀態總結

**MCP Bridge狀態**: ✅ 運行在端口6400
**部分MCP功能**: ✅ list_resources 可用
**創建/操作功能**: ⚠️ 需要在Unity中手動執行
**測試組件**: ✅ 已創建且可用

## 📊 可用測試組件

### 已就緒的測試腳本
- ✅ **MCPTestComponent.cs** (5.8KB) - 核心測試功能
- ✅ **MCPRecorderTestManager.cs** (9.7KB) - 錄製管理
- ✅ **MCPTestSceneController.cs** (10.7KB) - 場景控制
- ✅ **IntegrationTestManager.cs** (16.2KB) - 整合測試

## 🎥 Unity Recorder測試執行方案

### 步驟1: 在Unity中創建測試場景
```
1. 在Unity中創建新場景 "MCPTestScene"
2. 創建空GameObject "TestObject"
3. 添加MCPTestComponent腳本到TestObject
4. 添加Cube作為視覺元素
5. 創建基本材質用於顏色變化測試
```

### 步驟2: 配置Unity Recorder
```
1. 打開 Window > General > Recorder > Recorder Window
2. 添加Movie Recorder
3. 設置:
   - Format: MP4
   - Output: MCPTestRecordings/test_recording.mp4
   - Frame Rate: 30 FPS
   - Duration: 60 seconds
```

### 步驟3: 執行8步驟測試流程
在Unity Inspector中手動調用MCPTestComponent的方法：

1. **RunBasicTest()** - 基本功能測試
2. **ChangeColor(1,0,0)** - 顏色改變 (紅色)
3. **MoveToPosition(2,0,0)** - 位置移動
4. **RotateObject(0,45,0)** - 旋轉測試
5. **ScaleObject(1.5)** - 縮放測試
6. **ToggleAnimation()** - 動畫切換
7. **StartDelayedTest(1)** - 延遲測試
8. **ResetTest()** - 重置測試

### 步驟4: 自動化選項
如果需要自動執行，可以：
1. 添加MCPTestSceneController到場景
2. 設置autoRunTests = true
3. 運行場景自動執行所有測試

## 📋 測試記錄內容

### 需要記錄的項目
- ✅ Unity Recorder MP4視頻
- ✅ 每個測試步驟的視覺變化
- ✅ Console日誌輸出
- ✅ 組件狀態變化
- ✅ 測試執行時間

### 驗證標準
- 所有8個方法成功執行
- 視覺效果符合預期
- 無控制台錯誤
- 自動化流程運行順暢

## 🚀 立即執行建議

由於MCP Bridge已啟動但直接控制功能有限，建議：

1. **在Unity編輯器中手動創建測試場景**
2. **配置Unity Recorder開始錄製**
3. **手動執行8步驟測試流程**
4. **記錄所有測試結果和視覺效果**

這樣可以驗證我們創建的MCP測試架構是否完整有效，並通過Unity Recorder記錄完整的測試過程。

---
**下一步**: 在Unity編輯器中執行測試場景創建和錄製