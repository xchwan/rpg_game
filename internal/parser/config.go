package parser

type UnitConfig struct {
	Name   string
	HP     int
	MP     int
	STR    int
	Skills []string
}

type TroopConfig struct {
	Units []UnitConfig
}

type GameConfig struct {
	Troops []TroopConfig
	Inputs []int
}
