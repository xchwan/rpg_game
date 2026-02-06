package state

import "github.com/xchwan/rpg_game/internal/types"

type State struct {
	Type types.StateType
}

func (s *State) Set(t types.StateType) {
	s.Type = t
}

type StateBehavior interface {
	Set(state types.StateType)
}