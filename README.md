# Daily Dungeon

## TO DO:

### Map:
- Create premade map:
    - create room struct, then create a method to track a random point in the room (to be used for corridor generation)
    - create a method to alter a wall into a floor (for corridor generation)
    - create method to connect rooms with a corridor (for corridor generation)
    - Create method to check if rooms overlap (using some collision detection function)
- simulate generation algorithm
- seeding
    - can generate a random seed
    - can also take input seed

### UI:
- base + adjustable game size
- player hp
- player items

### Qol:
- collision
- clamp player position within bounds
- input should be a gamestate method

### Enemies:
- from entity
- spawn
- take damage
- die
- movement behavior

### Turn based:
- implement turn based combat

### Items:
- world owns items
- make item struct
- pick up items
- weapons
- health kit
- armor
- collectables

### Config:
- map size is not a config file setting.... its more like an on demand value for world generation when making a new game
- Should set static default config values and remove the main const
- Make a config file
- Read the config file and set those values to Config

### Game Mode:
- exit tile
- game over screen
- title screen

### Tile sets:
- base loadable tile set file
- emoji tile set?
- switch between them

### Kyanbasu:
- fix BG rendering
