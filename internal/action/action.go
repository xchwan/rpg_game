package action

import (
	"fmt"

	"github.com/xchwan/rpg_game/internal/domain"
)

var ActionMPCost = map[domain.ActionType]int{
	domain.BaseAttack:    0,
	domain.CheerUp:       100,
	domain.Curse:         100,
	domain.Fireball:      50,
	domain.OnePunch:      180,
	domain.Petrochemical: 100,
	domain.Poison:        80,
	domain.SelfExplosion: 200,
	domain.SelfHealing:   50,
	domain.Summon:        150,
	domain.Waterball:     50,
}

func GetMPCost(t domain.ActionType) int {
	if cost, ok := ActionMPCost[t]; ok {
		return cost
	}
	return 0
}

type Action struct {
	Type   domain.ActionType
	MPCost int
}

type ActionContext struct {
	Actor  domain.Actor
	Action *Action
	Battle domain.BattleContext
}

func (ctx *ActionContext) Verify(actor domain.Actor) bool {
	v := ctx.Battle.GetView()
	if ctx.Action.MPCost > actor.GetMP() {
		fmt.Fprintf(v, "你缺乏 MP，不能進行此行動。\n")
		return false
	}
	return true
}

func (ctx *ActionContext) LogAction(targets []domain.Actor) {
	if ctx == nil || ctx.Actor == nil {
		return
	}
	v := ctx.Battle.GetView()

	fmt.Fprintf(v, "[%d]%s", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	//BaseAttack 特殊語句
	if ctx.Action != nil && ctx.Action.Type == domain.BaseAttack {
		if len(targets) > 0 {
			fmt.Fprint(v, " 攻擊 ")
			for i, t := range targets {
				if i > 0 {
					fmt.Fprint(v, ", ")
				}
				fmt.Fprintf(v, "[%d]%s", t.GetTroopID(), t.GetName())
			}
		}
		fmt.Fprint(v, "。\n")
		return
	}

	if len(targets) > 0 {
		fmt.Fprint(v, " 對 ")
		for i, t := range targets {
			if i > 0 {
				fmt.Fprint(v, ", ")
			}
			fmt.Fprintf(v, "[%d]%s", t.GetTroopID(), t.GetName())
		}
	}

	if ctx.Action != nil {
		fmt.Fprintf(v, " 使用了 %s。\n", ctx.Action.Type.String())
	}
}

type ActionHandler interface {
	Handle(ctx *ActionContext) bool
	SetNext(next ActionHandler)
}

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
