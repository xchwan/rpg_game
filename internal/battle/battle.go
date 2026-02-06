package battle

import (
	"io"

	"github.com/xchwan/rpg_game/internal/parser"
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

func (b *Battle) SelectEnemy(u *unit.Unit, count int) []*unit.Unit {
	var res []*unit.Unit
	for count > 0 {
		idx := b.ConsumeInput()
		if u.TroopID == 1 {
			res = append(res, b.Troop2[idx])
		} else {
			res = append(res, b.Troop1[idx])
		}
		count--
	}
	return res
}

func (b *Battle) SelectAlly(u *unit.Unit, count int) []*unit.Unit {
	var res []*unit.Unit
	for count > 0 {
		idx := b.ConsumeInput()
		if u.TroopID == 1 {
			res = append(res, b.Troop1[idx])
		} else {
			res = append(res, b.Troop2[idx])
		}
		count--
	}
	return res
}

func (b *Battle) AllEnemies(u *unit.Unit) []*unit.Unit {
	if u.TroopID == 1 {
		return b.Troop2
	}
	return b.Troop1
}
