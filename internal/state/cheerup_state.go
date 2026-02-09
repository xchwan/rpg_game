package state

import "github.com/xchwan/rpg_game/internal/domain"

type CheerupState struct {}

func (s *CheerupState) BeforeS1(a domain.Actor, b domain.BattleContext) {}

func (s *CheerupState) CanAct() bool {
	return true
}

func (s *CheerupState) ModifyDamage(e *domain.Effect) {
	e.HPDelta = -50
}
