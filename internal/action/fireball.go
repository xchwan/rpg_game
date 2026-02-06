package action

import (
	"fmt"
)

type FireballHandler struct {
	BaseHandler
}

func (h *FireballHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != BaseAttack {
		return h.Pass(ctx)
	}
	
	target := ctx.Battle.AllEnemies(ctx.Actor)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	PrintDamage(ctx.Battle.GetOut(), ctx.Actor, target, 50)

	for _, a := range target {
		a.SetHP(a.GetHP() - 50)
	}

	return true
}