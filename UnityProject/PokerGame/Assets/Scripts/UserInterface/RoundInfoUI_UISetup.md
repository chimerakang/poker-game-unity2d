# RoundInfoUI Setup Guide

## Overview
This guide explains how to set up the RoundInfoUI component in Unity Editor to display round information, game phase, and pot amount.

## UI Layout Design

```
┌──────────────────────────────────────────────┐
│  Round 3 | Pre-Flop                          │
│  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━   │
│  Small Blind: $10  |  Big Blind: $20        │
│  Pot: $450                                    │
└──────────────────────────────────────────────┘
```

## Required UI Components

### 1. Round Info Panel

**Steps:**
1. Right-click in Hierarchy → UI → Panel
2. Rename to "RoundInfoPanel"
3. Set RectTransform:
   - Anchor: Top Stretch
   - Pos Y: -50
   - Height: 100
   - Left/Right: 20 (margins)

4. Set Image component:
   - Color: Semi-transparent dark (RGBA: 0, 0, 0, 200)
   - Or use custom sprite

### 2. Round Number Text

**Steps:**
1. Right-click RoundInfoPanel → UI → Text - TextMeshPro
2. Rename to "RoundText"
3. Set RectTransform:
   - Anchor: Top Left
   - Pos X: 20, Pos Y: -20
   - Width: 150, Height: 30

4. Set TextMeshProUGUI:
   - Text: "Round 1"
   - Font Size: 20
   - Color: White
   - Alignment: Left + Center Vertically

### 3. Phase Text

**Steps:**
1. Right-click RoundInfoPanel → UI → Text - TextMeshPro
2. Rename to "PhaseText"
3. Set RectTransform:
   - Anchor: Top Left
   - Pos X: 180, Pos Y: -20
   - Width: 150, Height: 30

4. Set TextMeshProUGUI:
   - Text: "Pre-Flop"
   - Font Size: 20
   - Color: Light Gray (will be controlled by script)
   - Alignment: Left + Center Vertically

### 4. Phase Progress Bar

**Steps:**
1. Right-click RoundInfoPanel → UI → Slider
2. Rename to "PhaseProgressBar"
3. Set RectTransform:
   - Anchor: Top Stretch
   - Pos Y: -50
   - Height: 8
   - Left: 20, Right: 20

4. Configure Slider:
   - Min Value: 0
   - Max Value: 1
   - Value: 0
   - Interactable: false (display only)

5. Customize appearance:
   - Background: Dark gray bar
   - Fill: Colored bar (will change with phase)
   - Remove Handle (not needed)

### 5. Blinds Text

**Steps:**
1. Right-click RoundInfoPanel → UI → Text - TextMeshPro
2. Rename to "SmallBlindText"
3. Set RectTransform:
   - Anchor: Top Left
   - Pos X: 20, Pos Y: -70
   - Width: 180, Height: 25

4. Set TextMeshProUGUI:
   - Text: "Small Blind: $10"
   - Font Size: 16
   - Color: Light Gray

5. Duplicate for "BigBlindText":
   - Pos X: 210
   - Text: "Big Blind: $20"

### 6. Pot Text

**Steps:**
1. Right-click RoundInfoPanel → UI → Text - TextMeshPro
2. Rename to "PotText"
3. Set RectTransform:
   - Anchor: Top Right
   - Pos X: -20, Pos Y: -20
   - Width: 200, Height: 30

4. Set TextMeshProUGUI:
   - Text: "Pot: $0"
   - Font Size: 22
   - Color: Yellow/Gold
   - Alignment: Right + Center Vertically
   - Font Style: Bold

## Assigning References to RoundInfoUI

### Option 1: Manual Assignment in Unity Editor

1. Select the "RoundInfoUI" GameObject in hierarchy (created at runtime)
2. Or create a prefab and assign before instantiation
3. Drag and drop UI elements to script fields:
   - Round Text → `roundText` field
   - Phase Text → `phaseText` field
   - Pot Text → `potText` field
   - Small Blind Text → `smallBlindText` field
   - Big Blind Text → `bigBlindText` field
   - Phase Progress Bar → `phaseProgressBar` field

### Option 2: Programmatic Assignment

Modify Table.cs to find and assign UI references:

```csharp
// In InitializeManagers(), after creating RoundInfoUI:
GameObject roundInfoPanel = GameObject.Find("RoundInfoPanel");
if (roundInfoPanel != null)
{
    var roundText = roundInfoPanel.transform.Find("RoundText").GetComponent<TextMeshProUGUI>();
    var phaseText = roundInfoPanel.transform.Find("PhaseText").GetComponent<TextMeshProUGUI>();
    var potText = roundInfoPanel.transform.Find("PotText").GetComponent<TextMeshProUGUI>();
    var smallBlindText = roundInfoPanel.transform.Find("SmallBlindText").GetComponent<TextMeshProUGUI>();
    var bigBlindText = roundInfoPanel.transform.Find("BigBlindText").GetComponent<TextMeshProUGUI>();
    var progressBar = roundInfoPanel.transform.Find("PhaseProgressBar").GetComponent<Slider>();

    // Use reflection to assign
    // (Better to make fields public or create SetUIReferences method)
}
```

