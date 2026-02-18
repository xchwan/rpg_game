package effect

import "github.com/xchwan/rpg_game/internal/domain"

type MpDeltaEffect struct {
	DeltaMP int
}

func (e MpDeltaEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	actor.SetMP(actor.GetMP() + e.DeltaMP)
}
