package command

import (
	"encoding/json"
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

type GhostAssistVoteCommand struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

var _ registry.NamedSerializableCommand = GhostAssistVoteCommand{}

// Deserialize implements registry.NamedSerializableCommand.
func (c GhostAssistVoteCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var cmd GhostAssistVoteCommand
	err := json.Unmarshal(data, &cmd)
	return cmd, err
}

// Name implements registry.NamedSerializableCommand.
func (c GhostAssistVoteCommand) Name() string {
	return "GhostAssistVoteCommand"
}

// Serialize implements registry.NamedSerializableCommand.
func (c GhostAssistVoteCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c GhostAssistVoteCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
	r.Add(event.GhostAssistVoteEvent{})
}

func (c GhostAssistVoteCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPlayerDead(c.PlayerID); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayerAlive(c.TargetID); err != nil {
		return nil, err
	}
	if _, ok := ctx.GameState.AssistVotes[c.PlayerID]; ok {
		return nil, fmt.Errorf("player %s has already voted", c.PlayerID)
	}

	return []game.Event{event.GhostAssistVoteEvent{PlayerID: c.PlayerID, TargetID: c.TargetID}}, nil
}
