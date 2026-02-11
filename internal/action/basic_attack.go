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

	if !ctx.Verify(ctx.Actor) {
		return true
	}

	targetEffect := domain.Effect{
		HPDelta:  -ctx.Actor.GetSTR(),
		Attacker: ctx.Actor,
		IsDamage: true,
	}
	ctx.Actor.ModifyDamage(&targetEffect)

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.LogAction(target)
	ctx.Battle.ApplyEffects(targetEffect, target)
	return true
}
