package unit

import (
	"github.com/xchwan/rpg_game/internal/action"
	"github.com/xchwan/rpg_game/internal/parser"
	"github.com/xchwan/rpg_game/internal/state"
	"github.com/xchwan/rpg_game/internal/types"
)

type Unit struct {
	Name    string
	HP      int
	MP      int
	STR     int
	Actions []action.Action
	State   state.State
	Sammon  *Unit
	Curse   []*Unit
	TroopID int
}

func NewUnit(cfg parser.UnitConfig, troopID int) *Unit {
	return &Unit{
		Name:    cfg.Name,
		HP:      cfg.HP,
		MP:      cfg.MP,
		STR:     cfg.STR,
		Actions: cfg.Actions,
		State: state.State{
			Type: types.NormalState,
		},
		TroopID: troopID,
	}
}
