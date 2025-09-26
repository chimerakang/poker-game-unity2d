package model

import (
	"sort"
	"strings"
)

// CardsCollection 撲克牌集合
type CardsCollection struct {
	Cards []*Card `json:"cards"`
}

// NewCardsCollection 創建新的撲克牌集合
func NewCardsCollection() *CardsCollection {
	return &CardsCollection{
		Cards: make([]*Card, 0),
	}
}

// NewCardsCollectionWithCards 使用指定的牌創建集合
func NewCardsCollectionWithCards(cards []*Card) *CardsCollection {
	return &CardsCollection{
		Cards: cards,
	}
}

// AddCard 添加一張牌
func (cc *CardsCollection) AddCard(card *Card) {
	cc.Cards = append(cc.Cards, card)
}

// AddCards 添加多張牌
func (cc *CardsCollection) AddCards(cards []*Card) {
	cc.Cards = append(cc.Cards, cards...)
}

// RemoveCard 移除一張牌
func (cc *CardsCollection) RemoveCard(card *Card) bool {
	for i, c := range cc.Cards {
		if c.IsEqual(card) {
			cc.Cards = append(cc.Cards[:i], cc.Cards[i+1:]...)
			return true
		}
	}
	return false
}

// RemoveCardBySuitAndValue 根據花色和點數移除牌
func (cc *CardsCollection) RemoveCardBySuitAndValue(suit CardSuit, value CardValue) bool {
	for i, c := range cc.Cards {
		if c.Suit == suit && c.Value == value {
			cc.Cards = append(cc.Cards[:i], cc.Cards[i+1:]...)
			return true
		}
	}
	return false
}

// Clear 清空所有牌
func (cc *CardsCollection) Clear() {
	cc.Cards = cc.Cards[:0]
}

// Count 獲取牌的數量
func (cc *CardsCollection) Count() int {
	return len(cc.Cards)
}

// IsEmpty 檢查集合是否為空
func (cc *CardsCollection) IsEmpty() bool {
	return len(cc.Cards) == 0
}

// GetCard 獲取指定索引的牌
func (cc *CardsCollection) GetCard(index int) *Card {
	if index >= 0 && index < len(cc.Cards) {
		return cc.Cards[index]
	}
	return nil
}

// Contains 檢查是否包含指定的牌
func (cc *CardsCollection) Contains(card *Card) bool {
	for _, c := range cc.Cards {
		if c.IsEqual(card) {
			return true
		}
	}
	return false
}

// SortAsc 按升序排序（從小到大）
func (cc *CardsCollection) SortAsc() {
	sort.Slice(cc.Cards, func(i, j int) bool {
		return cc.Cards[i].Compare(cc.Cards[j]) < 0
	})
}

// SortDesc 按降序排序（從大到小）
func (cc *CardsCollection) SortDesc() {
	sort.Slice(cc.Cards, func(i, j int) bool {
		return cc.Cards[i].Compare(cc.Cards[j]) > 0
	})
}

// Clone 創建集合的副本
func (cc *CardsCollection) Clone() *CardsCollection {
	clone := NewCardsCollection()
	for _, card := range cc.Cards {
		clone.AddCard(&Card{
			Suit:  card.Suit,
			Value: card.Value,
			ID:    card.ID,
		})
	}
	return clone
}

// Combine 合併兩個牌集合
func (cc *CardsCollection) Combine(other *CardsCollection) *CardsCollection {
	combined := cc.Clone()
	combined.AddCards(other.Cards)
	return combined
}

// GetHighestCard 獲取最大的牌
func (cc *CardsCollection) GetHighestCard() *Card {
	if cc.IsEmpty() {
		return nil
	}

	highest := cc.Cards[0]
	for _, card := range cc.Cards[1:] {
		if card.IsGreater(highest) {
			highest = card
		}
	}
	return highest
}

// GetLowestCard 獲取最小的牌
func (cc *CardsCollection) GetLowestCard() *Card {
	if cc.IsEmpty() {
		return nil
	}

	lowest := cc.Cards[0]
	for _, card := range cc.Cards[1:] {
		if card.IsLess(lowest) {
			lowest = card
		}
	}
	return lowest
}

// CountBySuit 計算指定花色的牌數量
func (cc *CardsCollection) CountBySuit(suit CardSuit) int {
	count := 0
	for _, card := range cc.Cards {
		if card.Suit == suit {
			count++
		}
	}
	return count
}

// CountByValue 計算指定點數的牌數量
func (cc *CardsCollection) CountByValue(value CardValue) int {
	count := 0
	for _, card := range cc.Cards {
		if card.Value == value {
			count++
		}
	}
	return count
}

// GetCardsByValue 獲取指定點數的所有牌
func (cc *CardsCollection) GetCardsByValue(value CardValue) []*Card {
	var cards []*Card
	for _, card := range cc.Cards {
		if card.Value == value {
			cards = append(cards, card)
		}
	}
	return cards
}

// GetCardsBySuit 獲取指定花色的所有牌
func (cc *CardsCollection) GetCardsBySuit(suit CardSuit) []*Card {
	var cards []*Card
	for _, card := range cc.Cards {
		if card.Suit == suit {
			cards = append(cards, card)
		}
	}
	return cards
}

// String 實現 Stringer 接口
func (cc *CardsCollection) String() string {
	if cc.IsEmpty() {
		return "[]"
	}

	var cardStrings []string
	for _, card := range cc.Cards {
		cardStrings = append(cardStrings, card.String())
	}

	return "[" + strings.Join(cardStrings, ", ") + "]"
}