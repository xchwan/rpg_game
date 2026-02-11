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

	if !ctx.Verify(ctx.Actor) {
		return true
	}

	targetEffect := domain.Effect{
		Curse:    ctx.Actor,
		Attacker: ctx.Actor,
	}
	actorEffect := domain.Effect{
		MPDelta: -ctx.Action.MPCost,
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)
	return true
}
