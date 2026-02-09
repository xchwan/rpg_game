package unit

import (
	"github.com/xchwan/rpg_game/internal/action"
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/parser"
	"github.com/xchwan/rpg_game/internal/state"
)

type Unit struct {
	ID      int
	Name    string
	HP      int
	MP      int
	STR     int
	Actions []action.Action
	State   state.State
	Sammon  int
	Curse   []*Unit
	TroopID int
}

func NewUnit(cfg parser.UnitConfig, troopID int) *Unit {
	return &Unit{
		Name:    cfg.Name,
		HP:      cfg.HP,
		MP:      cfg.MP,
		STR:     cfg.STR,
		//Actions: cfg.Actions,
		State: state.State{
			Type: domain.NormalState,
		},
		TroopID: troopID,
	}
}
func (u *Unit) GetID() int {return u.ID}
func (u *Unit) GetName() string {return u.Name}
func (u *Unit) GetHP() int {return u.HP}
func (u *Unit) GetMP() int {return u.MP}
func (u *Unit) SetHP(hp int) {u.HP = hp}
func (u *Unit) SetMP(mp int) {u.MP = mp}
func (u *Unit) GetSTR() int {return u.STR}
func (u *Unit) GetTroopID() int {return u.TroopID}
func (u *Unit) GetState() domain.StateType {return u.State.Type}
func (u *Unit) SetState(stateType domain.StateType, remain int) {u.State = state.State{Type: stateType, Remain: remain}}
func (u *Unit) SetCurse(curse domain.Actor) {
	if a, ok := curse.(*Unit); ok {
		u.Curse = append(u.Curse, a)
	}
}