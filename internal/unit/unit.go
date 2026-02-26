package unit

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/action"
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/parser"
	"github.com/xchwan/rpg_game/internal/state"
)

type Unit struct {
	Name     string
	HP       int
	MP       int
	STR      int
	Dead     bool
	Actions  []action.Action
	State    state.State
	Sammon   *Unit
	Curse    []*Unit
	TroopID  int
	Selector domain.InputSelector
}

func NewUnit(cfg parser.UnitConfig, troopID int) *Unit {
	actions := make([]action.Action, 0, len(cfg.Actions)+1)
	actions = append(actions, action.Action{
		Type:   domain.BaseAttack,
		MPCost: action.GetMPCost(domain.BaseAttack),
	})
	for _, name := range cfg.Actions {
		t, ok := domain.ParseActionType(name)
		if !ok {
			continue
		}
		actions = append(actions, action.Action{
			Type:   t,
			MPCost: action.GetMPCost(t),
		})
	}
	return &Unit{
		Name:    cfg.Name,
		HP:      cfg.HP,
		MP:      cfg.MP,
		STR:     cfg.STR,
		Dead:    false,
		Actions: actions,
		State: state.State{
			Type:     domain.NormalState,
			Remain:   0,
			Behavior: &state.NormalState{},
		},
		TroopID: troopID,
	}
}
func (u *Unit) GetName() string            { return u.Name }
func (u *Unit) GetHP() int                 { return u.HP }
func (u *Unit) GetMP() int                 { return u.MP }
func (u *Unit) SetHP(hp int)               { u.HP = hp }
func (u *Unit) SetMP(mp int)               { u.MP = mp }
func (u *Unit) GetSTR() int                { return u.STR }
func (u *Unit) GetDead() bool              { return u.Dead }
func (u *Unit) MarkDead()                   { u.Dead = true }
func (u *Unit) GetTroopID() int            { return u.TroopID }
func (u *Unit) GetState() domain.StateType { return u.State.Type }
func (u *Unit) GetActions() []domain.ActionType {
	var res []domain.ActionType
	for _, a := range u.Actions {
		res = append(res, a.Type)
	}
	return res
}
func (u *Unit) SetState(stateType domain.StateType, remain int) {
	behavior, ok := state.StateBehaviors[stateType]
	if !ok {
		return
	}
	u.State = state.State{Type: stateType, Remain: remain, Behavior: behavior}
}

func (u *Unit) GetCurse() []domain.Actor {
	result := make([]domain.Actor, len(u.Curse))
	for i, c := range u.Curse {
		result[i] = c
	}
	return result
}
func (u *Unit) SetCurse(curse domain.Actor) {
	if a, ok := curse.(*Unit); ok {
		u.Curse = append(u.Curse, a)
	}
}

func (u *Unit) GetSammon() domain.Actor {
	if u.Sammon == nil {
		return nil
	}
	return u.Sammon
}

func (u *Unit) SetSammon(sammon domain.Actor) {
	if a, ok := sammon.(*Unit); ok {
		u.Sammon = a
	}
}

func (u *Unit) GetStateBehavior() domain.StateBehavior {
	return u.State.Behavior
}

func (u *Unit) ModifyDamage(base int) int {
	if u.State.Behavior != nil {
		return u.State.Behavior.ModifyDamage(base)
	}
	return base
}

func (u *Unit) GetSelector() domain.InputSelector {
	return u.Selector
}

func (u *Unit) UnitTurn(b domain.BattleContext, dispatcher *action.ActionDispatcher) {
	fmt.Fprintf(b.GetView(), "輪到 [%d]%s (HP: %d, MP: %d, STR: %d, State: %s)。\n", u.GetTroopID(), u.GetName(), u.GetHP(), u.GetMP(), u.GetSTR(), u.GetState().String())
	u.State.Behavior.BeforeAct(u, b)
	if u.State.Behavior.CanAct() && u.HP > 0 {
		u.UnitAction(b, dispatcher)
	}
	u.HandleUnnormalState()
}

func (u *Unit) UnitAction(b domain.BattleContext, dispatcher *action.ActionDispatcher) {
	for {
		fmt.Fprint(b.GetView(), "選擇行動：")
		b.PrintActions(u)
		idx := u.Selector.ActionSelector(len(u.Actions))
		select_action := u.Actions[idx]
		ctx := &action.ActionContext{
			Actor:  u,
			Action: &select_action,
			Battle: b,
		}
		res := dispatcher.Execute(ctx)

		if res == action.Handled {
			return
		}
	}
}

func (u *Unit) HandleUnnormalState() {
	if u.State.Type != domain.NormalState {
		u.State.Remain--
		if u.State.Remain == 0 {
			u.SetState(domain.NormalState, 0)
		}
	}
}
