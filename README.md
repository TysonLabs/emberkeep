# Emberkeep

A co-op voxel dungeon RPG, written in Go.

A dragon stole the fire that kept the valley warm. You and your friends are the
last keepers of a ruined keep by the lake. Run dungeons to bring back embers
and rare materials, rebuild the keep, survive each longer winter, and one day
cross the ice to take the Heartfire back.

## Status

Early development. You can walk, jump, swim and fly through the whole
generated valley. You cannot change the world yet, and there is nothing to
fight. See the [roadmap](docs/roadmap.md) for what comes next.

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

You start on foot on the south shore of the lake, looking north to the peak.
The valley fills in around you over the first second or two.

| Flag | Effect |
|---|---|
| `-seed N` | Generate the world from seed `N` (default 1) |
| `-x N`, `-z N` | Start at this place, in blocks from the west and south edges (default the south shore). The world is 512 blocks each way |
| `-third` | Start in the third-person view |
| `-screenshot FILE` | Draw the start view, save it to `FILE` as a PNG, and exit |

### Controls

| Key | On foot | Flying |
|---|---|---|
| W A S D | Walk | Fly |
| Space | Jump. In water, swim up | Up |
| Left Shift | | Down |
| Left Ctrl | Sprint | Five times faster |
| V | Switch between first person and third person | |
| Left Alt (hold) | In third person, look round your character without turning it | |
| F | Start flying | Drop back into your body where the camera is |
| Mouse | Look | Look |
| Tab | Free or capture the mouse | The same |
| Esc | Quit | Quit |

The game starts in first person. In third person the camera follows behind
your character and moves closer when a wall or a tree is in the way. A
reticule marks the middle of the screen, which is where you are aiming.

In third person the mouse turns your character. Hold Left Alt and the mouse
turns only the camera, so you can look at your character from the side or the
front, and keep walking the way it faces. Let go and walk on, and the camera
comes back behind you. While flying you can see your character standing where
you left it.

On foot you walk up half-metre steps without jumping. A jump clears a ledge
of 1 m. Hold Space against a bank to climb out of the water.

## What makes it different

- **Half-metre blocks.** Blocks are 0.5 m, each with a 32×32 texture, so the
  world is clearly made of blocks but hills roll and roofs slope.
- **One small world.** A single hand-sized valley with seasons and weather,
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
