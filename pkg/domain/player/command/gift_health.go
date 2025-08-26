package command

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GiftHealthCommand struct {
	FromPlayerID string
	ToPlayerID   string
	Amount       int
}

var _ registry.NamedSerializableCommand = &GiftHealthCommand{}

func (c *GiftHealthCommand) FromProto(m proto.Message) {
	protoCommand := m.(*pb.GiftHealthCommand)
	c.FromPlayerID = protoCommand.FromPlayerId
	c.ToPlayerID = protoCommand.ToPlayerId
	c.Amount = int(protoCommand.Amount)
}

func (c GiftHealthCommand) ToProto() proto.Message {
	return &pb.GiftHealthCommand{
		FromPlayerId: c.FromPlayerID,
		ToPlayerId:   c.ToPlayerID,
		Amount:       int32(c.Amount),
	}
}

func (c GiftHealthCommand) ProtoMessage() proto.Message {
	return &pb.GiftHealthCommand{}
}

func (c GiftHealthCommand) Name() string {
	return "GiftHealthCommand"
}

func (c GiftHealthCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&event.GiftHealthEvent{})
}

func (c GiftHealthCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayerAlive(c.FromPlayerID); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayerAlive(c.ToPlayerID); err != nil {
		return nil, err
	}
	player := ctx.GameState.Players[c.FromPlayerID]
	if player.Health < c.Amount {
		return nil, fmt.Errorf("player %s does not have enough health to gift", c.FromPlayerID)
	}
	return []game.Event{&event.GiftHealthEvent{FromPlayerID: c.FromPlayerID, ToPlayerID: c.ToPlayerID, Amount: c.Amount}}, nil
}