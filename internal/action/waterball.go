package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type WaterballHandler struct{}

func (h *WaterballHandler) Type() domain.ActionType {
	return domain.Waterball
}
func (h *WaterballHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	targetEffect := domain.Effect{
		HPDelta:  -120,
		Attacker: ctx.Actor,
		IsDamage: true,
	}

	actorEffect := domain.Effect{
		MPDelta: -ctx.Action.MPCost,
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.Actor.ModifyDamage(&targetEffect)
	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)

	return Handled
}