### Option 3: Create Prefab (Recommended)

1. Create complete RoundInfoUI hierarchy as described above
2. Save as prefab
3. Modify Table.cs to instantiate prefab instead of creating empty GameObject

## Phase Colors Configuration

In Unity Inspector, customize phase colors:

| Phase | Suggested Color | RGB Values |
|-------|----------------|------------|
| Pre-Flop | Light Gray | (204, 204, 204) |
| Flop | Blue | (77, 179, 255) |
| Turn | Orange | (255, 179, 77) |
| River | Red | (255, 77, 77) |
| Showdown | Green | (77, 255, 77) |

## Animation Settings

Configurable in Inspector:

| Setting | Default | Description |
|---------|---------|-------------|
| Phase Change Duration | 0.5s | Duration of phase transition animation |
| Pot Update Duration | 0.3s | Duration of pot amount animation |
| Use Scale Animation | true | Enable/disable text scale on phase change |

## Testing

### Test Round Updates
```csharp
RoundInfoUI.Instance.UpdateRound(1);  // Round 1
RoundInfoUI.Instance.UpdateRound(2);  // Round 2
```

### Test Phase Changes
```csharp
RoundInfoUI.Instance.UpdatePhase(GamePhase.PreFlop);
RoundInfoUI.Instance.UpdatePhase(GamePhase.Flop);
RoundInfoUI.Instance.UpdatePhase(GamePhase.Turn);
RoundInfoUI.Instance.UpdatePhase(GamePhase.River);
RoundInfoUI.Instance.UpdatePhase(GamePhase.Showdown);
```

### Test Pot Updates
```csharp
RoundInfoUI.Instance.UpdatePot(100);   // Should animate from current to 100
RoundInfoUI.Instance.UpdatePot(250);   // Should animate from 100 to 250
RoundInfoUI.Instance.UpdatePot(500);   // Should animate from 250 to 500
```

### Verify Animations
- Phase change should show:
  - Color transition
  - Progress bar animation
  - Optional scale effect
- Pot update should show:
  - Number counting animation
  - Smooth transition

## Integration Points

The RoundInfoUI is automatically integrated with:

1. **GameStateManager**:
   - `OnPhaseChanged` → Updates phase display with animation
   - `OnRoundChanged` → Updates round number

2. **BetManager**:
   - `OnMainPotChanged` → Updates pot amount with animation

3. **Table.cs**:
   - Initializes with blind amounts
   - Subscribes to events
   - Forwards updates to RoundInfoUI

## Visual Hierarchy

```
Canvas
└── RoundInfoPanel (Panel)
    ├── RoundText (TextMeshProUGUI)
    ├── PhaseText (TextMeshProUGUI)
    ├── PhaseProgressBar (Slider)
    │   ├── Background (Image)
    │   └── Fill Area
    │       └── Fill (Image)
    ├── SmallBlindText (TextMeshProUGUI)
    ├── BigBlindText (TextMeshProUGUI)
    └── PotText (TextMeshProUGUI)
```

## Troubleshooting

**Issue: Phase colors not changing**
- Verify phase color settings in Inspector
- Check if phaseText reference is assigned
- Ensure animation coroutine is not being interrupted

**Issue: Progress bar not animating**
- Check if phaseProgressBar reference is assigned
- Verify slider Min=0, Max=1
- Ensure Fill image is present

**Issue: Pot amount not animating**
- Check if potText reference is assigned
- Verify Pot Update Duration > 0
- Ensure no errors in coroutine

**Issue: Text not visible**
- Check Canvas render mode (Screen Space - Overlay recommended)
- Verify text color is not same as background
- Check sorting order and layer

## Advanced Customization

### Custom Phase Icons
Add Image components for phase icons:
```csharp
// Add to RoundInfoUI.cs
[SerializeField] private Image phaseIcon;

private Sprite GetPhaseIcon(GamePhase phase)
{
    // Return appropriate icon sprite
}
```

### Sound Effects
Add audio on phase change:
```csharp
[SerializeField] private AudioClip phaseChangeSound;
private AudioSource audioSource;

private void PlayPhaseChangeSound()
{
    if (audioSource != null && phaseChangeSound != null)
    {
        audioSource.PlayOneShot(phaseChangeSound);
    }
}
```

### Particle Effects
Add particles on showdown:
```csharp
[SerializeField] private ParticleSystem showdownParticles;

if (phase == GamePhase.Showdown && showdownParticles != null)
{
    showdownParticles.Play();
}
```

## Future Enhancements

Potential improvements:
- [ ] Timer display for player turn
- [ ] Ante amount display
- [ ] Round history panel
- [ ] Hand strength indicator
- [ ] Community cards preview in phase bar
- [ ] Mobile responsive layout
