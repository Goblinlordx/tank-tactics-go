package game_test

import (
	"log"
	"reflect"
	"testing"

	"github.com/gemini-cli/tank-tactics-go/pkg/app"
	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	game_command "github.com/gemini-cli/tank-tactics-go/pkg/domain/game/command"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game/saveable"
	player_command "github.com/gemini-cli/tank-tactics-go/pkg/domain/player/command"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

func TestGameScenarios(t *testing.T) {
	r := app.NewAppRegistry()
	ctx := game.NewGameContext()
	executor := game.Executor{ctx}

	commands := []game.Command{
		&game_command.InitializeCommand{
			Players:     []string{"p1", "p2"},
			BoardHeight: 2,
			BoardWidth:  2,
			Config:      config.GameConfig{},
		},
		&game_command.TriggerRoundCommand{},
		&game_command.TriggerRoundCommand{},
		&game_command.TriggerRoundCommand{},
		&player_command.ShootCommand{AttackerID: "p1", TargetID: "p2"},
		&player_command.ShootCommand{AttackerID: "p1", TargetID: "p2"},
		&player_command.ShootCommand{AttackerID: "p1", TargetID: "p2"},
	}
	for _, c := range commands {
		if err := executor.Execute(c); err != nil {
			log.Panic(err)
		}
	}

	s := saveable.NewSavable(r, executor.Context.EventLog)
	data, err := proto.Marshal(s.FramedData)
	if err != nil {
		log.Panic(err)
	}
	log.Println(string(data))
	loadedFramedData := &pb.FramedData{}
	err = proto.Unmarshal(data, loadedFramedData)
	if err != nil {
		log.Panicln(err)
	}
	loadedSavable := saveable.Savable{FramedData: loadedFramedData}
	uel, err := loadedSavable.GetEventLog(r)
	if err != nil {
		log.Panicln(err)
	}
	if !reflect.DeepEqual(executor.Context.EventLog, uel) {
		t.Fail()
	}
}