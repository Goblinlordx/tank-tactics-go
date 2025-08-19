# Game Proposal: Tank Tactics

## 1. Overview

Tank Tactics is a turn-based, multiplayer strategy game of survival and resource management. Players control a single tank on a grid-based map, spending Action Points (AP) to move, attack, and upgrade. The goal is to be the last tank standing by strategically eliminating opponents while managing health and resources. The game is designed to be played over days or weeks, with AP being distributed periodically.

## 2. Core Gameplay

### 2.1. Objective

Survive to the end. The game concludes when a clear 1st, 2nd, and 3rd place can be determined from the remaining players.

### 2.2. Game Start

All players begin with:
- 3 Hearts (Health)
- 0 Action Points (AP)
- A starting range of 2 squares
- A random, unoccupied position on the game board.

### 2.3. Action Points (AP)

AP is the primary resource for performing actions.
- **Distribution:** Every 24 hours on a work day, each living player receives 1 AP.
- **Secrecy:** A player's AP total is secret from other players.

### 2.4. Player Actions

At any time, a player can spend AP to perform one of the following actions:

| Action | AP Cost | Description |
| :--- | :--- | :--- |
| **Move** | 1 AP | Move to an adjacent, unoccupied square (horizontally or vertically). |
| **Shoot** | 1 AP | Target a player within range. The target loses 1 heart. |
| **Add Heart** | 3 AP | Increase your own health by 1 heart. |
| **Upgrade Range**| 3 AP | Increase your shooting and interaction range by 1. |

## 3. Combat and Elimination

- **Death:** A player with 0 hearts is considered dead.
- **Kill Bonus:** The player who deals the final point of damage (the "killer") immediately receives all of the dead player's remaining AP.
- **Dead Players:** Dead players remain on the board as wreckage and cannot perform actions.
- **Revival:** A dead player can be revived if another player gifts them a heart. A revived player returns to the game with 1 heart and 0 AP.

## 4. Interaction

- **Gifting:** Players can send gifts of Hearts or Action Points to any other player (living or dead) who is within their current range. This is the mechanism for reviving dead players.

## 5. Optional Rules (Future Implementation)

- **Haunted:** Dead players form a jury. Each day they vote, and the player with the most votes is "haunted" and receives no AP for that day.
- **Ghost Assist:** The jury can vote to help a player. A player receiving 3+ jury votes gets an extra AP.
- **Health Spawn:** Once a day, a heart spawns on a random square. The first player to move onto that square gains an extra heart.
