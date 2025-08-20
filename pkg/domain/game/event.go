package game

type Event interface {
	Name() string
	Apply(GameState) GameState
}
