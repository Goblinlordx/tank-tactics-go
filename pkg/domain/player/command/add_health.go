package command

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type AddHealthCommand struct {
	PlayerID string
}

var _ registry.NamedSerializableCommand = &AddHealthCommand{}

func (c *AddHealthCommand) FromProto(m proto.Message) {
	c.PlayerID = m.(*pb.AddHealthCommand).PlayerId
}

func (c AddHealthCommand) ToProto() proto.Message {
	return &pb.AddHealthCommand{
		PlayerId: c.PlayerID,
	}
}

func (c AddHealthCommand) ProtoMessage() proto.Message {
	return &pb.AddHealthCommand{}
}

// Name implements registry.NamedSerializableCommand.
func (c AddHealthCommand) Name() string {
	return "AddHealthCommand"
}

func (c AddHealthCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&event.AddHeartEvent{})
}

func (c AddHealthCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidSufficientAP(c.PlayerID, 3); err != nil {
		return nil, err
	}
	return []game.Event{&event.AddHeartEvent{PlayerID: c.PlayerID}}, nil
}