# Emberkeep

A co-op voxel dungeon RPG, written in Go.

A dragon stole the fire that kept the valley warm. You and your friends are the
last keepers of a ruined keep by the lake. Run dungeons to bring back embers
and rare materials, rebuild the keep, survive each longer winter, and one day
cross the ice to take the Heartfire back.

## Status

Early development. You can walk, jump, swim and fly across generated land in
hexagons, and break and place blocks. What you build is not saved yet, and
there is nothing to fight. See the [roadmap](docs/roadmap.md) for what comes
next.

![A brick wall with a plank top and two windows, built in the valley, with the hotbar below](docs/images/milestone-3b.png)

![Standing on the south shore: trees, the lake ahead, and hills fading into the distance](docs/images/milestone-3a.png)

![Third person: the character on the shore, seen from behind](docs/images/third-person.png)

![The valley from above: a lake with sandy shores, trees on green hills, and grey mountains behind](docs/images/milestone-2.png)

## Run it

You need Go 1.26 or later and a C compiler, because the graphics library is
built from C source.

- **macOS:** install the Xcode command line tools (`xcode-select --install`).
- **Linux:** install a C compiler and the X11 and OpenGL development packages
  that [raylib-go](https://github.com/gen2brain/raylib-go#requirements) lists.
- **Windows:** install a MinGW-w64 C compiler.

```sh
make run          # build and start the client
make gate         # format check, vet, tests, and build
```

The first build compiles the graphics library and takes about a minute.
The game needs a graphics card with OpenGL 3.3 or later.

You start on foot beside the hearth at the middle of your own hexagon of
land, on the dirt road, looking along it towards the heart. The land fills
in around you over the first second or two.

The land is the heart in the middle, your 5 acre hexagon next to it, and
the hexagons that touch either. Dirt roads join the middles of the heart
and your hexagon, and cross ponds on plank bridges.

| Flag | Effect |
|---|---|
| `-seed N` | Generate the world from seed `N` (default 1) |
| `-x N`, `-z N` | Start at this place, in blocks from the west and south edges of the world (default beside your hearth). The world is 1536 blocks each way, with the heart's hearth at 768, 768 |
| `-third` | Start in the third-person view |
| `-model N` | Start in gear set `N`, from 1 to 3 |
| `-look plain` | Start in the plain look: every face lit the same, and no ground cover. The default is `lit` |
| `-chips` | With `-demo`: also knock pieces out of the wall and the ground |
| `-plot` | Preview the size of a player's hexagon from the start |
| `-bench N` | Fly a fixed path for `N` seconds once the world has loaded, print how long frames took, and exit. For comparing one build with another |
| `-screenshot FILE` | Draw the start view, save it to `FILE` as a PNG, and exit |
| `-demo` | With `-screenshot`: build a small wall in front of the start first |

### First-person and flying controls

| Key | First person | Flying |
|---|---|---|
| W A S D | Walk | Fly |
| Space | Jump. In water, swim up | Up |
| Left Shift | Dodge roll | Down |
| Left Ctrl | Sprint | Five times faster |
| V | Switch between first person and third person | |
| F | Start flying | Drop back into your body where the camera is |
| Mouse | Look | Look |
| Left mouse button | Break blocks. Hold to keep breaking | The same |
| Right mouse button | Place blocks. Hold to keep placing | The same |
| 1 to 8, or the mouse wheel | Pick the block to place | The same |
| B | Change the brush size | The same |
| Tab | Free or capture the mouse | The same |
| Esc | Quit | Quit |

The game starts in first person. In third person the camera follows behind
your character and moves closer when a wall or a tree is in the way. A
reticule marks the middle of the screen. In first person and while flying,
that is where you aim.

While flying you can see your character standing where you left it.

### Third-person controls

In third person the mouse works as it does in most online role-playing games.
The cursor is free until you hold a mouse button.

| Input | Action |
|---|---|
| Hold right mouse button | The mouse turns your character, and the camera with it |
| Hold left mouse button | The mouse turns only the camera, round your character |
| Hold both mouse buttons | Run forward |
| W S | Walk forward and back |
| A D | Turn. While the right mouse button is held, run to the side |
| Q E | Run to the side |
| Left Shift | Dodge roll |
| Click the left mouse button | Break the blocks under the cursor |
| Click the right mouse button | Place blocks against the blocks under the cursor |
| 1 to 8, or the mouse wheel | Pick the block to place |
| B | Change the brush size |
| Space, Left Ctrl, V, F, Esc | As on foot in first person |

After you look round with the left button, the camera stays where you put
it, also while you walk. Press the right button to turn your character to
where the camera looks.

Movement is quick and bouncy, in the style of an action game. In third
person your character turns to the way you move and runs there at full
speed: S turns it round and runs towards the camera, and it never steps
backwards. It bounces through each stride, swings its arms, jumps, lands with
a crouch, and swims, and its head follows where you look.

Left Shift is a dodge roll: a fast tumble the way you are moving, or the way
your character looks when you stand still. You cannot steer or jump during
it, and the next roll is ready 1.3 s after the last one started.

In first person, backwards is slower than forwards and you can only sprint
forwards.

### The character and its gear

Your character is short and sturdy, just under 1.5 m, and sculpted from
small voxels of about 3 cm. Armour and weapons are separate sculpted pieces,
because finding better-looking gear is a large part of the game.

There are no items yet. For now, press M in third person, or while flying,
to see the same character in three sets of gear: starter cloth, mid-game
iron, and end-game ember-forged plate.

![One voxel character in starter cloth, iron plate, and ember-forged plate](docs/images/voxel-gear.png)

### A player's land

Each player owns a hexagon of land, 5 acres for now (see
[the game design](docs/design.md)). The game currently generates the heart,
the first player's hexagon, the fogged land round them, and roads and hearths.
Ownership restrictions and visible fog are not built yet. Press H to preview
a hexagon's size: a border of light is drawn round the heart, with a tall
marker at the middle. Press H again for 2 acres, again for 10, and again to
hide it. The top left of the screen says which size is shown and whether you
stand inside it. The border stops nobody.

![A 5 acre hexagon's border of light across the valley, seen from a tree top](docs/images/plot-border.png)

### Light, ground cover and chipping

The world is made of cubes and stays that way. Three things make it richer.

- **Light.** A sun lights the land. Trees, hills and buildings cast
  shadows, and nooks are darker. Press L for the plain look, where every
  face is lit the same, to compare or to spare a slow machine. A change
  takes a few seconds while the land is drawn again.
- **Ground cover.** Grass tufts, flowers, bushes and stones stand on the
  ground, sculpted from the same small voxels as the character. You walk
  through them.
- **Chipping.** Every block is a grid of small cubes, 8 along each side,
  about 6 cm each. Press C, then use the left mouse button: each hit knocks
  a ball-shaped piece out of what you aim at, and further hits dig deeper. A
  block with nothing left is gone. Press C again to break whole blocks.

![The lit valley, a chipped wall and chipped ground, and a view from a tree top](docs/images/world-chips.png)

Limits for now: you still stand on, and aim at, whole cubes, so you cannot
walk into a hole smaller than a block. Chips are not saved and drop nothing.
The sun does not move yet.

### Building

- A frame shows the blocks you aim at. In first person you aim with the
  middle of the screen. In third person you aim with the cursor.
- You can reach blocks up to 6 m from your eyes.
- The brush is a cube of blocks. It starts at 2 blocks a side, which is 1 m.
  Press B for 4 blocks, 1 block, and back to 2.
- Brush cubes line up on a grid, so walls and floors fit together.
- Placing fills the empty part of a cube and keeps the blocks already there.
  You cannot place blocks where you stand.
- In third person a short click breaks or places. A press that you hold or
  drag only turns the view.
- The hotbar holds planks, brick, stone, dirt, grass, sand, log and leaves.
  Blocks are unlimited for now.
- Building starts when the whole land has loaded, a second or two after
  the start.

On foot you walk up half-metre steps without jumping. A jump clears a ledge
of 1 m. Hold Space against a bank to climb out of the water.

## What makes it different

- **Half-metre blocks.** Blocks are 0.5 m, each with a 32×32 texture, so the
  world is clearly made of blocks but hills roll and roofs slope.
- **One small world.** A compact cluster of hexagons with seasons and weather,
  not an endless map of biomes.
- **Dungeons feed the base.** Rare building materials only come from dungeon
  runs, so fighting and building depend on each other.
- **Light matters.** Lanterns keep dark things away. Lighting is planned to be
  ray traced through the block grid.
- **Client and server.** The server owns the world; clients connect to it.
  Single player runs the same server inside the client.

## Documentation

Start at the [documentation index](docs/README.md).

- [Game design](docs/design.md): the world, the story, and how the game plays.
- [Architecture](docs/architecture.md): technical decisions and the reasons for them.
- [Roadmap](docs/roadmap.md): milestones in build order.

## Licence

MIT. See [LICENSE](LICENSE).

Emberkeep is an original game. It borrows genre ideas from voxel sandbox games
and dungeon RPGs, and uses none of their names, characters, art, or text.
