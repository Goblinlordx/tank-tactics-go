package config

import (
	pb "github.com/gemini-cli/tank-tactics-go/proto"
	"google.golang.org/protobuf/proto"
)

// GameConfig holds the configuration settings for a game.
type GameConfig struct {
	GhostAssistEnabled bool `json:"ghost_assist_enabled"`
	GhostHauntEnabled  bool `json:"ghost_haunt_enabled"`
}

func (c *GameConfig) FromProto(m proto.Message) {
	protoConfig := m.(*pb.GameConfig)
	c.GhostAssistEnabled = protoConfig.GhostAssistEnabled
	c.GhostHauntEnabled = protoConfig.GhostHauntEnabled
}

func (c GameConfig) ToProto() proto.Message {
	return &pb.GameConfig{
		GhostAssistEnabled: c.GhostAssistEnabled,
		GhostHauntEnabled:  c.GhostHauntEnabled,
	}
}

// Copy creates a deep copy of the GameConfig.
func (c GameConfig) Copy() GameConfig {
	return GameConfig{
		GhostAssistEnabled: c.GhostAssistEnabled,
		GhostHauntEnabled:  c.GhostHauntEnabled,
	}
}