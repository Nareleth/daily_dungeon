package main

// The simulation is all updating game logic and system ticks.
// Simulating is a method of the gamestate that coordinates the interconnected systems.
func (g *Gamestate) Simulate() {
    // Initialize simple pointers
    p := g.Player
    w := g.World
    c := g.Cam

    // Update entity movement
    w.UpdateMovement()

    // Move the camera
    c.Anchor(p.X, p.Y)
}
