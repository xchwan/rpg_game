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
	Hero   *unit.Unit
	Troop1 []*unit.Unit
	Troop2 []*unit.Unit
	Out    io.Writer
	inputs []int
	cursor int
}

func NewBattle(troop1Cfg, troop2Cfg []parser.UnitConfig, inputs []int) *Battle {
	//TODO 因應Hero獨立 要改paser的邏輯
	t1 := make([]*unit.Unit, len(troop1Cfg))
	for i, u := range troop1Cfg {
		t1[i] = unit.NewUnit(u, 1)
	}

	t2 := make([]*unit.Unit, len(troop2Cfg))
	for i, u := range troop2Cfg {
		t2[i] = unit.NewUnit(u, 2)
	}

	return &Battle{
		Troop1: t1,
		Troop2: t2,
		inputs: inputs,
		cursor: 0,
	}
}

func (b *Battle) Run(inputs []int, chain *action.ActionChain) string { //到時候再改一下
	for !b.isEnd() {
		for _, u := range b.Troop1 {
			b.UnitAction(u, chain)
		}
		for _, u := range b.Troop2 {
			b.UnitAction(u, chain)
		}
	}
	return ""
}

func (b *Battle) UnitAction(u *unit.Unit, chain *action.ActionChain) {
	u.State.Behavior.BeforeS1(u, b)
	if u.State.Behavior.CanAct() {
		fmt.Fprintf(b.Out, "輪到 [%d]%s (HP: %d, MP: %d, STR: %d, State: %s)。\n", u.GetTroopID(), u.GetName(), u.GetHP(), u.GetMP(), u.GetSTR(), u.GetState().String())
		fmt.Fprint(b.Out, "選擇行動:")
		b.PrintActions(u)
		idx := b.ConsumeInput()
		select_action := u.Actions[idx]
		ctx := &action.ActionContext{
			Actor:  u,
			Action: &select_action,
			Battle: b,
		}
		chain.Execute(ctx)
	}
	if u.State.Type != domain.NormalState {
		u.State.Remain--
		if u.State.Remain == 0 {
			u.SetState(domain.NormalState, 0)
		}
	}
	if u.HP <= 0 {
		fmt.Fprintf(b.Out, "[%d]%s 死亡。\n", u.TroopID, u.Name)
		if u.Sammon != nil && u.Sammon.HP > 0 {
			u.Sammon.HP += 30
		}
		if u.Curse != nil {
			for _, c := range u.Curse {
				c.MP += u.MP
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
		if u.GetHP() > 0 {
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
	fmt.Fprintf(b.Out, "選擇 %d 位目標: ", count)
	enemies := b.AllEnemies(a)
	b.PrintTargets(enemies)
	var res []domain.Actor
	for i := 0; i < count; i++ {
		idx := b.ConsumeInput()
		res = append(res, enemies[idx])
	}
	return res
}

func (b *Battle) SelectAlly(a domain.Actor, count int) []domain.Actor {
	fmt.Fprintf(b.Out, "選擇 %d 位目標: ", count)
	allies := b.AllAllies(a)
	b.PrintTargets(allies)
	var res []domain.Actor
	for i := 0; i < count; i++ {
		idx := b.ConsumeInput()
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
	for _, u := range src {
		if u.HP > 0 {
			res = append(res, u)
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
	if effect.HPDelta < 0 {
		fmt.Fprintf(
			b.Out,
			"[%d]%s 對 [%d]%s 造成 %d 點傷害。\n",
			effect.Attacker.GetTroopID(), effect.Attacker.GetName(),
			actor.GetTroopID(), actor.GetName(),
			effect.HPDelta,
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
func (b *Battle) PrintActions(u *unit.Unit) {
	for i, a := range u.Actions {
		if i > 0 {
			fmt.Fprint(b.Out, " ")
		}
		fmt.Fprintf(b.Out, "(%d) [%d]%s", i, u.TroopID, a.Type.String())
	}
}

// 選擇目標/xx對...
func (b *Battle) PrintTargets(Actors []domain.Actor) {
	for i, a := range Actors {
		if i > 0 {
			fmt.Fprint(b.Out, " ")
		}
		fmt.Fprintf(b.Out, "(%d) [%d]%s", i, a.GetTroopID(), a.GetName())
	}
}
