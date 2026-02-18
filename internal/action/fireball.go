package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type FireballHandler struct{}

func (h *FireballHandler) Type() domain.ActionType {
	return domain.Fireball
}

func (h *FireballHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	target := ctx.Battle.AllEnemies(ctx.Actor)

	ectx := &domain.EffectContext{
		BaseDamage: -50,
	}

	targetEffect := []domain.Effect{
		&effect.HpDeltaEffect{
			DeltaHP: ectx.BaseDamage,
		},
		&effect.StateModifyEffect{},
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
