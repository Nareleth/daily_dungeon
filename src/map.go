package main


// Initialize a map tile to represent a space in the world.
type Tile struct {
    Glyph   Glyph
    X, Y    int
}


// Set of tiles
var (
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
                case x == 0 || y == 0 || x == w.Size || y == w.Size:
                    w.Map[y][x] = tile_wall

                default:
                    w.Map[y][x] = tile_floor
            }

            w.Map[y][x].X = x
            w.Map[y][x].Y = y
        }
    }
}

