package main


// The world holds the map, tiles, and entities that simulate the entire game.

// The world holds everything that exists in the game.
type World struct {
    Size        int
    Entities    []*Entity
    Map         [][]Tile
}


// Initialize a new world
func NewWorld(size int) *World{
    // Initializes the world
    w := &World{
        Size:       size,
        Entities:   make([]*Entity, 0),
        Map:        make([][]Tile, size),
    }

    // Generates the world map
    w.GenerateMap()

    // Returns the world
    return w
}


// ---- World Systems ----

// Move entities
func (w *World) UpdateMovement() {
    // loop through all entities
    for _, e := range w.Entities {
        // New position
        ex := e.X + e.VX
        ey := e.Y + e.VY

        e.SetPosition(ex, ey)    
        e.SetVelocity(0, 0)
    }
}
