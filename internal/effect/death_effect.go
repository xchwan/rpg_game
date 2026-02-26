package effect

import (
	"fmt"
	"github.com/xchwan/rpg_game/internal/domain"
)

type DeathEffect struct{}

func (e DeathEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	// if actor.GetHP() <= 0 {
	// 	fmt.Fprintf(ctx.GetView(), "[%d]%s 死亡。\n", actor.GetTroopID(), actor.GetName())
	// 	if actor.GetSammon() != nil && actor.GetSammon().GetHP() > 0 {
	// 		actor.GetSammon().SetHP(actor.GetSammon().GetHP() + 30)
	// 	}
	// 	if actor.GetCurse() != nil {
	// 		for _, c := range actor.GetCurse() {
	// 			c.SetHP(c.GetHP() + actor.GetMP())
	// 		}
	// 	}
	// }

	if actor.GetHP() > 0 {
		return
	}

	fmt.Fprintf(ctx.GetView(), "[%d]%s 死亡。\n",
		actor.GetTroopID(),
		actor.GetName(),
	)

	relations := ctx.FindRelationsByTarget(actor)

	for _, r := range relations {

		switch r.Type {

		case domain.RelationSummon:
			// 主人死亡 → 召喚物加血
			if r.From.GetHP() > 0 {
				r.From.SetHP(r.From.GetHP() + 30)
			}

		case domain.RelationCurse:
			// 被詛咒者死亡 → 詛咒者回血
			if r.From.GetHP() > 0 {
				r.From.SetHP(r.From.GetHP() + actor.GetMP())
			}
		}
	}

	ctx.RemoveRelationsOf(actor)
}
