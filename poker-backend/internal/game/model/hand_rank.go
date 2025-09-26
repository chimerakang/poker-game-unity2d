package model

import (
	"fmt"
	"sort"
)

// HandRank 手牌類型（數值越小牌型越大）
type HandRank int

const (
	RoyalFlush    HandRank = 1  // 皇家同花順
	StraightFlush HandRank = 2  // 同花順
	FourOfAKind   HandRank = 3  // 四條（鐵支）
	FullHouse     HandRank = 4  // 葫蘆
	Flush         HandRank = 5  // 同花
	Straight      HandRank = 6  // 順子
	ThreeOfAKind  HandRank = 7  // 三條
	TwoPair       HandRank = 8  // 兩對
	OnePair       HandRank = 9  // 一對
	HighCard      HandRank = 10 // 高牌
)

// HandEvaluation 手牌評估結果
type HandEvaluation struct {
	Rank        HandRank    `json:"rank"`
	Description string      `json:"description"`
	BestHand    []*Card     `json:"best_hand"`    // 最佳5張牌
	Kickers     []CardValue `json:"kickers"`      // 踢腳牌（用於比較相同牌型）
	Score       int         `json:"score"`        // 用於比較的分數
}

// HandsComparer 手牌比較器
type HandsComparer struct{}

// NewHandsComparer 創建新的手牌比較器
func NewHandsComparer() *HandsComparer {
	return &HandsComparer{}
}

// EvaluateHand 評估手牌（7張牌中選擇最佳5張）
func (hc *HandsComparer) EvaluateHand(cards *CardsCollection) *HandEvaluation {
	if cards.Count() < 5 {
		return &HandEvaluation{
			Rank:        HighCard,
			Description: "Invalid hand (less than 5 cards)",
			BestHand:    cards.Cards,
			Score:       0,
		}
	}

	// 排序牌（降序）
	sortedCards := cards.Clone()
	sortedCards.SortDesc()

	// 檢查各種牌型
	if eval := hc.checkRoyalFlush(sortedCards); eval != nil {
		return eval
	}
	if eval := hc.checkStraightFlush(sortedCards); eval != nil {
		return eval
	}
	if eval := hc.checkFourOfAKind(sortedCards); eval != nil {
		return eval
	}
	if eval := hc.checkFullHouse(sortedCards); eval != nil {
		return eval
	}
	if eval := hc.checkFlush(sortedCards); eval != nil {
		return eval
	}
	if eval := hc.checkStraight(sortedCards); eval != nil {
		return eval
	}
	if eval := hc.checkThreeOfAKind(sortedCards); eval != nil {
		return eval
	}
	if eval := hc.checkTwoPair(sortedCards); eval != nil {
		return eval
	}
	if eval := hc.checkOnePair(sortedCards); eval != nil {
		return eval
	}

	return hc.checkHighCard(sortedCards)
}

// checkRoyalFlush 檢查皇家同花順 (A, K, Q, J, 10 同花色)
func (hc *HandsComparer) checkRoyalFlush(cards *CardsCollection) *HandEvaluation {
	for suit := Club; suit <= Spade; suit++ {
		suitCards := cards.GetCardsBySuit(suit)
		if len(suitCards) >= 5 {
			// 檢查是否有 A, K, Q, J, 10
			hasAce := false
			hasKing := false
			hasQueen := false
			hasJack := false
			hasTen := false

			for _, card := range suitCards {
				switch card.Value {
				case Ace:
					hasAce = true
				case King:
					hasKing = true
				case Queen:
					hasQueen = true
				case Jack:
					hasJack = true
				case Ten:
					hasTen = true
				}
			}

			if hasAce && hasKing && hasQueen && hasJack && hasTen {
				bestHand := []*Card{}
				for _, card := range suitCards {
					if card.Value == Ace || card.Value == King || card.Value == Queen ||
						card.Value == Jack || card.Value == Ten {
						bestHand = append(bestHand, card)
					}
				}

				// 按降序排列
				sort.Slice(bestHand, func(i, j int) bool {
					return bestHand[i].Value > bestHand[j].Value
				})

				return &HandEvaluation{
					Rank:        RoyalFlush,
					Description: "Royal Flush",
					BestHand:    bestHand,
					Score:       int(RoyalFlush)*1000000 + int(Ace), // 皇家同花順分數最高
				}
			}
		}
	}
	return nil
}

