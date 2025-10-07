# Pot Manager API Documentation

## Overview

The Pot Manager system handles the calculation and distribution of poker pots, including main pots and side pots that occur when players go all-in with different chip amounts.

## Core Components

### PotManager

The main manager struct that handles pot calculation and distribution.

```go
type PotManager struct {
    MainPot  int32      `json:"main_pot"`   // Main pot amount
    SidePots []*SidePot `json:"side_pots"`  // List of side pots
}
```

### SidePot

Represents a side pot created when one or more players go all-in.

```go
type SidePot struct {
    Amount          int32    `json:"amount"`            // Amount of chips in this side pot
    EligiblePlayers []string `json:"eligible_players"`  // Player IDs eligible to win this pot
    MaxContribution int32    `json:"max_contribution"`  // Maximum bet amount that defines this pot level
}
```

### PotDistribution

The result of distributing a pot to a winner.

```go
type PotDistribution struct {
    WinnerID    string `json:"winner_id"`     // ID of the winning player
    Amount      int32  `json:"amount"`        // Amount of chips won
    PotType     string `json:"pot_type"`      // Type of pot (main/side)
    PotIndex    int    `json:"pot_index"`     // Index of side pot (-1 for main pot)
    IsShared    bool   `json:"is_shared"`     // Whether pot was split among multiple winners
    ShareCount  int    `json:"share_count"`   // Number of players sharing the pot
}
```

### PlayerContribution

Tracks a player's betting contribution for pot calculation.

```go
type PlayerContribution struct {
    PlayerID      string `json:"player_id"`       // Player ID
    TotalBet      int32  `json:"total_bet"`       // Total amount bet by this player
    IsAllIn       bool   `json:"is_all_in"`       // Whether player went all-in
    AllInAmount   int32  `json:"all_in_amount"`   // Amount when going all-in
}
```

## API Methods

### NewPotManager

Creates and initializes a new PotManager instance.

```go
func NewPotManager() *PotManager
```

**Returns:**
- `*PotManager`: A new pot manager ready to calculate and distribute pots

**Example:**
```go
pm := NewPotManager()
```

---

### CalculatePots

Calculates the main pot and all side pots based on player contributions using a layered pot calculation algorithm.

```go
func (pm *PotManager) CalculatePots(contributions []*PlayerContribution) error
```

**Algorithm:**
1. Sort contributions by total bet amount (ascending)
2. For each bet level:
   - Calculate the level amount (current bet - previous level)
   - Collect chips from all remaining eligible players
   - Create a pot with the collected amount and list of eligible players
   - Remove all-in players from future pot eligibility
3. The first pot is the main pot, subsequent pots are side pots

**Parameters:**
- `contributions`: List of player betting contributions with total bet and all-in status

**Returns:**
- `error`: Error if no contributions provided, nil otherwise

**Example:**
```go
contributions := []*PlayerContribution{
    {PlayerID: "A", TotalBet: 30, IsAllIn: true},
    {PlayerID: "B", TotalBet: 80, IsAllIn: true},
    {PlayerID: "C", TotalBet: 150, IsAllIn: false},
}

err := pm.CalculatePots(contributions)
if err != nil {
    log.Fatal(err)
}

// Results in:
// Main Pot: 90 (30×3, all eligible)
// Side Pot 1: 100 (50×2, B and C eligible)
// Side Pot 2: 70 (70×1, only C eligible)
```

---

### DistributePots

Determines winners and distributes all pots (main and side pots) accordingly.

```go
func (pm *PotManager) DistributePots(players map[string]*Player, activePlayers []string) ([]*PotDistribution, error)
```

**Distribution Process:**
1. If no side pots exist, distribute the main pot to winner(s)
2. If side pots exist, distribute from highest to lowest pot level
3. For each pot:
   - Filter eligible players who are still active (not folded)
   - Determine winner(s) by comparing hand strengths
   - Split pot evenly if multiple winners (handle remainder)
   - Create distribution records

**Parameters:**
- `players`: Map of all players with their hand evaluations
- `activePlayers`: List of player IDs who haven't folded

**Returns:**
- `[]*PotDistribution`: List of distribution results showing winner, amount, and pot info
- `error`: Error if no active players, nil otherwise

