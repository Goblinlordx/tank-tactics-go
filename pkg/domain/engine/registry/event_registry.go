package registry

import (
	"slices"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/serialize"
)

type NamedSerializableEvent interface {
	Named
	serialize.Serializable[NamedSerializableEvent]
	game.Event
}

type EventRegistry struct {
	events map[string]NamedSerializableEvent
}

func (r *EventRegistry) Register(v NamedSerializableEvent) {
	r.events[v.Name()] = v
}

func (r *EventRegistry) String() string {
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
