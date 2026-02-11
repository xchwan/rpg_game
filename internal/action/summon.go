package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type SummonHandler struct{}

func (h *SummonHandler) Type() domain.ActionType {
	return domain.Summon
}
func (h *SummonHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	actorEffect := domain.Effect{
		MPDelta: -ctx.Action.MPCost,
		Summon:  ctx.Actor,
	}
	target := []domain.Actor{}
	ctx.LogAction(target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)

	return Handled
}
