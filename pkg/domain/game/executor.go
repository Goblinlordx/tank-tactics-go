package game

type Executor struct {
	Context *GameContext
}

func (e *Executor) Execute(cmd Command) error {
	events, err := cmd.Handle(*e.Context)
	if err != nil {
		return err
	}
	next := e.Context.GameState
	for _, event := range events {
		next = event.Apply(next)
	}
	e.Context.GameState = next
	eventLog := e.Context.EventLog
	eventLog = append(eventLog, events...)
	e.Context.EventLog = eventLog
	return nil
}
