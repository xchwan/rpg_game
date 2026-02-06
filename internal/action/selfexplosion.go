package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/types"
)

type SelfExplosionHandler struct {
	BaseHandler
}

func (h *SelfExplosionHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != types.SelfExplosion {
		return h.Pass(ctx)
	}

	target := ctx.Battle.AllEnemies(ctx.Actor)
	ctx.Actor.SetMP(ctx.Actor.GetMP()-200)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	for _, a := range target {
		a.SetHP(a.GetHP() - 150)
		PrintDamage(ctx.Battle.GetOut(), ctx.Actor, a, 150)
	}
	ctx.Actor.SetHP(0)

	return true
}