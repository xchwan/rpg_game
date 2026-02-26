package effect

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type AttackerEffect struct {
	Attacker domain.Actor
	Actor    []domain.Actor
}

func (e *AttackerEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	ctx.WriteAttackLog(e.Actor, e.Attacker, ectx.HPDelta)
}
