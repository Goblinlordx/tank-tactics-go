package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type APGeneratedEvent struct {
	Generated map[string]int
}

// Deserialize implements registry.NamedSerializableEvent.
func (e APGeneratedEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event APGeneratedEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Name implements registry.NamedSerializableEvent.
func (e APGeneratedEvent) Name() string {
	return "APGeneratedEvent"
}

// Serialize implements registry.NamedSerializableEvent.
func (e APGeneratedEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e APGeneratedEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e APGeneratedEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	for id, ap := range e.Generated {
		next.Players[id].AP += ap
	}
	return next
}
