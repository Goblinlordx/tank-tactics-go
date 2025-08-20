package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type TallyGhostHauntEvent struct {
	Tally game.VoteTally
}

// Deserialize implements game.Event.
func (e TallyGhostHauntEvent) Deserialize(data json.RawMessage) (game.Event, error) {
	var evt TallyGhostHauntEvent
	err := json.Unmarshal(data, &evt)
	return evt, err
}

// Serialize implements game.Event.
func (e TallyGhostHauntEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e TallyGhostHauntEvent) Name() string {
	return "TallyGhostHauntEvent"
}

func (e TallyGhostHauntEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e TallyGhostHauntEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.HauntVotes = make(game.Votes)
	return next
}
