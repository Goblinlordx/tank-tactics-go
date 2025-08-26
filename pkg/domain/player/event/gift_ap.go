package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GiftAPEvent struct {
	FromPlayerID string
	ToPlayerID   string
	Amount       int
}

func (e *GiftAPEvent) FromProto(m proto.Message) {
	protoEvent := m.(*pb.GiftApEvent)
	e.FromPlayerID = protoEvent.FromPlayerId
	e.ToPlayerID = protoEvent.ToPlayerId
	e.Amount = int(protoEvent.Amount)
}

func (e GiftAPEvent) ToProto() proto.Message {
	return &pb.GiftApEvent{
		FromPlayerId: e.FromPlayerID,
		ToPlayerId:   e.ToPlayerID,
		Amount:       int32(e.Amount),
	}
}

func (e GiftAPEvent) ProtoMessage() proto.Message {
	return &pb.GiftApEvent{}
}

func (e *GiftAPEvent) Name() string {
	return "GiftAPEvent"
}

func (e *GiftAPEvent) String() string {
	return fmt.Sprintf("GiftAPEvent: FromPlayerID=%s, ToPlayerID=%s, Amount=%d", e.FromPlayerID, e.ToPlayerID, e.Amount)
}

func (e *GiftAPEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e GiftAPEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.FromPlayerID].AP -= e.Amount
	next.Players[e.ToPlayerID].AP += e.Amount
	return next
}
