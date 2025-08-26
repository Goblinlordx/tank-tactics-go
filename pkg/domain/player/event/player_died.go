package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type PlayerDiedEvent struct {
	PlayerID string `json:"player_id"`
}

func (e *PlayerDiedEvent) FromProto(m proto.Message) {
	e.PlayerID = m.(*pb.PlayerDiedEvent).PlayerId
}

func (e PlayerDiedEvent) ToProto() proto.Message {
	return &pb.PlayerDiedEvent{
		PlayerId: e.PlayerID,
	}
}

func (e PlayerDiedEvent) ProtoMessage() proto.Message {
	return &pb.PlayerDiedEvent{}
}

func (e *PlayerDiedEvent) Name() string {
	return "PlayerDiedEvent"
}

func (e *PlayerDiedEvent) String() string {
	return fmt.Sprintf("PlayerDiedEvent: PlayerID=%s", e.PlayerID)
}

func (e *PlayerDiedEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e PlayerDiedEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].IsAlive = false
	return next
}
