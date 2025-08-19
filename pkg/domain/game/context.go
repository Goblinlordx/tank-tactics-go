package game

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/config"
)

// EventLog is a slice of events that have occurred in the game.
// It represents the history of the game.
type EventLog []Event

// GameContext provides handlers with access to the current game state
// and other dependencies.
type GameContext struct {
	GameState GameState
	EventLog  EventLog
	Config    config.GameConfig
	RNG       RNG
}

// NewGameContext creates and initializes a new GameContext.
func NewGameContext() *GameContext {
	state := NewGameState()
	eventLog := make(EventLog, 0)
	return &GameContext{
		GameState: state,
		EventLog:  eventLog,
		Config:    config.GameConfig{},
		RNG:       NewRealRNG(),
	}
}

func (pc GameContext) ValidPhase(phases ...GamePhase) error {
	for _, phase := range phases {
		if pc.GameState.Phase == phase {
			return nil
		}
	}
	return fmt.Errorf("invalid action for game phase: %s", pc.GameState.Phase)
}

func (gc GameContext) ValidPlayer(id string) error {
	if _, ok := gc.GameState.Players[id]; !ok {
		return fmt.Errorf("invalid player id: %s", id)
	}
	return nil
}

func (gc GameContext) ValidPlayerAlive(id string) error {
	if err := gc.ValidPlayer(id); err != nil {
		return err
	}
	if !gc.GameState.Players[id].IsAlive {
		return fmt.Errorf("player is not alive: %s", id)
	}
	return nil
}

func (gc GameContext) ValidPlayerDead(id string) error {
	if err := gc.ValidPlayer(id); err != nil {
		return err
	}
	if !gc.GameState.Players[id].IsAlive {
		return fmt.Errorf("player is not alive: %s", id)
	}
	return nil
}

func (gc GameContext) ValidSufficientAP(id string, ap int) error {
	if err := gc.ValidPlayerAlive(id); err != nil {
		return err
	}
	if gc.GameState.Players[id].AP < ap {
		return fmt.Errorf("insufficient AP. player: %s, required AP: %d", id, ap)
	}
	return nil
}

func (gc GameContext) ValidTargetRange(actor string, target string) error {
	if err := gc.ValidPlayerAlive(actor); err != nil {
		return err
	}
	if err := gc.ValidPlayerAlive(target); err != nil {
		return err
	}
	p := gc.GameState.Players[actor]
	t := gc.GameState.Players[target]
	if p.Position.Distance(t.Position) > p.Range {
		return fmt.Errorf("target out of range. actor: %s, target: %s", actor, target)
	}

	return nil
}
