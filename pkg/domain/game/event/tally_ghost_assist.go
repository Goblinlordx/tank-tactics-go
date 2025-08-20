package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type TallyGhostAssistEvent struct {
	Tally game.VoteTally `json:"tally"`
}

// Deserialize implements game.Event.
func (e TallyGhostAssistEvent) Deserialize(data json.RawMessage) (game.Event, error) {
	var evt TallyGhostAssistEvent
	err := json.Unmarshal(data, &evt)
	return evt, err
}

// Serialize implements game.Event.
func (e TallyGhostAssistEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e TallyGhostAssistEvent) Name() string {
	return "TallyGhostAssistEvent"
}

func (e TallyGhostAssistEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e TallyGhostAssistEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.AssistVotes = make(game.Votes)
	return next
}
