package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type ShootEvent struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

// Deserialize implements registry.NamedSerializableEvent.
func (e ShootEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event ShootEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Name implements registry.NamedSerializableEvent.
func (e ShootEvent) Name() string {
	return "ShootEvent"
}

// Serialize implements registry.NamedSerializableEvent.
func (e ShootEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e ShootEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e ShootEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].AP -= 1
	next.Players[e.TargetID].Health -= 1
	return next
}
