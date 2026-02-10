package action

import (
	"fmt"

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

	ctx.LogAction(target)
	fmt.Println("xxx")
	ctx.Battle.ApplyEffects(targetEffect, target)
	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)
	fmt.Println("ggg")
	return true
}
