package registry

import (
	"slices"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/serialize"
)

type Named interface {
	Name() string
}

type NamedSerializableCommand interface {
	Named
	serialize.Serializable[NamedSerializableCommand]
	game.Command
}

type CommandRegistry struct {
	commands map[string]NamedSerializableCommand
}

func (r *CommandRegistry) Register(c NamedSerializableCommand) {
	r.commands[c.Name()] = c
}

func (r *CommandRegistry) String() string {
	names := make([]string, len(r.commands))
	i := 0
	for _, c := range r.commands {
		names[i] = c.Name()
		i++
	}
	slices.Sort(names)
	s := ""
	for _, n := range names {
		s += n + "\n"
	}
	return s
}
