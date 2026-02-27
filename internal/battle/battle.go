package battle

import (
	"fmt"
	"io"

	"github.com/xchwan/rpg_game/internal/action"
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/effect"
	"github.com/xchwan/rpg_game/internal/parser"
	"github.com/xchwan/rpg_game/internal/state"
	"github.com/xchwan/rpg_game/internal/unit"
)

type Battle struct {
	Troop1    []*unit.Unit
	Troop2    []*unit.Unit
	Relations []*domain.Relation
	Out       io.Writer
	inputs    []int
	cursor    int
	inputEOF  bool
}

func NewBattle(troop1Cfg, troop2Cfg []parser.UnitConfig, inputs []int, out io.Writer) *Battle {
	t1 := make([]*unit.Unit, len(troop1Cfg))
	for i, u := range troop1Cfg {
		t1[i] = unit.NewUnit(u, 1)
	}

	t2 := make([]*unit.Unit, len(troop2Cfg))
	for i, u := range troop2Cfg {
		t2[i] = unit.NewUnit(u, 2)
	}

	if out == nil {
		out = io.Discard
	}
	return &Battle{
		Troop1:    t1,
		Troop2:    t2,
		Relations: make([]*domain.Relation, 0),
		inputs:    inputs,
		cursor:    0,
		Out:       out,
	}
}

func (b *Battle) Run(inputs []int, dispatcher *action.ActionDispatcher) {
	b.SetupSelectorsForBattle()
	battleTroops := b.AllUnits()
	for {
		for i := 0; i < len(battleTroops); i++ {
			u := battleTroops[i]
			if u.HP <= 0 {
				continue
			}
			u.UnitTurn(b, dispatcher)
			if b.isEnd() {
				return
			}
			battleTroops = b.AllUnits()
		}
	}
}

func (b *Battle) isEnd() bool {
	if b.isTroopDead(b.Troop1) {
		fmt.Fprintln(b.Out, "你失敗了！")
		return true
	} else if b.isTroopDead(b.Troop2) {
		fmt.Fprintln(b.Out, "你獲勝了！")
		return true
	}
	return false
}

func (b *Battle) isTroopDead(t []*unit.Unit) bool {
	for _, u := range t {
		if u != nil && u.GetHP() > 0 {
			return false
		}
	}
	return true
}

func (b *Battle) ConsumeInput() int {
	if b.cursor >= len(b.inputs) {
		if !b.inputEOF {
			fmt.Fprintln(b.Out, "輸入索引已用完，預設使用 0。")
			b.inputEOF = true
		}
		return 0
	}
	v := b.inputs[b.cursor]
	b.cursor++
	return v
}

func (b *Battle) GetView() io.Writer {
	return b.Out
}

func (b *Battle) SelectEnemy(a domain.Actor, count int) []domain.Actor {
	enemies := b.AllEnemies(a)

	if len(enemies) <= count {
		return enemies
	}

	selector := a.GetSelector()
	if selector.RequirePrompt() {
		fmt.Fprintf(b.Out, "選擇 %d 位目標: ", count)
		b.PrintTargets(enemies)
	}
	selector.BeginSelect()
	defer selector.EndSelect()

	res := make([]domain.Actor, 0, count)
	for i := 0; i < count; i++ {
		idx := selector.TargetSelector(count, len(enemies))
		if idx < 0 || idx >= len(enemies) {
			idx = 0
		}
		res = append(res, enemies[idx])
	}
	return res
}

func (b *Battle) SelectAlly(a domain.Actor, count int) []domain.Actor {
	allies := b.AllAllies(a)

	if len(allies) <= count {
		return allies
	}

	selector := a.GetSelector()
	if selector.RequirePrompt() {
		fmt.Fprintf(b.Out, "選擇 %d 位目標: ", count)
		b.PrintTargets(allies)
	}
	selector.BeginSelect()
	defer selector.EndSelect()

	res := make([]domain.Actor, 0, count)
	for i := 0; i < count; i++ {
		idx := selector.TargetSelector(count, len(allies))
		if idx < 0 || idx >= len(allies) {
			idx = 0
		}
		res = append(res, allies[idx])
	}
	return res
}

func (b *Battle) AllAllies(a domain.Actor) []domain.Actor {
	var src []*unit.Unit
	if a.GetTroopID() == 1 {
		src = b.Troop1
	} else {
		src = b.Troop2
	}
	res := make([]domain.Actor, 0, len(src))
	if actor, ok := a.(*unit.Unit); ok {
		for _, u := range src {
			if u.HP > 0 && u != actor {
				res = append(res, u)
			}
		}
	}
	return res
}

