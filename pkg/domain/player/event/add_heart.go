package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type AddHeartEvent struct {
	PlayerID string `json:"player_id"`
}

func (e *AddHeartEvent) FromProto(m proto.Message) {
	e.PlayerID = m.(*pb.AddHeartEvent).PlayerId
}

func (e AddHeartEvent) ToProto() proto.Message {
	return &pb.AddHeartEvent{
		PlayerId: e.PlayerID,
	}
}

func (e AddHeartEvent) ProtoMessage() proto.Message {
	return &pb.AddHeartEvent{}
}

func (e *AddHeartEvent) Name() string {
	return "AddHeartEvent"
}

func (e *AddHeartEvent) String() string {
	return fmt.Sprintf("AddHeartEvent: PlayerID=%s", e.PlayerID)
}

func (e *AddHeartEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e AddHeartEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].AP -= 3
	next.Players[e.PlayerID].Health += 1
	return next
}
