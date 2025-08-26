package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type VictoryEvent struct {
	PlayerID string `json:"player_id"`
}

func (e *VictoryEvent) FromProto(m proto.Message) {
	e.PlayerID = m.(*pb.VictoryEvent).WinnerId
}

func (e VictoryEvent) ToProto() proto.Message {
	return &pb.VictoryEvent{
		WinnerId: e.PlayerID,
	}
}

func (e VictoryEvent) ProtoMessage() proto.Message {
	return &pb.VictoryEvent{}
}

func (e *VictoryEvent) Name() string {
	return "VictoryEvent"
}

func (e *VictoryEvent) String() string {
	return fmt.Sprintf("VictoryEvent: PlayerID=%s", e.PlayerID)
}

func (e *VictoryEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e VictoryEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	pid := e.PlayerID
	next.Winner = &pid
	next.Phase = game.TerminalPhase
	return next
}
