package action

import (
	"io"
)

type ActionType int

const (
	BaseAttack ActionType = iota
	Waterball
	Fireball
	SelfHealing
	Petrochemical
	Poison
	Summon
	SelfExplosion
	CheerUp
	Curse
	OnePunch
)

var actionTypeNames = map[ActionType]string{
	BaseAttack:    "攻擊",
	Waterball:     "水球",
	Fireball:      "火球",
	SelfHealing:   "自我治療",
	Petrochemical: "石化",
	Poison:        "中毒",
	Summon:        "召喚",
	SelfExplosion: "自爆",
	CheerUp:       "鼓舞",
	Curse:         "詛咒",
	OnePunch:      "一拳攻擊",
}

func (t ActionType) String() string {
	return actionTypeNames[t]
}

type Action struct {
	Type ActionType
}

type Actor interface {
	GetName() string
	GetHP() int
	GetMP() int
	GetSTR() int
	SetHP(int)
	SetMP(int)
	GetTroopID() int
	GetActions() []Action
}

type BattleContext interface {
	SelectEnemy(a Actor, count int) []Actor
	SelectAlly(a Actor, count int) []Actor
	AllEnemies(a Actor) []Actor
	GetOut() io.Writer
}

type Context struct {
	Actor  Actor
	Action *Action
	Battle BattleContext
}

type ActionHandler interface {
	Handle(ctx *Context) bool
	SetNext(next ActionHandler)
}

type BaseHandler struct {
	next ActionHandler
}

func (h *BaseHandler) SetNext(next ActionHandler) {
	h.next = next
}

func (h *BaseHandler) Pass(ctx *Context) bool {
	if h.next != nil {
		return h.next.Handle(ctx)
	}
	return false
}
