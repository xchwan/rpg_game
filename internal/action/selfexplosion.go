package action

import (
	"fmt"
)

type SelfExplosionHandler struct {
	BaseHandler
}

func (h *SelfExplosionHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != BaseAttack {
		return h.Pass(ctx)
	}

	target := ctx.Battle.SelectAlly(ctx.Actor, 1)
	target[0].AddCurse(&ctx.Actor)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	return true
}