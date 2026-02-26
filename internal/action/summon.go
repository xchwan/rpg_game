package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type SummonHandler struct{}

func (h *SummonHandler) Type() domain.ActionType {
	return domain.Summon
}
func (h *SummonHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{}

	actorEffect := []domain.Effect{
		&effect.SummonEffect{
			Owner: ctx.Actor,
		},
		&effect.MpDeltaEffect{
			DeltaMP: -ctx.Action.MPCost,
		},
	}
	target := []domain.Actor{}
	ctx.LogAction(target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor, ectx)

	return Handled
}
