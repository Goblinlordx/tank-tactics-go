package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type VictoryEvent struct {
	PlayerID string `json:"player_id"`
}

func (e VictoryEvent) Name() string {
	return "VictoryEvent"
}

func (e VictoryEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e VictoryEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var v VictoryEvent
	err := json.Unmarshal(data, &v)
	return v, err
}

func (e VictoryEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e VictoryEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	pid := e.PlayerID
	next.Winner = &pid
	next.Phase = game.TerminalPhase
	return next
}
