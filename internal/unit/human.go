package unit

import "github.com/xchwan/rpg_game/internal/domain"

type HumanSelector struct {
	Battle domain.BattleContext
}

func NewHumanSelector(ctx domain.BattleContext) *HumanSelector {
	return &HumanSelector{Battle: ctx}
}

func (s *HumanSelector) TargetSelector(targetCount int, selectCount int) int {
	return s.Battle.ConsumeInput()
}

func (s *HumanSelector) ActionSelector(count int) int {
	return s.Battle.ConsumeInput()
}

func (s *HumanSelector) BeginSelect()        {}
func (s *HumanSelector) EndSelect()          {}
func (s *HumanSelector) RequirePrompt() bool { return true }
