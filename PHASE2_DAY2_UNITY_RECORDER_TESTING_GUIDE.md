# Phase 2 Day 2: Unity Recorder Testing Guide

This guide provides comprehensive instructions for recording the testing process using Unity's built-in Unity Recorder for Phase 2 Day 2 of the poker game project.

## Prerequisites

- Unity 2022.3.62f1 must be installed
- Unity Hub should be available
- Unity MCP Bridge should be configured
- Project: `/Volumes/eclipse/unity_projects/poker-game-unity2d/UnityProject/PokerGame/`

## PART 1: Unity Recorder Setup

### 1.1 Install Unity Recorder Package

1. **Open Unity Project**:
   - Launch Unity Hub
   - Open the poker game project at `/Volumes/eclipse/unity_projects/poker-game-unity2d/UnityProject/PokerGame/`
   - Wait for project compilation to complete

2. **Access Package Manager**:
   - Go to `Window > Package Manager`
   - In the Package Manager, change dropdown from "In Project" to "Unity Registry"
   - Search for "Unity Recorder"

3. **Install Unity Recorder**:
   - Select "Unity Recorder" from search results
   - Click "Install" button
   - Wait for installation to complete
   - Verify installation by checking if "Unity Recorder" appears in the installed packages

### 1.2 Configure Recording Settings

1. **Open Unity Recorder**:
   - Go to `Window > General > Recorder > Recorder Window`
   - The Recorder window should dock in the Unity interface

2. **Create Movie Recorder**:
   - Click "+ Add Recorder" in the Recorder window
   - Select "Movie Recorder" from the dropdown

3. **Configure Video Settings**:
   - **Output Format**: MP4
   - **Resolution**: 1920 x 1080 (1080p)
   - **Frame Rate**: 60 FPS
   - **Quality**: High
   - **Capture**: Game View
   - **Flip Vertical**: Unchecked

4. **Configure Audio Settings**:
   - **Audio**: Enabled
   - **Sources**: Audio Listener (for system audio)
   - **Sample Rate**: 48000 Hz

5. **Set Output Location**:
   - **Output File**: Choose a dedicated folder for recordings
   - **Suggested Path**: `~/Desktop/Unity_Recordings/Phase2_Day2/`
   - **File Naming**: Use descriptive names (e.g., "01_Project_Loading", "02_StandardButton_Test")

## PART 2: Unity Project Opening with Recording

### 2.1 Record Unity Project Loading Process

**Procedure**:
1. Close Unity completely
2. Set up screen recording using Unity Recorder (external recording may be needed for this step)
3. **Recording Name**: `01_Unity_Project_Loading.mp4`
4. **Content to Capture**:
   - Unity Hub opening
   - Project selection and opening
   - Project compilation process
   - Console messages during loading
   - Asset database refresh
   - Script compilation completion

**Key Points to Document**:
- ✅ Project opens without critical errors
- ✅ All scripts compile successfully
- ✅ No missing asset references
- ✅ Console shows clean compilation
- ⚠️ Document any warnings or minor issues

## PART 3: UI Component Testing with Recording

### 3.1 StandardButton Testing

**Setup**:
1. Create a new test scene: `Assets/Scenes/Testing/StandardButtonTest.unity`
2. Add Canvas to scene if not present
3. Create test instances of StandardButton

**Recording Name**: `02_StandardButton_Component_Test.mp4`

**Test Procedure**:
1. **Create Button Instances**:
   - Create 5 buttons for each ButtonType:
     - Primary (Blue)
     - Secondary (Gray)
     - Success (Green)
     - Danger (Red)
     - Warning (Orange)

2. **Test Button Sizes**:
   - Create 3 instances of each type in different sizes:
     - Small (100x30)
     - Medium (150x40)
     - Large (200x50)

3. **Interactive Testing**:
   - Hover over each button to show hover effects
   - Click each button to demonstrate click functionality
   - Test with different text content
   - Verify color transitions

4. **Inspector Configuration**:
   - Show Inspector panel with StandardButton component
   - Demonstrate real-time property changes
   - Show text updates in play mode

**Expected Behaviors**:
- ✅ Smooth color transitions on hover
- ✅ Proper click feedback
- ✅ Text displays correctly
- ✅ Size configurations work properly
- ✅ All button types render with correct colors

### 3.2 PokerCard Testing

**Setup**:
1. Create test scene: `Assets/Scenes/Testing/PokerCardTest.unity`
2. Ensure CardsSprites component is available in scene
3. Create multiple PokerCard instances

**Recording Name**: `03_PokerCard_Component_Test.mp4`

**Test Procedure**:
1. **Card State Testing**:
   - FaceDown → FaceUp flip animations
   - Hidden state (invisible)
   - Selected state with highlight
   - Disabled state (grayed out)

2. **Card Size Testing**:
   - Small (80x112)
   - Medium (100x140)
   - Large (120x168)

3. **Interactive Features**:
   - Hover effects (scaling animation)
   - Click to select/deselect
   - Flip animations with timing

4. **Card Data Integration**:
   - Set different Card objects (various suits and values)
   - Verify sprite assignment from CardsSprites
   - Test card value display

**Expected Behaviors**:
- ✅ Smooth flip animations (0.5s duration)
- ✅ Proper hover scaling effects
- ✅ Selection state visual feedback
- ✅ Correct card sprite assignment
- ✅ Interactive state management

### 3.3 PlayerInfoCard Testing

**Setup**:
1. Create test scene: `Assets/Scenes/Testing/PlayerInfoCardTest.unity`
2. Create multiple PlayerInfoCard instances
3. Prepare test PlayerState data

