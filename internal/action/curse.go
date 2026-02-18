package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type CurseHandler struct{}

func (h *CurseHandler) Type() domain.ActionType {
	return domain.Curse
}
func (h *CurseHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{}

	targetEffect := []domain.Effect{
		&effect.CurseEffect{
			Curser: ctx.Actor,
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
