package command

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"

	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game/event"
)

type InitializeCommand struct {
	Players     []string          `json:"players"`
	BoardHeight int               `json:"boardHeight"`
	BoardWidth  int               `json:"boardWidth"`
	Config      config.GameConfig `json:"config"`
}

func (c InitializeCommand) Name() string {
	return "InitializeCommand"
}

func (c InitializeCommand) Serialize() (json.RawMessage, error) {
	return json.Marshal(c)
}

func (c InitializeCommand) Deserialize(data json.RawMessage) (registry.NamedSerializableCommand[game.GameContext, game.GameState], error) {
	var command InitializeCommand
	err := json.Unmarshal(data, &command)
	return command, err
}

func (c InitializeCommand) Register(r *registry.Registry[game.GameContext, game.GameState]) {
	r.Command.Register(c)
	r.Add(event.InitializeEvent{})
}

func (c InitializeCommand) Handle(ctx game.GameContext) ([]registry.Event[game.GameState], error) {
	if err := ctx.ValidPhase(game.UninitializedPhase); err != nil {
		return nil, err
	}

	if c.BoardHeight < 1 {
		return nil, fmt.Errorf("board height must be greater than 0")
	}
	if c.BoardWidth < 1 {
		return nil, fmt.Errorf("board width must be greater than 0")
	}
	if c.BoardHeight*c.BoardWidth < len(c.Players) {
		return nil, fmt.Errorf("board is too small for %d players", len(c.Players))
	}

	positions := make([]int, len(c.Players))
	for i := range positions {
		positions[i] = i
	}
	rand.Shuffle(len(positions), func(i, j int) {
		positions[i], positions[j] = positions[j], positions[i]
	})
	existing := map[string]bool{}
	players := []event.PlayerDescription{}
	for i, player := range c.Players {
		if existing[player] {
			return nil, fmt.Errorf("duplicate player %s", player)
		}
		x := positions[i] % c.BoardWidth
		y := positions[i] / c.BoardWidth
		players = append(players, event.PlayerDescription{
			ID: player,
			Position: common.Coordinate{
				X: x,
				Y: y,
			},
		})
		existing[player] = true
	}

	return []registry.Event[game.GameState]{event.InitializeEvent{
		Players:     players,
		BoardHeight: c.BoardHeight,
		BoardWidth:  c.BoardWidth,
		Config:      c.Config,
	}}, nil
}
