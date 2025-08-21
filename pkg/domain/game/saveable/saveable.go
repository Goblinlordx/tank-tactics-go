package saveable

import (
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type Savable struct {
	EventLog []registry.Container `json:"eventLog"`
}

func NewSavable(r *registry.Registry, eventLog game.EventLog) *Savable {
	boxedEventLog, err := r.BoxEventLog(eventLog)
	if err != nil {
		panic(err)
	}

	return &Savable{
		EventLog: boxedEventLog,
	}
}

func (s *Savable) GetEventLog(r *registry.Registry) (game.EventLog, error) {
	unboxedEventLog, err := r.UnboxEventLog(s.EventLog)
	if err != nil {
		return game.EventLog{}, err
	}

	return unboxedEventLog, nil
}
