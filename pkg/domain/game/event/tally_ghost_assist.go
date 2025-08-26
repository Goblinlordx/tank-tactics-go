package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type TallyGhostAssistEvent struct {
	Tally game.VoteTally `json:"tally"`
}

func (e *TallyGhostAssistEvent) FromProto(m proto.Message) {
	protoEvent := m.(*pb.TallyGhostAssistEvent)
	e.Tally = make(game.VoteTally)
	for k, v := range protoEvent.Votes {
		e.Tally[k] = int(v)
	}
}

func (e TallyGhostAssistEvent) ToProto() proto.Message {
	votes := make(map[string]int32)
	for k, v := range e.Tally {
		votes[k] = int32(v)
	}
	return &pb.TallyGhostAssistEvent{
		Votes: votes,
	}
}

func (e TallyGhostAssistEvent) ProtoMessage() proto.Message {
	return &pb.TallyGhostAssistEvent{}
}

func (e *TallyGhostAssistEvent) Name() string {
	return "TallyGhostAssistEvent"
}

func (e *TallyGhostAssistEvent) String() string {
	return fmt.Sprintf("TallyGhostAssistEvent: Tally=%v", e.Tally)
}

func (e *TallyGhostAssistEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e TallyGhostAssistEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.AssistVotes = make(game.Votes)
	return next
}
