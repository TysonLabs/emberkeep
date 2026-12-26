# The Home Keep

The Home Keep is the ruined keep in the middle of the family's land, which the
family rebuilds (#549). This page has its stages (`internal/homekeep` and
`data/world/home_keep.json`), the Home Hex it stands in (`internal/homehex`), and how
a stage comes in the game (`internal/server/homestage.go`).

**Only a world with the Home layout has one:** every new world. A world from before keeps
its own Keep and has none ([The Home layout](world_hex_map.md#the-home-layout-in-the-code)).

## The stages

| Stage | Name | What brings it | What opens (its id) |
|---|---|---|---|
| 0 | The Ruined Keep | A new world | Pip's welcome (`pips_welcome`), basic crafting (`crafting`), the Sparring ring (`sparring_ring`), the Bounty & "What Next, Keeper?" Board (`quest_board`), a weathered camp post |
| 1 | First Warmth | The Flooded Root Cellar cleared | Nothing new: the camp post becomes a roofed Keep notice board |
| 2 | The Workshop Plaza | The Overgrown Glasshouse cleared | The Workshop Plaza (`workshop_plaza`) |
| 3 | The Trophy & Keepsake Hall | The Hollow Under the Old Tree cleared | The Trophy & Keepsake Hall (`trophy_hall`) |
| 4 | The Restored Home Keep & Feast Hall | The Spring Ember brought home from The Elemental's Garden | The Feast Hall (`feast_hall`), the lookout path (`lookout_path`) |

The names and the words in the file are from Design's
`world_zones_and_keeps_spec.md`, section 1. That spec also names zones as what
brings a stage. Two of those zones were replaced, so the stages follow the four
dungeons.

## The rules

- **The stage is the world's.** One keeper's deed counts for the whole family. Two
  keepers may each do a part.
- **The Keep is built from the ground up**, one stage after the other. A dungeon
  cleared early is not lost: it counts when its stage is next. A family that clears
  the third dungeon first stays at stage 0. The first dungeon then brings stage 1, and
  the second brings stages 2 and 3 together.
- **Several stages may come at once.** The world goes straight to the highest. Whoever
  shows the celebration can go through the stages between the old and the new.
- **A stage never goes back**, also when the keeper who did the deed leaves the world.
- **A stage keeps all that opened before it.**
- **The Spring Ember is home when it is in a keeper's hearth**, not when the garden is
  cleared.

Why in order: a child can say it ("walls first, then the roof"), and the game can
always name one next thing to do. Going straight to the highest dungeon's stage would
open places whose own dungeon nobody has cleared. Counting dungeons in any order would
let the Hollow bring the stage that belongs to the Root Cellar.

## The Home Hex

The Home Hex is `[0, 0]`, one hexagon of 1.25 acres, 153 blocks across. It is the one
safe hexagon in the middle: nothing fights there, and nobody changes a block. North is
up:

```
              [arches: cellar, glasshouse, hollow, garden]
                             way out
        way out                                   way out
     trophy hall            Central              feast hall
      (stage 3)             Hearth               (stage 4)
        way out        board   landing            way out
                        Workshop Plaza (stage 2)
                             way out
```

| Thing | Where, from the hearth (east, south) | Stage |
|---|---|---|
| Central Hearth | 0, 0 | 0 |
| The landing: where the game puts a keeper | 0, 12 | 0 |
| The four dungeon arches, facing south | north side, `z` -26 | 0 |
| The quest board | -11, 17 | 0 as a camp post, 1 with a roof |
| A free place for Pip | 8, 14 | 0 |
| The Hearth Waystone, a prop, always lit ([Waystones](ui.md#map)) | -5, 12; one arrives at -2, 10 | 0 |
| The [Starter Weapon Rack](ui.md#the-starter-weapon-rack), a prop, facing south | 6, 9 | 0 |
| Six ways out with lamps, one on each side | | 0 |
| Workshop Plaza, with four pedestals and two stalls | south | 2 |
| Trophy & Keepsake Hall, with eight pedestals | west | 3 |
| Feast Hall, with tables, benches and a fire | east | 4 |
| The lookout path | beside the way north | 4 |

- **One source for each place.** `Land.KeepHearth`, `KeepLanding`, `KeepBoard` and
  `KeepArches` answer for both layouts. Whoever asks need not know which one it is.
- **All of it is on foot.** The ground is level for 48 blocks round the hearth, and no
  step on a way is higher than one block. Tests walk it on 40 seeds, at every stage.
- **A paved path leads to each arch.** No fallen stone lies on it, at any stage.
- **What stands does not move.** A stage adds to the ruin. The arches, the board and the
  ways are where they were.
- **The numbers are whole**, so every machine makes the same blocks.
- **To change it**, change `internal/homehex`. `Land.KeepRev` is made from its blocks, so
  a saved world gets the new Home Hex when it is loaded.

**See it:** `go run ./cmd/emberkeep -home-stage 4 -players 4 -screenshot home.png -x 896 -z 930 -face 896,860`.

## In the game

The server looks at the deeds of all the world's keepers when a dungeon is cleared, when
a Spring Ember goes into a hearth, and when a world is loaded (`Server.raiseHome`). At a
later stage:

1. The Home Hex is made again. No block outside it changes.
2. Those on the land get the chunks that changed. Those in a dungeon, a workshop or the
   grounds get the whole land when they come back.
3. Everybody gets `proto.KeepStage` with the new stage (protocol 34).
4. A keeper whose place is in a new block now is put on the landing, unhurt. Everybody
   else stays where they are. A test tries every place there is to stand.

The stage is saved with the world (`Land.KeepStage`, form 23) and is in `Welcome`.

A stage that comes while a player is there shows the banner of a ward (gold): the stage's
name, and "The Home Keep" under it. In a dungeon, a workshop or the grounds it waits until they are back on the land.
Joining a world shows none (`tellKeepRose`). Picture: `-home-stage 2 -demo -menu keeprise`.
The Map shows the stage's name under "The Home Keep".

**Not there yet:** a spoken word or a celebration as a stage comes, the family's real trophies
and My Blocks on the pedestals, chairs to sit on, and people of the Keep.

## For the code that uses it

The quests' places stand round the yard, on ground that is free at every stage (`planSites` in `internal/worldgen/keepplace.go`). Whoever builds more in the Home Hex keeps clear of them, or moves them: `TestEveryPlaceOfTheQuestsIsInTheHomeHex` says which.
The quests say where to go in [words of their own](quests/home-words.md) in such a world.

- `Built().Reached(before, keepers)` gives the stage from the stage before and the
  deeds of **all** the world's keepers, those who are away too.
- `Built().Opens(stage)` gives the places open at a stage. `Built().At(id)` gives the
  stage a place opens at.
- `Last` is the last stage, 4.

`Opens` says which places of the Home Keep stand. No stage locks anything.

## The file

`data/world/home_keep.json` is read strictly, and `go run ./cmd/playground -validate data`
checks it.

| Key | What it is |
|---|---|
| `stage` | Its number, 0 to 4, in order |
| `name` | Its name |
| `needs` | Not in stage 0. `do` is `clear` with a solo dungeon, or `bring_ember` with the end dungeon. `dungeon` is its id in `dungeons/spring.json`; one that does not exist is refused, and so is one that an earlier stage needs |
| `changes` | What is to be seen, in Design's words |
| `opens` | The places that the stage builds, each with an `id` that no other place has, a `name` and a `line` that says what it is |
| `upgrades` | The places of earlier stages that look better from this stage on, each with its `id` and a `line`. A stage opens or upgrades at least one place |

## Decided

Tyson answered Design's three open questions on 25 December 2026. No stage locks
anything.

1. **The quest board** is open from stage 0. At stage 0 it is a weathered camp post.
   Stage 1 makes it a roofed Keep notice board. It is the same board, in the same
   place and with the same use.
2. **The Workshop Plaza** of stage 2 is a place to gather and to show things: the
   family's My Blocks and creations. The workshops are open from the start.
3. **The Trophy & Keepsake Hall** of stage 3 is a place to show things. Trophies can
   be won before it. All that are earned, and later the bosses', stand on its
   pedestals. Five pedestals have a plaque with the best times against a boss
   ([Heroic challenges](ui.md#heroic-challenges)).
