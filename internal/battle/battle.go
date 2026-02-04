package battle

import "github.com/xchwan/rpg_game/internal/troop"

type Battle struct {
	Troop1 *troop.Troop
	Troop2 *troop.Troop
	Round  int
}

func NewBattle(t1 *troop.Troop, t2 *troop.Troop) *Battle {
	return &Battle{
		Troop1: t1,
		Troop2: t2,
		Round:  0,
	}
}

func (b *Battle) Run() {
	b.Round++
}
