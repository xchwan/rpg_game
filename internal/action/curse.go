package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type CurseHandler struct {
	BaseHandler
}

func (h *CurseHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.Curse {
		return h.Pass(ctx)
	}

	targetEffect := domain.Effect{
			Curse: ctx.Actor,
			Attacker: ctx.Actor,
		}
	actorEffect := domain.Effect{
		MPDelta: -100,
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)
	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// PrintTargets(ctx.Battle.GetOut(), target)
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	return true
}