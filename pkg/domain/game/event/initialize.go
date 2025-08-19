package event

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/board"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player"
)

type PlayerDescription struct {
	ID       string            `json:"id"`
	Position common.Coordinate `json:"position"`
}

type InitializeEvent struct {
	Players     []PlayerDescription `json:"players"`
	BoardHeight int                 `json:"boardHeight"`
	BoardWidth  int                 `json:"boardWidth"`
	Config      config.GameConfig   `json:"config"`
}

// Deserialize implements registry.NamedSerializableEvent.
func (e InitializeEvent) Deserialize(data json.RawMessage) (registry.NamedSerializableEvent, error) {
	var event InitializeEvent
	err := json.Unmarshal(data, &event)
	return event, err
}

// Name implements registry.NamedSerializableEvent.
func (e InitializeEvent) Name() string {
	return "InitializeEvent"
}

// Serialize implements registry.NamedSerializableEvent.
func (e InitializeEvent) Serialize() (json.RawMessage, error) {
	return json.Marshal(e)
}

func (e InitializeEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e InitializeEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Phase = game.ActivePhase
	next.Winner = nil
	next.Players = make(map[string]*player.Player, len(next.Players))
	for _, pd := range e.Players {
		next.Players[pd.ID] = player.NewPlayer(pd.ID, pd.Position)
	}
	next.Board = board.NewBoard(e.BoardHeight, e.BoardWidth)
	next.AssistVotes = game.NewVotes()
	next.HauntVotes = game.NewVotes()
	next.Config = e.Config.Copy()
	return next
}
