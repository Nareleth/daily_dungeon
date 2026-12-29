package main

import (
    "time"
    "github.com/Nareleth/kyanbasu"
)


// Conf
const (
    FPS = 30
    MapSize = 20
)


func main() {
    // Initialize term control
    t := kyanbasu.NewTerm()
    defer t.CloseTerm()

    // Initialize screen rendering
    s := kyanbasu.NewScreen(t)


    // Initialize new game state
    game := NewGame()

    // Initialize the player
    player := game.World.NewEntity(e_Player, 10, 10)

    // Handle reading key input
    //go func() { for { t.ReadKey() } }()
    go readInput(t, player)


    // Game Loop
    for {
        // Update Entitity state
        game.World.UpdateMovement()

        // Render game
        game.Render(s)

        // Set FPS
        time.Sleep(time.Second / time.Duration(FPS))
    }
}
