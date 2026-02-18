package effect

import "github.com/xchwan/rpg_game/internal/domain"

type StateEffect struct {
	Type   domain.StateType
	Remain int
}

func (e StateEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	actor.SetState(e.Type, e.Remain)
}
