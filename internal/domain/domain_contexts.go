package domain

import "io"

type InputSelector interface {
	TargetSelector(int, int) int
	ActionSelector(int) int
	BeginSelect()
	EndSelect()
	RequirePrompt() bool
}

type Actor interface {
	GetName() string
	GetHP() int
	GetMP() int
	SetHP(int)
	SetMP(int)
	GetSTR() int
	GetTroopID() int
	GetState() StateType
	GetActions() []ActionType
	SetState(StateType, int)
	SetCurse(Actor)
	ModifyDamage(*Effect)
	GetSelector() InputSelector
}

type BattleContext interface {
	GetView() io.Writer
	SelectAlly(Actor, int) []Actor
	SelectEnemy(Actor, int) []Actor
	AllAllies(Actor) []Actor
	AllEnemies(Actor) []Actor
	ApplyEffect(Effect, Actor)
	ApplyEffects(Effect, []Actor)
	PrintActions(Actor)
	ConsumeInput() int
}

type Effect struct {
	HPDelta  int
	MPDelta  int
	State    *State
	Curse    Actor
	Summon   Actor
	Attacker Actor
	IsDamage bool
}

type State struct {
	Type   StateType
	Remain int
}
