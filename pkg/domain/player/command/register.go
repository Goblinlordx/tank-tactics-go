package command

import "github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"

type PlayerCommands struct{}

func (PlayerCommands) Name() string {
	return "PlayerCommands"
}

func (PlayerCommands) Register(r *registry.Registry) {
	r.Add(AddHealthCommand{})
	r.Add(GhostAssistVoteCommand{})
	r.Add(GhostHauntVoteCommand{})
	r.Add(GiftAPCommand{})
	r.Add(GiftHealthCommand{})
	r.Add(MoveCommand{})
	r.Add(ShootCommand{})
	r.Add(UpgradeRangeCommand{})
}
