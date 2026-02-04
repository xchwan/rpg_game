package troop

import "github.com/xchwan/rpg_game/internal/unit"

type Troop struct {
	Units []*unit.Unit
}

func NewTroop() *Troop {
	return &Troop{
		Units: make([]*unit.Unit, 0),
	}
}

func (t *Troop) AddUnit(unit *unit.Unit) {
	t.Units = append(t.Units, unit)
}
