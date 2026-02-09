package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type CheerUpHandler struct {
	BaseHandler
}

func (h *CheerUpHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.CheerUp {
		return h.Pass(ctx)
	}

	targetEffect := domain.Effect{
			State: &domain.State{
				Type:   domain.CheerUpState,
				Remain: 3,
			},
		}

	actorEffect := domain.Effect{
		MPDelta: -100,
	}

	target := ctx.Battle.SelectAlly(ctx.Actor, 3)

	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)


	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// PrintTargets(ctx.Battle.GetOut(), target)
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	return true
}