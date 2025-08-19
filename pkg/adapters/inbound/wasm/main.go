//go:build wasm && js

package wasm

import (
	"encoding/json"
	"fmt"
	"log"
	"syscall/js"

	"github.com/gemini-cli/tank-tactics-go/pkg/application"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/action"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

var ( 
	gameContext *game.GameContext
	dispatcher  *application.Dispatcher
)

func main() {
	c := make(chan struct{}, 0)

	// Initialize the game engine
	gameContext = game.NewGameContext()
	dispatcher = application.NewDispatcher(gameContext)

	// Expose functions to JavaScript
	js.Global().Set("initGame", js.FuncOf(initGame))
	js.Global().Set("dispatchCommand", js.FuncOf(dispatchCommand))
	js.Global().Set("getGameState", js.FuncOf(getGameState))

	log.Println("Go WASM game engine initialized.")
	<-c
}

// initGame initializes a new game.
func initGame(this js.Value, args []js.Value) interface{} {
	playerIDs := []string{"Alice", "Bob"}
	boardWidth := 10
	boardHeight := 10

	// Optional: get playerIDs, boardWidth, boardHeight from args if needed

	cmd := action.InitializeGameCommand{
		PlayerIDs:   playerIDs,
		BoardWidth:  boardWidth,
		BoardHeight: boardHeight,
	}

	if err := dispatcher.Dispatch(cmd); err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("Failed to initialize game: %v", err)}
	}

	return map[string]interface{}{"success": true}
}

// dispatchCommand dispatches a command to the game engine.
// args[0] should be the command type string (e.g., "MoveCommand")
// args[1] should be the command data as a JSON string
func dispatchCommand(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 {
		return map[string]interface{}{"error": "Expected command type and data"}
	}

	cmdType := args[0].String()
	cmdDataJSON := args[1].String()

	var cmd interface{}
	switch cmdType {
	case "MoveCommand":
		var moveCmd action.MoveCommand
		if err := json.Unmarshal([]byte(cmdDataJSON), &moveCmd); err != nil {
			return map[string]interface{}{"error": fmt.Sprintf("Failed to unmarshal MoveCommand: %v", err)}
		}
		cmd = moveCmd
	// Add other command types here
	default:
		return map[string]interface{}{"error": fmt.Sprintf("Unknown command type: %s", cmdType)}
	}

	if err := dispatcher.Dispatch(cmd); err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("Failed to dispatch command: %v", err)}
	}

	return map[string]interface{}{"success": true}
}

// getGameState returns the current game state as a JSON string.
func getGameState(this js.Value, args []js.Value) interface{} {
	stateJSON, err := json.Marshal(gameContext.GameState)
	if err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("Failed to marshal game state: %v", err)}
	}
	return string(stateJSON)
}
