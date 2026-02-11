package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type BasicAttackHandler struct{}

func (h *BasicAttackHandler) Type() domain.ActionType {
	return domain.BaseAttack
}

func (h *BasicAttackHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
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
	return Handled
}
