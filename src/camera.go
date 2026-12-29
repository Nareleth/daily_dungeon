package main

// The camera represents the drawing viewport of the game.
// The camera follows the player in the direct center and renders a fixed
// set of tiles and assets surrounding them.
// The camera is set up as a rectangle with static dimensions and coordinates on the screen.


// -- Structs --

// Camera struct
type Camera struct {
    X, Y, W, H int
}


// -- Functions --

// Initialize a new Camera.
func NewCamera(x, y, w, h int) *Camera {
    return &Camera{
        X:      x,
        Y:      y,
        W:  w,
        H: h,
    }
}


// -- Methods --
// Anchor the camera to a specific coordinate
func (c *Camera) Anchor(x, y int) {
    c.X = x - c.W/2
    c.Y = y - c.H/2
}

