package action

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type FireballHandler struct {
	BaseHandler
}

func (h *FireballHandler) Handle(ctx *ActionContext) bool {
	if ctx.Action.Type != domain.Fireball {
		return h.Pass(ctx)
	}
	
	for _, t := range ctx.Targets {
		t.ApplyEffect(domain.Effect{
			HPDelta: -50,
		})
	}
	ctx.Actor.ApplyEffect(domain.Effect{
		MPDelta: -50,
	})
	

	// fmt.Fprintf(ctx.Battle.GetOut(), "[%d]%s 對 ", ctx.Actor.GetTroopID(), ctx.Actor.GetName())
	// PrintTargets(ctx.Battle.GetOut(), target)
	// fmt.Fprintf(ctx.Battle.GetOut(), " 使用了 %s\n", ctx.Action.Type.String())

	return true
}