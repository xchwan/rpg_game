package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type PetrochemicalHandler struct{}

func (h *PetrochemicalHandler) Type() domain.ActionType {
	return domain.Petrochemical
}
func (h *PetrochemicalHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{}

	targetEffect := []domain.Effect{
		&effect.StateEffect{
			Type:   domain.PetrochemicalState,
			Remain: 3,
		},
	}
	actorEffect := []domain.Effect{
		&effect.MpDeltaEffect{
			DeltaMP: -ctx.Action.MPCost,
		},
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target, ectx)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor, ectx)
	return Handled
}
