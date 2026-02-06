package state

type StateType int

const (
	Normal StateType = iota
	Petrochemical
	Poisoned
	CheerUp
)

var stateNames = map[StateType]string{
	Normal:        "正常",
	Petrochemical: "石化",
	Poisoned:      "中毒",
	CheerUp:       "鼓舞",
}

func (s StateType) String() string {
	return stateNames[s]
}

type State struct {
	Type StateType
}

func (s *State) Set(t StateType) {
	s.Type = t
}

