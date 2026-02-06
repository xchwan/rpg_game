package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/types"
)

type WaterballHandler struct {
	BaseHandler
}

func (h *WaterballHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != types.Waterball {
		return h.Pass(ctx)
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.Actor.SetMP(ctx.Actor.GetMP()-50)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	target[0].SetHP(target[0].GetHP() - 120)
	PrintDamage(ctx.Battle.GetOut(), ctx.Actor, target[0], 120)
	
	return true
}