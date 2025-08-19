package game

type Event[T any] interface {
	Apply(T) T
}
