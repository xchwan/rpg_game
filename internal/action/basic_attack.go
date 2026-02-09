package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type BasicAttackHandler struct {
	BaseHandler
}

func (h *BasicAttackHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.BaseAttack {
		return h.Pass(ctx)
	}

	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s %s [%d]%s。\n", ctx.Actor.GetTroopID(), ctx.Actor.GetName(), ctx.Action.Type.String(), target[0].GetTroopID(), target[0].GetName())
	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 [%d]%s 造成 %d 點傷害\n", ctx.Actor.GetTroopID(), ctx.Actor.GetName(), target[0].GetTroopID(), target[0].GetName(), damage)

	targetEffect := domain.Effect{
			HPDelta: -ctx.Actor.GetSTR(),
		}

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	
	ctx.Battle.ApplyEffects(targetEffect, target)

	return true
}