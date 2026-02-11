package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type SelfHealingHandler struct {
	BaseHandler
}

func (h *SelfHealingHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.SelfHealing {
		return h.Pass(ctx)
	}

	if !ctx.Verify(ctx.Actor) {
		return true
	}

	actorEffect := domain.Effect{
		HPDelta: 150,
		MPDelta: -ctx.Action.MPCost,
	}
	target := []domain.Actor{}
	ctx.LogAction(target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)
	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	return true
}
