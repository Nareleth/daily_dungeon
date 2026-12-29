package main

// The game configuration holds the dynamic settings to alter game presentation and runtime.
// The struct exists to hold these values as they would be structured and then coordinated by the gamestate.
// Eventually these will be read from a config file, but for now, they exist as hardcoded values.


// -- Structs --
// Config
type Config struct {
    FPS         int
    MapSize     int
    ResolutionW int
    ResolutionH int
}


// -- Functions --
// Default Config settings
func ResetConfig() Config {
    return Config {
        FPS:            30,
        MapSize:        30,
        ResolutionW:    20,
        ResolutionH:    20,
    }
}


// Load config values from file
