package unit

import (
	"fmt"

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
	Selector domain.InputSelector
}

func NewUnit(cfg parser.UnitConfig, troopID int) *Unit {
	actions := make([]action.Action, 0, len(cfg.Actions) + 1)
	actions = append(actions, action.Action{
		Type: domain.BaseAttack,
	})
	for _, name := range cfg.Actions {
		t, ok := domain.ParseActionType(name)
		if !ok {
			continue
		}
		actions = append(actions, action.Action{
			Type: t,
		})
	}
	var selector domain.InputSelector
	if cfg.Name == "英雄" {
		selector = &HumanSelector{}
	} else {
		selector = &AiSelector{}
	}
	return &Unit{
		Name: cfg.Name,
		HP:   cfg.HP,
		MP:   cfg.MP,
		STR:  cfg.STR,
		Actions: actions,
		State: state.State{
			Type:     domain.NormalState,
			Remain:   0,
			Behavior: &state.NormalState{},
		},
		TroopID: troopID,
		Selector: selector,
	}
}
func (u *Unit) GetName() string            { return u.Name }
func (u *Unit) GetHP() int                 { return u.HP }
func (u *Unit) GetMP() int                 { return u.MP }
func (u *Unit) SetHP(hp int)               { u.HP = hp }
func (u *Unit) SetMP(mp int)               { u.MP = mp }
func (u *Unit) GetSTR() int                { return u.STR }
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
func (u *Unit) SetCurse(curse domain.Actor) {
	if a, ok := curse.(*Unit); ok {
		u.Curse = append(u.Curse, a)
	}
}

func (u *Unit) ModifyDamage(effect *domain.Effect) {
	if u.State.Behavior != nil {
		u.State.Behavior.ModifyDamage(effect)
	}
}

func (u *Unit) GetSelector() domain.InputSelector {
	return u.Selector
}

func (u *Unit) UnitTurn(b domain.BattleContext, chain *action.ActionChain) {
	u.State.Behavior.BeforeS1(u, b)
	if u.State.Behavior.CanAct() {
		u.UnitAction(b, chain)
	}
	u.HandleUnnormalState()
	u.HandleUnitDead(b)
}


func (u *Unit) UnitAction(b domain.BattleContext, chain *action.ActionChain) {
	fmt.Fprintf(b.GetView()	, "輪到 [%d]%s (HP: %d, MP: %d, STR: %d, State: %s)。\n", u.GetTroopID(), u.GetName(), u.GetHP(), u.GetMP(), u.GetSTR(), u.GetState().String())
	fmt.Fprint(b.GetView(), "選擇行動:")
	b.PrintActions(u)
	idx := u.GetSelector().ActionSelector(len(u.GetActions()))
	select_action := u.Actions[idx]
	ctx := &action.ActionContext{
		Actor:  u,
		Action: &select_action,
		Battle: b,
	}
	chain.Execute(ctx)
}

func (u *Unit) HandleUnnormalState() {
	if u.State.Type != domain.NormalState {
		u.State.Remain--
		if u.State.Remain == 0 {
			u.SetState(domain.NormalState, 0)
		}
	}
}

func (u *Unit) HandleUnitDead(b domain.BattleContext) {
	if u.HP <= 0 {
		fmt.Fprintf(b.GetView(), "[%d]%s 死亡。\n", u.TroopID, u.Name)
		if u.Sammon != nil && u.Sammon.HP > 0 {
			u.Sammon.HP += 30
		}
		if u.Curse != nil {
			for _, c := range u.Curse {
				c.MP += u.MP
			}
		}
	}
}