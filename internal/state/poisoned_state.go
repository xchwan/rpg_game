package state

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type PoisonedState struct{}

func (s *PoisonedState) BeforeAct(a domain.Actor, b domain.BattleContext) {
	ectx := &domain.EffectContext{
		HPDelta: -30,
	}
	actorEffect := []domain.Effect{
		&effect.HpDeltaEffect{
			DeltaHP: ectx.HPDelta,
		},
	}

	b.ApplyEffect(actorEffect, a, ectx)
}
func (s *PoisonedState) CanAct() bool {
	return true
}

func (s *PoisonedState) ModifyDamage(base int) int { return base }

func (s *PoisonedState) OnOnePunch(t domain.Actor, b domain.BattleContext, ectx *domain.EffectContext) {
	ectx.Hitcount = 0
	for i := 0; i < 3 && t.GetHP() > 0; i++ {
		ectx.HPDelta = -80
		t.SetHP(t.GetHP() + ectx.HPDelta)
		ectx.Hitcount++
	}
}
