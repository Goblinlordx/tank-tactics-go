# Architecture

This document outlines the software architecture for the Tank Tactics game engine. The design follows the principles of **Domain-Driven Design (DDD)**, **Command Query Responsibility Segregation (CQRS)**, and **Event Sourcing**.

## 1. Core Principles

- **Domain-Driven Design:** The code is structured around the game's domain (e.g., `Player`, `Board`, `Action`) rather than technical concerns. This makes the codebase easier to understand and map to business requirements.
- **CQRS:** The model for updating the game state (Commands) is separate from the model for reading the game state (Queries). This separation simplifies the logic for state changes and allows for optimized data retrieval.
- **Event Sourcing:** The current state of the game is not stored directly. Instead, we store an immutable, append-only log of all `Events` that have ever occurred. The game state is derived by replaying these events.

## 2. Architectural Flow

Below is a diagram illustrating the flow of a command through the system.

```mermaid
graph TD
    subgraph Application Layer
        A[External Client API/CLI]
    end

    subgraph Domain Layer
        A --> B{Dispatcher};
        B -- Uses --> I[Command Registry];
        I -- to deserialize/instantiate --> C[Command];
        B --> D{Executor};
        D -- Calls Handle() on --> C;
        C -- Produces --> E[Events];
        D -- Appends Events to --> F[Event Log];
        D -- Calls Apply() on Events --> G[Game State];
        G -- Updates --> H[New Game State];
        D -- Updates GameContext with --> H;
        subgraph Registries
            I[Command Registry];
            J[Event Registry];
        end
    end

    A -- Query --> K[Query Service];
    K --> L[Read Model];

    style G fill:#f9f,stroke:#333,stroke-width:2px
    style H fill:#f9f,stroke:#333,stroke-width:2px
```

### Component Descriptions

- **External Client:** An API, CLI, or other interface that interacts with the system.
- **Dispatcher (Domain Layer):** An adapter that receives generic input (e.g., from an API, CLI, or network). It uses the `CommandRegistry` to deserialize/instantiate the appropriate `Command` object from this input, and then sends this instantiated `Command` to the `Executor` for processing. The `Dispatcher` is instantiated with an `Executor` dependency. The deserialization aspect is not yet fully implemented.
- **Command (Domain Layer)::** A simple data structure representing an intent to change the game state (e.g., `MovePlayerCommand`). Commands contain the business logic for their execution in their `Handle()` method, which produces `Events`.
- **Executor (Domain Layer):** The `Executor` is a game-agnostic component responsible for processing commands. It takes a `Command`, calls its `Handle()` method to produce `Events`. It then appends these `Events` to the `Event Log`, calls each `Event`'s `Apply()` method to update the `GameState`, and finally updates the `GameState` within its `GameContext` with the new state.
- **Command Registry (Domain Layer):** A registry that maps command types to their corresponding structs, primarily used for serialization and deserialization of commands.
- **Game Context (Domain Layer):** An object passed to a `Command`'s `Handle()` method, providing access to the current `GameState` and other dependencies (like an RNG or configuration) required for command processing.
- **Event (Domain Layer):** A simple data structure representing a fact that has occurred in the past (e.g., `PlayerMoved`). Events are immutable and contain the logic to update the `GameState` in their `Apply()` method.
- **Event Log:** The source of truth. A simple, append-only list of all events that have happened.
- **Event Registry (Domain Layer):** A registry that maps event types to their corresponding structs, primarily used for serialization and deserialization of events.
- **Game State:** The in-memory representation of the game's current state (players, board, etc.). It is derived by applying all events from the Event Log.
- **Query Service / Read Model:** (Future) A separate service responsible for providing optimized views of the game state for clients to read. This could be as simple as a direct view of the `GameState` object or a more complex, denormalized data store.

## 3. Directory Structure

The project is organized into two main packages:

- `pkg/application`: The thin adapter layer for dispatching commands.
- `pkg/domain`: The core business logic, structured by domain concepts (`game`, `player`, `board`, `action`).
