package command

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game/event"
)

type TriggerRoundCommand struct{}

// Deserialize implements registry.NamedSerializableCommand.
func (c TriggerRoundCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand, error) {
	var cmd TriggerRoundCommand
	err := json.Unmarshal(data, &cmd)
	return cmd, err
}

// Serialize implements registry.NamedSerializableCommand.
func (c TriggerRoundCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c TriggerRoundCommand) Name() string {
	return "TriggerRoundCommand"
}

func (c TriggerRoundCommand) Register(r *registry.Registry) {
	r.Command.Register(c)
	r.Add(event.RoundEndEvent{})
	r.Add(event.APGeneratedEvent{})
	r.Add(event.TallyGhostAssistEvent{})
	r.Add(event.TallyGhostHauntEvent{})
}

func (c TriggerRoundCommand) Handle(ctx game.GameContext) ([]game.Event, error) {
	if err := ctx.ValidPhase(game.ActivePhase); err != nil {
		return nil, err
	}
	events := []game.Event{event.RoundEndEvent{}}
	apGeneration := event.APGeneratedEvent{
		Generated: make(map[string]int),
	}
	for _, p := range ctx.GameState.Players {
		if p.IsAlive {
			apGeneration.Generated[p.ID] = 1
		}
	}

	if ctx.GameState.Config.GhostAssistEnabled {
		tally := ctx.GameState.AssistVotes.Tally()
		for id, count := range tally {
			if count < 3 {
				continue
			}
			if ctx.GameState.Players[id].IsAlive {
				apGeneration.Generated[id] += 1
			}
		}
		events = append(events, event.TallyGhostAssistEvent{Tally: tally})
	}

	if ctx.GameState.Config.GhostHauntEnabled {
		tally := ctx.GameState.HauntVotes.Tally()
		max := 0
		for _, count := range tally {
			if count > max {
				max = count
			}
		}
		if max > 0 {
			for id, count := range tally {
				if count < max {
					continue
				}
				if _, ok := apGeneration.Generated[id]; ok {
					apGeneration.Generated[id] -= 1
				}
			}
		}
		events = append(events, event.TallyGhostHauntEvent{Tally: tally})
	}
	events = append(events, apGeneration)

	return events, nil
}
