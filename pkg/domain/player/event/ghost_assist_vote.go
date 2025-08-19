package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type GhostAssistVoteEvent struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

// Deserialize implements registry.NamedSerializableEvent.
func (e GhostAssistVoteEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event GhostAssistVoteEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Name implements registry.NamedSerializableEvent.
func (e GhostAssistVoteEvent) Name() string {
	return "GhostAssistVoteEvent"
}

// Serialize implements registry.NamedSerializableEvent.
func (e GhostAssistVoteEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e GhostAssistVoteEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e GhostAssistVoteEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.AssistVotes[e.PlayerID] = e.TargetID
	return next
}
