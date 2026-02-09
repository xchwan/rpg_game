package battle

import (
	"io"

	"github.com/xchwan/rpg_game/internal/parser"
	"github.com/xchwan/rpg_game/internal/unit"
	"github.com/xchwan/rpg_game/internal/domain"
	"github.com/xchwan/rpg_game/internal/action"
	"github.com/xchwan/rpg_game/internal/state"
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

func (b *Battle) Run(inputs []int) string { //到時候再改一下
	b.inputs = inputs
	return ""
}

func (b *Battle) isEnd() bool {
	return true
}

func (b *Battle) ConsumeInput() int {
	v := b.inputs[b.cursor]
	b.cursor++
	return v
}

func (b *Battle) SelectEnemy(a domain.Actor, count int) []domain.Actor {
	enemies := b.AllEnemies(a)
	var res []domain.Actor
	for i := 0; i < count; i++ {
		idx := b.ConsumeInput()
		res = append(res, enemies[idx])
	}
	return res
}

func (b *Battle) SelectAlly(a domain.Actor, count int) []domain.Actor {
	allies := b.AllAllies(a)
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
		res = append(res, u)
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
		res = append(res, u)
	}
	return res
}

func (b *Battle) ApplyEffect(effect domain.Effect, actor domain.Actor) {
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
			Sammon: actor.GetID(),
		}
		switch actor.GetTroopID() {
        case 1:
            b.Troop1 = append(b.Troop1, &u)
        case 2:
            b.Troop2 = append(b.Troop2, &u)
        }
    }

    // log
    // fmt.Fprintf(b.Out, "[%d]%s 受到效果 HP:%d MP:%d 狀態:%v\n",
    //     target.GetTroopID(), target.GetName(), effect.HPDelta, effect.MPDelta, effect.AddState)
}

func (b *Battle) ApplyEffects(effect domain.Effect, targets []domain.Actor) {
    for _, t := range targets {
        b.ApplyEffect(effect, t)
    }
}