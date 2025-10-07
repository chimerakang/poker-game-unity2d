# InfoMessageManager UI Setup Guide

## Overview
This guide explains how to set up the InfoMessageManager UI components in Unity Editor.

## Required Components

### 1. Info Panel GameObject
Create a UI panel for displaying info messages.

**Steps:**
1. Right-click in Hierarchy → UI → Panel
2. Rename to "InfoPanel"
3. Set **RectTransform** properties:
   - Anchor Preset: **Top Center**
   - Pos X: 0
   - Pos Y: -100 (100 pixels from top)
   - Width: 400
   - Height: 60

4. Add **CanvasGroup** component (for fade effects)
   - Alpha: 0 (will be set by script)
   - Interactable: false
   - Block Raycasts: false

5. Set **Image** component:
   - Color: Black with alpha 180 (semi-transparent)
   - Or use a custom sprite

### 2. Info Text (TextMeshProUGUI)
Add text component inside InfoPanel.

**Steps:**
1. Right-click InfoPanel → UI → Text - TextMeshPro
2. Rename to "InfoText"
3. Set **RectTransform** properties:
   - Anchor Preset: **Stretch** (fill parent)
   - Left/Right/Top/Bottom: 10 (padding)

4. Set **TextMeshProUGUI** properties:
   - Font: Choose appropriate font
   - Font Size: 20-24
   - Alignment: Center (both horizontal and vertical)
   - Color: White
   - Overflow: Overflow
   - Wrapping: Enabled
   - Auto Size: Optional (can enable for dynamic sizing)

### 3. Assign References to InfoMessageManager

**Option A: Assign in Unity Editor (Recommended)**
1. Find the "InfoMessageManager" GameObject in hierarchy (created at runtime)
2. Or create a prefab variant and assign before instantiation
3. Drag InfoPanel to "Info Panel" field
4. Drag InfoText to "Info Text" field

**Option B: Assign via Code (Alternative)**
If you want to assign programmatically, modify Table.cs:

```csharp
// In InitializeManagers(), after creating InfoMessageManager:
GameObject infoPanel = GameObject.Find("InfoPanel");
TextMeshProUGUI infoText = infoPanel.GetComponentInChildren<TextMeshProUGUI>();

// Use reflection or make fields public temporarily to assign
var infoPanelField = typeof(InfoMessageManager).GetField("infoPanel",
    System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Instance);
infoPanelField.SetValue(infoMessageManager, infoPanel);

var infoTextField = typeof(InfoMessageManager).GetField("infoText",
    System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Instance);
infoTextField.SetValue(infoMessageManager, infoText);
```

**Option C: Create Prefab (Best Practice)**
1. Create InfoMessageManager prefab with UI components
2. Modify Table.cs to instantiate prefab instead of creating GameObject

## Settings Configuration

The InfoMessageManager has the following configurable settings:

| Setting | Default | Description |
|---------|---------|-------------|
| Default Duration | 2.5s | How long each message displays |
| Fade In Duration | 0.3s | Duration of fade-in animation |
| Fade Out Duration | 0.3s | Duration of fade-out animation |
| Max Queue Size | 10 | Maximum messages in queue |

These can be adjusted in the Inspector when InfoMessageManager is selected.

## Visual Design Example

```
┌─────────────────────────────────────────┐
│  Screen Top                             │
│              ↓ 100px                    │
│  ┌─────────────────────────────────┐   │
│  │                                   │   │
│  │  ℹ️ Player A 已跟注 $100          │   │
│  │                                   │   │
│  └─────────────────────────────────┘   │
│                                         │
│              Game Area                  │
│                                         │
└─────────────────────────────────────────┘
```

## Testing

After setup, test the system:

1. **Test Message Display:**
   ```csharp
   InfoMessageManager.Instance.ShowMessage("Test message", MessagePriority.Normal);
   ```

2. **Test Priority System:**
   ```csharp
   // Normal priority - queued
   InfoMessageManager.Instance.ShowMessage("Normal message", MessagePriority.Normal);

   // High priority - front of queue
   InfoMessageManager.Instance.ShowMessage("Important!", MessagePriority.High);

   // Critical - interrupts current
   InfoMessageManager.Instance.ShowMessage("CRITICAL!", MessagePriority.Critical);
   ```

3. **Test Animations:**
   - Verify smooth fade in/out
   - Check message auto-dismiss after duration
   - Verify queue processing

## Integration Points

The InfoMessageManager is automatically integrated with:

1. **BetManager** - Shows player betting actions
   - "Player A call $100"
   - "Player B raise $200"

2. **GameStateManager** - Shows phase changes
   - "Flop 階段開始"
   - "Turn 階段開始"

3. **Error Handling** - Shows validation errors
   - "❌ Insufficient chips"
   - "❌ Minimum bet is $50"

## Troubleshooting

**Issue: Messages not showing**
- Check InfoPanel and InfoText are assigned
- Verify Canvas is in scene
- Check CanvasGroup alpha is controlled by script

**Issue: Messages appear too quickly/slowly**
- Adjust Default Duration setting
- Modify Fade In/Out Duration

**Issue: Messages overlap or queue not working**
- Check Max Queue Size setting
- Verify message priority is set correctly

**Issue: UI blocking game interactions**
- Set CanvasGroup.BlockRaycasts = false
- Verify UI layer ordering

## Future Enhancements

Potential improvements:
- [ ] Different visual styles for different message types (error, info, success)
- [ ] Sound effects on message display
- [ ] Animation variations (slide in from top, etc.)
- [ ] Rich text formatting support
- [ ] Message history panel
