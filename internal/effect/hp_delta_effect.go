package effect

import "github.com/xchwan/rpg_game/internal/domain"

type HpDeltaEffect struct {
	DeltaHP int
}

func (e HpDeltaEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	actor.SetHP(actor.GetHP() + e.DeltaHP)
}
