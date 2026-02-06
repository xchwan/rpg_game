package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/types"
)

type PoisonHandler struct {
	BaseHandler
}

func (h *PoisonHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != types.Poison {
		return h.Pass(ctx)
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.Actor.SetMP(ctx.Actor.GetMP()-80)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	target[0].SetState(types.PoisonedState)

	return true
}