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


    // Initialize a new world
    world := NewWorld()

    // Initialize the player
    world.NewEntity("Player", 10, 10)

    // Handle reading key input
    go func() { for { t.ReadKey() } }()

    // Game Loop
    for {
        // Clear screen
        t.Clear()
    

        // Test
        t.WriteString("Hello World!")

        // Render Layers
        renderEntities(t, world)

        // Flush all writing
        t.Flush()

        // Set FPS
        time.Sleep(time.Second / FPS )
    }
}
