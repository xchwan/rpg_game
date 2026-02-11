package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type CheerUpHandler struct {
	BaseHandler
}

func (h *CheerUpHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.CheerUp {
		return h.Pass(ctx)
	}

	if !ctx.Verify(ctx.Actor) {
		return true
	}

	targetEffect := domain.Effect{
		State: &domain.State{
			Type:   domain.CheerUpState,
			Remain: 3,
		},
	}

	actorEffect := domain.Effect{
		MPDelta: -ctx.Action.MPCost,
	}

	target := ctx.Battle.SelectAlly(ctx.Actor, 3)

	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)
	return true
}
