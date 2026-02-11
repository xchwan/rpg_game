package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type SummonHandler struct {
	BaseHandler
}

func (h *SummonHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.Summon {
		return h.Pass(ctx)
	}

	if !ctx.Verify(ctx.Actor) {
		return true
	}

	actorEffect := domain.Effect{
		MPDelta: -150,
		Summon:  ctx.Actor,
	}
	target := []domain.Actor{}
	ctx.LogAction(target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)
	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	return true
}
