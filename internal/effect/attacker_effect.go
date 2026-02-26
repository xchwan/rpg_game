package effect

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type AttackerEffect struct {
	Attacker domain.Actor
}

func (e *AttackerEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	for i := 0; i < ectx.Hitcount; i++ {
		ctx.WriteAttackLog(actor, e.Attacker, ectx.HPDelta)
	}
}
