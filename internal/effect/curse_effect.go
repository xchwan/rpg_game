package effect

import "github.com/xchwan/rpg_game/internal/domain"

type CurseEffect struct {
	Curser domain.Actor
}

func (e CurseEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	actor.SetCurse(e.Curser)
}
