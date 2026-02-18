package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type CheerUpHandler struct{}

func (h *CheerUpHandler) Type() domain.ActionType {
	return domain.CheerUp
}

func (h *CheerUpHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{}

	targetEffect := []domain.Effect{
		&effect.StateEffect{
			Type:   domain.CheerUpState,
			Remain: 3,
		},
	}

	actorEffect := []domain.Effect{
		&effect.MpDeltaEffect{
			DeltaMP: -ctx.Action.MPCost,
		},
	}

	target := ctx.Battle.SelectAlly(ctx.Actor, 3)

	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target, ectx)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor, ectx)
	return Handled
}
