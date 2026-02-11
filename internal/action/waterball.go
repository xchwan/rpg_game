package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type WaterballHandler struct {
	BaseHandler
}

func (h *WaterballHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.Waterball {
		return h.Pass(ctx)
	}

	if !ctx.Verify(ctx.Actor) {
		return true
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
	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// PrintTargets(ctx.Battle.GetOut(), target)
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	// PrintDamage(ctx.Battle.GetOut(), ctx.Actor, target[0], 120)

	return true
}
