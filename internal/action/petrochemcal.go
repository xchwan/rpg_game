package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/types"
)

type PetrochemicalHandler struct {
	BaseHandler
}

func (h *PetrochemicalHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != types.Petrochemical {
		return h.Pass(ctx)
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.Actor.SetMP(ctx.Actor.GetMP()-100)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	
	target[0].SetState(types.PetrochemicalState)

	return true
}