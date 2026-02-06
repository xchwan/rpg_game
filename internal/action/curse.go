package action

import (
	"fmt"
)

type CurseHandler struct {
	BaseHandler
}

func (h *CurseHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != BaseAttack {
		return h.Pass(ctx)
	}

	target := ctx.Battle.SelectAlly(ctx.Actor, 1)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	target[0].AddCurse(&ctx.Actor)
	ctx.Actor.SetMP(ctx.Actor.GetMP()-100)

	return true
}