package domain

import (
	"io"
)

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
	GetDead() bool
	MarkDead()
	ModifyDamage(int) int
	GetSelector() InputSelector
	GetStateBehavior() StateBehavior
}

type BattleContext interface {
	GetView() io.Writer
	SelectAlly(Actor, int) []Actor
	SelectEnemy(Actor, int) []Actor
	AllAllies(Actor) []Actor
	AllEnemies(Actor) []Actor
	ApplyEffect([]Effect, Actor, *EffectContext)
	ApplyEffects([]Effect, []Actor, *EffectContext)
	AddUnit(Actor)
	AddRelations(*Relation)
	PrintActions(Actor)
	ConsumeInput() int
	WriteAttackLog(Actor, Actor, int)
	CreateUnit(Actor) Actor
	FindRelationsByTarget(Actor) []*Relation
	RemoveRelationsOf(Actor)
}

type Effect interface {
	Apply(actor Actor, ctx BattleContext, e *EffectContext)
}

type EffectContext struct {
	HPDelta  int
	Hitcount int
}

type State struct {
	Type   StateType
	Remain int
}

type Relation struct {
	From Actor
	To   Actor
	Type RelationType
}
