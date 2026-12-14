package main

import (
    "github.com/Nareleth/kyanbasu"
)


func renderEntities(t *kyanbasu.Term, w *World) {
    for _, e := range w.Entities {
        t.Move(e.X, e.Y)
        t.WriteRune(e.Sprite)
    }
}
