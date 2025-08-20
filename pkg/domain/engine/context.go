package engine

// EventLog is a slice of events that have occurred in the game.
// It represents the history of the game.
type EventLog[T any] []Event[T]

// GameContext provides handlers with access to the current game state
// and other dependencies.
type GameContext[T any, U any] struct {
	Dependencies U
	GameState    T
	EventLog     EventLog[T]
}

// NewGameContext creates and initializes a new GameContext.
func NewGameContext[T any, U any](dependencies U, initialState T) *GameContext[T, U] {
	eventLog := make(EventLog[T], 0)
	return &GameContext[T, U]{
		Dependencies: dependencies,
		GameState:    initialState,
		EventLog:     eventLog,
	}
}
