package registry

import (
	"slices"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type EventRegistry struct {
	events map[string]game.Event
}

func (r *EventRegistry) Register(v game.Event) {
	r.events[v.Name()] = v
}

func (r *EventRegistry) Get(name string) (game.Event, bool) {
	v, ok := r.events[name]
	return v, ok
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
