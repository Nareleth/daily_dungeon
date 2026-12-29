package main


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


// Generate the world map
func (w *World) GenerateMap() {
    // Initialize map dimensions
    for y := 0; y < w.Size; y++ {
        // Create a column of Tiles
        w.Map[y] = make([]Tile, w.Size)
        for x := 0; x < w.Size; x++ {
            // Set this specific tile

            // Temporary preset map
            switch {
                case x == 0 || y == 0 || x == w.Size -1 || y == w.Size -1:
                    w.Map[y][x] = tile_wall

                default:
                    w.Map[y][x] = tile_floor
            }

            w.Map[y][x].X = x
            w.Map[y][x].Y = y
        }
    }
}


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
