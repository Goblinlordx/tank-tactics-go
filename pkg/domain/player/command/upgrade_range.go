package command

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

type UpgradeRangeCommand struct {
	PlayerID string `json:"player_id"`
}

// Deserialize implements registry.NamedSerializableCommand.
func (c UpgradeRangeCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var cmd UpgradeRangeCommand
	err := json.Unmarshal(data, &cmd)
	return cmd, err
}

// Name implements registry.NamedSerializableCommand.
func (c UpgradeRangeCommand) Name() string {
	return "UpgradeRangeCommand"
}

// Serialize implements registry.NamedSerializableCommand.
func (c UpgradeRangeCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c UpgradeRangeCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
	r.Add(event.UpgradeRangeEvent{})
}

func (c UpgradeRangeCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidSufficientAP(c.PlayerID, 3); err != nil {
		return nil, err
	}

	return []game.Event{event.UpgradeRangeEvent{PlayerID: c.PlayerID}}, nil
}
