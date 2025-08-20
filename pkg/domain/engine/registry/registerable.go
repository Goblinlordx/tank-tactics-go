package registry

type Registry[Deps any, State any] struct {
	registered map[string]bool
	Command    CommandRegistry[Deps, State]
	Event      EventRegistry[State]
}

type Regiserable[Deps any, State any] interface {
	Named
	Register(*Registry[Deps, State])
}

func NewRegistry[Deps, State any]() *Registry[Deps, State] {
	cr := CommandRegistry[Deps, State]{make(map[string]NamedSerializableCommand[Deps, State])}
	er := EventRegistry[State]{make(map[string]NamedSerializableEvent[State])}
	return &Registry[Deps, State]{
		Command: cr,
		Event:   er,
	}
}

func (r *Registry[T, U]) Add(t Regiserable[T, U]) {
	if _, ok := r.registered[t.Name()]; ok {
		return
	}
	r.registered = make(map[string]bool)
	t.Register(r)
}

func (r *Registry[T, U]) ValidCommandType(s string) bool {
	_, ok := r.Command.Get(s)
	return ok
}

func (r *Registry[T, U]) ValidEventType(s string) bool {
	_, ok := r.Event.Get(s)
	return ok
}

func (r *Registry[T, U]) String() string {
	return "Registry:\n\n" + "-commands:\n" + r.Command.String() + "\n\n-events:\n" + r.Event.String()
}
