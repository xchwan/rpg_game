package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type Action struct {
	Type domain.ActionType
}

type ActionContext struct {
	Actor  domain.Actor
	Action *Action
	Battle domain.BattleView
}

type ActionHandler interface {
	Handle(ctx *ActionContext) bool
	SetNext(next ActionHandler)
}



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

type ActionChain struct {
	head ActionHandler
}

func NewActionChain(handlers ...ActionHandler) *ActionChain {
	for i := 0; i < len(handlers)-1; i++ {
		handlers[i].SetNext(handlers[i+1])
	}
	return &ActionChain{head: handlers[0]}
}

func (c *ActionChain) Execute(ctx *ActionContext) {
	if !c.head.Handle(ctx) {
		return ErrActionNotFound
	}
}