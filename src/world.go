package main


// The world holds everything that exists in the game.
type World struct {
    Entities    []Entity
}


// Initialize a new world
func NewWorld() *World{
    return &World{
        Entities: make([]Entity, 0),
    }
}

