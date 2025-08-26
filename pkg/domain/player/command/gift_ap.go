package command

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GiftAPCommand struct {
	FromPlayerID string
	ToPlayerID   string
	Amount       int
}

var _ registry.NamedSerializableCommand = &GiftAPCommand{}

func (c *GiftAPCommand) FromProto(m proto.Message) {
	protoCommand := m.(*pb.GiftApCommand)
	c.FromPlayerID = protoCommand.FromPlayerId
	c.ToPlayerID = protoCommand.ToPlayerId
	c.Amount = int(protoCommand.Amount)
}

func (c GiftAPCommand) ToProto() proto.Message {
	return &pb.GiftApCommand{
		FromPlayerId: c.FromPlayerID,
		ToPlayerId:   c.ToPlayerID,
		Amount:       int32(c.Amount),
	}
}

func (c GiftAPCommand) ProtoMessage() proto.Message {
	return &pb.GiftApCommand{}
}

func (c GiftAPCommand) Name() string {
	return "GiftAPCommand"
}

func (c GiftAPCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&event.GiftAPEvent{})
}

func (c GiftAPCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidSufficientAP(c.FromPlayerID, c.Amount); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayerAlive(c.ToPlayerID); err != nil {
		return nil, err
	}
	return []game.Event{&event.GiftAPEvent{FromPlayerID: c.FromPlayerID, ToPlayerID: c.ToPlayerID, Amount: c.Amount}}, nil
}