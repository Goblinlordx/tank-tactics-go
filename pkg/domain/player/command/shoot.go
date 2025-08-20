package command

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game/service"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

type ShootCommand struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

// Deserialize implements registry.NamedSerializableCommand.
func (c ShootCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var command ShootCommand
	err := json.Unmarshal(data, &command)
	return command, err
}

// Name implements registry.NamedSerializableCommand.
func (c ShootCommand) Name() string {
	return "ShootCommand"
}

// Serialize implements registry.NamedSerializableCommand.
func (c ShootCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c ShootCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
	r.Add(service.LifecycleEvents{})
	r.Add(event.ShootEvent{})
}

func (c ShootCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	events := []game.Event{}
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidSufficientAP(c.PlayerID, 1); err != nil {
		return nil, err
	}
	if err := ctx.ValidTargetRange(c.PlayerID, c.TargetID); err != nil {
		return nil, err
	}

	shootEvent := event.ShootEvent{
		PlayerID: c.PlayerID,
		TargetID: c.TargetID,
	}
	events = append(events, shootEvent)

	intermediary := shootEvent.Apply(ctx.GameState)
	stateEvents := service.CheckStateEvents(intermediary)
	events = append(events, stateEvents...)

	return events, nil
}
