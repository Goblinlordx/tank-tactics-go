package command

import "github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"

type GameCommands struct{}

func (GameCommands) Name() string {
	return "GameCommands"
}

func (c GameCommands) Register(r *registry.Registry) {
	r.Add(InitializeCommand{})
	r.Add(TriggerRoundCommand{})
}
