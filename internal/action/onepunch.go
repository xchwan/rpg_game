package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type OnePunchHandler struct {
	BaseHandler
}

func (h *OnePunchHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.OnePunch {
		return h.Pass(ctx)
	}

	if !ctx.Verify(ctx.Actor) {
		return true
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

	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// PrintTargets(ctx.Battle.GetOut(), target)
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())
	return true
}
