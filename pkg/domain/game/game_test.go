package game_test

import (
	"encoding/json"
	"log"
	"testing"

	"github.com/gemini-cli/tank-tactics-go/pkg/app"
	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	game_command "github.com/gemini-cli/tank-tactics-go/pkg/domain/game/command"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game/saveable"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player/command"
)

func TestGameScenarios(t *testing.T) {
	r := app.NewAppRegistry()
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
		log.Panic(err)
	}
	err = executor.Execute(command.ShootCommand{PlayerID: "p1", TargetID: "p2"})
	if err != nil {
		log.Panic(err)
	}
	err = executor.Execute(command.ShootCommand{PlayerID: "p1", TargetID: "p2"})
	if err != nil {
		log.Panic(err)
	}

	s := saveable.NewSavable(r, executor.Context.GameState, executor.Context.EventLog)
	data, err := json.Marshal(s)
	if err != nil {
		log.Panic(err)
	}
	log.Println(string(data))
	loaded := saveable.Savable{}
	err = json.Unmarshal(data, &loaded)
	if err != nil {
		log.Panic(err)
	}
	uel, err := loaded.GetEventLog(r)
	if err != nil {
		log.Panicln(err)
	}
	log.Println("Orig Log:", executor.Context.EventLog)
	log.Println("Log:", uel)
	log.Println("Original state:", executor.Context.GameState)
	log.Println("Loaded state:", loaded.State)

	// Scenario 1: Basic game flow
}
