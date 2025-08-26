package command

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GhostHauntVoteCommand struct {
	PlayerID string
	TargetID string
}

var _ registry.NamedSerializableCommand = &GhostHauntVoteCommand{}

func (c *GhostHauntVoteCommand) FromProto(m proto.Message) {
	protoCommand := m.(*pb.GhostHauntVoteCommand)
	c.PlayerID = protoCommand.VoterId
	c.TargetID = protoCommand.CandidateId
}

func (c GhostHauntVoteCommand) ToProto() proto.Message {
	return &pb.GhostHauntVoteCommand{
		VoterId:     c.PlayerID,
		CandidateId: c.TargetID,
	}
}

func (c GhostHauntVoteCommand) ProtoMessage() proto.Message {
	return &pb.GhostHauntVoteCommand{}
}

// Name implements registry.NamedSerializableCommand.
func (c GhostHauntVoteCommand) Name() string {
	return "GhostHauntVoteCommand"
}

func (c GhostHauntVoteCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&event.GhostHauntVoteEvent{})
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

	return []game.Event{&event.GhostHauntVoteEvent{PlayerID: c.PlayerID, TargetID: c.TargetID}}, nil
}