**Recording Name**: `04_PlayerInfoCard_Component_Test.mp4`

**Test Procedure**:
1. **Player State Testing**:
   - Empty (unoccupied seat)
   - Waiting (player joined, waiting for game)
   - Playing (active in game)
   - Folded (player folded)
   - AllIn (player all-in)
   - Winner (winner highlight)
   - Disconnected (offline player)

2. **Position Indicators**:
   - Dealer chip display
   - Small blind indicator (yellow)
   - Big blind indicator (red)
   - Normal position (no indicators)

3. **Dynamic Updates**:
   - Chips amount changes with animation
   - Bet amount display
   - Player action timer
   - Action text display

4. **Card Integration**:
   - Two-card display per player
   - Face down/up states
   - Card hiding for folded players

**Expected Behaviors**:
- ✅ State color changes work correctly
- ✅ Dealer and blind indicators display properly
- ✅ Action timer fills correctly
- ✅ Chip animation on amount changes
- ✅ Player cards display correctly

## PART 4: Scene Navigation Testing

### 4.1 Scene Testing Procedure

**Recording Name**: `05_Scene_Navigation_Test.mp4`

**Test Scenes in Order**:
1. **LoginNew Scene**:
   - UI layout rendering
   - Button interactions
   - Input field functionality
   - Navigation to main menu

2. **MainMenuNew Scene**:
   - Menu button layout
   - Navigation between sections
   - Settings accessibility
   - Join/Create table options

3. **TableNew Scene**:
   - Game table layout
   - Player seat arrangement
   - Community cards area
   - Action buttons positioning

**Performance Monitoring**:
- Monitor frame rate during scene transitions
- Check for memory spikes
- Document loading times
- Verify UI element positioning

## PART 5: Performance Documentation

### 5.1 Unity Profiler Setup

**Recording Name**: `06_Performance_Analysis.mp4`

**Profiler Configuration**:
1. **Open Profiler**: `Window > Analysis > Profiler`
2. **Enable Modules**:
   - CPU Usage
   - Memory
   - Rendering
   - UI

3. **Recording Procedure**:
   - Start profiler recording
   - Perform all component tests
   - Execute scene transitions
   - Document frame rate drops
   - Identify memory allocation spikes

**Key Metrics to Record**:
- ✅ Average FPS during animations
- ✅ Memory usage per scene
- ✅ Draw call count
- ✅ UI batch count
- ✅ Asset loading times

### 5.2 Performance Benchmarks

**Target Performance Standards**:
- **Frame Rate**: 60 FPS consistent
- **Scene Loading**: < 2 seconds
- **Animation Smoothness**: No frame drops during UI animations
- **Memory Usage**: < 100MB for UI-only scenes
- **UI Responsiveness**: < 100ms interaction delay

## Recording Guidelines

### General Recording Best Practices

1. **Recording Setup**:
   - Ensure Unity Game View is maximized
   - Set Game View to 1920x1080 resolution
   - Clear all console messages before recording
   - Close unnecessary Unity windows

2. **Recording Content**:
   - Start each recording with title overlay/text
   - Narrate actions being performed (if audio enabled)
   - Show both Scene and Game views when relevant
   - Include Inspector panel for component configuration

3. **Documentation During Recording**:
   - Timestamp significant events
   - Verbally note any issues or unexpected behaviors
   - Demonstrate successful test cases
   - Record failure cases for debugging

4. **File Organization**:
   ```
   ~/Desktop/Unity_Recordings/Phase2_Day2/
   ├── 01_Unity_Project_Loading.mp4
   ├── 02_StandardButton_Component_Test.mp4
   ├── 03_PokerCard_Component_Test.mp4
   ├── 04_PlayerInfoCard_Component_Test.mp4
   ├── 05_Scene_Navigation_Test.mp4
   └── 06_Performance_Analysis.mp4
   ```

## Expected Deliverables

### After Completing All Recordings

1. **Video Files**:
   - 6 main recording files (5-10 minutes each)
   - Additional clips for specific issues/bugs found
   - Performance analysis recording

2. **Test Summary Report**:
   - Component functionality status
   - Issues discovered during testing
   - Performance metrics summary
   - Recommendations for improvements

3. **Issue Documentation**:
   - Screenshots of any problems found
   - Timestamped locations in recordings
   - Severity assessment (Critical/High/Medium/Low)
   - Suggested fixes or workarounds

## Troubleshooting

### Common Issues and Solutions

1. **Unity Recorder Not Installing**:
   - Ensure Unity version compatibility
   - Try switching Package Manager source
   - Restart Unity Editor

2. **Recording Quality Issues**:
   - Check available disk space
   - Reduce recording resolution if performance issues
   - Close other resource-intensive applications

3. **Component Not Found**:
   - Verify all scripts compile successfully
   - Check for missing assemblies
   - Ensure proper namespace usage

4. **Performance Problems**:
   - Close Unity Profiler if not needed for specific recording
   - Disable vsync in Project Settings for testing
   - Monitor system resource usage

## Success Criteria

The Phase 2 Day 2 testing is successful when:

- ✅ All UI components function as designed
- ✅ No critical bugs in core functionality
- ✅ Performance meets target standards
- ✅ Scene navigation works smoothly
- ✅ All recordings are complete and clear
- ✅ Documentation is comprehensive

## Next Steps

After completing the recording process:

1. Review all recordings for completeness
2. Create issue reports for any problems found
3. Share recordings with team for review
4. Plan fixes for any identified issues
5. Prepare for backend integration testing in next phase

---

**Note**: This documentation assumes Unity 2022.3.62f1 is properly installed and configured. If you encounter version-specific issues, please document them as part of the testing process.