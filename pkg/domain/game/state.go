package game

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/board"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player"
)

type GamePhase int

const (
	UninitializedPhase GamePhase = iota
	ActivePhase
	TerminalPhase
)

type GameState struct {
	Phase       GamePhase                 `json:"phase"`
	Winner      *string                   `json:"winner,omitempty"`
	Players     map[string]*player.Player `json:"players"`
	Board       board.Board               `json:"board"`
	Config      config.GameConfig         `json:"config"`
	AssistVotes Votes                     `json:"assist_votes"`
	HauntVotes  Votes                     `json:"haunt_votes"`
}

// NewGameState creates and initializes a new GameState.
func NewGameState() GameState {
	return GameState{
		Phase:       UninitializedPhase,
		Players:     make(map[string]*player.Player),
		Board:       board.Board{},
		Config:      config.GameConfig{},
		AssistVotes: Votes{},
		HauntVotes:  Votes{},
	}
}

func (gs GameState) ApplyAll(es ...Event) GameState {
	for _, e := range es {
		gs = e.Apply(gs)
	}
	return gs
}

func (gs GameState) Copy() GameState {
	newGs := GameState{
		Phase:   gs.Phase,
		Winner:  gs.Winner,
		Players: make(map[string]*player.Player, len(gs.Players)),
		Board:   gs.Board.Copy(),
		// Assumes Board has a Copy method
		Config:      gs.Config.Copy(),
		AssistVotes: gs.AssistVotes.Copy(),
		HauntVotes:  gs.HauntVotes.Copy(),
	}

	for id, p := range gs.Players {
		newGs.Players[id] = p.Copy() // Assumes Player has a Copy method
	}

	return newGs
}

func RandomCoordinate(boardWidth, boardHeight int, rng RNG) common.Coordinate {
	return common.Coordinate{X: rng.Intn(boardWidth), Y: rng.Intn(boardHeight)}
}

func (p GamePhase) String() string {
	switch p {
	case UninitializedPhase:
		return "Uninitialized"
	case ActivePhase:
		return "Active"
	case TerminalPhase:
		return "Terminal"
	default:
		return "Unknown"
	}
}
