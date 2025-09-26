package model

import (
	"fmt"
)

// CardSuit 牌的花色
type CardSuit int32

const (
	Club CardSuit = iota    // 梅花
	Diamond                 // 方片
	Heart                   // 紅心
	Spade                   // 黑桃
)

// CardValue 牌的點數
type CardValue int32

const (
	Two CardValue = 2 + iota
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack  // 11
	Queen // 12
	King  // 13
	Ace   // 14
)

// CardColor 牌的顏色
type CardColor int32

const (
	Black CardColor = iota
	Red
)

// Card 撲克牌結構
type Card struct {
	Suit  CardSuit  `json:"suit"`
	Value CardValue `json:"value"`
	ID    int32     `json:"id"`
}

// NewCard 創建新的撲克牌
func NewCard(suit CardSuit, value CardValue, id int32) *Card {
	return &Card{
		Suit:  suit,
		Value: value,
		ID:    id,
	}
}

// GetCardColor 獲取牌的顏色
func (c *Card) GetCardColor() CardColor {
	if c.Suit == Diamond || c.Suit == Heart {
		return Red
	}
	return Black
}

// GetShortSign 獲取花色的符號表示
func (c *Card) GetShortSign() string {
	switch c.Suit {
	case Spade:
		return "♠"
	case Heart:
		return "♥"
	case Diamond:
		return "♦"
	case Club:
		return "♣"
	default:
		return "X"
	}
}

// GetShortValue 獲取點數的簡短表示
func (c *Card) GetShortValue() string {
	if c.Value >= Two && c.Value <= Ten {
		return fmt.Sprintf("%d", int(c.Value))
	}

	switch c.Value {
	case Jack:
		return "J"
	case Queen:
		return "Q"
	case King:
		return "K"
	case Ace:
		return "A"
	default:
		return "Y"
	}
}

// GetShortName 獲取牌的簡短名稱
func (c *Card) GetShortName() string {
	return c.GetShortValue() + c.GetShortSign()
}

// GetName 獲取牌的完整名稱
func (c *Card) GetName() string {
	suitName := map[CardSuit]string{
		Club:    "Club",
		Diamond: "Diamond",
		Heart:   "Heart",
		Spade:   "Spade",
	}

	valueName := map[CardValue]string{
		Two:   "Two",
		Three: "Three",
		Four:  "Four",
		Five:  "Five",
		Six:   "Six",
		Seven: "Seven",
		Eight: "Eight",
		Nine:  "Nine",
		Ten:   "Ten",
		Jack:  "Jack",
		Queen: "Queen",
		King:  "King",
		Ace:   "Ace",
	}

	return fmt.Sprintf("%s %s", valueName[c.Value], suitName[c.Suit])
}

// String 實現 Stringer 接口
func (c *Card) String() string {
	return c.GetShortName()
}

// Compare 比較兩張牌的大小
func (c *Card) Compare(other *Card) int {
	if c.Value == other.Value {
		if c.Suit == other.Suit {
			return 0 // 完全相同（在實際遊戲中不可能）
		}
		return int(c.Suit) - int(other.Suit)
	}
	return int(c.Value) - int(other.Value)
}

// IsEqual 檢查兩張牌是否相等
func (c *Card) IsEqual(other *Card) bool {
	return c.Compare(other) == 0
}

// IsGreater 檢查當前牌是否大於另一張牌
func (c *Card) IsGreater(other *Card) bool {
	return c.Compare(other) > 0
}

// IsLess 檢查當前牌是否小於另一張牌
func (c *Card) IsLess(other *Card) bool {
	return c.Compare(other) < 0
}