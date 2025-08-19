package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type RoundEndEvent struct{}

// Deserialize implements registry.NamedSerializableEvent.
func (e RoundEndEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event RoundEndEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Serialize implements registry.NamedSerializableEvent.
func (e RoundEndEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e RoundEndEvent) Name() string {
	return "RoundEndEvent"
}

func (e RoundEndEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e RoundEndEvent) Apply(state game.GameState) game.GameState {
	return state.Copy()
}
