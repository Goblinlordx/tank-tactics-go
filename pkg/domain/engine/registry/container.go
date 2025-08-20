package registry

import (
	"encoding/json"
	"fmt"
)

type Container struct {
	Name    string          `json:"name"`
	Payload json.RawMessage `json:"payload"`
}

func (r *Registry[T, U]) DeserializeCommnad(c []byte) (NamedSerializableCommand[T, U], error) {
	var container Container
	err := json.Unmarshal(c, &container)
	if err != nil {
		return nil, err
	}
	endec, ok := r.Command.Get(container.Name)
	if !ok {
		return nil, fmt.Errorf("invalid command type: %s", container.Name)
	}

	res, err := endec.Deserialize(container.Payload)
	return res, err
}

func (r *Registry[T, U]) BoxEvent(e NamedSerializableEvent[U]) (Container, error) {
	_, ok := r.Event.Get(e.Name())
	if !ok {
		return Container{}, fmt.Errorf("invalid command type: %s", e.Name())
	}

	payload, err := e.Serialize()
	if err != nil {
		return Container{}, err
	}

	return Container{
		Name:    e.Name(),
		Payload: payload,
	}, nil
}

func (r *Registry[T, U]) BoxEventLog(el []NamedSerializableEvent[U]) ([]Container, error) {
	cl := make([]Container, len(el))
	for _, e := range el {
		switch nse := e.(type) {
		case NamedSerializableEvent[U]:
			boxed, err := r.BoxEvent(nse)
			if err != nil {
				return nil, err
			}
			cl = append(cl, boxed)
		default:
			return nil, fmt.Errorf("invalid event type: %T", e)
		}
	}

	return cl, nil
}
