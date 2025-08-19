package board

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
)

type Tile struct {
	PlayerID string // Empty if unoccupied
	HasHeart bool
}

// Board represents the game board.
type Board struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// NewBoard creates a new board with the specified dimensions.
// It returns nil if the dimensions are invalid ().
func NewBoard(width, height int) Board {
	return Board{
		Width:  width,
		Height: height,
	}
}

// Copy creates a deep copy of the Board.
func (b Board) Copy() Board {
	newB := Board{
		Width:  b.Width,
		Height: b.Height,
	}

	return newB
}

func (b Board) ValidPosition(coord common.Coordinate) error {
	if coord.X < 0 || coord.X >= b.Width || coord.Y < 0 || coord.Y >= b.Height {
		return fmt.Errorf("invalid position: %v", coord)
	}
	return nil
}
