package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type WaterballHandler struct{}

func (h *WaterballHandler) Type() domain.ActionType {
	return domain.Waterball
}
func (h *WaterballHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{
		HPDelta: -120,
	}


	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)

	targetEffect := []domain.Effect{
		&effect.HpDeltaEffect{
			DeltaHP: ectx.HPDelta,
		},
		&effect.StateModifyEffect{
			Attacker: ctx.Actor,
		},
		&effect.AttackerEffect{
			Attacker: ctx.Actor,
			Actor:    target,
		},
	}

	actorEffect := []domain.Effect{
		&effect.MpDeltaEffect{
			DeltaMP: -ctx.Action.MPCost,
		},
	}

	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target, ectx)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor, ectx)

	return Handled
}
