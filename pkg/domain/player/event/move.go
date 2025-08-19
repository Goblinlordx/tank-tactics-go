package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type MoveEvent struct {
	PlayerID string            `json:"player_id"`
	Position common.Coordinate `json:"position"`
}

// Deserialize implements registry.NamedSerializableEvent.
func (e MoveEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event MoveEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Name implements registry.NamedSerializableEvent.
func (e MoveEvent) Name() string {
	return "MoveEvent"
}

// Serialize implements registry.NamedSerializableEvent.
func (e MoveEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e MoveEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e MoveEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].Position = e.Position.Copy()
	return next
}
