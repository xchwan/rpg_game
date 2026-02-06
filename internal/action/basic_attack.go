package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/types"
)

type BasicAttackHandler struct {
	BaseHandler
}

func (h *BasicAttackHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != types.BaseAttack {
		return h.Pass(ctx)
	}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	damage := ctx.Actor.GetSTR()

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s %s [%d]%s。\n", ctx.Actor.GetTroopID(), ctx.Actor.GetName(), ctx.Action.Type.String(), target[0].GetTroopID(), target[0].GetName())
	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 [%d]%s 造成 %d 點傷害\n", ctx.Actor.GetTroopID(), ctx.Actor.GetName(), target[0].GetTroopID(), target[0].GetName(), damage)
	
	target[0].SetHP(target[0].GetHP() - damage)
	return true
}