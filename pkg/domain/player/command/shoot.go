package command

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game/service"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type ShootCommand struct {
	AttackerID string
	TargetID   string
}

var _ registry.NamedSerializableCommand = &ShootCommand{}

func (c *ShootCommand) FromProto(m proto.Message) {
	protoCommand := m.(*pb.ShootCommand)
	c.AttackerID = protoCommand.AttackerId
	c.TargetID = protoCommand.TargetId
}

func (c ShootCommand) ToProto() proto.Message {
	return &pb.ShootCommand{
		AttackerId: c.AttackerID,
		TargetId:   c.TargetID,
	}
}

func (c ShootCommand) ProtoMessage() proto.Message {
	return &pb.ShootCommand{}
}

// Name implements registry.NamedSerializableCommand.
func (c ShootCommand) Name() string {
	return "ShootCommand"
}

func (c ShootCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&service.LifecycleEvents{})
	r.Add(&event.ShootEvent{})
}

func (c ShootCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	events := []game.Event{}
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidSufficientAP(c.AttackerID, 1); err != nil {
		return nil, err
	}
	if err := ctx.ValidTargetRange(c.AttackerID, c.TargetID); err != nil {
		return nil, err
	}

	shootEvent := &event.ShootEvent{
		AttackerID: c.AttackerID,
		TargetID:   c.TargetID,
	}
	events = append(events, shootEvent)

	intermediary := shootEvent.Apply(ctx.GameState)
	stateEvents := service.CheckStateEvents(intermediary)
	events = append(events, stateEvents...)

	return events, nil
}