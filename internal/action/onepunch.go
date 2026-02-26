package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type OnePunchHandler struct{}

func (h *OnePunchHandler) Type() domain.ActionType {
	return domain.OnePunch
}
func (h *OnePunchHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{}

	actorEffect := []domain.Effect{
		&effect.MpDeltaEffect{
			DeltaMP: -ctx.Action.MPCost,
		},
	}

	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor, ectx)

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)

	targetEffect := []domain.Effect{
		&effect.OnePunchEffect{
			Targets: target,
		},
		&effect.StateModifyEffect{
			Attacker: ctx.Actor,
		},
		&effect.AttackerEffect{
			Attacker: ctx.Actor,
			Actor:    target,
		},
	}
	//三連擊待處理
	ctx.LogAction(target)

	ctx.Battle.ApplyEffects(targetEffect, target, ectx)
	return Handled
}
