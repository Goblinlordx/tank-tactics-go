package app

import (
	"log"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	game_command "github.com/gemini-cli/tank-tactics-go/pkg/domain/game/command"
	player_command "github.com/gemini-cli/tank-tactics-go/pkg/domain/player/command"
)

func NewAppRegistry() *registry.Registry {
	r := registry.NewRegistry()
	r.Add(game_command.GameCommands{})
	r.Add(player_command.PlayerCommands{})
	log.Println(r)
	return r
}
