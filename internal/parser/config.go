package parser

type UnitConfig struct {
	Name    string
	HP      int
	MP      int
	STR     int
	Actions []string
}

type GameConfig struct {
	Troop1 []UnitConfig
	Troop2 []UnitConfig
	Inputs []int
}
