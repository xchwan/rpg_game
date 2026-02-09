package state

import "github.com/xchwan/rpg_game/internal/domain"

type PetrochemicalState struct {}

func (s *PetrochemicalState) BeforeS1(a domain.Actor, b domain.BattleView) {
}

func (s *PetrochemicalState) CanAct() bool {
	return false
}

func (s *PetrochemicalState) ModifyDamage(e *domain.Effect) {
}