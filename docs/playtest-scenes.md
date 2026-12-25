# Playtest scenes

A playtest scene starts the game at one exact point: a boss at a chosen level, a dungeon's last room, a step of a quest (#624).
It sets up the keeper, their weapons and gear, the hour and the creatures.

```
go run ./cmd/emberkeep -scene crystal_troll
go run ./cmd/emberkeep -scene crystal_troll -scene-level 4 -scene-weapon bow
```

| Flag or key | What it does |
|---|---|
| `-scene ID` | Starts in `data/playtest/ID.json`. A path that ends in `.json` works too, and that file's name need not be its id |
| `-scene-level N` | The keeper's level, and that of their weapons |
| `-scene-weapon ID` | The weapon in hand |
| F5 | Starts the scene again, from anywhere, also from a dungeon |
| F9 | Marks the moment, with a picture and a note. In a scene it needs no setting, and the fights are written down too: see [The playtest journal](playtest-journal.md) |

The two flags keep the gear of the scene as it is. To dress the keeper anew for a level, use `make playtest` ([Playtesting](playtest.md)).

A line over the fighting bar says what to do. A wrong flag stops the game before its window opens, and says why.
`-screenshot` takes a picture of a scene. `-scene` does not go with `-join` or `-quest`.

## It is never a kept world

- Only a server made with `server.Config.Playtest` applies a scene. The game sets it for `-scene` alone, on the server inside its own program.
- `Server.ApplyScene` is a call in the program. No message of the protocol asks for it, so nobody can ask a server for it over the network.
- A playtest server refuses to be saved.

## The file

`internal/playtest` reads and checks it, and names every mistake. Only the first five fields are required.

| Field | What |
|---|---|
| `$schema_version`, `id`, `name`, `do`, `level` | Version 1; the file's name; the name for people and for what a playtest records; the line on the screen; the keeper's level |
| `ask` | At most two questions for afterwards |
| `weapons` | The weapon types unlocked, the first one in hand: `id`, and if wanted `level`, `twists`, `mastery`, `bar` |
| `gear` | Pieces worn, or carried with `pack`: a `keepsake`, or a `slot`, `quality`, `line`, `weapon` and `gild`. Their rolls are the middle ones |
| `essence`, `fragments`, `embers`, `materials` | What the keeper carries |
| `place` | `zone` and `site` (a role of `encounters.json`) with `nth`; or `dungeon`, with `last_room`; or `spot`: `own_hearth`, `central_hearth`, `training_grounds` |
| `hour` | The hour of the day |
| `party` | Creatures at the encounter sites have the health for this many keepers. Dungeons keep to those who are there |
| `creatures`, `no_creatures` | Others at the place's site, any kind in any zone, with `level` and `count`; or none at any site |
| `no_harm`, `no_cooldown` | Nothing hurts the keeper; skills are ready at once |
| `quest`, `step`, `done`, `all_quests` | A quest with those before it done, or quests that are done |
| `home_stage` | The stage of the Home Keep, 0 to 4 |

A quest's own conditions still count: a `done` quest that makes the story skip the `step` starts the next one.

With no place, the keeper starts where the quest's step does, or beside their own hearth.

## What applying one does

`internal/server/scene.go` checks everything first. When something is wrong it changes nothing and gives the error.
Then it makes the keeper anew, and every encounter site as in a new world.

A keeper starts on open ground just outside the clear reach of the site, facing it.
So its creatures come out at once, and none is on top of the tester.

What was built or dug in the world stays when a scene starts again, also on the house or chair that a quest scene puts up. A friend in the same scene is not supported.
