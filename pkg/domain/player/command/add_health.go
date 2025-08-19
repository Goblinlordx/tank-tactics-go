package command

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

type AddHealthCommand struct {
	PlayerID string `json:"player_id"`
}

// Deserialize implements registry.NamedSerializableCommand.
func (c AddHealthCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var v AddHealthCommand
	err := json.Unmarshal(data, &v)
	return v, err
}

// Name implements registry.NamedSerializableCommand.
func (c AddHealthCommand) Name() string {
	return "AddHealthCommand"
}

// Serialize implements registry.NamedSerializableCommand.
func (c AddHealthCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c AddHealthCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
	r.Add(event.AddHeartEvent{})
}

func (c AddHealthCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidSufficientAP(c.PlayerID, 3); err != nil {
		return nil, err
	}
	return []game.Event{event.AddHeartEvent{PlayerID: c.PlayerID}}, nil
}
