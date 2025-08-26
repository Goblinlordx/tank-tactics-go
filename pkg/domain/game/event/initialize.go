package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/config"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/board"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/common"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/player"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type PlayerDescription struct {
	ID       string            `json:"id"`
	Position common.Coordinate `json:"position"`
}

type InitializeEvent struct {
	Players     []PlayerDescription `json:"players"`
	BoardHeight int                 `json:"boardHeight"`
	BoardWidth  int                 `json:"boardWidth"`
	Config      config.GameConfig   `json:"config"`
}

func (e *InitializeEvent) FromProto(m proto.Message) {
	protoEvent := m.(*pb.GameInitializedEvent)
	e.BoardHeight = int(protoEvent.BoardHeight)
	e.BoardWidth = int(protoEvent.BoardWidth)
	e.Players = make([]PlayerDescription, len(protoEvent.Players))
	for i, p := range protoEvent.Players {
		e.Players[i] = PlayerDescription{
			ID: p.Id,
			Position: common.Coordinate{
				X: int(p.Position.X),
				Y: int(p.Position.Y),
			},
		}
	}
	e.Config.FromProto(protoEvent.Config)
}

func (e InitializeEvent) ToProto() proto.Message {
	players := make([]*pb.PlayerDescription, len(e.Players))
	for i, p := range e.Players {
		players[i] = &pb.PlayerDescription{
			Id: p.ID,
			Position: &pb.Coordinate{
				X: int32(p.Position.X),
				Y: int32(p.Position.Y),
			},
		}
	}
	return &pb.GameInitializedEvent{
		Players:     players,
		BoardHeight: int32(e.BoardHeight),
		BoardWidth:  int32(e.BoardWidth),
		Config:      e.Config.ToProto().(*pb.GameConfig),
	}
}

func (e InitializeEvent) ProtoMessage() proto.Message {
	return &pb.GameInitializedEvent{}
}

func (e *InitializeEvent) Name() string {
	return "InitializeEvent"
}

func (e *InitializeEvent) String() string {
	return fmt.Sprintf("InitializeEvent: Players=%v, BoardHeight=%d, BoardWidth=%d", e.Players, e.BoardHeight, e.BoardWidth)
}

func (e *InitializeEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e InitializeEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Phase = game.ActivePhase
	next.Winner = nil
	next.Players = make(map[string]*player.Player, len(next.Players))
	for _, pd := range e.Players {
		next.Players[pd.ID] = player.NewPlayer(pd.ID, pd.Position)
	}
	next.Board = board.NewBoard(e.BoardHeight, e.BoardWidth)
	next.AssistVotes = game.NewVotes()
	next.HauntVotes = game.NewVotes()
	next.Config = e.Config.Copy()
	return next
}
