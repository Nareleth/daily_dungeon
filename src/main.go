package main

import (
    "time"
    "github.com/Nareleth/kyanbasu"
)


// Conf
const (
    // FPS
    FPS     = 30

    // Map Size
    MapSize = 30

    // Resolution
    ResW    = 20
    ResH    = 20
)


func main() {
    // Initialize term control
    t := kyanbasu.NewTerm()
    defer t.CloseTerm()

    // Initialize screen rendering
    s := kyanbasu.NewScreen(t)

    // Initialize new game state
    game := NewGame()

    // Handle reading key input
    go readInput(t, game.Player)


    // Game Loop
    for {
        // Update Entitity state
        //game.World.UpdateMovement()
        game.Simulate()

        // Render game
        game.Render(s)

        // Set FPS
        time.Sleep(time.Second / time.Duration(game.Config.FPS))
    }
}