func (b *Battle) AllEnemies(a domain.Actor) []domain.Actor {
	var src []*unit.Unit
	if a.GetTroopID() == 1 {
		src = b.Troop2
	} else {
		src = b.Troop1
	}
	res := make([]domain.Actor, 0, len(src))
	for _, u := range src {
		if u.HP > 0 {
			res = append(res, u)
		}
	}
	return res
}

func (b *Battle) AllUnits() []*unit.Unit {
	res := make([]*unit.Unit, 0, len(b.Troop1)+len(b.Troop2))
	res = append(res, b.Troop1...)
	res = append(res, b.Troop2...)
	return res
}

func (b *Battle) ApplyEffect(effects []domain.Effect, actor domain.Actor, ectx *domain.EffectContext) {
	for _, e := range effects {
		e.Apply(actor, b, ectx)
	}
	if actor.GetHP() <= 0 && !actor.GetDead() {
		actor.MarkDead()
		deathEffect := &effect.DeathEffect{}
		deathEffect.Apply(actor, b, ectx)
	}
}

func (b *Battle) ApplyEffects(effects []domain.Effect, targets []domain.Actor, ectx *domain.EffectContext) {
	for _, t := range targets {
		b.ApplyEffect(effects, t, ectx)
	}
}

// 選擇行動
func (b *Battle) PrintActions(u domain.Actor) {
	for i, a := range u.GetActions() {
		if i > 0 {
			fmt.Fprint(b.Out, " ")
		}
		fmt.Fprintf(b.Out, "(%d) %s", i, a.String())
	}
	fmt.Fprintf(b.Out, "\n")
}

// 選擇目標/xx對...
func (b *Battle) PrintTargets(Actors []domain.Actor) {
	for i, a := range Actors {
		if i > 0 {
			fmt.Fprint(b.Out, " ")
		}
		fmt.Fprintf(b.Out, "(%d) [%d]%s", i, a.GetTroopID(), a.GetName())
	}
	fmt.Fprintf(b.Out, "\n")
}

func (b *Battle) AddSelector(u *unit.Unit) {
	if u.Name == "英雄" {
		u.Selector = unit.NewHumanSelector(b)
	} else {
		u.Selector = unit.NewAiSelector(b)
	}
}

func (b *Battle) SetupSelectorsForBattle() {
	for _, u := range b.Troop1 {
		b.AddSelector(u)
	}
	for _, u := range b.Troop2 {
		b.AddSelector(u)
	}
}

func (b *Battle) AddUnit(actor domain.Actor) {
	u := actor.(*unit.Unit)
	b.AddSelector(u)
	switch u.TroopID {
	case 1:
		b.Troop1 = append(b.Troop1, u)
	case 2:
		b.Troop2 = append(b.Troop2, u)
	}
}

func (b *Battle) WriteAttackLog(actor domain.Actor, attacker domain.Actor, hpdelta int) {
	fmt.Fprintf(
		b.Out,
		"[%d]%s 對 [%d]%s 造成 %d 點傷害。\n",
		attacker.GetTroopID(), attacker.GetName(),
		actor.GetTroopID(), actor.GetName(),
		-hpdelta,
	)
}

func (b *Battle) CreateUnit(Actor domain.Actor) domain.Actor {
	actions := make([]action.Action, 0, 1)
	actions = append(actions, action.Action{
		Type:   domain.BaseAttack,
		MPCost: action.GetMPCost(domain.BaseAttack),
	})
	u := unit.Unit{
		Name:    "Slime",
		HP:      100,
		MP:      0,
		STR:     50,
		Dead:    false,
		Actions: actions,
		State: state.State{
			Type:     domain.NormalState,
			Remain:   0,
			Behavior: &state.NormalState{},
		},
		TroopID: Actor.GetTroopID(),
	}
	return &u
}

func (b *Battle) AddRelations(relation *domain.Relation) {
	b.Relations = append(b.Relations, relation)
}

func (b *Battle) FindRelationsByTarget(target domain.Actor) []*domain.Relation {
	result := make([]*domain.Relation, 0, len(b.Relations))
	for _, r := range b.Relations {
		if r.To == target {
			result = append(result, r)
		}
	}
	return result
}

func (b *Battle) RemoveRelationsOf(actor domain.Actor) {
	filtered := b.Relations[:0]

	for _, v := range b.Relations {
		if v.To != actor && v.From != actor {
			filtered = append(filtered, v)
		}
	}
	b.Relations = filtered
}
