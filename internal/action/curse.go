package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type CurseHandler struct{}

func (h *CurseHandler) Type() domain.ActionType {
	return domain.Curse
}
func (h *CurseHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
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
	return Handled
}
