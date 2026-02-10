package builder

import (
	"github.com/xchwan/rpg_game/internal/game"
	"github.com/xchwan/rpg_game/internal/parser"
	"io"
)

func BuildGame(cfg *parser.GameConfig, out io.Writer) *game.Game {
	return game.NewGame(cfg, out)
}
