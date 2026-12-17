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

    // Initialize a new world
    world := NewWorld(MapSize)

    // Generate the Map
    world.GenerateMap()

    // Initialize the player
    player := world.NewEntity(e_Player, 10, 10)

    // Handle reading key input
    //go func() { for { t.ReadKey() } }()
    go readInput(t, player)

    // Clear screen
    //t.Clear()

    // Game Loop
    for {
    
        // Update Entitity state
        world.UpdateMovement()

        // Render Layers
        renderMap(s, world)
        renderEntities(s, world)

        // Flush all rendering instructions
        s.Flush()

        // Set FPS
        time.Sleep(time.Second / time.Duration(FPS))
    }
}
