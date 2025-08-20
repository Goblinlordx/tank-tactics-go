package event

import "github.com/gemini-cli/tank-tactics-go/pkg/domain/game"

type GiftAPEvent struct {
	PlayerID string
	TargetID string
}

func (e GiftAPEvent) Name() string {
	return "GiftAPEvent"
}

func (e GiftAPEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].AP -= 1
	next.Players[e.PlayerID].AP += 1
	return next
}
