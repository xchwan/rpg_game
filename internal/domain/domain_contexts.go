package domain

import (
	"io"
)

type Actor interface {
	GetID() int
	GetName() string
	GetHP() int
	GetMP() int
	GetSTR() int
	GetTroopID() int
	GetState() StateType
}

type BattleView interface {
	ApplyEffect(eff Effect, actor Actor)
	ApplyEffects(eff Effect, actors []Actor)
	GetOut() io.Writer
}

type Effect struct {
	HPDelta int
	MPDelta int
	State *StateAdd
	Curse  Actor
	Summon *SammonInfo
}

type StateAdd struct {
	Type StateType
	Remain int
}

type SammonInfo struct {
	SammonID int
	Count int
}