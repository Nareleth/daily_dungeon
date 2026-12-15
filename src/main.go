package main

import (
    "time"
    "github.com/Nareleth/kyanbasu"
)


// Conf
const (
    FPS = 30
)


func main() {
    // Initialize term control
    t := kyanbasu.NewTerm()
    defer t.CloseTerm()

    // Initialize screen rendering
    s := kyanbasu.NewScreen(t)

    // Initialize a new world
    world := NewWorld()

    // Initialize the player
    player := world.NewEntity(e_Player, 10, 10)

    // Handle reading key input
    //go func() { for { t.ReadKey() } }()
    go readInput(t, player)

    // Game Loop
    for {
        // Clear screen
        t.Clear()
    
        // Update Entitity state
        world.UpdateMovement()

        // Test
        t.WriteString("Hello World!")

        // Render Layers
        renderEntities(s, world)

        // Flush all writing
        //t.Flush()
        s.Flush()

        // Set FPS
        time.Sleep(time.Second / FPS )
    }
}
