# Daily Dungeon

## TO DO:

### Map:
- figure out why it wont create wall on the final tile
- Create premade map
- viewport clamping to prevent crashing
- simulate generation algorithm
- seeding

### UI:
- base + adjustable game size
- player hp
- player items

### Qol:
- camera (player center)
- collision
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