// checkStraightFlush 檢查同花順
func (hc *HandsComparer) checkStraightFlush(cards *CardsCollection) *HandEvaluation {
	for suit := Club; suit <= Spade; suit++ {
		suitCards := cards.GetCardsBySuit(suit)
		if len(suitCards) >= 5 {
			// 檢查這些同花牌中是否有順子
			suitCollection := NewCardsCollectionWithCards(suitCards)
			if straightResult := hc.findStraight(suitCollection); straightResult != nil {
				return &HandEvaluation{
					Rank:        StraightFlush,
					Description: fmt.Sprintf("Straight Flush, %s high", straightResult.BestHand[0].GetShortValue()),
					BestHand:    straightResult.BestHand,
					Score:       int(StraightFlush)*1000000 + int(straightResult.BestHand[0].Value),
				}
			}
		}
	}
	return nil
}

// checkFourOfAKind 檢查四條
func (hc *HandsComparer) checkFourOfAKind(cards *CardsCollection) *HandEvaluation {
	valueCounts := hc.getValueCounts(cards)

	for value, count := range valueCounts {
		if count >= 4 {
			bestHand := []*Card{}
			kicker := (*Card)(nil)

			// 找出四條牌
			fourCards := cards.GetCardsByValue(value)[:4]
			bestHand = append(bestHand, fourCards...)

			// 找出最高的踢腳牌
			for _, card := range cards.Cards {
				if card.Value != value {
					if kicker == nil || card.Value > kicker.Value {
						kicker = card
					}
				}
			}

			if kicker != nil {
				bestHand = append(bestHand, kicker)
			}

			return &HandEvaluation{
				Rank:        FourOfAKind,
				Description: fmt.Sprintf("Four of a Kind, %ss", fourCards[0].GetShortValue()),
				BestHand:    bestHand,
				Kickers:     []CardValue{kicker.Value},
				Score:       int(FourOfAKind)*1000000 + int(value)*1000 + int(kicker.Value),
			}
		}
	}
	return nil
}

// checkFullHouse 檢查葫蘆
func (hc *HandsComparer) checkFullHouse(cards *CardsCollection) *HandEvaluation {
	valueCounts := hc.getValueCounts(cards)

	var threeValue CardValue = 0
	var pairValue CardValue = 0

	// 找三條
	for value, count := range valueCounts {
		if count >= 3 && value > threeValue {
			threeValue = value
		}
	}

	// 找對子（排除三條的值）
	for value, count := range valueCounts {
		if value != threeValue && count >= 2 && value > pairValue {
			pairValue = value
		}
	}

	// 如果有兩個三條，較小的三條作為對子
	if threeValue > 0 {
		for value, count := range valueCounts {
			if value != threeValue && count >= 3 && value > pairValue {
				pairValue = value
			}
		}
	}

	if threeValue > 0 && pairValue > 0 {
		bestHand := []*Card{}

		// 添加三條
		threeCards := cards.GetCardsByValue(threeValue)[:3]
		bestHand = append(bestHand, threeCards...)

		// 添加對子
		pairCards := cards.GetCardsByValue(pairValue)[:2]
		bestHand = append(bestHand, pairCards...)

		return &HandEvaluation{
			Rank:        FullHouse,
			Description: fmt.Sprintf("Full House, %ss over %ss", threeCards[0].GetShortValue(), pairCards[0].GetShortValue()),
			BestHand:    bestHand,
			Score:       int(FullHouse)*1000000 + int(threeValue)*1000 + int(pairValue),
		}
	}

	return nil
}

// checkFlush 檢查同花
func (hc *HandsComparer) checkFlush(cards *CardsCollection) *HandEvaluation {
	for suit := Club; suit <= Spade; suit++ {
		suitCards := cards.GetCardsBySuit(suit)
		if len(suitCards) >= 5 {
			// 取最高的5張同花牌
			sort.Slice(suitCards, func(i, j int) bool {
				return suitCards[i].Value > suitCards[j].Value
			})

			bestHand := suitCards[:5]
			kickers := make([]CardValue, len(bestHand))
			for i, card := range bestHand {
				kickers[i] = card.Value
			}

			score := int(Flush) * 1000000
			for i, card := range bestHand {
				score += int(card.Value) * (1000000 / (i*10 + 10))
			}

			return &HandEvaluation{
				Rank:        Flush,
				Description: fmt.Sprintf("Flush, %s high", bestHand[0].GetShortValue()),
				BestHand:    bestHand,
				Kickers:     kickers,
				Score:       score,
			}
		}
	}
	return nil
}

// checkStraight 檢查順子
func (hc *HandsComparer) checkStraight(cards *CardsCollection) *HandEvaluation {
	return hc.findStraight(cards)
}

