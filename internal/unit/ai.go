package unit

import (
	"github.com/xchwan/rpg_game/internal/domain"
)

type AiSelector struct {
	Battle domain.BattleContext
	seed   int
	cursor int
}

func NewAiSelector(ctx domain.BattleContext) *AiSelector {
	return &AiSelector{Battle: ctx, seed: 0, cursor: 0}
}

func (s *AiSelector) TargetSelector(targetCount int, selectCount int) int {
	idx := (s.seed + s.cursor) % selectCount
	s.cursor++
	return idx
}

func (s *AiSelector) ActionSelector(count int) int {
	res := s.seed % count
	s.seed++
	return res
}

func (s *AiSelector) BeginSelect() {
	s.cursor = 0
}

func (s *AiSelector) EndSelect() {
	s.seed++
}

func (s *AiSelector) RequirePrompt() bool    { return false }