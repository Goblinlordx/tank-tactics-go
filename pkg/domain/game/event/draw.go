package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type DrawEvent struct{}

// Deserialize implements game.Event.
func (e DrawEvent) Deserialize(data json.RawMessage) (game.Event, error) {
	var event DrawEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Serialize implements game.Event.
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
