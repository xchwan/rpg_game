package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type PetrochemicalHandler struct{}

func (h *PetrochemicalHandler) Type() domain.ActionType {
	return domain.Petrochemical
}
func (h *PetrochemicalHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	targetEffect := domain.Effect{
		State: &domain.State{
			Type:   domain.PetrochemicalState,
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
