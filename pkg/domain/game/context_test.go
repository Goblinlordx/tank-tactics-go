package game_test

import (
	"testing"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

func TestNewGameContext(t *testing.T) {
	t.Run("creates a new game context with a game state", func(t *testing.T) {
		ctx := game.NewGameContext()

		if ctx.EventLog == nil {
			t.Error("EventLog should be initialized, not nil")
		}
	})
}
