package unit

import "github.com/xchwan/rpg_game/internal/unit/state"

type Unit struct {
	Name   string
	HP     int
	MP     int
	STR    int
	Skills []string
	State  state.State
}

func NewUnit(name string, hp int, mp int, str int) *Unit {
	return &Unit{
		Name: name,
		HP:   hp,
		MP:   mp,
		STR:  str,
		State: state.State{
			StateName: "Normal",
		},
	}
}
