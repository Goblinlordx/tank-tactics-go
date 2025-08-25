package registry

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type Registry struct {
	registered map[string]bool
	Command    CommandRegistry
	Event      EventRegistry
}

type Regiserable interface {
	Named
	Register(*Registry)
}

func NewRegistry() *Registry {
	cr := CommandRegistry{make(map[string]NamedSerializableCommand)}
	er := EventRegistry{make(map[string]game.Event)}
	return &Registry{
		Command: cr,
		Event:   er,
	}
}

func (r *Registry) Add(t Regiserable) {
	if _, ok := r.registered[t.Name()]; ok {
		return
	}
	r.registered = make(map[string]bool)
	t.Register(r)
}

func (r *Registry) BoxEvent(e game.Event) (Container, error) {
	if _, ok := r.Event.Get(e.Name()); !ok {
		return Container{}, fmt.Errorf("unregistered event type: %s", e.Name())
	}

	payload, err := json.Marshal(e)
	if err != nil {
		return Container{}, err
	}

	return Container{e.Name(), payload}, nil
}

func (r *Registry) UnboxCommand(c Container) (game.Command, error) {
	t, ok := r.Command.Get(c.Name)
	if !ok {
		return nil, fmt.Errorf("unregistered event type: %s", c.Name)
	}
	v := reflect.New(reflect.TypeOf(t)).Interface()
	err := json.Unmarshal(c.Payload, v)
	if err != nil {
		return nil, err
	}
	value := reflect.ValueOf(v).Elem().Interface()
	return value.(game.Command), nil
}

func (r *Registry) UnboxEvent(c Container) (game.Event, error) {
	t, ok := r.Event.Get(c.Name)
	if !ok {
		return nil, fmt.Errorf("unregistered event type: %s", c.Name)
	}
	v := reflect.New(reflect.TypeOf(t)).Interface()
	err := json.Unmarshal(c.Payload, v)
	if err != nil {
		return nil, err
	}
	value := reflect.ValueOf(v).Elem().Interface()
	return value.(game.Event), nil
}

func (r *Registry) BoxEventLog(el []game.Event) ([]Container, error) {
	containers := make([]Container, len(el))
	for i, e := range el {
		c, err := r.BoxEvent(e)
		if err != nil {
			return nil, err
		}
		containers[i] = c
	}
	return containers, nil
}

func (r *Registry) UnboxEventLog(cl []Container) ([]game.Event, error) {
	events := make([]game.Event, len(cl))
	for i, c := range cl {
		e, err := r.UnboxEvent(c)
		if err != nil {
			return nil, err
		}
		events[i] = e
	}
	return events, nil
}

func (r *Registry) String() string {
	return "Registry:\n\n" + "-commands:\n" + r.Command.String() + "\n\n-events:\n" + r.Event.String()
}
