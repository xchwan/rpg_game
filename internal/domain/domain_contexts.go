package domain

import "io"

type Actor interface {
	GetName() string
	GetHP() int
	GetMP() int
	SetHP(int)
	SetMP(int)
	GetSTR() int
	GetTroopID() int
	GetState() StateType
	SetState(StateType, int)
	SetCurse(Actor)
	ModifyDamage(*Effect)
}

type BattleContext interface {
	GetView() io.Writer
	SelectAlly(Actor, int) []Actor
	SelectEnemy(Actor, int) []Actor
	AllAllies(Actor) []Actor
	AllEnemies(Actor) []Actor
	ApplyEffect(Effect, Actor)
	ApplyEffects(Effect, []Actor)
}

type Effect struct {
	HPDelta  int
	MPDelta  int
	State    *State
	Curse    Actor
	Summon   Actor
	Attacker Actor
}

type State struct {
	Type   StateType
	Remain int
}
