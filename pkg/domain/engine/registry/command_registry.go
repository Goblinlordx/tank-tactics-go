package registry

import (
	"slices"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

type Named interface {
	Name() string
}

type NamedSerializableCommand interface {
	Named
	game.Command
}

type CommandRegistry struct {
	commands map[string]NamedSerializableCommand
}

func (r *CommandRegistry) Register(c NamedSerializableCommand) {
	r.commands[c.Name()] = c
}

func (r *CommandRegistry) Get(name string) (game.Command, bool) {
	v, ok := r.commands[name]
	return v, ok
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
