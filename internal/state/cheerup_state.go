package state

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type CheerUpState struct{}

func (s *CheerUpState) BeforeAct(a domain.Actor, b domain.BattleContext) {}

func (s *CheerUpState) CanAct() bool {
	return true
}

func (s *CheerUpState) ModifyDamage(base int) int {
	return base - 50
}

func (s *CheerUpState) OnOnePunch(t domain.Actor, b domain.BattleContext, ectx *domain.EffectContext) {
	ectx.HPDelta = -100
	t.SetHP(t.GetHP() + ectx.HPDelta)
	t.SetState(domain.NormalState, 0)
	ectx.Hitcount = 1
}
