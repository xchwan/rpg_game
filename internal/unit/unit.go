package unit

import (
	"github.com/xchwan/rpg_game/internal/action"
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/parser"
	"github.com/xchwan/rpg_game/internal/state"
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

func (u *Unit) ApplyState(add domain.StateAdd) {
    
}

func (u *Unit) ApplyEffect(eff domain.Effect) {
	
}