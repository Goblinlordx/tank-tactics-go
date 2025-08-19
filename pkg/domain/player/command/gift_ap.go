package command

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

type GiftAPCommand struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

// Deserialize implements registry.NamedSerializableCommand.
func (c GiftAPCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var cmd GiftAPCommand
	err := json.Unmarshal(data, &cmd)
	return cmd, err
}

// Serialize implements registry.NamedSerializableCommand.
func (c GiftAPCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c GiftAPCommand) Name() string {
	return "GiftAPCommand"
}

func (c GiftAPCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
}

func (c GiftAPCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidSufficientAP(c.PlayerID, 1); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayerAlive(c.TargetID); err != nil {
		return nil, err
	}
	return []game.Event{event.GiftAPEvent{PlayerID: c.PlayerID}}, nil
}
