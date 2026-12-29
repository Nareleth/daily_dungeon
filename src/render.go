package main

import (
    "github.com/Nareleth/kyanbasu"
)


// Render the map
func (g *Gamestate) DrawMap(s *kyanbasu.Screen) {
    w := g.World
    c := g.Cam

    /*
    // Loop through the map tiles
    for y := 0; y < w.Size; y++ {
        for x := 0; x < w.Size; x++ {
    */

    // Loop through the camera viewport
    for y := 0; y < c.H; y++ {
        for x := 0; x < c.W; x++ {
            // Get the viewport coordinates
            viewX := c.X+x
            viewY := c.Y+y

            this_tile := tile_none

            // Check if this tile exists in the world
            _, ok := w.GetTile(viewX, viewY)
            if ok {
                // Initialize this specific tile from the world and camera coordinate
                this_tile = w.Map[viewY][viewX]
            }


            // Convert this tile into a kyanbasu renderable Tile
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


// Render debug text
func (g *Gamestate) DrawDebug(s *kyanbasu.Screen) {
    // Set drawing area
    TextAreaX := 0
    TextAreaY := ResH + 1

    // Label Debug
    s.Term.Move(TextAreaX, TextAreaY)
    s.Term.WriteString("Debug")

    // Label Player Coordinates
    s.Term.Move(TextAreaX, TextAreaY +1)
    s.Term.WriteString("Player: (%d, %d)", g.Player.X, g.Player.Y)

    // Label Camera Coordinates
    s.Term.Move(TextAreaX, TextAreaY +2)
    s.Term.WriteString("Camera: (%d, %d) [%dx%d]", g.Cam.X, g.Cam.Y, g.Cam.W, g.Cam.H)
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

    // Write debug text
    g.DrawDebug(s)

    // Flush all rendering instructions
    s.Flush()
}
