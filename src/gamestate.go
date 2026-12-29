package main

// The gamestate is the top level struct that owns all major game components.
// A new game will run on a new state.
// Gamestate holds game data as well as game presentation.
// Additionally, a gamestate coordinates game logic rather than directly changing it.

// -- Structs --

// Game State
type Gamestate struct {
    // world
    World   *World
    // player
    // entities
    // effects

    // mode
    // camera
    Cam  Camera
    // log
    // seed

}


// -- Functions --

// Initialize a new gamestate
func NewGame() *Gamestate {
    // Initialize gamestate components
    world   := NewWorld(MapSize)
    camera  := NewCamera(0, 0, 0, 0)


    return &Gamestate {
        World:  world,
        Cam:    camera,
    }
}
