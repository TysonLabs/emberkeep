# Signs of life and light (#459)

The village carries on without you. Chimneys smoke by the hour, blinds come
down at dusk, washing fills with wind, fireflies come out over the grass,
three cats and a yard of hens live by the clock, and every torch in the world
has a real flame. Nothing asks the player to do anything.

It is a part of fine detail ([Fine detail](detail.md)): with Detail off, in the
plain look, or with `-life off`, none of it is made or drawn. It changes no
block, light, save, message or collision. Nothing here can be hit, aimed at or
picked up.

## How it moves cheaply

A cell of detail is a baked mesh and cannot move, so **nothing here is a
recipe**: no block is claimed and nothing is registered. There are two halves:

| Half | Files | Holds |
|---|---|---|
| Pure | `internal/detail/dress/life*.go` | What there is and where, from the blocks, the Keep's plan and a hash; the vertex arrays; where each animal is at a moment |
| Client | `cmd/emberkeep/life.go` | The meshes on the card, one shader, the animals' parts, the halos |

- **The patch**: one mesh for each chunk of 32 blocks with life in it
  (`Life.Patch`). The vertex shader moves it by the time and the hour; the
  processor does nothing for it from frame to frame. Each vertex has a kind
  (`LifeStill` to `LifeBlindHem`), a phase and an amount.
- **Smoke** is one mesh of 24 puffs, drawn once a chimney.
- **Animals** are pieces as parts, each drawn with its own place.
- Everything is opaque: a puff or a flame shrinks to nothing, it never fades.
  Only the halos round lights at night blend.
- One wind: `gust` in the shader is one field over the land, from the west, so
  a sheet fills and a moment later the smoke beside it leans.

| | Low | Medium | High | Ultra |
|---|---|---|---|---|
| Patches to | 32 blocks | 64 | 96 | 128 |
| Hens and cats to | 32 | 48 | 64 | 96 |
| Smoke to, and from how many chimneys | 200, 8 | 320, 12 | 400, 16 | 480, 20 |
| Bees, moths, shadows in windows, halos | none | yes | yes | yes |
| Boxes of a flame | half | all | all | all |

**After an edit** the changed chunk's patch is dropped in the same frame and
made again at once, so a broken torch has no flame. The patches round it are
made again one a frame. A thing of the plan looks at its blocks when it is
drawn: a chipped window has no blind, a line with a block in its way is gone.

**Quads.** Life may hold 4 hundredths of `MaxQuads` (`LifeShare`): half of the
share it has with players' builds. `TestLifeFitsItsShare` counts it from the six
views, with every smoke and animal: at most 10,562 of 12,800 at Low, 15,964 of
40,000 at Medium, 22,309 of 96,000 at High, 32,130 of 240,000 at Ultra. These quads are **not** in the
client's own count against `MaxQuads`; `-bench` prints them on their own line.

**Measured** with the hooks, on a busy M-series Mac, by the Heart's hearth at
21:00 (`-bench 8 -bench-still`, High): with life 13.44 and 15.70 ms a frame,
without it 13.89 and 13.71 ms. The two runs with life differ by more than the
two states do, so its cost is not settled: measure again on a quiet machine. It
drew 7,238 quads in 34 calls and held 45 patches; the slowest took 0.8 ms to
make. Nothing was measured on the slow laptop of #190.

**Reduced motion**: the wind stands, the lamps are still, nobody passes the
windows, and flames, fireflies, bees and moths go at a third of their speed.
Smoke and animals go on. No lamp's light changes by more than 8%, or faster than twice a second.

## What there is

- **Fire** (`life_fire.go`). A plot's hearth has the one fire: `builds_hearth`
  draws only the coal it burns on. In the workshop no flame is drawn while top
  layers are hidden, since its torch may be. A flame on every torch and on embers with air over
  them, on any land and in any hall; a small one on a torch with a block over
  it. Torches, embers and lanterns have a soft halo at night, and some lanterns
  two moths. A hearth of logs has a thin smoke.
  A place's recipe puts no still flame on embers or a torch: it would stand in
  the moving one.
