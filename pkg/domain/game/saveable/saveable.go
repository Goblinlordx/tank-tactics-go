package saveable

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	game "github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	game_event "github.com/gemini-cli/tank-tactics-go/pkg/domain/game/event"
	player_event "github.com/gemini-cli/tank-tactics-go/pkg/domain/player/event"
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

type Savable struct {
	FramedData *pb.FramedData
}

func NewSavable(r *registry.Registry, eventLog game.EventLog) *Savable {
	protoEventLog := &pb.EventLog{}
	for _, e := range eventLog {
		switch e.Name() {
		case "InitializeEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_GameInitialized{GameInitialized: e.ToProto().(*pb.GameInitializedEvent)}})
		case "APGeneratedEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_ApGenerated{ApGenerated: e.ToProto().(*pb.ApGeneratedEvent)}})
		case "DrawEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_Draw{Draw: e.ToProto().(*pb.DrawEvent)}})
		case "RoundEndEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_RoundEnd{RoundEnd: e.ToProto().(*pb.RoundEndEvent)}})
		case "TallyGhostAssistEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_TallyGhostAssist{TallyGhostAssist: e.ToProto().(*pb.TallyGhostAssistEvent)}})
		case "TallyGhostHauntEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_TallyGhostHaunt{TallyGhostHaunt: e.ToProto().(*pb.TallyGhostHauntEvent)}})
		case "VictoryEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_Victory{Victory: e.ToProto().(*pb.VictoryEvent)}})
		case "AddHeartEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_AddHeart{AddHeart: e.ToProto().(*pb.AddHeartEvent)}})
		case "GhostAssistVoteEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_GhostAssistVoteEvent{GhostAssistVoteEvent: e.ToProto().(*pb.GhostAssistVoteEvent)}})
		case "GhostHauntVoteEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_GhostHauntVoteEvent{GhostHauntVoteEvent: e.ToProto().(*pb.GhostHauntVoteEvent)}})
		case "GiftAPEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_GiftApEvent{GiftApEvent: e.ToProto().(*pb.GiftApEvent)}})
		case "GiftHealthEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_GiftHealthEvent{GiftHealthEvent: e.ToProto().(*pb.GiftHealthEvent)}})
		case "MoveEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_MoveEvent{MoveEvent: e.ToProto().(*pb.MoveEvent)}})
		case "PlayerDiedEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_PlayerDied{PlayerDied: e.ToProto().(*pb.PlayerDiedEvent)}})
		case "ShootEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_ShootEvent{ShootEvent: e.ToProto().(*pb.ShootEvent)}})
		case "UpgradeRangeEvent":
			protoEventLog.Events = append(protoEventLog.Events, &pb.Event{Event: &pb.Event_UpgradeRangeEvent{UpgradeRangeEvent: e.ToProto().(*pb.UpgradeRangeEvent)}})
		default:
			panic(fmt.Sprintf("unknown event type: %s", e.Name()))
		}
	}

	data, err := proto.Marshal(protoEventLog)
	if err != nil {
		panic(err)
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		panic(err)
	}

	hasher := sha256.New()
	hasher.Write(salt)
	hasher.Write(data)
	hash := hasher.Sum(nil)

	return &Savable{
		FramedData: &pb.FramedData{
			Version: 0,
			Salt:    salt,
			Hash:    hash,
			Data:    data,
		},
	}
}

func (s *Savable) GetEventLog(r *registry.Registry) (game.EventLog, error) {
	if s.FramedData.Version != 0 {
		return nil, fmt.Errorf("unsupported framed data version: %d", s.FramedData.Version)
	}

	hasher := sha256.New()
	hasher.Write(s.FramedData.Salt)
	hasher.Write(s.FramedData.Data)
	recalculatedHash := hasher.Sum(nil)

	if fmt.Sprintf("%x", recalculatedHash) != fmt.Sprintf("%x", s.FramedData.Hash) {
		return nil, fmt.Errorf("data integrity check failed")
	}

	protoEventLog := &pb.EventLog{}
	err := proto.Unmarshal(s.FramedData.Data, protoEventLog)
	if err != nil {
		return nil, err
	}

	unboxedEventLog := make([]game.Event, len(protoEventLog.Events))
	for i, event := range protoEventLog.Events {
		var actualEvent game.Event
		var protoMessage proto.Message
		switch x := event.Event.(type) {
		case *pb.Event_GameInitialized:
			actualEvent = &game_event.InitializeEvent{}
			protoMessage = x.GameInitialized
		case *pb.Event_ApGenerated:
			actualEvent = &game_event.APGeneratedEvent{}
			protoMessage = x.ApGenerated
		case *pb.Event_Draw:
			actualEvent = &game_event.DrawEvent{}
			protoMessage = x.Draw
		case *pb.Event_RoundEnd:
			actualEvent = &game_event.RoundEndEvent{}
			protoMessage = x.RoundEnd
		case *pb.Event_TallyGhostAssist:
			actualEvent = &game_event.TallyGhostAssistEvent{}
			protoMessage = x.TallyGhostAssist
		case *pb.Event_TallyGhostHaunt:
			actualEvent = &game_event.TallyGhostHauntEvent{}
			protoMessage = x.TallyGhostHaunt
		case *pb.Event_Victory:
			actualEvent = &game_event.VictoryEvent{}
			protoMessage = x.Victory
		case *pb.Event_AddHeart:
			actualEvent = &player_event.AddHeartEvent{}
			protoMessage = x.AddHeart
		case *pb.Event_GhostAssistVoteEvent:
			actualEvent = &player_event.GhostAssistVoteEvent{}
			protoMessage = x.GhostAssistVoteEvent
		case *pb.Event_GhostHauntVoteEvent:
			actualEvent = &player_event.GhostHauntVoteEvent{}
			protoMessage = x.GhostHauntVoteEvent
		case *pb.Event_GiftApEvent:
			actualEvent = &player_event.GiftAPEvent{}
			protoMessage = x.GiftApEvent
		case *pb.Event_GiftHealthEvent:
			actualEvent = &player_event.GiftHealthEvent{}
			protoMessage = x.GiftHealthEvent
		case *pb.Event_MoveEvent:
			actualEvent = &player_event.MoveEvent{}
			protoMessage = x.MoveEvent
		case *pb.Event_PlayerDied:
			actualEvent = &player_event.PlayerDiedEvent{}
			protoMessage = x.PlayerDied
		case *pb.Event_ShootEvent:
			actualEvent = &player_event.ShootEvent{}
			protoMessage = x.ShootEvent
		case *pb.Event_UpgradeRangeEvent:
			actualEvent = &player_event.UpgradeRangeEvent{}
			protoMessage = x.UpgradeRangeEvent
		default:
			return nil, fmt.Errorf("unknown event type: %T", x)
		}
		actualEvent.FromProto(protoMessage)
		unboxedEventLog[i] = actualEvent
	}

	return unboxedEventLog, nil
}