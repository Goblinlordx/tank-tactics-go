package player

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

// Player represents a player in the game.
type Player struct {
	ID       string
	Health   int
	AP       int
	Range    int
	Position common.Coordinate
	IsAlive  bool
}

func (p *Player) FromProto(m proto.Message) {
	protoPlayer := m.(*pb.Player)
	p.ID = protoPlayer.Id
	p.Health = int(protoPlayer.Health)
	p.AP = int(protoPlayer.Ap)
	p.Range = int(protoPlayer.Range)
	p.Position.FromProto(protoPlayer.Position)
	p.IsAlive = protoPlayer.IsAlive
}

func (p Player) ToProto() proto.Message {
	return &pb.Player{
		Id:       p.ID,
		Health:   int32(p.Health),
		Ap:       int32(p.AP),
		Range:    int32(p.Range),
		Position: p.Position.ToProto().(*pb.Coordinate),
		IsAlive:  p.IsAlive,
	}
}

// NewPlayer creates a new player with default starting values.
func NewPlayer(id string, position common.Coordinate) *Player {
	return &Player{
		ID:       id,
		Health:   3,
		AP:       0,
		Range:    2,
		Position: position,
		IsAlive:  true,
	}
}

// Copy creates a deep copy of the Player.
func (p *Player) Copy() *Player {
	return &Player{
		ID:       p.ID,
		Health:   p.Health,
		AP:       p.AP,
		Range:    p.Range,
		Position: p.Position, // Coordinate is a struct, so this is a copy
		IsAlive:  p.IsAlive,
	}
}