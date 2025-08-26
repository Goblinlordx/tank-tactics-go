package service

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	game_event "github.com/gemini-cli/tank-tactics-go/pkg/domain/game/event"
	player_event "github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	protov2 "google.golang.org/protobuf/proto"
)

type LifecycleEvents struct{}

func (LifecycleEvents) Name() string {
	return "LifecycleEvents"
}

func (LifecycleEvents) ProtoMessage() protov2.Message {
	return nil
}

func (l *LifecycleEvents) Register(r *registry.Registry) {
	r.Add(&player_event.PlayerDiedEvent{})
	r.Add(&game_event.VictoryEvent{})
	r.Add(&game_event.DrawEvent{})
}

func checkDeaths(state game.GameState) []game.Event {
	events := []game.Event{}
	for _, p := range state.Players {
		if p.IsAlive && p.Health <= 0 {
			events = append(events, &player_event.PlayerDiedEvent{
				PlayerID: p.ID,
			})
		}
	}
	return events
}

func checkVictory(state game.GameState) []game.Event {
	events := []game.Event{}
	playersAlive := len(state.Players)
	winner := ""
	for _, p := range state.Players {
		if !p.IsAlive {
			playersAlive--
		} else {
			winner = p.ID
		}
	}
	if playersAlive == 1 {
		events = append(events, &game_event.VictoryEvent{PlayerID: winner})
	}
	if playersAlive == 0 {
		events = append(events, &game_event.DrawEvent{})
	}
	return events
}

func CheckStateEvents(state game.GameState) []game.Event {
	events := []game.Event{}
	deathEvents := checkDeaths(state)
	intermediary := state.ApplyAll(deathEvents...)
	victoryEvents := append(events, checkVictory(intermediary)...)

	events = append(events, deathEvents...)
	events = append(events, victoryEvents...)

	return events
}