**Example:**
```go
playerMap := map[string]*Player{
    "A": playerA,
    "B": playerB,
    "C": playerC,
}

distributions, err := pm.DistributePots(playerMap, []string{"A", "B", "C"})
if err != nil {
    log.Fatal(err)
}

// distributions[0] = {WinnerID: "A", Amount: 150, PotType: "main", ...}
// distributions[1] = {WinnerID: "B", Amount: 100, PotType: "side", ...}
```

---

### GetTotalPot

Calculates and returns the sum of the main pot and all side pots.

```go
func (pm *PotManager) GetTotalPot() int32
```

**Returns:**
- `int32`: Total amount of chips across all pots

**Example:**
```go
total := pm.GetTotalPot()
fmt.Printf("Total pot: %d\n", total)
```

---

### GetPotCount

Returns the total number of pots (main pot plus all side pots).

```go
func (pm *PotManager) GetPotCount() int
```

**Returns:**
- `int`: Number of pots (0 if none, 1 if only main pot, or count of side pots)

**Example:**
```go
count := pm.GetPotCount()
fmt.Printf("Number of pots: %d\n", count)
```

---

### ValidateDistribution

Verifies that the pot distributions are correct by checking total amounts.

```go
func (pm *PotManager) ValidateDistribution(distributions []*PotDistribution) error
```

**Validation Checks:**
1. Total distributed amount equals total pot amount
2. Each individual pot's distributed amount matches the pot's actual amount

**Parameters:**
- `distributions`: List of pot distribution results to validate

**Returns:**
- `error`: Error describing validation failure, nil if validation passes

**Example:**
```go
err := pm.ValidateDistribution(distributions)
if err != nil {
    log.Printf("Distribution validation failed: %v", err)
}
```

---

### GetPotSummary

Generates a human-readable summary of all pots for debugging and logging.

```go
func (pm *PotManager) GetPotSummary() string
```

**Returns:**
- `string`: Formatted summary of all pots

**Example:**
```go
summary := pm.GetPotSummary()
fmt.Println(summary)
// Output:
// Total Pots: 3
// Main Pot 0: 120 (Eligible: [A B C D])
// Side Pot 1: 150 (Eligible: [B C D])
// Side Pot 2: 140 (Eligible: [C D])
```

## Usage Scenarios

### Scenario 1: Simple Pot (No All-ins)

When all players bet the same amount:

```go
pm := NewPotManager()

contributions := []*PlayerContribution{
    {PlayerID: "player1", TotalBet: 100, IsAllIn: false},
    {PlayerID: "player2", TotalBet: 100, IsAllIn: false},
    {PlayerID: "player3", TotalBet: 100, IsAllIn: false},
}

pm.CalculatePots(contributions)

// Result:
// MainPot: 300
// SidePots: [] (empty)
// Total: 300
```

### Scenario 2: Single All-in Player

When one player goes all-in for less:

```go
pm := NewPotManager()

contributions := []*PlayerContribution{
    {PlayerID: "player1", TotalBet: 50, IsAllIn: true},
    {PlayerID: "player2", TotalBet: 100, IsAllIn: false},
    {PlayerID: "player3", TotalBet: 100, IsAllIn: false},
}

pm.CalculatePots(contributions)

// Result:
// MainPot: 150 (50×3, all eligible)
// SidePots: [
//   {Amount: 150, EligiblePlayers: [player1, player2, player3], MaxContribution: 50},
//   {Amount: 100, EligiblePlayers: [player2, player3], MaxContribution: 100}
// ]
// Total: 250
```

### Scenario 3: Multiple All-ins

Complex scenario with multiple all-in players:

```go
pm := NewPotManager()

contributions := []*PlayerContribution{
    {PlayerID: "player1", TotalBet: 30, IsAllIn: true},
    {PlayerID: "player2", TotalBet: 80, IsAllIn: true},
    {PlayerID: "player3", TotalBet: 150, IsAllIn: false},
    {PlayerID: "player4", TotalBet: 150, IsAllIn: false},
}

pm.CalculatePots(contributions)

// Result:
// Pot Structure:
// - Main Pot: 120 (30×4, all players eligible)
// - Side Pot 1: 150 (50×3, player2, 3, 4 eligible)
// - Side Pot 2: 140 (70×2, player3, 4 eligible)
// Total: 410
```

