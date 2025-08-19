package command

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

type MoveCommand struct {
	PlayerID string            `json:"player_id"`
	Position common.Coordinate `json:"position"`
}

// Deserialize implements registry.NamedSerializableCommand.
func (c MoveCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var cmd MoveCommand
	err := json.Unmarshal(data, &cmd)
	return cmd, err
}

// Name implements registry.NamedSerializableCommand.
func (c MoveCommand) Name() string {
	return "MoveCommand"
}

// Serialize implements registry.NamedSerializableCommand.
func (c MoveCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c MoveCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
	r.Add(event.MoveEvent{})
}

func (c MoveCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayer(c.PlayerID); err != nil {
		return nil, err
	}
	if err := ctx.GameState.Board.ValidPosition(c.Position); err != nil {
		return nil, err
	}
	player := ctx.GameState.Players[c.PlayerID]
	d := player.Position.Distance(c.Position)
	if d == 0 {
		return nil, errors.New("invalid move of 0")
	}
	if d > 1 {
		return nil, fmt.Errorf("invalid move of %d", d)
	}
	for _, p := range ctx.GameState.Players {
		if p.ID != c.PlayerID && p.IsAlive && p.Position == c.Position {
			return nil, errors.New("invalid move into occupied space")
		}
	}

	return []game.Event{event.MoveEvent{PlayerID: c.PlayerID, Position: c.Position}}, nil
}
