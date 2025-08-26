package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GiftHealthEvent struct {
	FromPlayerID string
	ToPlayerID   string
	Amount       int
}

func (e *GiftHealthEvent) FromProto(m proto.Message) {
	protoEvent := m.(*pb.GiftHealthEvent)
	e.FromPlayerID = protoEvent.FromPlayerId
	e.ToPlayerID = protoEvent.ToPlayerId
	e.Amount = int(protoEvent.Amount)
}

func (e GiftHealthEvent) ToProto() proto.Message {
	return &pb.GiftHealthEvent{
		FromPlayerId: e.FromPlayerID,
		ToPlayerId:   e.ToPlayerID,
		Amount:       int32(e.Amount),
	}
}

func (e GiftHealthEvent) ProtoMessage() proto.Message {
	return &pb.GiftHealthEvent{}
}

func (e *GiftHealthEvent) Name() string {
	return "GiftHealthEvent"
}

func (e *GiftHealthEvent) String() string {
	return fmt.Sprintf("GiftHealthEvent: FromPlayerID=%s, ToPlayerID=%s, Amount=%d", e.FromPlayerID, e.ToPlayerID, e.Amount)
}

func (e *GiftHealthEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e GiftHealthEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.FromPlayerID].Health -= e.Amount
	next.Players[e.ToPlayerID].Health += e.Amount
	return next
}
