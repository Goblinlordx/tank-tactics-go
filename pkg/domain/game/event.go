package game

type Event interface {
	Apply(GameState) GameState
}
