package state

import "github.com/xchwan/rpg_game/internal/domain"

type PoisonedState struct{}

func (s *PoisonedState) BeforeAct(a domain.Actor, b domain.BattleContext) {
	actorEffect := domain.Effect{
		HPDelta: -30,
	}

	b.ApplyEffect(actorEffect, a)
}
func (s *PoisonedState) CanAct() bool {
	return true
}

func (s *PoisonedState) ModifyDamage(e *domain.Effect) {}
