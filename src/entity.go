package main

// An entity represents an acting thing in the game.
// Entites have stats and generic functions that all entities utilize.
type Entity struct {
    Id          string
    Sprite      rune
    X, Y        int
}


func (w *World)NewEntity(id string, x, y int) {
    var sprite rune
    switch id {
        case "Player":
            sprite = '@'

        default:
            sprite = ' '
    }

    e := Entity{
        Id:     id,
        Sprite: sprite,
        X:      x,
        Y:      y,
    }

    w.Entities = append(w.Entities, e)
}
