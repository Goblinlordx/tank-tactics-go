package registry

import (
	"fmt"
	"reflect"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	protov2 "google.golang.org/protobuf/proto"
)

type Registry struct {
	registered map[string]bool
	Command    CommandRegistry
	Event      EventRegistry
	EventTypes map[string]reflect.Type
	CommandTypes map[string]reflect.Type
}

type Regiserable interface {
	Named
	Register(*Registry)
	ProtoMessage() protov2.Message
}

func NewRegistry() *Registry {
	cr := CommandRegistry{make(map[string]NamedSerializableCommand)}
	er := EventRegistry{make(map[string]game.Event)}
	et := make(map[string]reflect.Type)
	ct := make(map[string]reflect.Type)
	return &Registry{
		Command:    cr,
		Event:      er,
		EventTypes: et,
		CommandTypes: ct,
	}
}

func (r *Registry) Add(t Regiserable) {
	if _, ok := r.registered[t.Name()]; ok {
		return
	}
	r.registered = make(map[string]bool)
	t.Register(r)
	if t.ProtoMessage() != nil {
		if _, ok := t.(game.Event); ok {
			r.EventTypes[t.Name()] = reflect.TypeOf(t.ProtoMessage()).Elem()
		} else if _, ok := t.(game.Command); ok {
			r.CommandTypes[t.Name()] = reflect.TypeOf(t.ProtoMessage()).Elem()
		}
	}
}

func (r *Registry) BoxEvent(e game.Event) ([]byte, error) {
	if _, ok := r.Event.Get(e.Name()); !ok {
		return nil, fmt.Errorf("unregistered event type: %s", e.Name())
	}

	payload, err := protov2.Marshal(e.ToProto())
	if err != nil {
		return nil, err
	}

	return payload, nil
}

func (r *Registry) UnboxCommand(name string, payload []byte) (game.Command, error) {
	t, ok := r.Command.Get(name)
	if !ok {
		return nil, fmt.Errorf("unregistered command type: %s", name)
	}

	protoType, ok := r.CommandTypes[name]
	if !ok {
		return nil, fmt.Errorf("unregistered command type: %s", name)
	}
	protoMessage := reflect.New(protoType).Interface().(protov2.Message)

	err := protov2.Unmarshal(payload, protoMessage)
	if err != nil {
		return nil, err
	}

	value := reflect.New(reflect.TypeOf(t)).Interface().(game.Command)
	value.FromProto(protoMessage)
	return value, nil
}

func (r *Registry) BoxCommand(cmd game.Command) ([]byte, error) {
	if _, ok := r.Command.Get(cmd.Name()); !ok {
		return nil, fmt.Errorf("unregistered command type: %s", cmd.Name())
	}

	payload, err := protov2.Marshal(cmd.ToProto())
	if err != nil {
		return nil, err
	}

	return payload, nil
}

func (r *Registry) UnboxEvent(name string, payload []byte) (game.Event, error) {
	t, ok := r.Event.Get(name)
	if !ok {
		return nil, fmt.Errorf("unregistered event type: %s", name)
	}

	protoType, ok := r.EventTypes[name]
	if !ok {
		return nil, fmt.Errorf("unregistered event type: %s", name)
	}
	protoMessage := reflect.New(protoType).Interface().(protov2.Message)

	err := protov2.Unmarshal(payload, protoMessage)
	if err != nil {
		return nil, err
	}

	value := reflect.New(reflect.TypeOf(t)).Interface().(game.Event)
	value.FromProto(protoMessage)
	return value, nil
}



func (r *Registry) String() string {
	return "Registry:\n\n" + "-commands:\n" + r.Command.String() + "\n\n-events:\n" + r.Event.String()
}
