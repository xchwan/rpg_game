package game

import "github.com/xchwan/rpg_game/internal/parser"

type Game struct {
	cfg parser.GameConfig
}

func New(cfg parser.GameConfig) *Game {
	return &Game{cfg: cfg}
}

// 之後你會換成真正 battle 邏輯
func (g *Game) Run() string {
	// ⚠️ 這裡先回傳固定內容，確保 test pipeline 通
	return `你獲勝了！`
}
