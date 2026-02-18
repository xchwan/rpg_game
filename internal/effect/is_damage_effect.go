package effect

import "github.com/xchwan/rpg_game/internal/domain"

type IsDamageEffect struct {
	DeltaMP int
}

func (e IsDamageEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	actor.SetMP(actor.GetMP() + e.DeltaMP)
}
