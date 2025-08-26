package command

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type UpgradeRangeCommand struct {
	PlayerID string
}

var _ registry.NamedSerializableCommand = &UpgradeRangeCommand{}

func (c *UpgradeRangeCommand) FromProto(m proto.Message) {
	c.PlayerID = m.(*pb.UpgradeRangeCommand).PlayerId
}

func (c UpgradeRangeCommand) ToProto() proto.Message {
	return &pb.UpgradeRangeCommand{
		PlayerId: c.PlayerID,
	}
}

func (c UpgradeRangeCommand) ProtoMessage() proto.Message {
	return &pb.UpgradeRangeCommand{}
}

// Name implements registry.NamedSerializableCommand.
func (c UpgradeRangeCommand) Name() string {
	return "UpgradeRangeCommand"
}

func (c UpgradeRangeCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&event.UpgradeRangeEvent{})
}

func (c UpgradeRangeCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidSufficientAP(c.PlayerID, 3); err != nil {
		return nil, err
	}

	return []game.Event{&event.UpgradeRangeEvent{PlayerID: c.PlayerID}}, nil
}