- **A chimney you built.** A torch at the foot of a flue, walled in on four
  sides for three blocks or more and then open to the sky, within 24 blocks:
  the top smokes (`LifeFlue`). The game says nothing about it.
- **Fireflies** over grass, more under trees, from dusk to before dawn, on every
  land that is out of the mist. None where somebody has built.
- **Smoke** (`life_smoke.go`). The Keep's twelve chimneys by their own hours: the
  baker's is first, before dawn; the chandler's never goes out; the lamplighter
  gets up at noon.
- **Washing** (`life_wash.go`). Six lines and the mice's. The healer has four
  cream socks and one red one; the mice have its partner.
- **Windows** (`life_window.go`). A blind on each upper window of the yard's
  houses comes down in the evening, one after the other. The scribe's are last,
  the lamplighter's come down in the morning, and the healer keeps one window
  open all night. From 18:30 somebody goes past a dozen of them: a hat, a cook
  with a rolling pin, a cat after a ball. No one stops and looks out.
- **On the ground** (`life_yard.go`). The hen yard behind the miller's, bees by
  the beekeeper's washing, flour from the baker's door with a cat's paws
  beside it, wet paws at the fountain, and one bare foot of the first giant on
  the grass between the herbalist's and the road. Never explained.
- **Hens and cats** (`life_animals.go`). Eight hens, four chicks, three cats.
  Where each is comes from the server's time of day and nothing else, so all
  players see the same cat on the same bench and nothing is sent. Biscuit, the
  baker's: the crates in the morning, a bench from noon, the Heart's hearth by
  night. The grey one is the cooper's, the moggy the lamplighter's. Three hens
  have got out and sleep by the road.
  - What they do about you is this computer's alone: a hen steps aside, a cat
    looks round, and at a keeper who stands still by it for three seconds it
    closes its eyes slowly and opens them.
  - They are the keepers' animals, not wildlife (`internal/wildlife`): no wild
    animal is placed on the Keep, and `TestTheKeepIsNoHabitat` holds.

## The hooks

| File | Call |
|---|---|
| `main.go` | `sc.life = newLife(valley, g.land, sc.props.grows)` beside `newWild`, and `unload`; `sc.life.enter(g.land, false)` beside `sc.detail.leave`, when the old world goes, and `sc.life.enter(...)` beside `sc.detail.enter`, when the new one is whole; `sc.life.update(g, loading.done(), dt)` beside `sc.wild.update`, before `draw`; `sc.life.report()` in the bench |
| `scene.go` | `s.life.draw(s, lens, eye, ahead, aspect, f)` after `s.wild.draw`; `s.life.forget(chunks)` in `remesh`; the uniform `lifeT` from `s.life.flicker()`, and `flick` on `faceCol` and `lampCol` in the block shader |
| `remesh.go` | `s.life.forget` in `took1` |

## Pictures

`-life-at SECONDS` holds the motion, so that two pictures compare; with `-hour`
the animals are where that hour has them. `-life off` draws none of it.

    go run ./cmd/emberkeep -wildlife off -detail high -screenshot washing.png -x 797 -z 1009 -face 799,997 -pitch 4 -hour 10 -life-at 3
    go run ./cmd/emberkeep -wildlife off -detail high -screenshot fire.png -x 890 -z 1074 -face 896,1068 -pitch -6 -hour 21 -life-at 30
    go run ./cmd/emberkeep -wildlife off -detail high -screenshot hens.png -x 1066.5 -z 932.5 -face 1073,926 -pitch -14 -hour 11 -life-at 30

## Not built

- Swallows and their nests: the rule "no bird's perch" of [The Keep](keep.md)
  would bend, and the owner has not said yes.
- Fresh footprints behind a keeper, and steam from kettles.
