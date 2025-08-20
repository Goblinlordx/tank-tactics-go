package registry

import (
	"slices"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/serialize"
)

type NamedSerializableEvent[T any] interface {
	Named
	serialize.Serializable[NamedSerializableEvent[T]]
	engine.Event[T]
}

type EventRegistry[State any] struct {
	events map[string]NamedSerializableEvent[State]
}

func (r *EventRegistry[T]) Register(v NamedSerializableEvent[T]) {
	r.events[v.Name()] = v
}

func (r *EventRegistry[T]) Get(name string) (NamedSerializableEvent[T], bool) {
	v, ok := r.events[name]
	return v, ok
}

func (r *EventRegistry[T]) String() string {
	names := make([]string, len(r.events))
	i := 0
	for _, c := range r.events {
		names[i] = c.Name()
		i++
	}
	slices.Sort(names)
	s := ""
	for _, n := range names {
		s += n + "\n"
	}
	return s
}
