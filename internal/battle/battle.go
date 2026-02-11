package battle

import (
	"fmt"
	"io"

	"github.com/xchwan/rpg_game/internal/action"
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/parser"
	"github.com/xchwan/rpg_game/internal/state"
	"github.com/xchwan/rpg_game/internal/unit"
)

type Battle struct {
	Troop1 []*unit.Unit
	Troop2 []*unit.Unit
	Out    io.Writer
	inputs []int
	cursor int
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
		Troop1: t1,
		Troop2: t2,
		inputs: inputs,
		cursor: 0,
		Out:    out,
	}
}

func (b *Battle) Run(inputs []int, chain *action.ActionChain) {
	b.SeletorforBattle()
	for {
		for _, u := range b.Troop1 {
			if u.HP <= 0 {
				continue
			}
			u.UnitTurn(b, chain)
			if b.isEnd() {
				return
			}
		}
		for _, u := range b.Troop2 {
			if u.HP <= 0 {
				continue
			}
			u.UnitTurn(b, chain)
			if b.isEnd() {
				return
			}
		}
	}
}

func (b *Battle) isEnd() bool {
	if b.isTroopDead(b.Troop1) {
		fmt.Fprintln(b.Out, "你失敗了!")
		return true
	} else if b.isTroopDead(b.Troop2) {
		fmt.Fprintln(b.Out, "你獲勝了!")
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

func (b *Battle) ApplyEffect(effect domain.Effect, actor domain.Actor) {
	if effect.IsDamage {
		damage := -1 * effect.HPDelta
		if damage < 0 {
			damage = 0
		}
		fmt.Fprintf(
			b.Out,
			"[%d]%s 對 [%d]%s 造成 %d 點傷害。\n",
			effect.Attacker.GetTroopID(), effect.Attacker.GetName(),
			actor.GetTroopID(), actor.GetName(),
			damage,
		)
	}
	// 修改 HP/MP
	actor.SetHP(actor.GetHP() + effect.HPDelta)
	actor.SetMP(actor.GetMP() + effect.MPDelta)
	// 新增狀態
	if effect.State != nil {
		actor.SetState(effect.State.Type, effect.State.Remain)
	}
	if effect.Curse != nil {
		actor.SetCurse(effect.Curse)
	}
	// 處理召喚
	if a, ok := actor.(*unit.Unit); ok {
		if effect.Summon != nil {
			u := unit.Unit{
				Name:    "Slime",
				HP:      100,
				MP:      0,
				STR:     50,
				Actions: []action.Action{},
				State: state.State{
					Type: domain.NormalState,
				},
				TroopID: actor.GetTroopID(),
				Sammon:  a,
			}
			switch actor.GetTroopID() {
			case 1:
				b.Troop1 = append(b.Troop1, &u)
			case 2:
				b.Troop2 = append(b.Troop2, &u)
			}
		}
	}
}

func (b *Battle) ApplyEffects(effect domain.Effect, targets []domain.Actor) {
	for _, t := range targets {
		b.ApplyEffect(effect, t)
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

func (b *Battle) SeletorforBattle() {
	for _, u := range b.Troop1 {
		b.AddSelector(u)
	}
	for _, u := range b.Troop2 {
		b.AddSelector(u)
	}
}
