package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type APGeneratedEvent struct {
	Generated map[string]int32
}

func (e *APGeneratedEvent) FromProto(m proto.Message) {
	e.Generated = m.(*pb.ApGeneratedEvent).Generated
}

func (e APGeneratedEvent) ToProto() proto.Message {
	return &pb.ApGeneratedEvent{
		Generated: e.Generated,
	}
}

func (e *APGeneratedEvent) ProtoMessage() proto.Message {
	return &pb.ApGeneratedEvent{}
}

func (e *APGeneratedEvent) Name() string {
	return "APGeneratedEvent"
}

func (e *APGeneratedEvent) String() string {
	return fmt.Sprintf("APGeneratedEvent: Generated=%v", e.Generated)
}

func (e *APGeneratedEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e APGeneratedEvent) Apply(state game.GameState) game.GameState {
	for id, ap := range e.Generated {
		state.Players[id].AP += int(ap)
	}
	return state
}
