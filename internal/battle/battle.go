package battle

import (
	"io"

	"github.com/xchwan/rpg_game/internal/unit"
	"github.com/xchwan/rpg_game/internal/parser"
)


type Battle struct {
	troop1 []*unit.Unit
	troop2 []*unit.Unit
	out io.Writer
	inputs []int
	cursor int
}

func NewBattle(troop1Cfg, troop2Cfg []parser.UnitConfig, inputs []int) *Battle {
	t1 := make([]*unit.Unit, len(troop1Cfg))
	for i, u := range troop1Cfg {
		t1[i] = unit.NewUnit(u)
	}

	t2 := make([]*unit.Unit, len(troop2Cfg))
	for i, u := range troop2Cfg {
		t2[i] = unit.NewUnit(u)
	}

	return &Battle{
		troop1: t1,
		troop2: t2,
		inputs: inputs,
		cursor: 0,
	}
}

func (b *Battle) Run(inputs []int) string {//到時候再改一下
	for !b.isEnd() && cursor < len(inputs) {
		for _, u := range attatcker {
			if u.HP <= 0 {
				continue
			}	
		}
	}
}

func (b *Battle) isEnd() bool {
	return true
}

func (b *Battle) ConsumeInput() int {
	v := b.inputs[b.cursor]
	b.cursor++
	return v
}