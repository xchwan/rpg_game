package domain

type StateType int

const (
	NormalState StateType = iota
	PetrochemicalState
	PoisonedState
	CheerUpState
)

var stateNames = map[StateType]string{
	NormalState:        "正常",
	PetrochemicalState: "石化",
	PoisonedState:      "中毒",
	CheerUpState:       "受到鼓舞",
}

func (s StateType) String() string {
	return stateNames[s]
}
