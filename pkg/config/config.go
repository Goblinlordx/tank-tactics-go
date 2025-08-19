package config

// GameConfig holds the configuration settings for a game.
type GameConfig struct {
	GhostAssistEnabled bool `json:"ghost_assist_enabled"`
	GhostHauntEnabled  bool `json:"ghost_haunt_enabled"`
}

// Copy creates a deep copy of the GameConfig.
func (c GameConfig) Copy() GameConfig {
	return GameConfig{
		GhostAssistEnabled: c.GhostAssistEnabled,
		GhostHauntEnabled:  c.GhostHauntEnabled,
	}
}
