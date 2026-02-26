package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type BasicAttackHandler struct{}

func (h *BasicAttackHandler) Type() domain.ActionType {
	return domain.BaseAttack
}

func (h *BasicAttackHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{
		HPDelta: -ctx.Actor.GetSTR(),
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
	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target, ectx)
	return Handled
}
