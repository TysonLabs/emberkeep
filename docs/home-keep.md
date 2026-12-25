# The Home Keep's stages

The Home Keep is the ruined keep in the middle of the family's land, which the
family rebuilds (#549). This page is about its rules: `internal/homekeep` and
`data/world/home_keep.json`.

**Nothing in the game uses this yet.** No world has a Home Keep, and the save, the
messages and the land do not know its stage.

## The stages

| Stage | Name | What brings it | What opens (its id) |
|---|---|---|---|
| 0 | The Ruined Keep | A new world | Pip's welcome (`pips_welcome`), basic crafting (`crafting`), the Sparring ring (`sparring_ring`) |
| 1 | First Warmth | The Flooded Root Cellar cleared | The Bounty & "What Next, Keeper?" Board (`quest_board`) |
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

## For the code that will use it

- `Built().Reached(before, keepers)` gives the stage from the stage before and the
  deeds of **all** the world's keepers, those who are away too.
- `Built().Opens(stage)` gives the places open at a stage. `Built().At(id)` gives the
  stage a place opens at.
- `Last` is the last stage, 4.

`Opens` says which places of the Home Keep stand. It is not a reason to lock
something that players can use without a Home Keep.

## The file

`data/world/home_keep.json` is read strictly, and `go run ./cmd/playground -validate data`
checks it.

| Key | What it is |
|---|---|
| `stage` | Its number, 0 to 4, in order |
| `name` | Its name |
| `needs` | Not in stage 0. `do` is `clear` with a solo dungeon, or `bring_ember` with the end dungeon. `dungeon` is its id in `dungeons/spring.json`; one that does not exist is refused, and so is one that an earlier stage needs |
| `changes` | What is to be seen, in Design's words |
| `opens` | One place or more, each with an `id` that no other place has, a `name` and a `line` that says what it is |

## Still open

These need an answer before a world uses the stages:

1. **The quest board** opens at stage 1, but today's worlds have the board and its
   daily bounties from the start. Does a new world wait for it?
2. **My Blocks** belong to the Workshop Plaza of stage 2, but every keeper can paint
   and use them from the start. Is the plaza only a place to show them?
3. **Echoes, keepsakes and challenge decorations** can be won before stage 3. Is the
   Trophy & Keepsake Hall only a place to show them?
