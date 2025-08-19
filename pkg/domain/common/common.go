package common

import "math"

// Coordinate represents a position on the game board.
type Coordinate struct {
	X int `json:"x"`
	Y int `json:"y"`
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
