package main

import (
    "github.com/Nareleth/kyanbasu"
)


// Render all entities
func renderEntities(s *kyanbasu.Screen, w *World) {
    for _, e := range w.Entities {
        glyph := e.Glyph

        // Create a rendering cell for this entity
        this_cell := kyanbasu.Cell {
            Char:   glyph.Char,
            FG:     glyph.FG,
            BG:     glyph.BG,
        }

        //s.SetCell(e.X, e.Y, this_cell)
        s.Term.Move(e.X, e.Y)
        s.Term.WriteRune(this_cell.Char)
    }
}
