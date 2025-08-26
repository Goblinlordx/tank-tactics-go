package common

import (
	"math"

	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

// Coordinate represents a position on the game board.
type Coordinate struct {
	X int
	Y int
}

func (c *Coordinate) FromProto(m proto.Message) {
	protoCoord := m.(*pb.Coordinate)
	c.X = int(protoCoord.X)
	c.Y = int(protoCoord.Y)
}

func (c Coordinate) ToProto() proto.Message {
	return &pb.Coordinate{
		X: int32(c.X),
		Y: int32(c.Y),
	}
}

func (c Coordinate) Copy() Coordinate {
	return Coordinate{c.X, c.Y}
}

func (c Coordinate) Equals(other Coordinate) bool {
	return c.X == other.X && c.Y == other.Y
}

func (c Coordinate) Distance(other Coordinate) int {
	return int(math.Abs(float64(c.X-other.X)) + math.Abs(float64(c.Y-other.Y)))
}