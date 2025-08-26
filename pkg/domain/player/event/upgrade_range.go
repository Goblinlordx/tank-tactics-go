package event

import (
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type UpgradeRangeEvent struct {
	PlayerID string `json:"player_id"`
}

func (e *UpgradeRangeEvent) FromProto(m proto.Message) {
	e.PlayerID = m.(*pb.UpgradeRangeEvent).PlayerId
}

func (e UpgradeRangeEvent) ToProto() proto.Message {
	return &pb.UpgradeRangeEvent{
		PlayerId: e.PlayerID,
	}
}

func (e UpgradeRangeEvent) ProtoMessage() proto.Message {
	return &pb.UpgradeRangeEvent{}
}

func (e *UpgradeRangeEvent) Name() string {
	return "UpgradeRangeEvent"
}

func (e *UpgradeRangeEvent) String() string {
	return fmt.Sprintf("UpgradeRangeEvent: PlayerID=%s", e.PlayerID)
}

func (e *UpgradeRangeEvent) Register(r *registry.Registry) {
	r.Event.Register(e)
}

func (e UpgradeRangeEvent) Apply(state game.GameState) game.GameState {
	next := state.Copy()
	next.Players[e.PlayerID].Range += 1
	return next
}
