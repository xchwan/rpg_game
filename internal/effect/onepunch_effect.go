package effect

import "github.com/xchwan/rpg_game/internal/domain"

type OnePunchEffect struct {
	Targets []domain.Actor
}

func (e *OnePunchEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	for _, t := range e.Targets {
		if t.GetHP() >= 500 {
			ectx.BaseDamage = 300
			actor.SetHP(actor.GetHP() - 300)
		} else {
			t.GetStateBehavior().OnOnePunch(actor, ctx, ectx)
		}
	}
}
