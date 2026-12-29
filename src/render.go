package main

import (
    "github.com/Nareleth/kyanbasu"
)


// Render the map
func (g *Gamestate) DrawMap(s *kyanbasu.Screen) {
    w := g.World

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


// Render all game entities
func (g *Gamestate) DrawEntities(s *kyanbasu.Screen) {
    for _, e := range g.World.Entities {
        glyph := e.Glyph

        // Create a rendering cell for this entitiy
        this_cell := kyanbasu.Cell {
            Char:   glyph.Char,
            FG:     glyph.FG,
            BG:     glyph.BG,
        }

        s.SetCell(e.X, e.Y, this_cell)
    }
}


// Main rendering wrapper
func (g *Gamestate) Render(s *kyanbasu.Screen) {
    // Update camera position

    // draw map
    g.DrawMap(s)

    // draw entities
    g.DrawEntities(s)

    // draw effects
    // draw ui

    // Flush all rendering instructions
    s.Flush()
}
