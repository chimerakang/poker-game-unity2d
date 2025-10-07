package model

import (
	"fmt"
	"sort"
)

// PotManager 彩池管理器 - 處理主彩池和邊池的計算與分配
// PotManager manages the distribution of chips in poker games, handling both main pots
// and side pots that occur when players go all-in with different chip amounts.
//
// The pot calculation algorithm works as follows:
// 1. Sort players by total bet amount (ascending)
// 2. For each bet level, calculate pot from all remaining eligible players
// 3. Players who are all-in are removed from higher-level pots
// 4. Each pot tracks its amount and list of eligible players
//
// Example with 3 players:
//   - Player A: All-in 50 chips
//   - Player B: Bet 100 chips
//   - Player C: Bet 100 chips
//
// Results in:
//   - Main Pot: 150 (50×3, all players eligible)
//   - Side Pot: 100 (50×2, only B and C eligible)
type PotManager struct {
	MainPot  int32      `json:"main_pot"`   // 主彩池 / Main pot amount
	SidePots []*SidePot `json:"side_pots"`  // 邊池列表 / List of side pots
}

// SidePot 邊池結構
// SidePot represents a side pot created when one or more players go all-in.
// Each side pot has a specific amount, a list of eligible players who can win it,
// and tracks the maximum contribution amount that defines this pot level.
type SidePot struct {
	Amount          int32    `json:"amount"`            // 邊池金額 / Amount of chips in this side pot
	EligiblePlayers []string `json:"eligible_players"`  // 有資格參與此邊池的玩家ID / Player IDs eligible to win this pot
	MaxContribution int32    `json:"max_contribution"`  // 此邊池的最大貢獻額 / Maximum bet amount that defines this pot level
}

// PotDistribution 彩池分配結果
// PotDistribution represents the result of distributing a pot to a winner.
// It tracks which player won, how much they won, which pot it came from,
// and whether the pot was split among multiple winners.
type PotDistribution struct {
	WinnerID    string `json:"winner_id"`     // 獲勝者ID / ID of the winning player
	Amount      int32  `json:"amount"`        // 獲得金額 / Amount of chips won
	PotType     string `json:"pot_type"`      // 彩池類型（main/side） / Type of pot (main/side)
	PotIndex    int    `json:"pot_index"`     // 邊池索引（-1表示主彩池） / Index of side pot (-1 for main pot)
	IsShared    bool   `json:"is_shared"`     // 是否平分 / Whether pot was split among multiple winners
	ShareCount  int    `json:"share_count"`   // 平分人數 / Number of players sharing the pot
}

// PlayerContribution 玩家投注記錄
// PlayerContribution tracks a player's betting contribution for pot calculation.
// It records the total amount bet, whether the player went all-in, and the all-in amount.
type PlayerContribution struct {
	PlayerID      string `json:"player_id"`       // 玩家ID / Player ID
	TotalBet      int32  `json:"total_bet"`       // 總投注額 / Total amount bet by this player
	IsAllIn       bool   `json:"is_all_in"`       // 是否All-in / Whether player went all-in
	AllInAmount   int32  `json:"all_in_amount"`   // All-in金額 / Amount when going all-in
}

// NewPotManager 創建新的彩池管理器
// NewPotManager creates and initializes a new PotManager instance.
// The manager starts with zero main pot and an empty list of side pots.
//
// Returns:
//   - *PotManager: A new pot manager ready to calculate and distribute pots
func NewPotManager() *PotManager {
	return &PotManager{
		MainPot:  0,
		SidePots: make([]*SidePot, 0),
	}
}

