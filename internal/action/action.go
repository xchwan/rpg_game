package action

import (
	"io"
	"fmt"

	"github.com/xchwan/rpg_game/internal/state"
	"github.com/xchwan/rpg_game/internal/types"
)

type Action struct {
	Type types.ActionType
}

type Actor interface {
	GetName() string
	GetHP() int
	GetMP() int
	GetSTR() int
	SetHP(hp int)
	SetMP(mp int)
	GetTroopID() int
	GetActions() []Action
	GetState() state.State
	SetState(state types.StateType)
	AddCurse(a *Actor)
}

type BattleContext interface {
	SelectEnemy(a Actor, count int) []Actor
	SelectAlly(a Actor, count int) []Actor
	AllEnemies(a Actor) []Actor
	AddTroopMember(a Actor)
	GetOut() io.Writer
}

type Context struct {
	Actor  Actor
	Action *Action
	Battle BattleContext
}

type ActionHandler interface {
	Handle(ctx *Context) bool
	SetNext(next ActionHandler)
}

//選擇目標/xx對...
func PrintTargets(out io.Writer, Actors []Actor) {
	for i, a := range Actors {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprintf(out, "(%d) [%d]%s", i, a.GetTroopID(), a.GetName())
	}
}

//選擇行動
func PrintActions(out io.Writer, Actor Actor) {
	for i, a := range Actor.GetActions() {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprintf(out, "(%d) [%d]%s", i, Actor.GetTroopID(), a.Type.String())
	}
}

//對..造成傷害
func PrintDamage(out io.Writer, Actor Actor, DamageActor Actor, damage int) {
	fmt.Fprintf(out, " [%d]%s 對 [%d]%s 造成 %d 點傷害", Actor.GetTroopID(), Actor.GetName(), DamageActor.GetTroopID(), DamageActor.GetName(), damage)
}

type BaseHandler struct {
	next ActionHandler
}

func (h *BaseHandler) SetNext(next ActionHandler) {
	h.next = next
}

func (h *BaseHandler) Pass(ctx *Context) bool {
	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return false
}
