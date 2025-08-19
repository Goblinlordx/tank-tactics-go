# Implementation Plan

This document outlines the phased implementation plan for the Tank Tactics game engine, following a Test-Driven Development (TDD) methodology.

## Definition of Done

No task or feature is considered complete until it meets all the following criteria:

1.  **All Tests Pass:** All unit and integration tests in the suite must pass.
2.  **Vet Checks Pass:** The code must pass `go vet ./...` with no issues.
3.  **Documentation Updated:** The implementation plan (this document) must be updated to reflect the completion of the task.
4.  **Changes Committed:** All associated code and documentation changes must be committed to version control.

## Phase 1: Core Domain & Game Initialization

*Goal: Establish the architectural foundation and implement the first action: creating a game.*

- [x] **Project Scaffolding**
  - [x] Initialize Go module (`go mod init`)
  - [x] Create initial directory structure (`/pkg/application`, `/pkg/domain/*`)
- [x] **Domain Modeling (TDD)**
  - [x] `domain/board`: Define `Coordinate`, `Tile`, and `Board` structs and test their behavior.
  - [x] `domain/player`: Define `Player` struct and test its initialization.
  - [x] `domain/game`: Define `GameState`, `Event` interface, `GameContext`, and `EventLog`.
- [x] **GameConfig Integration**
  - [x] Introduce `pkg/config` with `GameConfig` struct.
  - [x] Add `Config` field to `GameContext` and `GameState`.
  - [x] Update `InitializeGameCommand` and `GameInitializedEvent` to handle `GameConfig`.
- [x] **`InitializeGame` Action (TDD)**
  - [x] `domain/action`: Create `InitializeGameCommand` struct.
  - [x] `domain/action`: Create `GameInitializedEvent` struct with an `Apply` method.
  - [x] `domain/action`: Create `HandleInitializeGameCommand` function.
  - [x] Write comprehensive tests to ensure a game is created in a valid initial state.

## Phase 2: Core Player Actions

*Goal: Implement the fundamental actions a player can take.*

- [x] **`Move` Action (TDD)**
  - [x] Implement `MoveCommand`, `PlayerMovedEvent`, and `HandleMoveCommand`.
  - [x] Add validation logic (e.g., valid coordinates, unoccupied square).
- [x] **`Shoot` Action (TDD)**
  - [x] Implement `ShootCommand`, `PlayerShotEvent`, and `HandleShootCommand`.
  - [x] Add validation logic (e.g., target in range, target is alive).
- [x] **`AddHeart` Action (TDD)**
  - [x] Implement `AddHeartCommand`, `HeartAddedEvent`, and `HandleAddHeartCommand`.
- [x] **`UpgradeRange` Action (TDD)**
  - [x] Implement `UpgradeRangeCommand`, `RangeUpgradedEvent`, and `HandleUpgradeRangeCommand`.

## Phase 3: Game Rules & State Changes

*Goal: Implement game logic that affects players and the environment.*

- [x] **AP Generation**
  - [x] Implement a mechanism to grant 1 AP to all living players periodically.
  - [x] Implement command to trigger AP generation.
- [x] **Player Death & Revival**
  - [x] Implement logic for player death when hearts reach 0.
  - [x] Implement AP transfer from the dead player to the killer.
  - [x] Implement player revival via gifting.
- [x] **Gifting**
  - [x] Implement `GiftCommand`, `GiftSentEvent`, and `HandleGiftCommand` for both AP and Hearts.

## Phase 4: Queries & Application Layer

*Goal: Build the systems for reading game data and interacting with the domain.*

- [x] **Query Models**
  - [x] Develop data structures (Read Models) optimized for client consumption.
- [x] **Query Service**
  - [x] Create functions to retrieve game state information (e.g., `GetPlayerInfo`, `GetVisibleBoard`).
- [x] **Application Dispatcher**
  - [x] Implement the `Executor` to process commands by calling their `Handle()` methods.
  - [x] Use the `main()` function in `cmd/game/main.go` as the `Dispatcher` to create and send commands to the `Executor`.
- [x] **CLI Application**
  - [x] Create a `main.go` to demonstrate game initialization, command dispatch, and state querying.

## Phase 5: Optional Rules (Future Work)

*Goal: Implement the optional rules as described in the game proposal.*

- [x] **Haunted**
  - [x] Implement `VoteCommand` and `HandleVoteCommand`.
  - [x] Add `IsHaunted` field to `Player` struct.
  - [x] Implement daily vote tallying and haunted status application.
  - [x] Update AP generation to skip haunted players.
- [x] **Ghost Assist**
  - [x] Implement `GhostAssistCommand` and `HandleGhostAssistCommand`.
  - [x] Implement `PlayerAssistedEvent`.
  - [x] Implement `CastGhostAssistVoteCommand` and `GhostAssistVoteCastEvent` to separate vote types.
- [x] **Health Spawn**
  - [x] Update `Board` struct to track spawned hearts.
  - [x] Implement `SpawnHeartCommand` and `HeartSpawnedEvent`.
  - [x] Implement `HeartCollectedEvent`.
  - [x] Modify `MoveCommand` handler to check for and collect spawned hearts.

- [x] **WASM Compilation**
  - [x] Identify WASM Requirements.
  - [x] Create `pkg/adapters/inbound/wasm/main.go`.
  - [x] Build Script.
  - [x] Simple HTML/JS Host.
  - [x] Demonstrate.
  - [x] **Note:** `wasm_exec.js` needs to be manually placed in `pkg/adapters/inbound/wasm/` from Go source (`https://raw.githubusercontent.com/golang/go/release-branch.go1.24/lib/wasm/wasm_exec.js`).