package builder

import (
	"github.com/xchwan/rpg_game/internal/game"
	"github.com/xchwan/rpg_game/internal/parser"
)

func BuildGame(cfg parser.GameConfig) *game.Game {
	return game.NewGame(cfg)
}
