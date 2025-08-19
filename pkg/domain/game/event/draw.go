package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type DrawEvent struct{}

// Deserialize implements registry.NamedSerializableEvent.
func (e DrawEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event DrawEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Serialize implements registry.NamedSerializableEvent.
func (e DrawEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e DrawEvent) Name() string {
	return "DrawEvent"
}

func (e DrawEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e DrawEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Phase = game.TerminalPhase
	return next
}
