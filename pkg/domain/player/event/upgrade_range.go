package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type UpgradeRangeEvent struct {
	PlayerID string `json:"player_id"`
}

// Deserialize implements registry.NamedSerializableEvent.
func (e UpgradeRangeEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event UpgradeRangeEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Name implements registry.NamedSerializableEvent.
func (e UpgradeRangeEvent) Name() string {
	return "UpgradeRangeEvent"
}

// Serialize implements registry.NamedSerializableEvent.
func (e UpgradeRangeEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e UpgradeRangeEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e UpgradeRangeEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].Range += 1
	return next
}
