package state

import "github.com/xchwan/rpg_game/internal/domain"

type PetrochemicalState struct{}

func (s *PetrochemicalState) BeforeAct(a domain.Actor, b domain.BattleContext) {
}

func (s *PetrochemicalState) CanAct() bool {
	return false
}

func (s *PetrochemicalState) ModifyDamage(e *domain.Effect) {
}
