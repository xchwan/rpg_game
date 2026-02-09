package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type Action struct {
	Type domain.ActionType
}

type ActionContext struct {
	Actor  domain.Actor
	Targets []domain.Actor
	Action *Action
	Battle domain.BattleView
}

type ActionHandler interface {
	Handle(ctx *ActionContext) bool
	SetNext(next ActionHandler)
}

// //選擇目標/xx對...
// func PrintTargets(out io.Writer, Actors []domain.Actor) {
// 	for i, a := range Actors {
// 		if i > 0 {
// 			fmt.Fprint(out, " ")
// 		}
// 		fmt.Fprintf(out, "(%d) [%d]%s", i, a.GetTroopID(), a.GetName())
// 	}
// }

// //選擇行動
// func PrintActions(out io.Writer, Actor domain.Actor) {
// 	for i, a := range Actor.GetActions() {
// 		if i > 0 {
// 			fmt.Fprint(out, " ")
// 		}
// 		fmt.Fprintf(out, "(%d) [%d]%s", i, Actor.GetTroopID(), a.Type.String())
// 	}
// }

// //對..造成傷害
// func PrintDamage(out io.Writer, Actor Actor, DamageActor Actor, damage int) {
// 	fmt.Fprintf(out, " [%d]%s 對 [%d]%s 造成 %d 點傷害", Actor.GetTroopID(), Actor.GetName(), DamageActor.GetTroopID(), DamageActor.GetName(), damage)
// }

type BaseHandler struct {
	next ActionHandler
}

func (h *BaseHandler) SetNext(next ActionHandler) {
	h.next = next
}

func (h *BaseHandler) Pass(ctx *ActionContext) bool {
	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return false
}
