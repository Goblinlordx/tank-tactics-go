package game

import "google.golang.org/protobuf/proto"

type Command interface {
	Name() string
	Handle(ctx GameContext) ([]Event, error)
	ToProto() proto.Message
	FromProto(proto.Message)
}
