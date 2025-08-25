package main

import (
	"encoding/json"

	"github.com/gemini-cli/tank-tactics-go/pkg/app"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/engine/registry"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

var exec = game.Executor{Context: game.NewGameContext()}
var reg = app.NewAppRegistry()

func HandleCommand(input []byte) error {
	var ct registry.Container
	err := json.Unmarshal(input, &ct)
	if err != nil {
		return err
	}
	cmd, err := reg.UnboxCommand(ct)
	if err != nil {
		return err
	}
	err = exec.Execute(cmd)
	if err != nil {
		return err
	}

	return nil
}

func main() {}