// findStraight 查找順子
func (hc *HandsComparer) findStraight(cards *CardsCollection) *HandEvaluation {
	// 去重並按降序排序
	uniqueValues := make(map[CardValue]*Card)
	for _, card := range cards.Cards {
		if existing, ok := uniqueValues[card.Value]; !ok || card.Value > existing.Value {
			uniqueValues[card.Value] = card
		}
	}

	var sortedValues []CardValue
	for value := range uniqueValues {
		sortedValues = append(sortedValues, value)
	}

	sort.Slice(sortedValues, func(i, j int) bool {
		return sortedValues[i] > sortedValues[j]
	})

	// 檢查A,2,3,4,5的特殊順子（A作為1）
	if len(sortedValues) >= 5 {
		if hc.hasValues(sortedValues, []CardValue{Ace, Five, Four, Three, Two}) {
			bestHand := []*Card{
				uniqueValues[Five], uniqueValues[Four], uniqueValues[Three],
				uniqueValues[Two], uniqueValues[Ace],
			}
			return &HandEvaluation{
				Rank:        Straight,
				Description: "Straight, 5 high (wheel)",
				BestHand:    bestHand,
				Score:       int(Straight)*1000000 + int(Five), // A,2,3,4,5順子以5為高
			}
		}
	}

	// 檢查普通順子
	for i := 0; i <= len(sortedValues)-5; i++ {
		if hc.isConsecutive(sortedValues[i:i+5]) {
			bestHand := []*Card{}
			for j := i; j < i+5; j++ {
				bestHand = append(bestHand, uniqueValues[sortedValues[j]])
			}

			return &HandEvaluation{
				Rank:        Straight,
				Description: fmt.Sprintf("Straight, %s high", bestHand[0].GetShortValue()),
				BestHand:    bestHand,
				Score:       int(Straight)*1000000 + int(sortedValues[i]),
			}
		}
	}

	return nil
}

// checkThreeOfAKind 檢查三條
func (hc *HandsComparer) checkThreeOfAKind(cards *CardsCollection) *HandEvaluation {
	valueCounts := hc.getValueCounts(cards)

	for value, count := range valueCounts {
		if count >= 3 {
			bestHand := []*Card{}
			kickers := []*Card{}

			// 找出三條牌
			threeCards := cards.GetCardsByValue(value)[:3]
			bestHand = append(bestHand, threeCards...)

			// 找出踢腳牌
			for _, card := range cards.Cards {
				if card.Value != value {
					kickers = append(kickers, card)
				}
			}

			// 按降序排序踢腳牌並取前2張
			sort.Slice(kickers, func(i, j int) bool {
				return kickers[i].Value > kickers[j].Value
			})

			kickerCount := 2
			if len(kickers) < 2 {
				kickerCount = len(kickers)
			}

			bestHand = append(bestHand, kickers[:kickerCount]...)

			kickerValues := make([]CardValue, kickerCount)
			for i := 0; i < kickerCount; i++ {
				kickerValues[i] = kickers[i].Value
			}

			score := int(ThreeOfAKind) * 1000000
			score += int(value) * 10000
			for i, kickerValue := range kickerValues {
				score += int(kickerValue) * (1000 / (i + 1))
			}

			return &HandEvaluation{
				Rank:        ThreeOfAKind,
				Description: fmt.Sprintf("Three of a Kind, %ss", threeCards[0].GetShortValue()),
				BestHand:    bestHand,
				Kickers:     kickerValues,
				Score:       score,
			}
		}
	}
	return nil
}

// checkTwoPair 檢查兩對
func (hc *HandsComparer) checkTwoPair(cards *CardsCollection) *HandEvaluation {
	valueCounts := hc.getValueCounts(cards)

	var pairs []CardValue
	for value, count := range valueCounts {
		if count >= 2 {
			pairs = append(pairs, value)
		}
	}

	if len(pairs) >= 2 {
		// 按降序排序對子
		sort.Slice(pairs, func(i, j int) bool {
			return pairs[i] > pairs[j]
		})

		highPair := pairs[0]
		lowPair := pairs[1]

		bestHand := []*Card{}

		// 添加高對
		highPairCards := cards.GetCardsByValue(highPair)[:2]
		bestHand = append(bestHand, highPairCards...)

		// 添加低對
		lowPairCards := cards.GetCardsByValue(lowPair)[:2]
		bestHand = append(bestHand, lowPairCards...)

		// 找踢腳牌
		var kicker *Card
		for _, card := range cards.Cards {
			if card.Value != highPair && card.Value != lowPair {
				if kicker == nil || card.Value > kicker.Value {
					kicker = card
				}
			}
		}

		if kicker != nil {
			bestHand = append(bestHand, kicker)
		}

		score := int(TwoPair) * 1000000
		score += int(highPair) * 10000
		score += int(lowPair) * 1000
		if kicker != nil {
			score += int(kicker.Value)
		}

		return &HandEvaluation{
			Rank:        TwoPair,
			Description: fmt.Sprintf("Two Pair, %ss and %ss", highPairCards[0].GetShortValue(), lowPairCards[0].GetShortValue()),
			BestHand:    bestHand,
			Kickers:     []CardValue{kicker.Value},
			Score:       score,
		}
	}

	return nil
}

