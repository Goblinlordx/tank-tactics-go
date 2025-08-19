package command_test

import (
	"testing"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
)

func TestAddHealth(t *testing.T) {
	state := game.NewGameState()
	player := player.NewPlayer("p1", common.Coordinate{X: 0, Y: 0})
	init := player.Health
	state.Players[player.ID] = player
	event := event.AddHeartEvent{PlayerID: player.ID}
	result := event.Apply(state)
	if result.Players[player.ID].Health != init+1 {
		t.Errorf("Expected health to be %d, got %d", init+1, result.Players[player.ID].Health)
	}
}
