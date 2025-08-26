package command

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	protov2 "google.golang.org/protobuf/proto"
)

type GameCommands struct{}

func (GameCommands) Name() string {
	return "GameCommands"
}

func (GameCommands) ProtoMessage() protov2.Message {
	return nil
}

func (c GameCommands) Register(r *registry.Registry) {
	r.Add(&InitializeCommand{})
	r.Add(&TriggerRoundCommand{})
}