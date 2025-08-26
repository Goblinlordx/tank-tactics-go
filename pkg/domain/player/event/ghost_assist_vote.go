package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GhostAssistVoteEvent struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

func (e *GhostAssistVoteEvent) FromProto(m proto.Message) {
	protoEvent := m.(*pb.GhostAssistVoteEvent)
	e.PlayerID = protoEvent.VoterId
	e.TargetID = protoEvent.CandidateId
}

func (e GhostAssistVoteEvent) ToProto() proto.Message {
	return &pb.GhostAssistVoteEvent{
		VoterId:     e.PlayerID,
		CandidateId: e.TargetID,
	}
}

func (e GhostAssistVoteEvent) ProtoMessage() proto.Message {
	return &pb.GhostAssistVoteEvent{}
}

func (e *GhostAssistVoteEvent) Name() string {
	return "GhostAssistVoteEvent"
}

func (e *GhostAssistVoteEvent) String() string {
	return fmt.Sprintf("GhostAssistVoteEvent: PlayerID=%s, TargetID=%s", e.PlayerID, e.TargetID)
}

func (e *GhostAssistVoteEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e GhostAssistVoteEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.AssistVotes[e.PlayerID] = e.TargetID
	return next
}
