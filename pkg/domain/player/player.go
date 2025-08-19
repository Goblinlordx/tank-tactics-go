package player

import "github.com/gemini-cli/tank-tactics-go/pkg/domain/common"

// Player represents a player in the game.
type Player struct {
	ID       string            `json:"id"`
	Health   int               `json:"health"`
	AP       int               `json:"ap"`
	Range    int               `json:"range"`
	Position common.Coordinate `json:"position"`
	IsAlive  bool              `json:"isAlive"`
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
