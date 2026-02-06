package action

import (
	"fmt"
	"github.com/xchwan/rpg_game/internal/types"
)

type SelfHealingHandler struct {
	BaseHandler
}

func (h *SelfHealingHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != types.SelfHealing {
		return h.Pass(ctx)
	}

	ctx.Actor.SetMP(ctx.Actor.GetMP() - 50)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	ctx.Actor.SetHP(ctx.Actor.GetHP() + 150)

	return true
}