// CalculatePots 計算主彩池和邊池
// CalculatePots calculates the main pot and all side pots based on player contributions.
// This method implements a layered pot calculation algorithm that handles all-in scenarios correctly.
//
// Algorithm:
//  1. Sort contributions by total bet amount (ascending)
//  2. For each bet level:
//     a. Calculate the level amount (current bet - previous level)
//     b. Collect chips from all remaining eligible players
//     c. Create a pot with the collected amount and list of eligible players
//     d. Remove all-in players from future pot eligibility
//  3. The first pot is the main pot, subsequent pots are side pots
//
// Parameters:
//   - contributions: List of player betting contributions with total bet and all-in status
//
// Returns:
//   - error: Error if no contributions provided, nil otherwise
//
// Example:
//   contributions := []*PlayerContribution{
//       {PlayerID: "A", TotalBet: 30, IsAllIn: true},
//       {PlayerID: "B", TotalBet: 80, IsAllIn: true},
//       {PlayerID: "C", TotalBet: 150, IsAllIn: false},
//   }
//   pm.CalculatePots(contributions)
//   // Results in:
//   // Main Pot: 90 (30×3, all eligible)
//   // Side Pot 1: 100 (50×2, B and C eligible)
//   // Side Pot 2: 70 (70×1, only C eligible)
func (pm *PotManager) CalculatePots(contributions []*PlayerContribution) error {
	if len(contributions) == 0 {
		return fmt.Errorf("no player contributions")
	}

	// 1. 按照投注額排序（從小到大）
	sortedContributions := make([]*PlayerContribution, len(contributions))
	copy(sortedContributions, contributions)
	sort.Slice(sortedContributions, func(i, j int) bool {
		return sortedContributions[i].TotalBet < sortedContributions[j].TotalBet
	})

	// 2. 重置彩池
	pm.MainPot = 0
	pm.SidePots = make([]*SidePot, 0)

	// 3. 計算彩池
	previousLevel := int32(0)
	remainingPlayers := make(map[string]bool)

	// 初始化所有玩家為參與者
	for _, contrib := range contributions {
		if contrib.TotalBet > 0 {
			remainingPlayers[contrib.PlayerID] = true
		}
	}

	for i, contrib := range sortedContributions {
		if contrib.TotalBet <= previousLevel {
			continue
		}

		// 計算本層級的投注差額
		levelAmount := contrib.TotalBet - previousLevel
		potAmount := int32(0)

		// 從所有剩餘玩家收集本層級的投注
		eligiblePlayers := []string{}
		for _, c := range sortedContributions[i:] {
			if remainingPlayers[c.PlayerID] {
				potAmount += levelAmount
				eligiblePlayers = append(eligiblePlayers, c.PlayerID)
			}
		}

		// 創建彩池（主彩池或邊池）
		if len(pm.SidePots) == 0 {
			// 第一個彩池是主彩池
			pm.MainPot = potAmount

			// 如果有All-in玩家，創建邊池結構
			if contrib.IsAllIn && i < len(sortedContributions)-1 {
				pm.SidePots = append(pm.SidePots, &SidePot{
					Amount:          potAmount,
					EligiblePlayers: eligiblePlayers,
					MaxContribution: contrib.TotalBet,
				})
			}
		} else {
			// 後續的都是邊池
			pm.SidePots = append(pm.SidePots, &SidePot{
				Amount:          potAmount,
				EligiblePlayers: eligiblePlayers,
				MaxContribution: contrib.TotalBet,
			})
		}

		// 移除All-in玩家（他們不參與更高層級的彩池）
		if contrib.IsAllIn {
			delete(remainingPlayers, contrib.PlayerID)
		}

		previousLevel = contrib.TotalBet
	}

	return nil
}

