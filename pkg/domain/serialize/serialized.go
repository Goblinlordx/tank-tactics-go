package serialize

type Container struct {
	Name string `json:"name"`
	Data []byte `json:"items"`
}
