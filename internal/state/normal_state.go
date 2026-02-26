package state

import "github.com/xchwan/rpg_game/internal/domain"

type NormalState struct{}

func (s *NormalState) BeforeAct(a domain.Actor, b domain.BattleContext) {}

func (s *NormalState) CanAct() bool {
	return true
}

func (s *NormalState) ModifyDamage(base int) int { return base }

func (s *NormalState) OnOnePunch(t domain.Actor, b domain.BattleContext, ectx *domain.EffectContext) {
	ectx.HPDelta = -100
	t.SetHP(t.GetHP() + ectx.HPDelta)
	ectx.Hitcount = 1
}
