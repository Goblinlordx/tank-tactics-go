package game

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/board"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type GamePhase int

const (
	UninitializedPhase GamePhase = iota
	ActivePhase
	TerminalPhase
)

func (gp GamePhase) ToProto() pb.GamePhase {
	switch gp {
	case UninitializedPhase:
		return pb.GamePhase_UNINITIALIZED_PHASE
	case ActivePhase:
		return pb.GamePhase_ACTIVE_PHASE
	case TerminalPhase:
		return pb.GamePhase_TERMINAL_PHASE
	default:
		return pb.GamePhase_UNINITIALIZED_PHASE
	}
}

func (gp *GamePhase) FromProto(pbp pb.GamePhase) {
	switch pbp {
	case pb.GamePhase_UNINITIALIZED_PHASE:
		*gp = UninitializedPhase
	case pb.GamePhase_ACTIVE_PHASE:
		*gp = ActivePhase
	case pb.GamePhase_TERMINAL_PHASE:
		*gp = TerminalPhase
	default:
		*gp = UninitializedPhase
	}
}

type GameState struct {
	Phase       GamePhase
	Winner      *string
	Players     map[string]*player.Player
	Board       board.Board
	Config      config.GameConfig
	AssistVotes Votes
	HauntVotes  Votes
}

func (gs *GameState) FromProto(m proto.Message) {
	protoState := m.(*pb.GameState)
	gs.Phase.FromProto(protoState.Phase)
	gs.Winner = &protoState.Winner
	gs.Players = make(map[string]*player.Player)
	for id, p := range protoState.Players {
		player := &player.Player{}
		player.FromProto(p)
		gs.Players[id] = player
	}
	gs.Board.FromProto(protoState.Board)
	gs.Config.FromProto(protoState.Config)
	gs.AssistVotes = make(Votes)
	for k, v := range protoState.AssistVotes {
		gs.AssistVotes[k] = v
	}
	gs.HauntVotes = make(Votes)
	for k, v := range protoState.HauntVotes {
		gs.HauntVotes[k] = v
	}
}

func (gs GameState) ToProto() proto.Message {
	players := make(map[string]*pb.Player)
	for id, p := range gs.Players {
		players[id] = p.ToProto().(*pb.Player)
	}

	var winner string
	if gs.Winner != nil {
		winner = *gs.Winner
	}

	assistVotes := make(map[string]string)
	for k, v := range gs.AssistVotes {
		assistVotes[k] = v
	}

	hauntVotes := make(map[string]string)
	for k, v := range gs.HauntVotes {
		hauntVotes[k] = v
	}

	return &pb.GameState{
		Phase:       gs.Phase.ToProto(),
		Winner:      winner,
		Players:     players,
		Board:       gs.Board.ToProto().(*pb.Board),
		Config:      gs.Config.ToProto().(*pb.GameConfig),
		AssistVotes: assistVotes,
		HauntVotes:  hauntVotes,
	}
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