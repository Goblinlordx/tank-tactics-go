package command

import (
	"encoding/json"
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

type GhostHauntVoteCommand struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

// Deserialize implements registry.NamedSerializableCommand.
func (c GhostHauntVoteCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var cmd GhostHauntVoteCommand
	err := json.Unmarshal(data, &cmd)
	return cmd, err
}

// Name implements registry.NamedSerializableCommand.
func (c GhostHauntVoteCommand) Name() string {
	return "GhostHauntVoteCommand"
}

// Serialize implements registry.NamedSerializableCommand.
func (c GhostHauntVoteCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c GhostHauntVoteCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
	r.Add(event.GhostHauntVoteEvent{})
}

func (c GhostHauntVoteCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPlayerDead(c.PlayerID); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayerAlive(c.TargetID); err != nil {
		return nil, err
	}
	if _, ok := ctx.GameState.HauntVotes[c.PlayerID]; ok {
		return nil, fmt.Errorf("player %s has already voted", c.PlayerID)
	}

	return []game.Event{event.GhostHauntVoteEvent{PlayerID: c.PlayerID, TargetID: c.TargetID}}, nil
}
