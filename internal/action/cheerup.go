package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type CheerUpHandler struct{}

func (h *CheerUpHandler) Type() domain.ActionType {
	return domain.CheerUp
}

func (h *CheerUpHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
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
	return Handled
}
