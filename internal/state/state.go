package state

import "github.com/xchwan/rpg_game/internal/domain"

type State struct {
	Type domain.StateType
	Remain int
	Behavior StateBehavior
}

func (s *State) Set(t domain.StateType) {
	s.Type = t
}

type StateBehavior interface {
	BeforeS1(a domain.Actor, b domain.BattleContext)
    CanAct() bool
    ModifyDamage(e *domain.Effect)
}