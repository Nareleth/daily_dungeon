package main

import (
    "time"
    "github.com/Nareleth/kyanbasu"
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
        game.Simulate()

        // Render game
        game.Render(s)

        // Set FPS
        time.Sleep(time.Second / time.Duration(game.Config.FPS))
    }
}
