package unit

import "github.com/xchwan/rpg_game/internal/unit/state"

type Unit struct {
	Name string
	HP   int
	MP   int
	STR  int
	State state.State
}