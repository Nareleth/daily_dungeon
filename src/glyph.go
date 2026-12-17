package main

import (
    "github.com/Nareleth/kyanbasu"
)

// The contents of this file will eventually be replaced with a json file.
// Glyphs represent the overall tilesheet/sprites used for the game.
// Glyphs using the kyanbasu set hae a rune character, a foreground color, and background color.
type Glyph struct {
    Char    rune
    FG      kyanbasu.Color
    BG      kyanbasu.Color
}


// Preset Gylphs
var (
    glyph_none      = Glyph{ Char: ' ', FG: kyanbasu.Color_Reset, BG: kyanbasu.Color_Reset }
    glyph_player    = Glyph{ Char: '@', FG: kyanbasu.Color_Green, BG: kyanbasu.Color_Reset }
    glyph_t_wall    = Glyph{ Char: '#', FG: kyanbasu.Color_Reset, BG: kyanbasu.Color_Reset }
    glyph_t_floor   = Glyph{ Char: '.', FG: kyanbasu.Color_Reset, BG: kyanbasu.Color_Reset }
)
