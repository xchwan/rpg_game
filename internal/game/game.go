package game

import (
	"bytes"

	"github.com/xchwan/rpg_game/internal/battle"
	"github.com/xchwan/rpg_game/internal/parser"
	"github.com/xchwan/rpg_game/internal/action"
)

type Game struct {
	cfg    parser.GameConfig
	battle *battle.Battle
	output bytes.Buffer
}

func NewGame(cfg parser.GameConfig) *Game {
	b := battle.NewBattle(cfg.Troop1, cfg.Troop2, cfg.Inputs)
	return &Game{
		cfg:    cfg,
		battle: b,
	}
}

// 之後你會換成真正 battle 邏輯
func (g *Game) Run() string {
	chain := action.NewActionChain(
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
	return g.battle.Run(g.cfg.Inputs, chain) //待修改
}
