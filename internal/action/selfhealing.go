package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type SelfHealingHandler struct{}

func (h *SelfHealingHandler) Type() domain.ActionType {
	return domain.SelfHealing
}
func (h *SelfHealingHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	actorEffect := domain.Effect{
		HPDelta: 150,
		MPDelta: -ctx.Action.MPCost,
	}
	target := []domain.Actor{}
	ctx.LogAction(target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)

	return Handled
}
