package registry

import "encoding/json"

type Container struct {
	Name    string          `json:"name"`
	Payload json.RawMessage `json:"payload"`
}
