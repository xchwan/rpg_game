package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/types"
)

type SummonHandler struct {
	BaseHandler
}

func (h *SummonHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != types.Summon {
		return h.Pass(ctx)
	}

	ctx.Actor.SetMP(ctx.Actor.GetMP()-150)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	ctx.Battle.AddTroopMember(ctx.Actor)
	
	return true
}