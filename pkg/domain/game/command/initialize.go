package command

import (
	"fmt"
	"math/rand/v2"

	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type InitializeCommand struct {
	Players     []string
	BoardHeight int
	BoardWidth  int
	Config      config.GameConfig
}

func (c *InitializeCommand) FromProto(m proto.Message) {
	protoCommand := m.(*pb.InitializeGameCommand)
	c.Players = protoCommand.Players
	c.BoardHeight = int(protoCommand.BoardHeight)
	c.BoardWidth = int(protoCommand.BoardWidth)
	c.Config.FromProto(protoCommand.Config)
}

func (c InitializeCommand) ToProto() proto.Message {
	return &pb.InitializeGameCommand{
		Players:     c.Players,
		BoardHeight: int32(c.BoardHeight),
		BoardWidth:  int32(c.BoardWidth),
		Config:      c.Config.ToProto().(*pb.GameConfig),
	}
}

func (c InitializeCommand) ProtoMessage() proto.Message {
	return &pb.InitializeGameCommand{}
}

func (c InitializeCommand) Name() string {
	return "InitializeCommand"
}

func (c InitializeCommand) Register(r *registry.Registry) {
	r.Command.Register(&c)
	r.Add(&event.InitializeEvent{})
}

func (c InitializeCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.UninitializedPhase); err != nil {
		return nil, err
	}
	positions := make([]int, len(c.Players))
	for i := range positions {
		positions[i] = i
	}
	rand.Shuffle(len(positions), func(i, j int) {
		positions[i], positions[j] = positions[j], positions[i]
	})
	existing := map[string]bool{}
	players := []event.PlayerDescription{}
	for i, player := range c.Players {
		if existing[player] {
			return nil, fmt.Errorf("duplicate player %s", player)
		}
		x := positions[i] % c.BoardWidth
		y := positions[i] / c.BoardWidth
		players = append(players, event.PlayerDescription{
			ID: player,
			Position: common.Coordinate{
				X: x,
				Y: y,
			},
		})
		existing[player] = true
	}
	if c.BoardHeight < 1 {
		return nil, fmt.Errorf("board height must be greater than 0")
	}
	if c.BoardWidth < 1 {
		return nil, fmt.Errorf("board width must be greater than 0")
	}
	if c.BoardHeight*c.BoardWidth < len(c.Players) {
		return nil, fmt.Errorf("board is too small for %d players", len(c.Players))
	}

	return []game.Event{&event.InitializeEvent{
		Players:     players,
		BoardHeight: c.BoardHeight,
		BoardWidth:  c.BoardWidth,
		Config:      c.Config,
	}}, nil
}