// checkOnePair 檢查一對
func (hc *HandsComparer) checkOnePair(cards *CardsCollection) *HandEvaluation {
	valueCounts := hc.getValueCounts(cards)

	for value, count := range valueCounts {
		if count >= 2 {
			bestHand := []*Card{}
			kickers := []*Card{}

			// 找出對子
			pairCards := cards.GetCardsByValue(value)[:2]
			bestHand = append(bestHand, pairCards...)

			// 找出踢腳牌
			for _, card := range cards.Cards {
				if card.Value != value {
					kickers = append(kickers, card)
				}
			}

			// 按降序排序踢腳牌並取前3張
			sort.Slice(kickers, func(i, j int) bool {
				return kickers[i].Value > kickers[j].Value
			})

			kickerCount := 3
			if len(kickers) < 3 {
				kickerCount = len(kickers)
			}

			bestHand = append(bestHand, kickers[:kickerCount]...)

			kickerValues := make([]CardValue, kickerCount)
			for i := 0; i < kickerCount; i++ {
				kickerValues[i] = kickers[i].Value
			}

			score := int(OnePair) * 1000000
			score += int(value) * 10000
			for i, kickerValue := range kickerValues {
				score += int(kickerValue) * (1000 / (i + 1))
			}

			return &HandEvaluation{
				Rank:        OnePair,
				Description: fmt.Sprintf("Pair of %ss", pairCards[0].GetShortValue()),
				BestHand:    bestHand,
				Kickers:     kickerValues,
				Score:       score,
			}
		}
	}
	return nil
}

// checkHighCard 檢查高牌
func (hc *HandsComparer) checkHighCard(cards *CardsCollection) *HandEvaluation {
	// 取最高的5張牌
	sortedCards := cards.Clone()
	sortedCards.SortDesc()

	handSize := 5
	if sortedCards.Count() < 5 {
		handSize = sortedCards.Count()
	}

	bestHand := sortedCards.Cards[:handSize]
	kickerValues := make([]CardValue, len(bestHand))
	for i, card := range bestHand {
		kickerValues[i] = card.Value
	}

	score := int(HighCard) * 1000000
	for i, card := range bestHand {
		score += int(card.Value) * (1000000 / ((i+1) * 10))
	}

	return &HandEvaluation{
		Rank:        HighCard,
		Description: fmt.Sprintf("High Card, %s", bestHand[0].GetShortValue()),
		BestHand:    bestHand,
		Kickers:     kickerValues,
		Score:       score,
	}
}

// getValueCounts 獲取每個點數的牌數量
func (hc *HandsComparer) getValueCounts(cards *CardsCollection) map[CardValue]int {
	counts := make(map[CardValue]int)
	for _, card := range cards.Cards {
		counts[card.Value]++
	}
	return counts
}

// hasValues 檢查是否包含指定的所有點數
func (hc *HandsComparer) hasValues(values []CardValue, required []CardValue) bool {
	valueSet := make(map[CardValue]bool)
	for _, v := range values {
		valueSet[v] = true
	}

	for _, req := range required {
		if !valueSet[req] {
			return false
		}
	}
	return true
}

// isConsecutive 檢查5個點數是否連續
func (hc *HandsComparer) isConsecutive(values []CardValue) bool {
	if len(values) != 5 {
		return false
	}

	for i := 1; i < len(values); i++ {
		if values[i-1]-values[i] != 1 {
			return false
		}
	}
	return true
}

// CompareHands 比較兩手牌的大小
func (hc *HandsComparer) CompareHands(hand1, hand2 *HandEvaluation) int {
	// 分數越小越大（皇家同花順分數最小）
	if hand1.Score < hand2.Score {
		return 1 // hand1 勝
	} else if hand1.Score > hand2.Score {
		return -1 // hand2 勝
	}
	return 0 // 平局
}