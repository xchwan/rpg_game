package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type OnePunchHandler struct{}

func (h *OnePunchHandler) Type() domain.ActionType {
	return domain.OnePunch
}
func (h *OnePunchHandler) Handle(ctx *ActionContext) HandleResult {

	if !ctx.Verify(ctx.Actor) {
		return Invalid
	}

	actorEffect := domain.Effect{
		MPDelta: -ctx.Action.MPCost,
	}

	ctx.Battle.ApplyEffect(actorEffect, ctx.Actor)

	target := ctx.Battle.SelectEnemy(ctx.Actor, 1)
	ctx.LogAction(target)
	for _, t := range target {
		if t.GetHP() >= 500 {
			targetEffect := domain.Effect{
				HPDelta:  -300,
				Attacker: ctx.Actor,
				IsDamage: true,
			}
			ctx.Actor.ModifyDamage(&targetEffect)
			ctx.Battle.ApplyEffect(targetEffect, t)
		} else if t.GetState() == domain.PoisonedState || t.GetState() == domain.PetrochemicalState {
			for i := 0; i < 3; i++ {
				if t.GetHP() <= 0 {
					break
				}
				targetEffect := domain.Effect{
					HPDelta:  -80,
					Attacker: ctx.Actor,
					IsDamage: true,
				}
				ctx.Actor.ModifyDamage(&targetEffect)
				ctx.Battle.ApplyEffect(targetEffect, t)
			}
		} else if t.GetState() == domain.CheerUpState {
			targetEffect := domain.Effect{
				HPDelta: -100,
				State: &domain.State{
					Type:   domain.NormalState,
					Remain: 0,
				},
				Attacker: ctx.Actor,
				IsDamage: true,
			}
			ctx.Actor.ModifyDamage(&targetEffect)
			ctx.Battle.ApplyEffect(targetEffect, t)
		} else {
			targetEffect := domain.Effect{
				HPDelta:  -100,
				Attacker: ctx.Actor,
				IsDamage: true,
			}
			ctx.Actor.ModifyDamage(&targetEffect)
			ctx.Battle.ApplyEffect(targetEffect, t)
		}
	}
	return Handled
}
