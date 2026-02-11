package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type FireballHandler struct {
	BaseHandler
}

func (h *FireballHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.Fireball {
		return h.Pass(ctx)
	}

	if !ctx.Verify(ctx.Actor) {
		return true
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

	return true
}
