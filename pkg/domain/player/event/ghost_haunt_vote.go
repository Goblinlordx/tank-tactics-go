package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GhostHauntVoteEvent struct {
	PlayerID string `json:"player_id"`
	TargetID string `json:"target_id"`
}

func (e *GhostHauntVoteEvent) FromProto(m proto.Message) {
	protoEvent := m.(*pb.GhostHauntVoteEvent)
	e.PlayerID = protoEvent.VoterId
	e.TargetID = protoEvent.CandidateId
}

func (e GhostHauntVoteEvent) ToProto() proto.Message {
	return &pb.GhostHauntVoteEvent{
		VoterId:     e.PlayerID,
		CandidateId: e.TargetID,
	}
}

func (e GhostHauntVoteEvent) ProtoMessage() proto.Message {
	return &pb.GhostHauntVoteEvent{}
}

func (e *GhostHauntVoteEvent) Name() string {
	return "GhostHauntVoteEvent"
}

func (e *GhostHauntVoteEvent) String() string {
	return fmt.Sprintf("GhostHauntVoteEvent: PlayerID=%s, TargetID=%s", e.PlayerID, e.TargetID)
}

func (e *GhostHauntVoteEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e GhostHauntVoteEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.HauntVotes[e.PlayerID] = e.TargetID
	return next
}
