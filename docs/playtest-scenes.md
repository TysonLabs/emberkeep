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
| `$schema_version`, `id`, `name`, `do`, `level` | Version 2; the file's name; the name for people and for what a playtest records; the line on the screen; the keeper's level |
| `ask` | At most two questions for afterwards |
| `weapons` | The weapon types unlocked, the first one in hand: `id`, and if wanted `level`, `twists`, `mastery`, `bar` |
| `gear` | Pieces worn, or carried with `pack`: see [Gear in a scene](#gear-in-a-scene) |
| `essence`, `fragments`, `embers`, `materials` | What the keeper carries. A material is one of `gear.json`, or a tier's: `meadow_copper_ore`, `crag_crystal_shard`, `bog_hide_moss_iron`, `amber_sap`, `ashen_obsidian_ingot`, `heartfire_dragon_scale` |
| `place` | `zone` and `site` (a role of `encounters.json`) with `nth`, and with `banner` to start before the site's Heroic Challenge banner; or `dungeon`, with `last_room`; or `spot`: `own_hearth`, `central_hearth`, `training_grounds` |
| `hour` | The hour of the day |
| `party` | Creatures at the encounter sites have the health for this many keepers. Dungeons keep to those who are there |
| `creatures`, `no_creatures` | Others at the place's site, any kind in any zone, with `level` and `count`; or none at any site |
| `no_harm`, `no_cooldown` | Nothing hurts the keeper; skills are ready at once |
| `quest`, `step`, `done`, `all_quests` | A quest with those before it done, or quests that are done |
| `home_stage` | The stage of the Home Keep, 0 to 4 |

A quest's own conditions still count: a `done` quest that makes the story skip the `step` starts the next one.

### Gear in a scene

A piece is one of four kinds, in the ids of `data/gear/catalogue.json` (#604):

```
"gear": [
  {"slot": "chest", "tier": "crag_crystal", "rarity": "rare", "perk": "second_wind"},
  {"slot": "main_hand", "tier": "meadow_copper", "rarity": "common", "weapon": "sword_shield"},
  {"unique": "bog_walker_boots"},
  {"slot": "helm", "rarity": "epic", "line": "melee", "gild": 3, "pack": true},
  {"keepsake": "night_light"}
]
```

- **A tier's piece** has a `slot`, a `tier` and a `rarity`, from `common` to `epic`. `main_hand` has a `weapon` too. A `perk` is
  for a rare or epic piece, one that its slot may have; it may be left out.
- **A unique** has its id alone, and is the only legendary piece.
- **A Spring piece** has no `tier`. It has a `line`, or a `weapon` in `main_hand`, and is `common`, `uncommon` or `epic`. Only an epic
  one has a `gild`, to 5. There is none for `cape`, `ring` and `off_hand`. The line `cloth` is for common armour only. Its rolls are the middle ones.
- **A keepsake** has its id alone, and is in a scene once.
- One piece is worn in a slot, and the worn weapon is of the type in hand. An `off_hand` piece is worn only with a weapon for one hand:
  beside a bow or another weapon for both, it wants `pack`.

The slots are `helm`, `chest`, `legs`, `boots`, `gloves`, `cape`, `amulet`, `ring`, `main_hand` and `off_hand`. A scene of version 1, from
2.8.0's playtest tools, is refused, and the error says what to write instead.

**The scene for loot and gear** is `loot_and_gear`: a keeper in tiered gear with a perk and a unique, before a goblin pack whose
leaders drop. The pack holds pieces to wear and to salvage, and materials to make more.

**The scene for the waystones** is `waystones`: a keeper by the Hearth Waystone. They walk to the Meadowlands (about 120 blocks), light its waystone, travel home and back, and try to leave a fight. A waystone that is lit stays lit: play it in a new world to light it again.

**The scene for the Starter Weapon Rack** is `starter_rack`: a keeper with bare hands in the courtyard. Press F by the rack and pick a weapon. F5 empties their hands again, to pick another.

**The scene for the Bow** is `bow_shots`: a keeper with the Bow before eight Sproutlings and two Acorn Slingers, near and far. Tap, hold until the gold ring closes, and press 1.

**The scene for the Heroic challenges** is `heroic_crystal_troll`: a keeper before the Crystal Troll's banner, which is off. Press F at it and fight. Play it again without the banner to compare. A best time stays in that playtest world.

**The scenes for the bosses' combos** are `mossy_ruin_golem`, `ashen_dread_knight` and `old_rootmother` (#635). Watch the blows without hitting first, roll when the raised blow comes down, and hit back while the boss hangs under its stars. At half its health it roars, and its combo changes.

**The scene for the Fire Staff** is `staff_shots`: a keeper with the staff before eight Sproutlings, one Acorn Slinger and one Swamp Bear. Shoot, let them come close, and press 1. The small ones fly back, and the bear hardly moves.

**The scene for the Acorn Slinger** is `acorn_slinger`: a pocket of the meadow with him and his Sproutlings. Bat an acorn back, hit the giant acorn while its fuse burns, hit him while he loads his log, and beat him last. Let him get away, and he is back in 60 to 90 seconds with a bandage.

**The scene for the dodge roll and the jump strike** is `roll_and_jump`: one slow Amber Treant in a pocket of the meadow. Roll through its swings, then strike in the fall of a jump and look for the gold number.

**The scene for Health Potions** is `health_potions`: a keeper of level 4 before eight Sproutlings and a Swamp Bear in the meadow. Get hurt, press R, walk over the blue drops, then stand still for five seconds. For the orbs at a boss's notches play `heroic_crystal_troll`.

With no place, the keeper starts where the quest's step does, or beside their own hearth.

## What applying one does

`internal/server/scene.go` checks everything first. When something is wrong it changes nothing and gives the error.
Then it makes the keeper anew, and every encounter site as in a new world.

A keeper starts on open ground just outside the clear reach of the site, facing it.
So its creatures come out at once, and none is on top of the tester.

Loot that lies on the ground goes when a scene starts, so the last scene's never comes into the new kit. What was built or dug in the world stays when a scene starts again, also on the house or chair that a quest scene puts up. A friend in the same scene is not supported.
