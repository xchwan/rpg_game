package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/domain"
)

type Action struct {
	Type domain.ActionType
}

type ActionContext struct {
	Actor  domain.Actor
	Action *Action
	Battle domain.BattleContext
}

func (ctx *ActionContext) LogAction(targets []domain.Actor) {
	v := ctx.Battle.GetView()
	if ctx == nil || ctx.Actor == nil {
		return
	}

	// 印出行動者
	fmt.Fprintf(v, "[%d]%s", ctx.Actor.GetTroopID(), ctx.Actor.GetName())

	// 印出目標
	if len(targets) > 0 {
		fmt.Fprint(v, " 對 ")
		for i, t := range targets {
			if i > 0 {
				fmt.Fprint(v, ", ")
			}
			fmt.Fprintf(v, "[%d]%s", t.GetTroopID(), t.GetName())
		}
	}

	// 印出動作名稱
	if ctx.Action != nil {
		fmt.Fprintf(v, " 使用了 %s\n", ctx.Action.Type.String())
	}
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
		return
	}
}