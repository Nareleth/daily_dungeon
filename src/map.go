package main


// -- Tile --
// Initialize a map tile to represent a space in the world.
type Tile struct {
    Glyph   Glyph
    X, Y    int
}


// Set of tiles
var (
    tile_none   = Tile{ Glyph: glyph_none }
    tile_wall   = Tile{ Glyph: glyph_t_wall }
    tile_floor  = Tile{ Glyph: glyph_t_floor }
)


// -- Room --
// Room type
type Room struct {
    X, Y, W, H int
}


// Get a random room tile
// func (r Room) GetRoomRandTile() {}

// -- Map generation functions --
// Generate the world map
func (w *World) GenerateMap() {
    // Initialize map dimensions
    for y := 0; y < w.Size; y++ {
        // Create a column of Tiles
        w.Map[y] = make([]Tile, w.Size)
        for x := 0; x < w.Size; x++ {
            // Initialize blank tiles
            w.Map[y][x] = tile_none
        }
    }

    // Map border
    w.Generate_Rectangle(0, 0, w.Size, w.Size)

    // Preset map rooms
    w.Generate_Rectangle(7, 7, 10, 10)

}


// Create a rectangle room
func (w *World) Generate_Rectangle(x, y, l, h int) {
    // Loop through rectangle dimensions
    for ry := y; ry < y+h; ry++ {
        for rx := x; rx < x+l; rx++ {
                // Set tiles
                switch {
                    // Ensure rectangle is in bounds
                    case x < 0 || y < 0 || x > w.Size || y > w.Size:
                        return

                    // Rectangle edge
                    case rx == x || ry == y || rx ==  x+l-1 || ry == y+h-1:
                        w.Map[ry][rx] = tile_wall

                    // Rectangle area
                    default:
                        w.Map[ry][rx] = tile_floor
                }
            }
    }
}


// -- Tile logic functions--
// Check if given coordinates are within map boundaries
func (w *World) InBounds(x, y int) bool {
    return x >= 0 && x < w.Size && y >= 0 && y < w.Size
}


// Conditionally return if a map tile exists
func (w *World) GetTile(x, y int) (Tile, bool) {
    if !w.InBounds(x, y) {
        return tile_none, false
    }
    return w.Map[y][x], true
}