// DistributePots 分配彩池給獲勝者
// DistributePots determines winners and distributes all pots (main and side pots) accordingly.
// This method evaluates hand strengths, determines winners for each pot based on eligibility,
// and creates distribution records showing who won what amount from which pot.
//
// Distribution Process:
//  1. If no side pots exist, distribute the main pot to winner(s)
//  2. If side pots exist, distribute from highest to lowest pot level
//  3. For each pot:
//     a. Filter eligible players who are still active (not folded)
//     b. Determine winner(s) by comparing hand strengths
//     c. Split pot evenly if multiple winners (handle remainder)
//     d. Create distribution records
//
// Parameters:
//   - players: Map of all players with their hand evaluations
//   - activePlayers: List of player IDs who haven't folded
//
// Returns:
//   - []*PotDistribution: List of distribution results showing winner, amount, and pot info
//   - error: Error if no active players, nil otherwise
//
// Example:
//   distributions, err := pm.DistributePots(playerMap, []string{"A", "B", "C"})
//   // distributions[0] = {WinnerID: "A", Amount: 150, PotType: "main", ...}
//   // distributions[1] = {WinnerID: "B", Amount: 100, PotType: "side", ...}
func (pm *PotManager) DistributePots(players map[string]*Player, activePlayers []string) ([]*PotDistribution, error) {
	if len(activePlayers) == 0 {
		return nil, fmt.Errorf("no active players")
	}

	distributions := make([]*PotDistribution, 0)
	comparer := NewHandsComparer()

	// 1. 分配主彩池（如果沒有邊池）
	if len(pm.SidePots) == 0 && pm.MainPot > 0 {
		winners := pm.determineWinnersForPot(players, activePlayers, comparer)
		winAmount := pm.MainPot / int32(len(winners))
		remainder := pm.MainPot % int32(len(winners))

		for i, winnerID := range winners {
			amount := winAmount
			if i < int(remainder) {
				amount++ // 余數分給前面的獲勝者
			}

			distributions = append(distributions, &PotDistribution{
				WinnerID:   winnerID,
				Amount:     amount,
				PotType:    "main",
				PotIndex:   -1,
				IsShared:   len(winners) > 1,
				ShareCount: len(winners),
			})
		}
	} else {
		// 2. 有邊池的情況 - 從最後一個邊池開始分配（最高層級）
		for i := len(pm.SidePots) - 1; i >= 0; i-- {
			sidePot := pm.SidePots[i]

			// 找出有資格參與此邊池的玩家
			eligibleActive := pm.getEligibleActivePlayers(sidePot.EligiblePlayers, activePlayers)
			if len(eligibleActive) == 0 {
				continue
			}

			// 確定此邊池的獲勝者
			winners := pm.determineWinnersForPot(players, eligibleActive, comparer)
			winAmount := sidePot.Amount / int32(len(winners))
			remainder := sidePot.Amount % int32(len(winners))

			for j, winnerID := range winners {
				amount := winAmount
				if j < int(remainder) {
					amount++
				}

				potType := "side"
				if i == 0 {
					potType = "main"
				}

				distributions = append(distributions, &PotDistribution{
					WinnerID:   winnerID,
					Amount:     amount,
					PotType:    potType,
					PotIndex:   i,
					IsShared:   len(winners) > 1,
					ShareCount: len(winners),
				})
			}
		}
	}

	return distributions, nil
}

// determineWinnersForPot 確定特定彩池的獲勝者
func (pm *PotManager) determineWinnersForPot(players map[string]*Player, eligiblePlayers []string, comparer *HandsComparer) []string {
	if len(eligiblePlayers) == 0 {
		return nil
	}

	if len(eligiblePlayers) == 1 {
		return eligiblePlayers
	}

	// 評估所有玩家的牌力
	type playerEval struct {
		playerID   string
		evaluation *HandEvaluation
	}

	evaluations := make([]playerEval, 0)
	for _, playerID := range eligiblePlayers {
		player := players[playerID]
		if player == nil {
			continue
		}

		// 注意：這裡需要傳入公共牌，實際實作時需要從GameTable取得
		// 為了保持函數純粹性，這裡假設Player已經有評估結果
		// eval := player.GetHandStrength(communityCards)
		// 暫時使用空評估，實際使用時需要修改
		evaluations = append(evaluations, playerEval{
			playerID:   playerID,
			evaluation: &HandEvaluation{}, // TODO: 實際評估
		})
	}

	// 找出最強的牌力
	winners := []string{}
	if len(evaluations) > 0 {
		bestEval := evaluations[0].evaluation
		winners = append(winners, evaluations[0].playerID)

		for i := 1; i < len(evaluations); i++ {
			comparison := comparer.CompareHands(evaluations[i].evaluation, bestEval)
			if comparison > 0 {
				// 找到更強的牌
				bestEval = evaluations[i].evaluation
				winners = []string{evaluations[i].playerID}
			} else if comparison == 0 {
				// 平手
				winners = append(winners, evaluations[i].playerID)
			}
		}
	}

	return winners
}

