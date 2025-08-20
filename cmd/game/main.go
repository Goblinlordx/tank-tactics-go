package main

import (
	"log"

	"github.com/gemini-cli/tank-tactics-go/pkg/app"
	"github.com/gemini-cli/tank-tactics-go/pkg/domain/game"
)

func main() {
	r := app.NewAppRegistry()
	log.Println(r)
	// fmt.Println("Starting Tank Tactics CLI Demo")

	// // 1. Initialize Game
	// ctx := game.NewGameContext()
	// dispatcher := application.NewDispatcher(ctx)

	// playerIDs := []string{"Alice", "Bob", "Charlie"}
	// initCmd := action.InitializeGameCommand{
	// 	PlayerIDs:   playerIDs,
	// 	BoardWidth:  10,
	// 	BoardHeight: 10,
	// }

	// log.Printf("Dispatching InitializeGameCommand: %+v", initCmd)
	// if err := dispatcher.Dispatch(initCmd); err != nil {
	// 	log.Fatalf("Failed to initialize game: %v", err)
	// }
	// fmt.Println("Game Initialized.")
	// printGameState(ctx.GameState)

	// // 2. Move a player
	// fmt.Println("\n--- Moving Alice ---")
	// // Ensure Alice has AP
	// ctx.GameState.Players["Alice"].AP = 1
	// moveCmd := action.MoveCommand{PlayerID: "Alice", TargetCoordinate: common.Coordinate{X: 0, Y: 1}}
	// log.Printf("Dispatching MoveCommand: %+v", moveCmd)
	// if err := dispatcher.Dispatch(moveCmd); err != nil {
	// 	log.Fatalf("Failed to move Alice: %v", err)
	// }
	// fmt.Println("Alice moved.")
	// printGameState(ctx.GameState)

	// // 3. Alice shoots Bob
	// fmt.Println("\n--- Alice shoots Bob ---")
	// // Ensure Alice has AP
	// ctx.GameState.Players["Alice"].AP = 1
	// // Ensure Alice is in range of Bob
	// ctx.GameState.Players["Alice"].Position = common.Coordinate{X: 0, Y: 0}
	// ctx.GameState.Players["Bob"].Position = common.Coordinate{X: 0, Y: 1}
	// shootCmd := action.ShootCommand{PlayerID: "Alice", TargetPlayerID: "Bob"}
	// log.Printf("Dispatching ShootCommand: %+v", shootCmd)
	// if err := dispatcher.Dispatch(shootCmd); err != nil {
	// 	log.Fatalf("Failed for Alice to shoot Bob: %v", err)
	// }
	// fmt.Println("Alice shot Bob.")
	// printGameState(ctx.GameState)

	// // 4. Bob adds a heart
	// fmt.Println("\n--- Bob adds a heart ---")
	// // Ensure Bob has AP
	// ctx.GameState.Players["Bob"].AP = 3
	// addHeartCmd := action.AddHeartCommand{PlayerID: "Bob"}
	// log.Printf("Dispatching AddHeartCommand: %+v", addHeartCmd)
	// if err := dispatcher.Dispatch(addHeartCmd); err != nil {
	// 	log.Fatalf("Failed for Bob to add heart: %v", err)
	// }
	// fmt.Println("Bob added a heart.")
	// printGameState(ctx.GameState)

	// // 5. Trigger a new round
	// fmt.Println("\n--- Triggering a new round ---")
	// triggerRoundCmd := action.TriggerRoundCommand{CurrentTime: time.Now()}
	// log.Printf("Dispatching TriggerRoundCommand: %+v", triggerRoundCmd)
	// if err := dispatcher.Dispatch(triggerRoundCmd); err != nil {
	// 	log.Fatalf("Failed to trigger round: %v", err)
	// }
	// fmt.Println("New round triggered.")
	// printGameState(ctx.GameState)

	// fmt.Println("\n--- Final Game State ---")
	// printGameState(ctx.GameState)

	// fmt.Println("\n--- Event Log --- ")
	// for i, event := range ctx.EventLog {
	// 	fmt.Printf("Event %d: %T\n", i, event)
	// }
}

func printGameState(gs *game.GameState) {
	// fmt.Println("Current Game State:")
	// fmt.Printf("  Board: %dx%d\n", gs.Board.Width, gs.Board.Height)
	// if gs.Board.SpawnedHeartCoordinate != nil {
	// 	fmt.Printf("  Spawned Heart at: %+v\n", *gs.Board.SpawnedHeartCoordinate)
	// }
	// fmt.Println("  Players:")
	// for id, p := range gs.Players {
	// 	fmt.Printf("    ID: %s, Health: %d, AP: %d, Range: %d, Pos: %+v, Alive: %t\n",
	// 		id, p.Health, p.AP, p.Range, p.Position, p.IsAlive)
	// }
}
