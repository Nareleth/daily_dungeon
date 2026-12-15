package main


// A string type for the kind of entities that can be spawned
type EntityType string

const (
    e_Player EntityType = "Player"
)


// An entity represents an acting thing in the game.
// Entites have stats and generic functions that all entities utilize.
type Entity struct {
    Id          string
    Glyph       Glyph
    X, Y        int
    VX, VY      int
}


// Set the position of an entity
func (e *Entity) SetPosition(x, y int) {
    e.X = x
    e.Y = y
}


// Set the velocity of an entity
func (e *Entity) SetVelocity(dx, dy int) {
    e.VX = dx
    e.VY = dy
}


// Use the parent world to add a new entity.
func (w *World)NewEntity(ent EntityType, x, y int) *Entity{
    id := string(ent)
    var glyph Glyph

    switch ent {
        case e_Player:
            glyph = glyph_player

        default:
            glyph = glyph_none
    }

    e := &Entity{
        Id:     id,
        Glyph:  glyph,
        X:      x,
        Y:      y,
        VX:     0,
        VY:     0,
    }

    w.Entities = append(w.Entities, e)
    return e
}



