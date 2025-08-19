package game_test

import (
	"log"
	"testing"

	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	game_command "github.com/gemini-cli/tank-tactics-go/pkg/domain/game/command"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/command"
)

func TestGameScenarios(t *testing.T) {
	ctx := game.NewGameContext()
	executor := game.Executor{ctx}
	// log.Println(executor.Context.GameState)
	executor.Execute(game_command.InitializeCommand{
		Players:     []string{"p1", "p2"},
		BoardHeight: 2,
		BoardWidth:  2,
		Config:      config.GameConfig{},
	})
	// log.Println("after", executor.Context.GameState, executor.Context.EventLog)
	executor.Execute(game_command.TriggerRoundCommand{})
	// log.Println("after", executor.Context.GameState, executor.Context.EventLog)
	err := executor.Execute(game_command.TriggerRoundCommand{})
	if err != nil {
		log.Println(err)
	}
	err = executor.Execute(game_command.TriggerRoundCommand{})
	if err != nil {
		log.Println(err)
	}
	err = executor.Execute(command.ShootCommand{PlayerID: "p1", TargetID: "p2"})
	if err != nil {
		log.Println(err)
	}
	err = executor.Execute(command.ShootCommand{PlayerID: "p1", TargetID: "p2"})
	if err != nil {
		log.Println(err)
	}
	err = executor.Execute(command.ShootCommand{PlayerID: "p1", TargetID: "p2"})
	if err != nil {
		log.Println(err)
	}
	log.Println(executor.Context.GameState, executor.Context.EventLog)

	log.Println(executor.Context.GameState.Players["p1"], executor.Context.GameState.Players["p2"])

	// Scenario 1: Basic game flow
}
