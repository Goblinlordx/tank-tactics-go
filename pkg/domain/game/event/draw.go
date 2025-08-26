package event

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type DrawEvent struct{}

func (e *DrawEvent) FromProto(m proto.Message) {}

func (e DrawEvent) ToProto() proto.Message {
	return &pb.DrawEvent{}
}

func (e DrawEvent) ProtoMessage() proto.Message {
	return &pb.DrawEvent{}
}

func (e *DrawEvent) Name() string {
	return "DrawEvent"
}

func (e *DrawEvent) String() string {
	return "DrawEvent"
}

func (e *DrawEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e DrawEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Phase = game.TerminalPhase
	return next
}