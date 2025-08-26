package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type MoveEvent struct {
	PlayerID string            `json:"player_id"`
	Position common.Coordinate `json:"position"`
}

func (e *MoveEvent) FromProto(m proto.Message) {
	protoEvent := m.(*pb.MoveEvent)
	e.PlayerID = protoEvent.PlayerId
	e.Position = common.Coordinate{
		X: int(protoEvent.X),
		Y: int(protoEvent.Y),
	}
}

func (e MoveEvent) ToProto() proto.Message {
	return &pb.MoveEvent{
		PlayerId: e.PlayerID,
		X:        int32(e.Position.X),
		Y:        int32(e.Position.Y),
	}
}

func (e MoveEvent) ProtoMessage() proto.Message {
	return &pb.MoveEvent{}
}

func (e *MoveEvent) Name() string {
	return "MoveEvent"
}

func (e *MoveEvent) String() string {
	return fmt.Sprintf("MoveEvent: PlayerID=%s, Position=%v", e.PlayerID, e.Position)
}

func (e *MoveEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e MoveEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].Position = e.Position.Copy()
	return next
}
