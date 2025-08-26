package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type ShootEvent struct {
	AttackerID string `json:"attacker_id"`
	TargetID   string `json:"target_id"`
}

func (e *ShootEvent) FromProto(m proto.Message) {
	e.AttackerID = m.(*pb.ShootEvent).AttackerId
}

func (e ShootEvent) ToProto() proto.Message {
	return &pb.ShootEvent{
		AttackerId: e.AttackerID,
		TargetId:   e.TargetID,
	}
}

func (e ShootEvent) ProtoMessage() proto.Message {
	return &pb.ShootEvent{}
}

func (e *ShootEvent) Name() string {
	return "ShootEvent"
}

func (e *ShootEvent) String() string {
	return fmt.Sprintf("ShootEvent: AttackerID=%s, TargetID=%s", e.AttackerID, e.TargetID)
}

func (e *ShootEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e ShootEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.AttackerID].AP -= 1
	next.Players[e.TargetID].Health -= 1
	return next
}
