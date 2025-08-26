package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type TallyGhostHauntEvent struct {
	Tally game.VoteTally
}

func (e *TallyGhostHauntEvent) FromProto(m proto.Message) {
	protoEvent := m.(*pb.TallyGhostHauntEvent)
	e.Tally = make(game.VoteTally)
	for k, v := range protoEvent.Votes {
		e.Tally[k] = int(v)
	}
}

func (e TallyGhostHauntEvent) ToProto() proto.Message {
	votes := make(map[string]int32)
	for k, v := range e.Tally {
		votes[k] = int32(v)
	}
	return &pb.TallyGhostHauntEvent{
		Votes: votes,
	}
}

func (e TallyGhostHauntEvent) ProtoMessage() proto.Message {
	return &pb.TallyGhostHauntEvent{}
}

func (e *TallyGhostHauntEvent) Name() string {
	return "TallyGhostHauntEvent"
}

func (e *TallyGhostHauntEvent) String() string {
	return fmt.Sprintf("TallyGhostHauntEvent: Tally=%v", e.Tally)
}

func (e *TallyGhostHauntEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e TallyGhostHauntEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.HauntVotes = make(game.Votes)
	return next
}
