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
	
	targetEffect := domain.Effect{
		State: &domain.StateAdd{
			Type: domain.PetrochemicalState,
			Remain: 3,
		},
	}
	actorEffect := domain.Effect{
		MPDelta: -100,
	}

	ctx.Battle.ApplyEffects(targetEffect, ctx.Targets)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)
	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// PrintTargets(ctx.Battle.GetOut(), target)
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	return true
}