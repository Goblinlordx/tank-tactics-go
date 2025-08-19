package registry

type Registry struct {
	registered map[string]bool
	Command    CommandRegistry
	Event      EventRegistry
}

type Regiserable interface {
	Named
	Register(*Registry)
}

func NewRegistry() *Registry {
	cr := CommandRegistry{make(map[string]NamedSerializableCommand)}
	er := EventRegistry{make(map[string]NamedSerializableEvent)}
	return &Registry{
		Command: cr,
		Event:   er,
	}
}

func (r *Registry) Add(t Regiserable) {
	if _, ok := r.registered[t.Name()]; ok {
		return
	}
	r.registered = make(map[string]bool)
	t.Register(r)
}

func (r *Registry) String() string {
	return "Registry:\n\n" + "-commands:\n" + r.Command.String() + "\n\n-events:\n" + r.Event.String()
}
