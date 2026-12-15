package main

import (
    "os"
    "github.com/Nareleth/kyanbasu"
)

func readInput(t *kyanbasu.Term, p *Entity) {
    for {
        // Read key press
        key := t.ReadKey()


        // Handle key command
        switch key {
            // ---- State ----
            // Quit Game
            case kyanbasu.Key_q:
                t.CloseTerm()
                os.Exit(0)

            // ---- Movement ----
            case kyanbasu.Key_w:
                p.SetVelocity(0, -1)

            case kyanbasu.Key_a:
                p.SetVelocity(-1, 0)

            case kyanbasu.Key_s:
                p.SetVelocity(0, 1)

            case kyanbasu.Key_d:
                p.SetVelocity(1, 0)
        }
    }
}
