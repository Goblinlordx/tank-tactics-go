package game

import (
	"testing"
)

func TestNewGameState(t *testing.T) {
	t.Run("creates a new game state with empty players and a board", func(t *testing.T) {
		gs := NewGameState()

		if gs.Players == nil {
			t.Error("Players map should be initialized, not nil")
		}

		if len(gs.Players) != 0 {
			t.Errorf("Expected 0 players, got %d", len(gs.Players))
		}
	})
}
