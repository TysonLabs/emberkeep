# Emberkeep

A co-op voxel dungeon RPG, written in Go.

A dragon stole the fire that kept the valley warm. You and your friends are the
last keepers of a ruined keep by the lake. Run dungeons to bring back embers
and rare materials, rebuild the keep, survive each longer winter, and one day
cross the ice to take the Heartfire back.

## Status

Early development. Milestones 1 and 2 are done: the client generates the
whole valley and lets you fly a camera through it. There is no gameplay yet.
See the [roadmap](docs/roadmap.md) for what comes next.

![The valley: a lake with sandy shores, trees on green hills, and grey mountains behind](docs/images/milestone-2.png)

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

You start on the south shore of the lake, looking north to the peak. The
valley fills in around you over the first second or two.

| Flag | Effect |
|---|---|
| `-seed N` | Generate the world from seed `N` (default 1) |
| `-screenshot FILE` | Draw the start view, save it to `FILE` as a PNG, and exit |

### Controls

| Key | Action |
|---|---|
| W A S D | Move |
| Space / Left Shift | Up / down |
| Left Ctrl | Move five times faster |
| Mouse | Look |
| Tab | Free or capture the mouse |
| Esc | Quit |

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
