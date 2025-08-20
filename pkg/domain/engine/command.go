package engine

type Command[Ctx any, State any] interface {
	Handle(Ctx) ([]Event[State], error)
}
