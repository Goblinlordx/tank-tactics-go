package command

import (
	"errors"
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type MoveCommand struct {
	PlayerID string
	Position common.Coordinate
}

var _ registry.NamedSerializableCommand = &MoveCommand{}

func (c *MoveCommand) FromProto(m proto.Message) {
	protoCommand := m.(*pb.MoveCommand)
	c.PlayerID = protoCommand.PlayerId
	c.Position = common.Coordinate{
		X: int(protoCommand.X),
		Y: int(protoCommand.Y),
	}
}

func (c MoveCommand) ToProto() proto.Message {
	return &pb.MoveCommand{
		PlayerId: c.PlayerID,
		X:        int32(c.Position.X),
		Y:        int32(c.Position.Y),
	}
}

func (c MoveCommand) ProtoMessage() proto.Message {
	return &pb.MoveCommand{}
}

// Name implements registry.NamedSerializableCommand.
func (c MoveCommand) Name() string {
	return "MoveCommand"
}

func (c MoveCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&event.MoveEvent{})
}

func (c MoveCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	if err := ctx.ValidPlayer(c.PlayerID); err != nil {
		return nil, err
	}
	if err := ctx.GameState.Board.ValidPosition(c.Position); err != nil {
		return nil, err
	}
	player := ctx.GameState.Players[c.PlayerID]
	d := player.Position.Distance(c.Position)
	if d == 0 {
		return nil, errors.New("invalid move of 0")
	}
	if d > 1 {
		return nil, fmt.Errorf("invalid move of %d", d)
	}
	for _, p := range ctx.GameState.Players {
		if p.ID != c.PlayerID && p.IsAlive && p.Position == c.Position {
			return nil, errors.New("invalid move into occupied space")
		}
	}

	return []game.Event{&event.MoveEvent{PlayerID: c.PlayerID, Position: c.Position}}, nil
}