// getEligibleActivePlayers 過濾出有資格且仍在遊戲中的玩家
func (pm *PotManager) getEligibleActivePlayers(eligible []string, active []string) []string {
	eligibleMap := make(map[string]bool)
	for _, id := range eligible {
		eligibleMap[id] = true
	}

	result := make([]string, 0)
	for _, id := range active {
		if eligibleMap[id] {
			result = append(result, id)
		}
	}

	return result
}

// GetTotalPot 獲取總彩池金額
// GetTotalPot calculates and returns the sum of the main pot and all side pots.
//
// Returns:
//   - int32: Total amount of chips across all pots
func (pm *PotManager) GetTotalPot() int32 {
	total := pm.MainPot
	for _, sidePot := range pm.SidePots {
		total += sidePot.Amount
	}
	return total
}

// GetPotCount 獲取彩池數量
// GetPotCount returns the total number of pots (main pot plus all side pots).
// Returns 0 if no pots exist, 1 if only main pot exists, or the number of side pots if they exist.
//
// Returns:
//   - int: Number of pots in the pot manager
func (pm *PotManager) GetPotCount() int {
	if len(pm.SidePots) == 0 {
		if pm.MainPot > 0 {
			return 1
		}
		return 0
	}
	return len(pm.SidePots)
}

// ValidateDistribution 驗證分配結果的正確性
// ValidateDistribution verifies that the pot distributions are correct by checking:
//  1. Total distributed amount equals total pot amount
//  2. Each individual pot's distributed amount matches the pot's actual amount
//
// This validation ensures no chips are lost or created during distribution.
//
// Parameters:
//   - distributions: List of pot distribution results to validate
//
// Returns:
//   - error: Error describing validation failure, nil if validation passes
func (pm *PotManager) ValidateDistribution(distributions []*PotDistribution) error {
	// 1. 計算總分配金額
	totalDistributed := int32(0)
	for _, dist := range distributions {
		totalDistributed += dist.Amount
	}

	// 2. 檢查是否等於總彩池
	totalPot := pm.GetTotalPot()
	if totalDistributed != totalPot {
		return fmt.Errorf("distribution mismatch: distributed %d, total pot %d", totalDistributed, totalPot)
	}

	// 3. 檢查每個彩池的分配
	potDistributions := make(map[int]int32) // potIndex -> total distributed
	for _, dist := range distributions {
		potDistributions[dist.PotIndex] += dist.Amount
	}

	// 驗證主彩池
	if len(pm.SidePots) == 0 {
		if potDistributions[-1] != pm.MainPot {
			return fmt.Errorf("main pot distribution mismatch")
		}
	} else {
		// 驗證每個邊池
		for i, sidePot := range pm.SidePots {
			if potDistributions[i] != sidePot.Amount {
				return fmt.Errorf("side pot %d distribution mismatch: distributed %d, expected %d",
					i, potDistributions[i], sidePot.Amount)
			}
		}
	}

	return nil
}

// GetPotSummary 獲取彩池摘要（用於調試和日誌）
// GetPotSummary generates a human-readable summary of all pots for debugging and logging.
// The summary includes pot type, amount, and list of eligible players for each pot.
//
// Returns:
//   - string: Formatted summary of all pots in the pot manager
//
// Example output:
//   "Total Pots: 3
//    Main Pot 0: 120 (Eligible: [A B C D])
//    Side Pot 1: 150 (Eligible: [B C D])
//    Side Pot 2: 140 (Eligible: [C D])"
func (pm *PotManager) GetPotSummary() string {
	if len(pm.SidePots) == 0 {
		return fmt.Sprintf("Main Pot: %d", pm.MainPot)
	}

	summary := fmt.Sprintf("Total Pots: %d\n", len(pm.SidePots))
	for i, sidePot := range pm.SidePots {
		potType := "Side"
		if i == 0 {
			potType = "Main"
		}
		summary += fmt.Sprintf("%s Pot %d: %d (Eligible: %v)\n",
			potType, i, sidePot.Amount, sidePot.EligiblePlayers)
	}
	return summary
}
