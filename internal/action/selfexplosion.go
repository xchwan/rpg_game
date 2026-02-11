package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type SelfExplosionHandler struct{}

func (h *SelfExplosionHandler) Type() domain.ActionType {
	return domain.SelfExplosion
}
func (h *SelfExplosionHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	targetEffect := domain.Effect{
		HPDelta:  -150,
		Attacker: ctx.Actor,
		IsDamage: true,
	}

	actorEffect := domain.Effect{
		HPDelta: -ctx.Actor.GetHP(),
		MPDelta: -ctx.Action.MPCost,
	}

	enemies := ctx.Battle.AllEnemies(ctx.Actor)
	allies := ctx.Battle.AllAllies(ctx.Actor)
	target := append(allies, enemies...)
	ctx.Actor.ModifyDamage(&targetEffect)
	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)

	return Handled
}
