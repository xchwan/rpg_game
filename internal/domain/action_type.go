package domain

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
	Poison:        "下毒",
	Summon:        "召喚",
	SelfExplosion: "自爆",
	CheerUp:       "鼓舞",
	Curse:         "詛咒",
	OnePunch:      "一拳攻擊",
}

func (t ActionType) String() string {
	return actionTypeNames[t]
}
