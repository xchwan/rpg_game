package effect

import "github.com/xchwan/rpg_game/internal/domain"

type SummonEffect struct {
	Owner domain.Actor
}

func (e SummonEffect) Apply(actor domain.Actor, ctx domain.BattleContext, ectx *domain.EffectContext) {
	ally := ctx.CreateUnit(e.Owner)
	ctx.AddUnit(ally)
	ctx.AddRelations(&domain.Relation{
		From: actor,
		To:   ally,
		Type: domain.RelationSummon,
	})
}
