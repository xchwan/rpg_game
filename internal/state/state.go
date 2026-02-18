package state

import "github.com/xchwan/rpg_game/internal/domain"

type State struct {
	Type     domain.StateType
	Remain   int
	Behavior domain.StateBehavior
}

func (s *State) Set(t domain.StateType) {
	s.Type = t
}

var StateBehaviors = map[domain.StateType]domain.StateBehavior{
	domain.NormalState:        &NormalState{},
	domain.PoisonedState:      &PoisonedState{},
	domain.CheerUpState:       &CheerUpState{},
	domain.PetrochemicalState: &PetrochemicalState{},
}
