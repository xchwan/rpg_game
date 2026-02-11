package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type PetrochemicalHandler struct {
	BaseHandler
}

func (h *PetrochemicalHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.Petrochemical {
		return h.Pass(ctx)
	}

	if !ctx.Verify(ctx.Actor) {
		return true
	}

	targetEffect := domain.Effect{
		State: &domain.State{
			Type:   domain.PetrochemicalState,
			Remain: 3,
		},
		Attacker: ctx.Actor,
	}
	actorEffect := domain.Effect{
		MPDelta: -ctx.Action.MPCost,
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)
	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// PrintTargets(ctx.Battle.GetOut(), target)
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	return true
}
