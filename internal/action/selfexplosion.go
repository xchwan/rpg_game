package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type SelfExplosionHandler struct{}

func (h *SelfExplosionHandler) Type() domain.ActionType {
	return domain.SelfExplosion
}
func (h *SelfExplosionHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{
		HPDelta: -150,
	}


	enemies := ctx.Battle.AllEnemies(ctx.Actor)
	allies := ctx.Battle.AllAllies(ctx.Actor)
	target := append(allies, enemies...)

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
		&effect.HpDeltaEffect{
			DeltaHP: -ctx.Actor.GetHP(),
		},
	}

	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target, ectx)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor, ectx)

	return Handled
}
