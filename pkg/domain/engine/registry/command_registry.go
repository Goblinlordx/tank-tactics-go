package registry

import (
	"slices"

	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/serialize"
)

type Named interface {
	Name() string
}

type NamedSerializableCommand[Ctx any, State any] interface {
	Named
	serialize.Serializable[NamedSerializableCommand[Ctx, State]]
	engine.Command[Ctx, State]
}

type CommandRegistry[Deps any, State any] struct {
	commands map[string]NamedSerializableCommand[Deps, State]
}

func (r *CommandRegistry[T, U]) Register(c NamedSerializableCommand[T, U]) {
	r.commands[c.Name()] = c
}

func (r *CommandRegistry[T, U]) Get(name string) (NamedSerializableCommand[T, U], bool) {
	v, ok := r.commands[name]
	return v, ok
}

func (r *CommandRegistry[T, U]) String() string {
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
