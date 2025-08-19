package game

type Command[T any, U any] interface {
	Handle(ctx GameContext[T, U]) ([]Event[T], error)
}
