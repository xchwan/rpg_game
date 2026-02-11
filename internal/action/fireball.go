package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type FireballHandler struct{}

func (h *FireballHandler) Type() domain.ActionType {
	return domain.Fireball
}

func (h *FireballHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	targetEffect := domain.Effect{
		HPDelta:  -50,
		Attacker: ctx.Actor,
		IsDamage: true,
	}
	actorEffect := domain.Effect{
		MPDelta: -ctx.Action.MPCost,
	}

	target := ctx.Battle.AllEnemies(ctx.Actor)
	ctx.Actor.ModifyDamage(&targetEffect)

	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)

	return Handled
}
