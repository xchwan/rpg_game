package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/types"
)

type OnePunchHandler struct {
	BaseHandler
}

func (h *OnePunchHandler) Handle(ctx *Context) bool {
	if ctx.Action.Type != types.OnePunch {
		return h.Pass(ctx)
	}
	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.Actor.SetMP(ctx.Actor.GetMP()-180)

	fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	PrintTargets(ctx.Battle.GetOut(), target)
	fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	if target[0].GetHP() >= 500 {
		target[0].SetHP(target[0].GetHP() - 300)
		PrintDamage(ctx.Battle.GetOut(), ctx.Actor, target[0], 300)
	}else if target[0].GetState().Type == types.PoisonedState || target[0].GetState().Type == types.PetrochemicalState {
		for i := 0; i < 3; i++ {
			target[0].SetHP(target[0].GetHP() - 80)
			PrintDamage(ctx.Battle.GetOut(), ctx.Actor, target[0], 80)
		}
	}else if target[0].GetState().Type == types.CheerUpState {
		target[0].SetHP(target[0].GetHP() - 100)
		target[0].SetState(types.NormalState)
		PrintDamage(ctx.Battle.GetOut(), ctx.Actor, target[0], 100)
	}else if target[0].GetState().Type == types.NormalState {
		target[0].SetHP(target[0].GetHP() - 100)
		PrintDamage(ctx.Battle.GetOut(), ctx.Actor, target[0], 100)
	}
	return true
}