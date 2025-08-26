package event

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type RoundEndEvent struct{}

func (e *RoundEndEvent) FromProto(m proto.Message) {}

func (e RoundEndEvent) ToProto() proto.Message {
	return &pb.RoundEndEvent{}
}

func (e RoundEndEvent) ProtoMessage() proto.Message {
	return &pb.RoundEndEvent{}
}

func (e *RoundEndEvent) Name() string {
	return "RoundEndEvent"
}

func (e *RoundEndEvent) String() string {
	return "RoundEndEvent"
}

func (e *RoundEndEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e RoundEndEvent) Apply(state game.GameState) game.GameState {
	return state.Copy()
}