package effect

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type StateModifyEffect struct {
	Attacker domain.Actor
}

func (e *StateModifyEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	damage := ectx.HPDelta
	ectx.HPDelta = e.Attacker.ModifyDamage(damage)
	actor.SetHP(actor.GetHP() + ectx.HPDelta - damage)
}
