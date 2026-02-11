package state

import "github.com/xchwan/rpg_game/internal/domain"

type CheerUpState struct{}

func (s *CheerUpState) BeforeAct(a domain.Actor, b domain.BattleContext) {}

func (s *CheerUpState) CanAct() bool {
	return true
}

func (s *CheerUpState) ModifyDamage(e *domain.Effect) {
	e.HPDelta -= 50
}
