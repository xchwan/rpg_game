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
	BaseAttack:    "普通攻擊",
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

var ActionMPCost = map[ActionType]int{
	BaseAttack:    0,
	CheerUp:       100,
	Curse:         100,
	Fireball:      50,
	OnePunch:      180,
	Petrochemical: 100,
	Poison:        80,
	SelfExplosion: 200,
	SelfHealing:   50,
	Summon:        150,
	Waterball:     50,
}

var nameToActionType = func() map[string]ActionType {
	m := make(map[string]ActionType, len(actionTypeNames))
	for t, name := range actionTypeNames {
		m[name] = t
	}
	return m
}()

func ParseActionType(name string) (ActionType, bool) {
	t, ok := nameToActionType[name]
	return t, ok
}

func (t ActionType) String() string {
	return actionTypeNames[t]
}
