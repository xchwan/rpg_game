package action

import (
	"fmt"
	"github.com/xchwan/rpg_game/internal/state"

)

type CheerUpHandler struct {
	BaseHandler
}

func (h *CheerUpHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != BaseAttack {
		return h.Pass(ctx)
	}

	target := ctx.Battle.SelectAlly(ctx.Actor, 3)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	
	for _, a := range target {
		a.SetState(state.CheerUp)
	}
	ctx.Actor.SetMP(ctx.Actor.GetMP()-100)

	return true
}