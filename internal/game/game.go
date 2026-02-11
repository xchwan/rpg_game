package game

import (
	"io"

	"github.com/xchwan/rpg_game/internal/action"
	"github.com/xchwan/rpg_game/internal/battle"
	"github.com/xchwan/rpg_game/internal/parser"
)

type Game struct {
	cfg    parser.GameConfig
	battle *battle.Battle
}

func NewGame(cfg *parser.GameConfig, out io.Writer) *Game {
	b := battle.NewBattle(cfg.Troop1, cfg.Troop2, cfg.Inputs, out)
	return &Game{
		cfg:    *cfg,
		battle: b,
	}
}

// 之後你會換成真正 battle 邏輯
func (g *Game) Run() {
	dispatcher := action.NewActionDispatcher(
		&action.BasicAttackHandler{},
		&action.CheerUpHandler{},
		&action.CurseHandler{},
		&action.FireballHandler{},
		&action.OnePunchHandler{},
		&action.PetrochemicalHandler{},
		&action.PoisonHandler{},
		&action.SelfExplosionHandler{},
		&action.SelfHealingHandler{},
		&action.SummonHandler{},
		&action.WaterballHandler{},
	)
	g.battle.Run(g.cfg.Inputs, dispatcher)
}
