package game

type Command interface {
	Handle(ctx GameContext) ([]Event, error)
}
