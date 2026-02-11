package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type SelfExplosionHandler struct {
	BaseHandler
}

func (h *SelfExplosionHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.SelfExplosion {
		return h.Pass(ctx)
	}

	if !ctx.Verify(ctx.Actor) {
		return true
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
	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// PrintTargets(ctx.Battle.GetOut(), target)
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	return true
}
