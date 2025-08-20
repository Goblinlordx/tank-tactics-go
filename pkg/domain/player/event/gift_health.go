package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type GiftHealthEvent struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

// Deserialize implements game.Event.
func (e GiftHealthEvent) Deserialize(data json.RawMessage) (game.Event, error) {
	var event GiftHealthEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Name implements game.Event.
func (e GiftHealthEvent) Name() string {
	return "GiftHealthEvent"
}

// Serialize implements game.Event.
func (e GiftHealthEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e GiftHealthEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e GiftHealthEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].Health -= 1
	next.Players[e.TargetID].Health += 1
	return next
}
