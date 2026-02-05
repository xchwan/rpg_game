package unit

import (
	"github.com/xchwan/rpg_game/internal/unit/state"
	"github.com/xchwan/rpg_game/internal/parser"
)
type Unit struct {
	Name   string
	HP     int
	MP     int
	STR    int
	Skills []string
	State  state.State
}

func NewUnit(cfg parser.UnitConfig) *Unit {
	return &Unit{
		Name: cfg.Name,
		HP:   cfg.HP,
		MP:   cfg.MP,
		STR:  cfg.STR,
		Skills: cfg.Skills,
		State: state.State{
			StateName: "Normal",
		},
	}
}
