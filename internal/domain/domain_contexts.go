package domain

import (
	"io"
)

type Actor interface {
	GetName() string
	GetHP() int
	GetMP() int
	GetSTR() int
	SetHP(hp int)
	SetMP(mp int)
	GetTroopID() int
	AddCurse(a *Actor)
	ApplyEffect(eff Effect)
	GetState() StateType
}

type BattleView interface {
	GetOut() io.Writer
}

type Effect struct {
	HPDelta int
	MPDelta int
	State StateAdd
	Curse  *Actor
	Summon int
}

type StateAdd struct {
	Type StateType
	Remain int
}