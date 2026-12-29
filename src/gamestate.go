package main

// The gamestate is the top level struct that owns all major game components.
// A new game will run on a new state.
// Gamestate holds game data as well as game presentation.
// Additionally, a gamestate coordinates game logic rather than directly changing it.

// -- Structs --
// Game State
type Gamestate struct {
    World       *World
    Player      *Entity
    // entities
    // effects

    Config      Config
    // mode
    Cam         *Camera
    // log
    // seed

}


// -- Functions --

// Initialize a new gamestate
func NewGame() *Gamestate {
    config := ResetConfig()
    world := NewWorld(config.MapSize)

    return &Gamestate {
        World:  world,
        Player: world.NewEntity(e_Player, 10, 10),
        Config: config,
        Cam:    NewCamera(0, 0, config.ResolutionW, config.ResolutionH),
    }
}
