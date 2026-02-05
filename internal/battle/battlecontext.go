package battle

type BattleContext interface {
	ConsumeInput() (int, error)
}