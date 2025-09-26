package model

import (
	"math/rand"
	"time"
)

// Deck 撲克牌組
type Deck struct {
	cards *CardsCollection
	rng   *rand.Rand
}

// NewDeck 創建新的撲克牌組
func NewDeck() *Deck {
	deck := &Deck{
		cards: NewCardsCollection(),
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	deck.initializeStandardDeck()
	return deck
}

// initializeStandardDeck 初始化標準52張牌
func (d *Deck) initializeStandardDeck() {
	cardID := int32(0)

	for suit := Club; suit <= Spade; suit++ {
		for value := Two; value <= Ace; value++ {
			card := NewCard(suit, value, cardID)
			d.cards.AddCard(card)
			cardID++
		}
	}
}

// Shuffle 洗牌
func (d *Deck) Shuffle() {
	cards := d.cards.Cards
	for i := len(cards) - 1; i > 0; i-- {
		j := d.rng.Intn(i + 1)
		cards[i], cards[j] = cards[j], cards[i]
	}
}

// Deal 發一張牌
func (d *Deck) Deal() *Card {
	if d.cards.IsEmpty() {
		return nil
	}

	card := d.cards.Cards[0]
	d.cards.Cards = d.cards.Cards[1:]
	return card
}

// DealHand 發多張牌
func (d *Deck) DealHand(count int) *CardsCollection {
	hand := NewCardsCollection()
	for i := 0; i < count && !d.cards.IsEmpty(); i++ {
		card := d.Deal()
		if card != nil {
			hand.AddCard(card)
		}
	}
	return hand
}

// Reset 重置牌組（重新創建並洗牌）
func (d *Deck) Reset() {
	d.cards.Clear()
	d.initializeStandardDeck()
	d.Shuffle()
}

// CardsLeft 剩餘牌數
func (d *Deck) CardsLeft() int {
	return d.cards.Count()
}

// IsEmpty 檢查牌組是否為空
func (d *Deck) IsEmpty() bool {
	return d.cards.IsEmpty()
}

// PeekTop 查看頂部的牌但不移除
func (d *Deck) PeekTop() *Card {
	if d.cards.IsEmpty() {
		return nil
	}
	return d.cards.Cards[0]
}

// PeekTopN 查看頂部N張牌但不移除
func (d *Deck) PeekTopN(n int) []*Card {
	if n <= 0 || d.cards.IsEmpty() {
		return nil
	}

	count := n
	if count > d.cards.Count() {
		count = d.cards.Count()
	}

	return d.cards.Cards[:count]
}

// AddCard 添加牌回牌組（通常用於收回牌）
func (d *Deck) AddCard(card *Card) {
	d.cards.AddCard(card)
}

// AddCards 添加多張牌回牌組
func (d *Deck) AddCards(cards []*Card) {
	d.cards.AddCards(cards)
}

// String 實現 Stringer 接口
func (d *Deck) String() string {
	return d.cards.String()
}