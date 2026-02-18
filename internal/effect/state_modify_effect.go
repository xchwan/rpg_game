package effect

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type StateModifyEffect struct{}

func (e *StateModifyEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	damage := ectx.BaseDamage
	ectx.FinalDamage = actor.ModifyDamage(damage)
	actor.SetHP(actor.GetHP() - ectx.FinalDamage)
}
