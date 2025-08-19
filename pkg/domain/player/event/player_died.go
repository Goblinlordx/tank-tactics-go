package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type PlayerDiedEvent struct {
	PlayerID string `json:"player_id"`
}

// Deserialize implements registry.NamedSerializableEvent.
func (e PlayerDiedEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event PlayerDiedEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Serialize implements registry.NamedSerializableEvent.
func (e PlayerDiedEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (PlayerDiedEvent) Name() string {
	return "PlayerDiedEvent"
}

func (e PlayerDiedEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e PlayerDiedEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].IsAlive = false
	return next
}
