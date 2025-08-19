package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type AddHeartEvent struct {
	PlayerID string `json:"player_id"`
}

// Deserialize implements registry.NamedSerializableEvent.
func (e AddHeartEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event AddHeartEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Serialize implements registry.NamedSerializableEvent.
func (e AddHeartEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e AddHeartEvent) Name() string {
	return "AddHeartEvent"
}

func (e AddHeartEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e AddHeartEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].AP -= 3
	next.Players[e.PlayerID].Health += 1
	return next
}
