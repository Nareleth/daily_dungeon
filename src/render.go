package main

import (
    "github.com/Nareleth/kyanbasu"
)


// Render the map
func renderMap(s *kyanbasu.Screen, w *World) {
    // Loop through the map tiles
    for y := 0; y < w.Size; y++ {
        for x := 0; x < w.Size; x++ {
            // Initialize this specific tile
            this_tile := w.Map[y][x]

            // Convert this tile into a kyanbasu Tile
            this_cell := kyanbasu.Cell {
                Char:   this_tile.Glyph.Char,
                FG:     this_tile.Glyph.FG,
                BG:     this_tile.Glyph.BG,
            }

            // Render the tile
            s.SetCell(x, y, this_cell)
        }
    }
}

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

        s.SetCell(e.X, e.Y, this_cell)
    }
}
