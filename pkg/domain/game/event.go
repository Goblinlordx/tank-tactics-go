package game

import "google.golang.org/protobuf/proto"

type Event interface {
	Name() string
	Apply(GameState) GameState
	ToProto() proto.Message
	FromProto(proto.Message)
}