### Scenario 4: Split Pot (Tie)

When multiple players have the same hand strength:

```go
pm := NewPotManager()

// After calculating pots
distributions, _ := pm.DistributePots(playerMap, []string{"player1", "player2", "player3"})

// If player1 and player2 tie for best hand:
// distributions = [
//   {WinnerID: "player1", Amount: 150, IsShared: true, ShareCount: 2},
//   {WinnerID: "player2", Amount: 150, IsShared: true, ShareCount: 2},
// ]
```

## Error Handling

The Pot Manager API can return the following errors:

1. **No Contributions Error**
   - Occurs when: `CalculatePots()` is called with empty contributions
   - Error message: `"no player contributions"`

2. **No Active Players Error**
   - Occurs when: `DistributePots()` is called with no active players
   - Error message: `"no active players"`

3. **Distribution Mismatch Error**
   - Occurs when: `ValidateDistribution()` finds total mismatch
   - Error message: `"distribution mismatch: distributed X, total pot Y"`

4. **Pot Distribution Error**
   - Occurs when: Individual pot amounts don't match distributions
   - Error message: `"side pot X distribution mismatch: distributed Y, expected Z"`

## Integration with Game Table

The Pot Manager is integrated into the GameTable for showdown processing:

```go
// In game_table.go
type GameTable struct {
    // ... other fields
    Pot        int32       `json:"pot"`
    PotManager *PotManager `json:"pot_manager"`
}

func (gt *GameTable) showdown() {
    // 1. Collect player contributions
    contributions := gt.collectPlayerContributions()

    // 2. Calculate pots
    if err := gt.PotManager.CalculatePots(contributions); err != nil {
        fmt.Printf("Error calculating pots: %v\n", err)
        gt.endGame()
        return
    }

    // 3. Get active players
    activePlayers := gt.getActivePlayerIDs()

    // 4. Create player map and evaluate hands
    playerMap := make(map[string]*Player)
    for _, player := range gt.Players {
        if player.IsInGame() && !player.HasFolded() {
            player.GetHandStrength(gt.CommunityCards)
            playerMap[player.UserID] = player
        }
    }

    // 5. Distribute pots
    distributions := gt.distributePotsToWinners(playerMap, activePlayers)

    // 6. Validate
    if err := gt.PotManager.ValidateDistribution(distributions); err != nil {
        fmt.Printf("Warning: validation failed: %v\n", err)
    }

    // 7. Apply distributions
    for _, dist := range distributions {
        player := playerMap[dist.WinnerID]
        player.WinChips(dist.Amount)
        player.AddXP(10)
    }
}
```

## Testing

The pot manager includes comprehensive unit tests in `pot_manager_test.go`:

```bash
# Run pot manager tests
go test ./internal/game/model/... -v -run TestPotManager

# Current test coverage (6/9 tests passing):
# ✅ TestSimplePot
# ✅ TestSplitPot
# ✅ TestGetPotCount
# ✅ TestEmptyContributions
# ✅ TestZeroBetContributions
# ✅ TestGetPotSummary
# ⏭️ TestSingleAllIn (needs adjustment)
# ⏭️ TestMultipleAllIns (needs adjustment)
# ⏭️ TestSplitPotWithRemainder (skipped - needs redesign)
```

## Performance Considerations

1. **Sorting Complexity**: O(n log n) where n is number of players
2. **Pot Calculation**: O(n²) in worst case with many all-ins
3. **Distribution**: O(n × p) where p is number of pots
4. **Memory**: O(n + p) for storing contributions and pots

For typical poker games (8 players max), performance is negligible.

## Future Enhancements

Potential improvements for the pot manager:

1. **Rake Calculation**: Support for house rake/fee deduction
2. **Odd Chip Rule**: Configurable rules for remainder distribution
3. **Multi-Hand Support**: Handle multiple hands in tournament formats
4. **Audit Trail**: Detailed logging of pot calculations for debugging
5. **Performance Optimization**: Cache calculations for repeated queries

---

**Last Updated**: 2025-10-06
**Version**: 1.0.0
**Author**: Poker Game Unity 2D Team
