package serialize

import "encoding/json"

type Serializable[T any] interface {
	Serialize() (json.RawMessage, error)
	Deserialize(json.RawMessage) (T, error)
}

type Named interface {
	Name() string
}
