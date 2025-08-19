package player_test

import (
	"testing"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player"
)

func TestNewPlayer(t *testing.T) {
	t.Run("creates a new player with default starting values", func(t *testing.T) {
		playerID := "player1"
		pos := common.Coordinate{X: 1, Y: 1}

		p := player.NewPlayer(playerID, pos)

		if p.ID != playerID {
			t.Errorf("Expected player ID to be %s, got %s", playerID, p.ID)
		}

		if p.Health != 3 {
			t.Errorf("Expected initial health to be 3, got %d", p.Health)
		}

		if p.AP != 0 {
			t.Errorf("Expected initial AP to be 0, got %d", p.AP)
		}

		if p.Range != 2 {
			t.Errorf("Expected initial range to be 2, got %d", p.Range)
		}

		if p.Position != pos {
			t.Errorf("Expected position to be %+v, got %+v", pos, p.Position)
		}
	})
}
