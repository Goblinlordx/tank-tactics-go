package app

import (
	"log"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	game_command "github.com/gemini-cli/tank-tactics-go/pkg/domain/game/command"
	player_command "github.com/gemini-cli/tank-tactics-go/pkg/domain/player/command"
)

func NewAppRegistry() *registry.Registry {
	r := registry.NewRegistry()
	r.Add(game_command.GameCommands{})
	r.Add(player_command.PlayerCommands{})
	log.Println(r)
	b := []byte("{\"name\":\"InitializeCommand\",\"payload\":{\"players\":[\"p1\",\"p2\"],\"boardHeight\":2,\"boardWidth\":1}}")
	ctx := game.NewGameContext()
	ex := game.Executor{ctx}
	cmd, err := r.DeserializeCommnad(b)
	if err != nil {
		panic(err)
	}
	err = ex.Execute(cmd)
	if err != nil {
		panic(err)
	}
	log.Println(ex.Context.GameState)
	return r
}
