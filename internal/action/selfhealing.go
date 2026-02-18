package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type SelfHealingHandler struct{}

func (h *SelfHealingHandler) Type() domain.ActionType {
	return domain.SelfHealing
}
func (h *SelfHealingHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{}

	actorEffect := []domain.Effect{
		&effect.HpDeltaEffect{
			DeltaHP: 150,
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
