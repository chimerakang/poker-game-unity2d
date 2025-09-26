package model

// GamePhase 遊戲階段
type GamePhase int32

const (
	PhaseWaiting  GamePhase = 0 // 等待階段
	PhasePreFlop  GamePhase = 1 // 發牌前
	PhaseFlop     GamePhase = 2 // 翻牌
	PhaseTurn     GamePhase = 3 // 轉牌
	PhaseRiver    GamePhase = 4 // 河牌
	PhaseShowdown GamePhase = 5 // 攤牌
)

// String 實現 Stringer 接口
func (gp GamePhase) String() string {
	switch gp {
	case PhaseWaiting:
		return "WAITING"
	case PhasePreFlop:
		return "PRE_FLOP"
	case PhaseFlop:
		return "FLOP"
	case PhaseTurn:
		return "TURN"
	case PhaseRiver:
		return "RIVER"
	case PhaseShowdown:
		return "SHOWDOWN"
	default:
		return "UNKNOWN"
	}
}

// IsActive 檢查階段是否是活躍的遊戲階段
func (gp GamePhase) IsActive() bool {
	return gp >= PhasePreFlop && gp <= PhaseRiver
}

// IsShowdown 檢查是否為攤牌階段
func (gp GamePhase) IsShowdown() bool {
	return gp == PhaseShowdown
}

// IsWaiting 檢查是否為等待階段
func (gp GamePhase) IsWaiting() bool {
	return gp == PhaseWaiting
}

// NextPhase 獲取下一階段
func (gp GamePhase) NextPhase() GamePhase {
	switch gp {
	case PhaseWaiting:
		return PhasePreFlop
	case PhasePreFlop:
		return PhaseFlop
	case PhaseFlop:
		return PhaseTurn
	case PhaseTurn:
		return PhaseRiver
	case PhaseRiver:
		return PhaseShowdown
	case PhaseShowdown:
		return PhaseWaiting
	default:
		return PhaseWaiting
	}
}

// RequiresCommunityCards 檢查此階段是否需要公共牌
func (gp GamePhase) RequiresCommunityCards() bool {
	return gp >= PhaseFlop && gp <= PhaseShowdown
}

// GetCommunityCardsCount 獲取此階段應該展示的公共牌數量
func (gp GamePhase) GetCommunityCardsCount() int {
	switch gp {
	case PhaseFlop, PhaseTurn, PhaseRiver, PhaseShowdown:
		if gp == PhaseFlop {
			return 3 // 翻牌階段顯示3張
		} else if gp == PhaseTurn {
			return 4 // 轉牌階段顯示4張
		} else if gp == PhaseRiver || gp == PhaseShowdown {
			return 5 // 河牌和攤牌階段顯示5張
		}
	}
	return 0 // 其他階段不顯示公共牌
}