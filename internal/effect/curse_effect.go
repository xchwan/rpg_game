package effect

import "github.com/xchwan/rpg_game/internal/domain"

type CurseEffect struct {
	Curser domain.Actor
}

func (e CurseEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	ctx.AddRelations(&domain.Relation{
		From: e.Curser,
		To:   actor,
		Type: domain.RelationCurse,
	})
}
