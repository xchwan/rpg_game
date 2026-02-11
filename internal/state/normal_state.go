package state

import "github.com/xchwan/rpg_game/internal/domain"

type NormalState struct{}

func (s *NormalState) BeforeAct(a domain.Actor, b domain.BattleContext) {}

func (s *NormalState) CanAct() bool {
	return true
}

func (s *NormalState) ModifyDamage(e *domain.Effect) {}
