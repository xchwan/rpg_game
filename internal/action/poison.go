package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type PoisonHandler struct{}

func (h *PoisonHandler) Type() domain.ActionType {
	return domain.Poison
}
func (h *PoisonHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	targetEffect := domain.Effect{
		State: &domain.State{
			Type:   domain.PoisonedState,
			Remain: 3,
		},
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
