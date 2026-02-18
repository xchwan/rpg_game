package state

import "github.com/xchwan/rpg_game/internal/domain"

type PetrochemicalState struct{}

func (s *PetrochemicalState) BeforeAct(a domain.Actor, b domain.BattleContext) {
}

func (s *PetrochemicalState) CanAct() bool {
	return false
}

func (s *PetrochemicalState) ModifyDamage(base int) int { return base }

func (s *PetrochemicalState) OnOnePunch(t domain.Actor, b domain.BattleContext, ectx *domain.EffectContext) {
	for i := 0; i < 3 && t.GetHP() > 0; i++ {
		ectx.BaseDamage = 80
		t.SetHP(t.GetHP() - 80)
	}
}
