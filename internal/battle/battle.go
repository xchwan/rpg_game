package battle

import "github.com/xchwan/rpg_game/internal/troop"

type Battle struct {
	Troop1 *troop.Troop
	Troop2 *troop.Troop
	Round int
}