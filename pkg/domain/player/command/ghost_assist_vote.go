package command

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GhostAssistVoteCommand struct {
	PlayerID string
	TargetID string
}

var _ registry.NamedSerializableCommand = &GhostAssistVoteCommand{}

func (c *GhostAssistVoteCommand) FromProto(m proto.Message) {
	protoCommand := m.(*pb.GhostAssistVoteCommand)
	c.PlayerID = protoCommand.VoterId
	c.TargetID = protoCommand.CandidateId
}

func (c GhostAssistVoteCommand) ToProto() proto.Message {
	return &pb.GhostAssistVoteCommand{
		VoterId:     c.PlayerID,
		CandidateId: c.TargetID,
	}
}

func (c GhostAssistVoteCommand) ProtoMessage() proto.Message {
	return &pb.GhostAssistVoteCommand{}
}

// Name implements registry.NamedSerializableCommand.
func (c GhostAssistVoteCommand) Name() string {
	return "GhostAssistVoteCommand"
}

func (c GhostAssistVoteCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&event.GhostAssistVoteEvent{})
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

	return []game.Event{&event.GhostAssistVoteEvent{PlayerID: c.PlayerID, TargetID: c.TargetID}}, nil
}