package engine

type Event[State any] interface {
	Apply(state State) State
}
