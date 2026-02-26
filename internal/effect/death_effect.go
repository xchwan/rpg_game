package effect

import (
	"fmt"
	"github.com/xchwan/rpg_game/internal/domain"
)

type DeathEffect struct {}

func (e DeathEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
		if actor.GetHP() <= 0 {
			fmt.Fprintf(ctx.GetView(), "[%d]%s 死亡。\n", actor.GetTroopID(), actor.GetName())
			if actor.GetSammon() != nil && actor.GetSammon().GetHP() > 0 {
				actor.GetSammon().SetHP(actor.GetSammon().GetHP() + 30)
			}
			if actor.GetCurse() != nil {
				for _, c := range actor.GetCurse() {
					c.SetHP(c.GetHP() + actor.GetMP())
				}
			}
		}
}