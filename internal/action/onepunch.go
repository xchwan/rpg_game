package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
)

type OnePunchHandler struct{}

func (h *OnePunchHandler) Type() domain.ActionType {
	return domain.OnePunch
}
func (h *OnePunchHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	ectx := &domain.EffectContext{}

	actorEffect := []domain.Effect{
		&effect.MpDeltaEffect{
			DeltaMP: -ctx.Action.MPCost,
		},
	}

	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor, ectx)

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.LogAction(target)

	targetEffect := []domain.Effect{
		&effect.StateModifyEffect{Attacker: ctx.Actor},
		&effect.AttackerEffect{Attacker: ctx.Actor},
	}

	for _, t := range target {
		if t.GetHP() >= 500 {
			ectx.HPDelta = -300
			t.SetHP(t.GetHP() + ectx.HPDelta)
			ectx.Hitcount = 1
		} else {
			t.GetStateBehavior().OnOnePunch(t, ctx.Battle, ectx)
		}
		ctx.Battle.ApplyEffect(targetEffect, t, ectx)
	}
	return Handled
}
