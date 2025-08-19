package command

import (
	"encoding/json"
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

type GiftHealthCommand struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

// Deserialize implements registry.NamedSerializableCommand.
func (c GiftHealthCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var cmd GiftHealthCommand
	err := json.Unmarshal(data, &cmd)
	return cmd, err
}

// Name implements registry.NamedSerializableCommand.
func (c GiftHealthCommand) Name() string {
	return "GiftHealthCommand"
}

// Serialize implements registry.NamedSerializableCommand.
func (c GiftHealthCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c GiftHealthCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
	r.Add(event.GiftHealthEvent{})
}

func (c GiftHealthCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayerAlive(c.PlayerID); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayerAlive(c.TargetID); err != nil {
		return nil, err
	}
	player := ctx.GameState.Players[c.PlayerID]
	if player.Health < 2 {
		return nil, fmt.Errorf("player %s does not have enough health to gift", c.PlayerID)
	}
	return []game.Event{event.GiftAPEvent{PlayerID: c.PlayerID}}, nil
}
