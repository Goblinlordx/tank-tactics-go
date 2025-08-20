package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type GhostHauntVoteEvent struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

// Deserialize implements game.Event.
func (e GhostHauntVoteEvent) Deserialize(data json.RawMessage) (game.Event, error) {
	var event GhostHauntVoteEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Serialize implements game.Event.
func (e GhostHauntVoteEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e GhostHauntVoteEvent) Name() string {
	return "GhostHauntVoteEvent"
}

func (e GhostHauntVoteEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e GhostHauntVoteEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.HauntVotes[e.PlayerID] = e.TargetID
	return next
}
