# Tooling and data formats

The design tools live in this repository, beside the game (#221). The
playground (`cmd/playground`) is the tool today; a later tool goes under
`tools/`. They read the same data files as the game, with the same code.
This page lists the data formats, what a tool may import, and how design
checks a data folder.

Every flag and hotkey of the playground is in [the playground](playground.md).
The axis table of the wrist and blade joints (#220) is in "The blade's
edge" in [Clip files](animation.md#the-blades-edge).

## Build and run

From a fresh clone, with Go installed:

```sh
go build -o bin/playground ./cmd/playground
./bin/playground
```

`make build` builds it beside the game. See "Build and run" in
[the playground](playground.md).

## Data formats

Every data file starts with `"$schema_version"`. A reader checks it before
anything else. A file with no version, or a version the reader does not
know, is refused with a message that names the file, the version found
and the versions the reader knows:

```text
effects/impact.json: $schema_version 1: this game reads version 3; the file is older (see docs/tooling.md)
animation/slash.json: no $schema_version: this game reads version 1
```

| File | Version | Reader | Described in |
|---|---|---|---|
| `animation/*.json` (one per action or stance, and versions such as `slash_v2.json`) | 1 | `internal/pose` (`clipfile.go`, `version.go`) | [Clip files](animation.md) |
| `animation/<creature>/*.json` | 1 | `internal/creature` (`clip.go`) | "A creature's clips" in [Clip files](animation.md) |
| `blending/blending.json` | 1 | `internal/pose` (`blending.go`) | "Layers and crossfades" in [Clip files](animation.md) |
| `movement/fluidity.json` | 1 | `internal/fluidity` | [Movement and combat fluidity](movement.md) |
| `effects/weapons/<id>.json`, one for each later weapon | 1 | `cmd/internal/impact` (`weaponfiles.go`) | "The effects" in [How to build a weapon](weapons.md) |
| `effects/impact.json` | 3 | `cmd/internal/impact` (`settings.go`) | "Effect settings" in [Clip files](animation.md) |
| `effects/vfx.json` | 3 | `cmd/internal/impact` (`vfx.go`) | "Effect settings" in [Clip files](animation.md) |
| `effects/emitters.json` | 1 | `cmd/internal/impact` (`emitters.go`) | "Effect settings" in [Clip files](animation.md) |
| `effects/marks.json` | 1 | `cmd/internal/impact` (`marks.go`) | "Effect settings" in [Clip files](animation.md) |
| `effects/feel.json` | 1 | `cmd/internal/impact` (`weaponfeel.go`) | "Effect settings" in [Clip files](animation.md) |
| `effects/carve.json` | 1 | `internal/carve` (`rules.go`) | "Effect settings" in [Clip files](animation.md) |
| `effects/abilities.json` | 1 | `cmd/internal/impact` (`abilities.go`) | "Ability effects" in [Clip files](animation.md) |
| `effects/beats.json` | 1 | `cmd/internal/impact` (`beats.go`) | "The four beats" in [Clip files](animation.md) |
| `effects/loot.json` | 1 | `cmd/internal/impact` (`loot.go`) | "Loot on the ground" in [ui.md](ui.md#loot-on-the-ground) |
| `checks/checks.json` (the playground only) | 1 | `cmd/internal/animcheck` | "Checks as JSON" in [the playground](playground.md), and "Trying changes without building the game" in [Clip files](animation.md) |
| `codex/*.json`, and `codex/weapons/<id>.json` and `codex/mixes/<id>.json` with only `entries` | 1 | `internal/codex` | [The Codex](codex.md) |
| `challenges/*.json` | 1 | `internal/challenges` | "Challenges" in [ui.md](ui.md) |
| `progress/progress.json` | 2 | `internal/progress` (`tuning.go`) | "Season 1 progress" in [Architecture](architecture.md) |
| `weapons/<id>.json`, one for each weapon | 3 | `internal/combat` (`families.go`); its skill levels are checked against `progress/progress.json` (the folder's, else the built-in one) | "Weapon families" in [Architecture](architecture.md) |
| `weapons/mixes/<id>.json`, one for each mix | 2 | `internal/combat` (`mixes.go`); its skills are checked against the weapons' files (the folder's, else the built-in one) | "Mixes" in [Weapon skills](skills.md#mixes-484) |
| `gear/gear.json` | 1 | `internal/gear` (`tuning.go`) | "Season 1 gear" in [Architecture](architecture.md) |
| `gear/catalogue.json` | 1 | `internal/loot` (`catalogue.go`); its zones are checked against `world/zones.json` (the folder's, else the built-in one) | "gear/catalogue.json" below |
| `dungeons/spring.json` | 1 | `internal/dungeon` (`dungeon.go`) | "Dungeon runs" and "The Elemental's Garden" in [Architecture](architecture.md) |
| `wildlife/wildlife.json` | 1 | `internal/wildlife` (`tuning.go`) | "Wildlife" in [Architecture](architecture.md) |
| `audio/recipes/*.json` | 1 | `internal/synth` (`recipe.go`) | "Recipes" in [Sound](audio.md) |
| `audio/events/*.json`, `audio/places/*.json`, `audio/music/*.json`, `audio/voices/*.json` | 1 each | `internal/audio` (`tables.go`); they are checked against each other and the recipes | [Sound](audio.md) |
| `world/zones.json` | 1 | `internal/zones/zonefile`, and `internal/zones` for the game; the quests and dungeons it names are checked against the folder's, else the built-in ones | "world/zones.json" below |
| `world/encounters.json` | 2 | `internal/encounter`; its zones and levels are checked against `world/zones.json` (the folder's, else the built-in one) | "world/encounters.json" below, and "Encounter pockets" in [Architecture](architecture.md) |
| `world/heroic.json` | 1 | `internal/heroic`; `playground -validate` checks that each boss is a creature at that site of that zone | "world/heroic.json" below |
| `world/combos.json` | 1 | `internal/combos`; its creatures and attacks are checked against the game's | "world/combos.json" below |
| `world/arenas.json` | 1 | `internal/arenas` | "world/arenas.json" below, and "Sealed arenas" in [Architecture](architecture.md#sealed-arenas-670) |
| `rack/rack.json` | 1 | `internal/rack` | "rack/rack.json" below |
| `world/home_keep.json` | 1 | `internal/homekeep`; the dungeons it names are checked against the folder's, else the built-in ones | [The Home Keep's stages](home-keep.md#the-file) |
| `knockback/knockback.json` | 1 | `internal/knockback` | "Pushes and poise" in [Architecture](architecture.md), and "knockback/knockback.json" below |
| `duel/duel.json` | 1 | `internal/duel` | [Friendly duels](server.md#friendly-duels), and "duel/duel.json" below |
| `daytime/daytime.json` | 1 | `internal/daytime` | "Day and night" in [Architecture](architecture.md), and "daytime/daytime.json" below |
| `echoes/echoes.json` | 1 | `internal/echo` | [Echoes](echoes.md) |
| `jokes/pip.json` | 1 | `internal/jokebook` | [Pip's jokes](pip.md) |
| `quests/*.json` | 1 | `internal/quest`; the whole set is checked by `internal/questcheck` | [Quests](quests.md) |
| `questprops/*.json` | 1 | `internal/questprop` | [Quests: how a thing looks](quests.md#how-a-thing-looks) |
| `playtest/*.json` | 2 (1 is refused, with what to write instead) | `internal/playtest` | [Playtest scenes](playtest-scenes.md) |
| `quests/scenes/*.json` | 1 | `internal/quest` (`ReadStage`, `CheckStages`) | [Quests: a set piece](quests.md#a-set-piece) |
| `castmodel/skeletons.json`, `castmodel/figures/*.json`, `castmodel/clips/*.json` | 1 | `internal/castmodel` | [The cast](cast.md). The folder is read as a whole |
| `fittings/fittings.json` | 1 | `internal/fitting` | "fittings/fittings.json" below, and [Building in fine detail](fine-building.md) |
| `keep/keep.json` | 3 | `internal/keep` (`plan.go`, `check.go`) | "The Keep's plan" below, and [The Keep](keep.md) |
| `pieces/*.json` | 1 | `internal/detail` (`piece.go`) | "The piece format" in [Fine detail](detail.md). Each file is one piece and is read on its own. A palette entry may also say `"sway": true`: its voxels move in the wind (leaves, flowers, a hanging board); it goes with a material or a colour and does not change the material. Limits, each refused with its reason: the file at most 256 KB; the name at most 40 letters; at most 16,384 voxels filled; at most 1,024 faces after joining; a palette letter that no voxel uses; a piece that is not `passable` more than 3 voxels thick along its thinnest side (one small cube of recess and one voxel proud of it). A file that is refused defines no colour. To look at every piece: `go test ./internal/detail -run TestThePiecesContactSheet -sheet /tmp/pieces.png` (`-sheet-only a,b`, `-sheet-scale 12`, `-sheet-cols 3`) draws each from the front, from behind and at half fineness, with its anchor voxel in pink, its size, its anchor and its faces |
| `keep/alive.json` | 1 | `internal/keep` (`alive.go`) | "What makes the Keep alive" below |
| `keep/wards.json` | 1 | `internal/keep` (`wards.go`); its kinds are checked against `dungeons/spring.json` (the folder's, else the built-in one) | "The Keep's wards" below, and "The Keep's wards" in [Architecture](architecture.md) |
| `keep/loot.json` | 1 | `internal/keep` (`loot.go`); checked against `keep/wards.json` and `gear/gear.json` (the folder's, else the built-in ones) | "The Keep's loot and bounties" below, and in [Architecture](architecture.md) |
| `keep/bounties.json` | 1 | `internal/keep` (`bounty.go`); checked against `keep/wards.json` and `gear/gear.json` (the folder's, else the built-in ones), and the built-in `world/encounters.json` | The same |
| `models/creatures/<name>/creature.json` | 1 | `internal/creature` (`file.go`) | [Making a character](models.md) |

The paths are in `data/`, except the creature files. Except for the Codex
and challenge files, the readers are strict: a field that is unknown,
misspelled or written twice is refused, with the file and the field. An
embedded struct's fields are read as the outer struct's (#325: the end
dungeon embeds a dungeon's). A
file that leaves out required fields is refused with every one of them
named, each on its own line. The
Codex and challenge readers keep their existing format checks: they leave
a bad file or entry out and say why; the others stop.

### daytime/daytime.json

The day and night of the land (#400). Each name ends in its unit.

| Key | Range | What it is |
|---|---|---|
| `day_minutes` | 2 to 240 | A whole day and night in real minutes, on a server whose host has not set `-day-minutes` (20) |
| `sunrise_hour`, `sunset_hour` | 3 to 9, 15 to 21 | When the sun rises and sets (6, 18) |
| `day_share` | 0.5 to 0.9 | The share of the real time from sunrise to sunset (0.75); the evening, the night and the dawn have the rest |
| `start_hour` | 0 to less than 24 | The hour a new world starts at (8) |
| `night_from_hour`, `night_to_hour` | sunset to 24, 0 to sunrise | When the night's animals are out (19.5 to 5) |
| `keys` | 2 or more, hours in order | The sky at some hours: `hour`, `sky` (overhead) and `horizon` (also the fog), `sky_light` and `sun_light` (the share of the day's light for each colour: `#ffffff` is the full day; at night the sun's is the moon's), and `stars` (0 to 1). Colours are `#rrggbb`. Between two keys the look is mixed; after the last it mixes towards the first |

### world/heroic.json

The bosses with a Heroic challenge, and how much harder they are in it (#635). The first five values multiply the boss's own.

| Field | What it is |
|---|---|
| `note` | Optional words for people |
| `health`, `harm` | Its whole health (1 to 5) and the harm of its hits (1 to 3) |
| `wait` | Its rest after its ordinary attack, 0.5 to 1 |
| `warning` | The time from the start of a warning to the hit, 0.5 to 1. A lob keeps its own |
| `least_warning_s` | No warning is made shorter than this, in seconds: 0.65 to 2. An attack that already warns for less keeps its own |
| `bosses[]` | `creature` (its id, also in the save: do not change it), `name` on screen, `zone`, and the role of its `site` |

What it drops is `heroic_leader` or `heroic_boss` in `gear/catalogue.json`.

### world/combos.json

What each boss does in a fight (#635). **Every number is a first value** for the playtest. The
table of all bosses and the rules are in [Boss combos and half health](architecture.md#boss-combos-and-half-health-635).
Look at a change with [`playground -combos`](playground.md#previewing-a-bosss-combos).

| Key | What it is |
|---|---|
| `note` | Words for people |
| `roar_s` | The pause at half health in seconds, 1 to 5 |
| `bosses[]` | `creature` is its id, once. `whole` has its moves from the start, `half` those after its roar. Each list begins with a single blow and has a combo |
| `whole[].rest_s` | The time from the last hit to the next wind-up in seconds, 1.2 to 10, and never less than its last attack takes to end |
| `whole[].harm` | Multiplies the harm of each blow of the move, 0.1 to 1. Left out, it is 1 |
| `whole[].steps[]` | One blow, or 2 or 3 |
| `steps[].attack` | The attack's number: the boss's own two, or one made for a combo (`Own` in `internal/creature/attack.go`) |
| `steps[].after_s` | From the hit before to the start of this wind-up, 0.2 to before the end of the attack that it cuts. Not in the first step |
| `steps[].delay_s` | How much longer it waits with its blow raised, 0 to 1.5. Only for a lob, or an attack with a `Hold` |
| `steps[].aim` | It turns to its target again as the wind-up starts |
| `steps[].gaps` | A splash of three goes into the two gaps of the one before |

No warning may be under 0.65 s.

### world/arenas.json

How the arenas of bosses close, open and look (#670). Which arenas there are is not here: every site of the role `arena` in `world/encounters.json`, and the last room of every dungeon.

| Field | What it is |
|---|---|
| `note` | Optional words for people |
| `retry_s` | Once nobody in the fight is up, they all get up at the gate this long after the last fall, 1 to 12 seconds (3) |
| `gate_out` | How far outside the edge the gate is, 0.5 to 6 blocks (1.5) |
| `gate_near` | A keeper's last safe ground is their gate if it is within this of the edge, 2 to 24 blocks (8) |
| `enter` | On the land, how far inside the edge a keeper must be to be in the fight, 0.2 to 1 block (0.5). In a dungeon's room all of it counts |
| `calm_s` | After a reset no new fight begins for this long, 1 to 10 seconds (3) |
| `idle_s` | A fight with no blow either way for this long is over, and the edge opens, 20 to 300 seconds (45) |
| `wall` | How high the edge is drawn, 0.5 to 4 blocks (1.6) |
| `looks` | The boss's muted colour, by creature id, as `#RRGGBB`. The wall is half that and half cool white. A strong colour, or one with more red than green and blue, is refused: those are danger's |

### duel/duel.json

Friendly duels (#635). **Every number is a placeholder.**

| Key | Range | What it is |
|---|---|---|
| `note` | | Words for people |
| `harm_share` | 0.05 to 2 | The share of a blow's harm that a rival takes |
| `round_s` | 20 to 300 | The longest round |
| `slow.share` | 0.3 to 1 | The share of their speed a rival keeps when a push, stun or freeze reaches them |
| `slow.most_s` | 0 to 2 | The longest such slow |
| `slow.rest_s` | 1 to 30 | The time after a slow in which there is no other |

### world/survival.json

Health Potions, health orbs and rest (#670). **Every number is a placeholder.** What the game does
with them is in [Health Potions, health orbs and rest](architecture.md#health-potions-health-orbs-and-rest-670).
A boss's notches, 75, 50 and 25%, are not data: the server and the bar share them
(`survival.Notches`). The reader (`internal/survival`) has the ranges and names a key that is out of them.

| Key | What it is |
|---|---|
| `note` | Words for people |
| `potion.charges` | The charges of a new keeper |
| `potion.more` | Each gives one charge more: `dungeons` is how many dungeons a keeper has cleared, or `hearth` the tier their hearth has reached. With them at most 8 charges |
| `potion.heal`, `potion.slow_heal` | The shares of the most health healed at once, and over `potion.slow_s` seconds in parts `potion.slow_every_s` apart |
| `potion.wait_s` | The time between two drinks |
| `orb.chance`, `orb.elite_chance` | The chance of an orb from a common and a strong creature, times `orb.hurt_times` while a keeper there is under `orb.hurt_below` of their health |
| `orb.reach` | How near its keeper takes it, in blocks |
| `orb.heal` | The share of the most health it gives when the charges are full |
| `orb.lasts_s`, `orb.most_live` | How long it lies, and how many one keeper may have |
| `orb.notch_orbs` | The least and most orbs for each keeper at a notch of a boss's bar |
| `rest.after_s`, `rest.share_per_s` | The time after any harm until a keeper rests, and the share of the most health it heals a second |

### knockback/knockback.json

Pushes and poise (#639). **Every number is a first guess** for Design and the playtest. What the game does with them is in
[Pushes and poise](architecture.md#pushes-and-poise-639).

| Key | Range | What it is |
|---|---|---|
| `note` | | Words for people |
| `basic_rest_s` | 0.25 to 10 | How long after a basic attack's push the same creature is not pushed by another one |
| `weapons.<id>.push_blocks` | 0 to 2 | How far a hit of the weapon's basic attack pushes (all 0 as shipped, to keep the balance). A skill's push is its own `knock_blocks`. Every weapon type is named |
| `weapons.<id>.poise` | 0 to 100 | What each hit with the weapon drains |
| `weapons.<id>.heavy` | 0 to 100 each | Optional. What a heavy blow drains on top: `finisher` for the end of the weapon's combo, or a skill of the weapon by its ID |
| `poise.on` | true or false | Whether poise does anything |
| `poise.window_s` | 1.8 to 2.5 | How long a stagger lasts |
| `poise.harm_factor` | 1 to 2 | Times the harm of a hit on a staggered creature |
| `poise.immune_s` | 3 to 60 | How long after a stagger nothing drains poise. Then it is full |
| `poise.parry_share`, `poise.counter_share`, `poise.roll_share` | 0 to 1 each | The share of a creature's whole poise that a Perfect Parry, the counter after it and a roll through a blow drain (#635) |
| `poise.refills_after_s` | 1 to 60 | Poise is full again after so long with no drain |
| `ranks` | | What a creature stands for its rank: `common`, `strong` (it drops as a strong enemy or a leader), `boss` and `end_boss` |
| `creatures.<folder>` | | What a kind stands. The higher of its rank's and its kind's number counts |
| `resists` | 0 to 1; a boss's rank 0.9 to 1 | The share of a push it does not feel |
| `poise` (of a rank or creature) | 0 to 10000 | What it takes to stagger it; 0 is never |
| `timed_poise` (of a rank or creature) | 0 to 10000 | Optional. For one with `poise` 0: a poise that only parries, counters and rolls through a blow drain (#635) |

### world/zones.json

The leveling zones of the land (#549): groups of 1 to 3 hexagons, each with
a name and a level band, for the map to draw. They are data only: the plots,
the quests and the dungeons do not change with them. The land does for five, in the Old
layout, which only pictures and tests make anew (a new world's zones are in `homeZones`, [The world hex map](world_hex_map.md#the-home-layout-in-the-code)):
hexagons given to `bubbling_bog` become [the Bubbling Bog](bog.md#which-worlds-have-it), those given to
`mossy_meadowlands` [the Mossy Meadowlands](meadow.md#which-worlds-have-it), those given to
`goblin_crags` [the Goblin Crags](crags.md#which-worlds-have-it), those given to
`whispering_amberwood` [the Whispering Amberwood](amberwood.md#which-worlds-have-it), and one given to
`dragons_mountain_keep` [Dragon's Mountain Keep](mountain.md#which-worlds-have-it). The game
reads them with `internal/zones` (`Built`, or `Load` for a folder; with no
file there are no zones). `zones` is a list, in the order a list shows them.
Every key is required.

| Key | What it is |
|---|---|
| `id`, `season`, `icon` | Ids: small letters, digits and `_`, a letter first. No two zones have the same `id`. `icon` names the picture the map shows |
| `name` | The name players read |
| `hexes` | At most 3 hexagons as `[q, r]` (`hexgrid.Hex`: the Heart's middle is `[0, 0]`, q counts east, r south). An empty list is a zone that is not placed yet: the map draws nothing for it |
| `levels` | The level band, `[least, most]`, from 1 to the highest level (10) |
| `tint` | The zone's colour, `#rrggbb`. No two zones have the same one, and none is red or orange: those are for danger ([ui.md](ui.md)) |
| `quests` | The ids of quests in `quests/` that belong to the zone |
| `dungeon` | The id of the dungeon in `dungeons/spring.json` with its entrance there, or `""` |
| `secrets` | Ids of its secrets. Nothing has such an id yet, so only the form is checked |

The reader refuses a hexagon that is in two zones, or that is outside the
world's land: the Heart, the 18 plots and the fogged land round them, as in a
world with every plot taken. A world with fewer players has less land.

The Bubbling Bog is on `[3, 1]`, `[4, 0]` and `[4, -1]`
([The world hex map](world_hex_map.md)), and has no dungeon. Its hexagons are
for worlds made now: a saved world keeps the ones it was made with, or none
([The Bubbling Bog](bog.md#which-worlds-have-it)). The other four Spring zones have no
hexagons, and none of the five has quests yet: that is not decided (#549).

### world/encounters.json

The encounter pockets of The Bubbling Bog (#567), the Mossy Meadowlands
(#570), the Goblin Crags (#575) and the Whispering Amberwood (#576): which creatures come out at a zone's sites, and when. `zones` is a list
with one entry for each zone, never two for the same one. Where the sites are
is the land's, not this file's. Lengths are in blocks (0.5 m), across the ground and from the edge of
a site's circle; times are in seconds. Every key of an entry but `note`,
`first_pockets`, `boss_respawn_s`, `above_band` and the roles is required, and every number is a first value
for Design. The numbers in the table are the bog's. The crags' and the Amberwood's
are the same, and the meadow's too but for a `notice` of 12.

| Key | What it is |
|---|---|
| `zone` | The id of the zone in `zones.json`. Its name and levels are what a keeper is told as they come to a site |
| `clear_reach` | Creatures come out, a cleared site's time passes and sunrise fills a site only while every keeper is further than this (28). With `leash` and `join_reach` it must let a keeper in one site be out of the next one's: the bog's are 48 blocks apart, middle to middle, the meadow's 30 or more from edge to edge, the crags' 37 or more, and the Amberwood's 41 or more. The mountain is small, its nearest two 26.1 apart, so its own is 24 |
| `wake_reach` | A site wakes for a keeper this near (40; the mountain's 36), at least 8 more than `clear_reach` |
| `sleep_after_s` | A site sleeps this long after the last keeper left its wake reach (10) |
| `leash` | How far the creatures of an arena or a court go from it, and from where they can be hurt (18; the mountain's 18). A pack goes by `aggro` |
| `join_reach` | A keeper this much further out than the leash is told where they are, and can be helped up (10; the mountain's 6) |
| `aggro` | Optional: how the zone's packs, all but its arena and court, notice keepers and give them up (#670, "Packs notice, chase and give up" in [Architecture](architecture.md)). Left out, they go by `leash` and `give_up_s`. Its keys are below |
| `notice`, `give_up_s` | How near a creature notices a keeper (14; the meadow's 12), and for an arena or a court how long after the last keeper left the leash it must notice one anew (3) |
| `heal_after_s` | With no keeper within the leash this long, its creatures are whole again (10) |
| `piece_share` | Optional, 0 to 1. The share of the pieces of `gear/catalogue.json` that the zone's leaders and bosses drop; 0 or left out is all of them. Less where they are beaten often: [Balance](balance.md#the-new-loot-604) |
| `respawn_s` | A cleared site is empty for a time between these two (`[60, 90]`). The pace of the game hangs on it, with `xp_share` and `loot_chance`: [Balance](balance.md#the-zones-pace-549) |
| `boss_respawn_s` | Optional: the same for the zone's boss, in its `arena` or `court` (`[180, 300]`), so that nobody farms one boss. Left out, it is `respawn_s` |
| `above_band` | Optional: less XP for a keeper above the zone's levels. `free` levels above the highest cost nothing (1), `each` level more takes this share off (0.25), and `least` is always left (0.25). It counts for each keeper alone: a friend within the levels has all of theirs. The Amberwood and the mountain have none, for no keeper is so far above them |
| `on_return` | What a keeper who comes back within `clear_reach` does to that time: `pause` it, or `reset` it to the start (`pause`) |
| `most_awake` | The most creatures out in the whole zone (60; the mountain's 50). 1 to 160. A site that would pass it waits. The zones may ask for more than 160 together, but no more than 160 creatures are ever out in all of them: see below |
| `party_health` | Their health with 1, 2, 3 and 4 or more keepers at the site (`[1, 1.5, 2, 2.5]`). It follows who comes and goes in the fight ([Strength](architecture.md#encounter-pockets)). In the Home layout, a keeper who is safe at home is not counted |
| `night_speed` | Their speed by night, times that by day (0.9) |
| `stroll` | With nobody to fight: `speed`, a share of their own, and `rest_s`, how long one that roams stands between two walks |
| `pocket`, `roam`, `arena`, `conservatory`, `stream`, `bridge`, `vent`, `wall`, `court` | The creatures of a site of that role. Leave out a role the zone's land has no site of; an empty list is a mistake. Only the meadow has `conservatory` and `stream`, and only the mountain the last four |
| `first_pockets` | Optional, the meadow's: the first `sites` pockets of the zone, the nearest to a way in, have the creatures of its own `pocket` in place of the others' |

**Never more than 160 in all.** `encounter.MaxAwake` (160) is the most creatures out in
every zone together. When there is no room, a site waits whole; the waiting site nearest
to a player comes out first. It was 120 until the five zones were all in the world. Then
a player could walk up to a camp and find it empty, because the others' packs were out.

The limit is there for the data sent, not for the server's time: a player near any site
that is awake is told of every creature that is out, in all the zones. A tick has 50 ms.
As an indication only, 18 players at 18 sites over the five zones, seed 7, on a Mac with
other work (load 7 to 8):

| Limit | Sites | Creatures out | Sites empty | Mean tick | 99 of 100 ticks under | Sent to each player |
|---|---|---|---|---|---|---|
| 120 | spread over the zones | 115 | 1 | 0.39 ms | 0.59 ms | 74 KB/s |
| 160 | spread over the zones | 132 | 0 | 0.42 ms | 0.65 ms | 83 KB/s |
| 120 | the 18 fullest | 120 | 7 | 0.43 ms | 0.71 ms | 51 KB/s |
| 160 | the 18 fullest | 160 | 3 | 0.50 ms | 0.79 ms | 82 KB/s |

With 18 players at random sites, 400 tries, the limit of 120 kept a pack in 12 of them,
and 160 in none. To raise it further, first send each player only the creatures near them.

Each creature has `creature` (its id), `count` (`[least, most]`, at most 20),
`night_extra` (so many more by night, never past the most), `levels`
(`[least, most]`, inside the zone's), `health` and `harm` (times its kind's
own), `xp_share` (of `awards.enemy` in `progress/tuning.json`) and `loot`:
`none`, `common` or `strong`, the Keep's drops for its level. A site's XP is paid
together as its last creature falls, so a share may be worth less than one XP: 0.05 is
half of one. A creature with loot may have a `loot_chance`, 0.01 to 1: how often it drops
any. Left out, it always does. It may have a
`notice` too, 1 to 64 blocks: it waits still until a keeper is that near to it, or
hurts it. Left out, it notices keepers with its pack.

`aggro` has these keys, all required. A dungeon in `dungeons/spring.json` may have the same
object, with a `notice` in it too (12).

| Key | What it is |
|---|---|
| `fast_notice`, `fast_speed` | A keeper who goes at `fast_speed` blocks a second or faster (11.5: a walk is 9, a sprint 14) is noticed only within `fast_notice` blocks (10), not the zone's `notice` |
| `ledge` | From more than this many blocks higher or lower a creature needs a clear view of all of a keeper (4) |
| `call` | One that notices, or is hit, calls those of its own pack this near to itself (8) |
| `alert_s` | They turn to the keeper this long before they come (0.6; never under 0.4) |
| `leash` | One this far from its home gives up (27; the mountain's 24; a dungeon's 40). In a zone at most `leash` and `join_reach` together, so that `clear_reach` still holds |
| `lose_sight_s` | One that sees no keeper it goes for in this time gives up (6) |
| `home_speed`, `reset_heal_s` | It runs home at so many times its speed (1.5), and is whole there after so long (1.5) |

Creatures of one list may have the same `share`, a short name: they have one count
between them. It is rolled once, and each one of that number is any of those creatures,
all as likely. Two or more must have the name, with the same `count` and `night_extra`;
`most_awake` counts them once. Each keeps its own levels, health, harm, XP and loot. The
Amberwood's `leader` is 1 or 2 of scarecrows and wisps in all.

### rack/rack.json

The Starter Weapon Rack's places (#609), in order: at most four, each with `weapon`, the id of a weapon type, and `line`,
what it does in words for a child of 6 (at most 60 letters). A weapon type with no file in `data/weapons` yet is left
out of the game's rack. The name on the card is the weapon's own.

### gear/catalogue.json

Every piece of the new loot (#604, [Loot and gear](loot_and_gear.md)): what
it gives, what it costs to craft, what it gives back and what drops it. The
game uses all of it but the `drops` of an `enemy` and a `raid_boss` and the perk Breath Blocker. A saved world names slots,
rarities and tiers by their place in the lists, and perks, unique pieces and
materials by `id`: never remove one, and add new ones at the end. The reader refuses an unknown or missing field, and
a list that is not whole and in its order. No piece asks for a level, so the
file has no field for one. Words are for a child of six: short and plain.

| Field | What it is |
|---|---|
| `note` | Optional words for people; it says which values are placeholders |
| `slots[]` | The ten slots, in the order of `internal/loot`: `id`, `name` on screen, and the `noun` for a piece with no name of its own |
| `weapons[]` | The sixteen weapon types, in the order of `progress.json`: `id`, the `noun` in a piece's name, and `two_handed` |
| `tiers[]` | The six tiers in order: `id` (the folder of Design's models), `name`, `zone` (an id of `world/zones.json`, or the raid's own id with `raid` true), `material` (`id` and `name`), `weapon_word` (before a weapon's noun: "Copper Bow") and `pieces`, the name of each other slot's piece |
| `stats[]` | The ten slots in order, then `two_handed`, a main-hand piece that takes both hands. `cost` (1 to 1000) is how much of its tier's material a piece costs. `start`, `per_tier` and `per_rarity` are each attack, defense and health, 0 to 1000 and not all 0. A piece gives `start`, and `per_tier` for each tier after the first, and `per_rarity` for each rarity after Common. Nothing is rolled |
| `craft_rarity` | The rarity a craft gives: `common` or `uncommon` |
| `salvage` | How much of its tier's material a piece of each rarity gives back: at least 1, never less than the rarity before, and always less than the cheapest `cost` |
| `perks[]` | The perks, a closed list (the game needs code for each): `id`, `name`, `words`, and `slots`, whose Rare and Epic pieces may drop with it (none: only uniques have it) |
| `perk_numbers` | How much each perk does ([Perks](loot_and_gear.md#perks)): a share is more than 0 and at most 1, `blocks` at most 16, and a time in seconds at most 60. Muck Walker and Breath Blocker have none |
| `uniques[]` | The signature pieces, always Legendary: `id`, `name`, `slot`, `tier`, `weapon` (a weapon type, for a main-hand piece only), `model` (the file's name without `.vox`, or `""` while there is no file: the piece is known but does not drop) and `perk` |
| `perk_chance` | How often a `rare` and an `epic` piece that drops has a perk (0 to 1) |
| `drops` | For an `enemy`, a `pack_leader`, a `boss`, a `raid_boss`, and a `heroic_leader` and a `heroic_boss` (a boss beaten in its [Heroic challenge](architecture.md#heroic-challenges-and-best-times-635)), what each keeper gets: `materials` (least and most) at `material_chance`; `pieces` pieces (0 to 10), each at `piece_chance`, their `rarities` in percent (they make 100, and Legendary is 0); and one of the zone's uniques at `unique_chance`, or an Epic piece in a zone with none that has a model |

A creature may have `"by_party": true`. Its number is then not rolled: it is the least of
`count` for one keeper, the most for four or more, and evenly between for two and three.
`night_extra` comes on top, never past the most. The keepers who count are those within
`wake_reach` and `join_reach` together of the site's edge as it comes out
([the mountain's guard](mountain.md#creatures-and-packs)). Creatures of one `share` all have it, or none.
Left out, the number is rolled. Only the warriors and mages of the mountain's `bridge` have it.

### The Keep's plan

`data/keep/keep.json` lays out the Keep in the Heart (#383, #419, #420,
#429, #430, #433 and #444, parts K1, K2, K3, K5, K6, K7 and K8 of [The Keep](keep.md)). Every length is in blocks (0.5 m). Positions are
from the Keep's middle (the Heart's middle) at the Crag's top: x east, y
up, z south. A point `[x, z]` is a corner between columns, so a plan whose
numbers are symmetric gives symmetric blocks.

| Field | What it is |
|---|---|
| `note` | Optional words for people; not part of the Keep's `Rev` |
| `crag.radius`, `crag.height` | The round plateau of stone the Keep stands on, and its top over the lowest land the Heart's middle can have (block 188): the Crag's top is at the same height in every world, and its cliff is lower where the land is higher |
| `chasm` | Optional (v2). The ring of air round the Crag: `outer` radius (past the Crag's), `floor` (under the Crag's top, negative), `mist`, the height its mist starts thickening from (between the floor and 0) |
| `ledges[]` | Optional (v2). Roads cut into the Crag's cliff: `name`; `inner` and `outer` radius of the band (inside the Crag); `from` and `to`, two ways out from the middle `[x, z]` less than half a turn apart, between which the ledge runs; `y`, the floor's height at `from` and at `to` (it slopes evenly between); `parapet` on the outer edge (0 for none) |
| `terraces[]` | Optional (v2). Raised courts: `name`; `points`, the outline `[x, z]` (3 or more); `top`, the court's height over the Crag; `edge` and `parapet`, a wall round its edge (both or neither, 0 for none); optional `crenel` |
| `walls[]` | `name`; `points`, the middle of the wall as a closed list of `[x, z]` (3 or more); optional `open` (v2): the list is not closed, a wall of 2 points or more with square ends; optional `base` (v2), the height over the Crag it stands on; `height` of the wall-walk over its base; `thickness`; `walk`, the wall-walk's width between the parapets; `crenel`, a merlon's length, a gap's and the parapet's height (0 for none); optional `gates[]`: `at` (on the wall's line), `width`, `height`; optional `buttress` (K3): buttresses along the outer face of a closed wall, this far apart (8 or more) |
| `towers[]` | `name`; `at` `[x, z]`; `radius`; `wall`, the ring's thickness (as thick as the radius: a solid tower, with no `floors`, its battlements on its outer 3 blocks); optional `base` (v2) and `foot` (v2, 0 or less: solid stone that far under the base, to stand on a lower court); `height` of the stone over its base; `roof`: `cone` (with `roof_height`), `flat` or `brazier` (with `crenel`, 0 for none); `floors`, heights over its base, rising, each under the roof; optional (K3) `tiles` (a cone roofed in red tile, not slate), `turrets` (4: a small turret at each corner of its top; radius 8 or more) and `banners` (1: one facing out from the Keep's middle; 4: one each way); optional (K6) `stair`, a keeper's stair 3 blocks wide round the inside of the wall that climbs this much a turn (12 or more; each floor's top a whole number of turns up), starting at the base at `stair_way`, and `doors[]` through the wall: `way`, `y` (the sill over the base), `width` (3 or more), `height` (5 or more) |
| `halls[]` | `name`; `min` and `max`, the outside's corners `[x, z]`; optional `base` (v2); `wall` thickness; `height` of the walls over the base; `inside`, the room's height under the ceiling; `ridge` of the roof, which runs along the longer side; `windows`: `width`, `height`, `spacing` (middle to middle, from the middle of each wall), `sill`; optional `doors[]`: `side` (`north`, `south`, `east`, `west`, one each), `width`, `height`; optional (K6) `furnish`: `great` dresses it as the Great Hall (an aisle of red cloth, a dais, two rows of pillars, stained glass in the windows) |
| `ramps[]` | Optional (v2). Roads, stairs and bridges in a straight line: `name`; `from` and `to` `[x, y, z]`, the floor's ends (never steeper than one block up for each block along, so a keeper walks it); `width`; `parapet` on both sides (0 for none); `clear`, the air kept over the floor (0 for none); optional `covered` (walls and a roof over the clear air: clear 3 or more, width 4 or more); optional `under`: `fill` (stone down to `down`), `arches` (a deck on piers `pier` long every `span`, round arches between, down to `down`), `arch` (one arch `depth` deep in the middle) or none; optional `land`, `from` or `to`: that end meets the land, and its floor there is the land's surface, not its `y` (`Stamp` reads it); optional (K5) `steps`, giant steps this high (2 or more, a part of the climb) instead of a smooth slope, and `keeper`, the width of a keeper stair at each side inside the parapets that climbs a block at a time (needs `steps`) |
| `statues[]` | Optional (v2). The guardians: `name`; `at` `[x, z]`; `base`, the feet's height; `height` (20 or more); `facing` (`north`, `south`, `east`, `west`); `pedestal`, the foot of the square pillar under the feet (up to the base); `width` of the pillar; optional (K5) `pose`: `sword` (the default) or `flame`, holding up a brazier of embers |
| `hearth` | Optional (v2). `[x, z]` of the Heart's hearth, set on the stone of the Keep there |
| `yard` | Optional (K5). The Hearthyard's dressing, each part with an optional `base`: `plazas[]` (`at`, `radius`), `paths[]` (`from`, `to`, `width`), `fountains[]` (`name`, `at`, `radius`, `inner`, the inner basin's, and `middle`, the pedestal's, with 3 blocks between each), `houses[]` (`name`, `min`, `max`, 6 or more each way; `storey`, 6 or more; `walls`, the eaves' height, `storey` + 5 or more; `roof`, `slate` or `tiles`; `door`, a side; optional `chimney`; optional (K6) `stone`, a ward building of the Keep's stone), `trees[]` (`name`, `at`, `height`, `crown`, 3 or more; the height 2 × `crown` + 4 or more), `props[]` (`kind`: `crates`, `barrels`, `stall`, `lamp`, `bush`, `well`, `cart`, `bench`, `bed` or `brazier`; `at`; `facing` for those that have a front) and `hangings[]` (long banners: `at`, the cloth's column at the wall; `facing`; `top`, the rod's height; `length`, not under the ground; `width`) |
| `arches[]` | Optional (K5). The dungeon arches: `name`; `dungeon`, the dungeon's id (one arch each); `at`, the middle of the mouth on a face; `facing`; `width` (6 or more); `height` to the crown of its round head (half the width + 4 or more); `depth`, how far the passage goes in; optional `sealed` (a ring of embers) and `base`. The game offers the dungeon to a keeper in the passage |
| `board` | Optional (K5). The quest board: `at`, `facing`, optional `base` |
| `corridors[]` | Optional (K6). Passages of dark mossy stone with torches: `name`; `from` and `to` in a line along x or z; `width` (3 or more); `height` to the crown of the vault; optional `base`; `cells`, a cell behind iron bars either side every this many blocks (7 or more, 0 for none); `chests`, a chest in every this-many-th cell (0 for none) |
| `pieces[]` | Optional (K6). Authored pieces: `name`; `file`, a piece in `data/keep/pieces/<file>.bp` (a-z, 0-9 and _); `at` `[x, y, z]`, where the piece's lowest north-west block goes; optional `turn`, quarter turns clockwise (0 to 3). Its blocks are laid over the Keep's; its air is not. The pieces are read from the game's own data even when `-file` names another plan, and their bytes are part of the plan's `Rev` |
| `caverns` | Optional (v3, K7). The great cavern in the Crag under the Keep. `layers[]`, from the bottom up, one on another: `y` `[from, to]` (under the Crag's top, 16 or more under it, and over the world's bottom), `radius` of the hall's outline, `rough` (a quarter of the radius at most; the outline's wobble), `water` (the lowest layer only: the lake). The hall, with its roughness, stays 16 inside the Crag's cliff. `islands[]`: `at`, `radius` (rock in the lake). `falls[]`: `at`, `size` (even, 32 at most), a waterfall from the roof into the lake, fed by a pocket of still water in the rock over the roof. `root`: `at`, `radius`, the Ember Root, a pillar from the lake bed to the roof. `pillars[]`: `at`, `radius`, `top`: a rock pillar from the lake bed to `top` (or the roof, if lower), `radius` at its foot and top; it flares at the foot, bulges in the middle and tapers up, with ember seams. `arches[]`: `from`, `to` (both in the hall's walls), `y` (its underside at its middle, 8 or more over the floor), `width` (3 or more), `thick` (2 or more): a natural rock bridge across the hall, rising to its middle and thicker at its ends, under the roof. `bridges[]`: `from`, `to`, `width`, a lit causeway over the lake on the hall's floor. `wells[]`: `at`, `size` (even, 12 or more), a square shaft from the Crag's top to the hall's floor with a keeper stair down its walls. `tunnels[]`: `from`, `to`, `width`, a flat way on the hall's floor, `to` in the hall |
| `secrets` | Optional (K8, #444). The Keep's secrets: `xp`, the XP a keeper earns for each hidden room they find (0 to 1000); `rooms[]`, hidden rooms: `id` (a-z, 0-9 and _, a letter first, 1 to 32 bytes, unique across rooms, levers and keys; the id the server saves, so keep it when the room moves), `name` (shown to players), `at` `[x, z]`, the middle of the door in the face of the wall, `facing` (the way out of the room to the keeper's side), optional `base`, `pass` (the passage from the door to the room, 0 to 16), `width`, `deep` and `height` of the room inside (5 to 24), `opens` (`push`: a cracked wall that opens for good; `lever`: a door a lever opens and closes; `key`: a door of iron bars with a gold lock that a key opens for good), `key` (with `opens: key`), optional `mist` (mist breathes out of the door while it is closed) and `dress` (`treasure`, `books`, `shrine` or `garden`); `levers[]`: `id`, `room` (a room that opens by lever; every such room has one), `at`, `facing`, optional `base` and `banner` (a banner hangs over the lever); `keys[]`: `id`, `name`, `sources[]` (1 to 64) where a keeper finds it: `kind` `rest` (a pale stone with the key on it), `at`, optional `base`. Each key opens a room. At most 64 rooms, levers and keys in all |

The reader refuses a plan whose stone would reach block 511, the
Heartfire's (`keep.Heartfire`), a name used twice, a length that is not positive
or is over 1000, an opening, floor or window that does not fit its
part, a ramp a keeper could not walk, and a wall, tower, hall, statue or
hearth that does not stand on the stone of the Keep under it (the court
its base names: a ledge, a terrace, the Crag's top or the Chasm's floor),
and `turrets`, `banners`, `tiles` or `buttress` with a value it does not
take, a Hearthyard part (K5) that breaks the rules in its row above, and caverns that are not one hall inside the Crag: layers that
gap or overlap, water other than the lowest, a fall that does not land
in the lake or whose pocket is not closed in by rock, a well whose foot
is in the lake, whose middle is not in the hall or that comes within 16
of the cliff, a tunnel that does not reach it.
Every problem is named at once, with the part and the field.
Whether the plan fits the Heart is checked against the land's own Heart
(`worldgen.Land.KeepOutside`, and a worldgen test), not by the reader.

To make a piece: build it in your workshop room (one chunk), then run
`go run ./cmd/keeptool export -save world.emberkeep -keeper NAME -out
data/keep/pieces/NAME.bp` on the saved world. It writes the room as a
blueprint in chunk form 5 and prints its box; name it in `pieces[]`.
It refuses a room with a player's own block (it needs that world's
painted-block table) or a chipped block (a piece keeps whole blocks); the
plan's reader refuses such a piece too.
A piece may be built of any block of the Build Library, the Keep's own
among them (#637).

`go run ./cmd/keeptool plan -out keep.png` reads the game's plan (or
`-file FILE`), checks it with the same reader, and draws it from above
and from the south, one pixel a block, with the outline of the Heart
where it comes inside the picture. It prints the plan's `Rev`, the
Crag's cliff and the Keep's height over the lowest land, and how many of
its columns are outside the Heart, if any. A changed plan is
stamped into every saved world on the server's next start (see "Built so
far" in [The Keep](keep.md)).

### What makes the Keep alive

`data/keep/alive.json` (version 1, #432, part K11 of [The Keep](keep.md))
holds the numbers of the Keep's life, which each game draws on its own:
nothing is sent. It is checked against the plan it dresses (the folder's
`keep.json`, or the game's): a tower or a hall it names must be in the
plan.

| Field | What it is |
|---|---|
| `note` | Optional words for people |
| `flocks[]` | At most 12. Birds circling a tower and never landing: `tower`, by its name in `keep.json`; `birds` (1 to 60); `out_blocks`, the nearest circle out from the tower's wall (2 to 80), and `wide_blocks`, how much farther out the farthest is (0 to 80); `low_blocks` and `high_blocks`, the heights they fly between over the top of the tower's stone (-200 to 200, high at least low); `speed_blocks_s` (1 to 40); `wingspan_blocks` (0.5 to 6). A test holds that every flock's air, at its widest and highest, is empty |
| `wind` | The banners' cloth: `sway_blocks`, how far it moves (0 to 1), and `wave_s`, how many seconds a wave takes to run down it (0.5 to 20) |
| `bell` | The Spire's bell: `hours`, at most 4, of the land's clock it tolls at (0 to 24); `tolls` (1 to 24), one every `every_s` (0.5 to 20); while it tolls the flocks wheel `startle` times as wide (1 to 3) and `lift_blocks` higher (0 to 60) |
| `shafts` | The sun's light through a hall's windows by day: `hall`, by its name in `keep.json`; `long_blocks`, how far into the hall (1 to 120); `strength`, how bright (0 to 1) |
| `spray` | The mist where each waterfall lands: `puffs` for each (0 to 64), rising `rise_blocks` (0 to 80) and spreading `spread_blocks` (0 to 40) over `life_s` seconds (0.5 to 30) |

`playground -validate` checks it with the other data files.

### The Keep's wards

`data/keep/wards.json` (version 1, #443, part K9 of [The Keep](keep.md))
holds where the Keep's monsters live and the rules their wards keep. The
server reads it (see "The Keep's wards" in
[Architecture](architecture.md)). Positions are blocks from the Keep's
middle, x east and z south, as in `keep.json`; a `y` is a range of floors
over the Crag's top, the heights a keeper's feet are at in that place.
It is checked against the plan (the folder's `keep.json`, or the game's)
and the dungeons (the folder's `spring.json`, or the game's).

| Field | What it is |
|---|---|
| `note` | Optional words for people |
| `most_awake`, `most_in_ward` | The most creatures awake in the Keep (1 to 60) and in one ward (1 to 15, at most `most_awake`). 60 and 15 are the ceilings #369's measure set without more work |
| `wake_reach_blocks` | How near a ward a keeper wakes it (0 to 64) |
| `watch_reach_blocks` | How near a ward a keeper is told of its creatures (at least `wake_reach_blocks`, at most 128) |
| `sleep_after_s` | How long after the last keeper left its wake reach a ward sleeps (1 to 600) |
| `heal_after_s` | How long after the last keeper left a ward its creatures are whole again (1 to 600) |
| `back_after_s` | How long after its defeat a creature comes back at its spawn point (1 to 3600) |
| `spawn_clear_blocks` | No creature comes out with a keeper nearer its spawn point than this (0 to 32) |
| `revive_s`, `bubble_s` | The Hearth-Bubble (#609), in the wards and at the encounter sites: how long a friend stands by to help a keeper up (0.5 to 30), and how long after the fall the bubble opens by itself (at least `revive_s`, at most 60). A dungeon's own time is `party.revive` in its file |
| `party_health` | How many times its kind's health a creature has for one to four keepers in its ward, also as they come and go in the fight: the first is 1, then never less, at most 4 |
| `hearthyard` | The Hearthyard: `points`, its outline (at least 3, each on the Crag), and `y`. No ward may overlap it |
| `wards[]` | Each ward: `name` (unique); `points` and `y` as the Hearthyard's; `levels`, its creatures' levels, lowest first (1 to 10); `creatures`, each a `kind` (an enemy of the dungeons' file), a `count` (at least 1; at most `most_in_ward` in all), an optional `level` within the ward's (else the ward's are spread over its creatures, lowest first) and an optional `loot` (`enemy`, the default, or `strong_enemy`: a strong one's drop, `strong_drop` in `loot.json`); `spawns`, one point for each creature, in order, inside the ward and at least `spawn_clear_blocks` plus `wake_reach_blocks` from the Hearthyard. No two wards overlap (their outlines and their `y`) |

A creature's health and harm are its kind's in the dungeons' file times
the band of its level (the dungeon whose foes' level is the highest at
or below it). A test holds that every spawn point has a floor in the
game's Keep. `playground -validate` checks it with the other data files.

### The Keep's loot and bounties

`data/keep/loot.json` and `data/keep/bounties.json` (version 1 each,
#451, part K10 of [The Keep](keep.md)) hold the Keep's chests, its
creatures' drops and the quest board's daily bounties. The server reads
them (see "The Keep's loot and bounties" in
[Architecture](architecture.md)). They are checked against the wards
(the folder's `wards.json`, or the game's) and the gear (the folder's
`gear.json`, or the game's).

A **win** is a gear reward: `essence` (a range, 0 to 1000000, least
first); optionally a `material` (one of `gear.json`'s) with its `chance`
(0 to 1) and `count` (a range, 1 to 1000); `piece_chance` and
`uncommon_share` (0 to 1): a piece at its chance, uncommon at its share
of those, of the weapon in hand's line; `slot` `weapon` for a weapon, or
left out for any slot. A **reward** is a win with `xp` (0 to 5000) for
the keeper and the weapon in hand.

`loot.json`:

| Field | What it is |
|---|---|
| `note` | Optional words for people |
| `chest_reach_blocks` | How near a chest a keeper opens it, across and up or down (1 to 16) |
| `bands[]` | By creature level, in order from level 1 to 10, no gap: `levels` (the band's lowest and highest), `drop` (a win: what a creature drops for each keeper in its ward), `strong_drop` (a win: a creature with `loot` `strong_enemy`), `chest` (a reward: a ward's chest of the band, once a day) |
| `secret_chest` | A reward: a hidden room's chest, once for good. Each hidden room of `keep.json` (`secrets.rooms`) has one, by the room's id, on the room's floor nearest its middle |
| `chests[]` | At most 128 together with the hidden rooms' chests (one per room of `keep.json`). A ward's chest: `id` (a to z, 0 to 9 and `_`, starting with a letter, at most 32, unique and no hidden room's id; saved: never change or reuse one), `ward` (by its name in `wards.json`), `at` (a block column inside the ward). It stands on the ward's highest floor in its column and has the ward's highest level. A test holds that each has a floor in the game's Keep |
| `keys[]` | Optional, at most 64. A place a key of `keep.json` (`secrets.keys`) is found besides its rest: `key` (its id), and `chest` (an id of `chests`) or `ward` (by its name), not both, and `chance` (over 0, at most 1). A keeper who carries the key is not rolled for it |

`bounties.json`:

| Field | What it is |
|---|---|
| `note` | Optional words for people |
| `day_starts_hour` | The hour, server time, the Keep's day starts (0 to 23): new bounties, the wards' chests full again |
| `groups` | How many bounties the board offers a day, one from each group (1 to 6) |
| `board_reach_blocks` | How near the board a keeper takes or claims a bounty (2 to 32) |
| `share_reach_blocks` | How near a friend in a keeper's party counts with them (0 to 128) |
| `bounties[]` | At most 64. `id` (as a chest's), `group` (1 to `groups`; every group has one), `text` (the board's line, at most 48 letters), `goal` and `reward`. A `goal` is a `kind`: `defeat` (`count` creatures in `ward`, of `creature`'s kind if named, which must be one of the ward's), `chest` (open `count` of the Keep's chests; no ward) or `reach` (come into `ward`; `count` 1); `count` is 1 to 100 |
| `home_bounties[]` | The board's bounties in a world with no giant Keep (`#549`), in the same form. A `goal` is only `defeat`: `count` creatures in `zone` (a zone's id in `world/encounters.json`), of `creature`'s kind if named, which must be one of the zone's. No id is in both lists, and the two together are at most 64. With none, that board is empty |

Each group's bounties come in turn, a day each, from the group's own
place, so a day gives the same offers on every server with the same
file. `playground -validate` checks both files with the other data files.

## When a format changes

A change that makes old files wrong raises the file's `$schema_version`.
The same pull request:

1. Adds a line to "Version history" below: the file, the old and new
   version, and what changed.
2. Updates the doc that describes the file.
3. Adds a migration in the reader where it is cheap: the reader then
   knows the old version too and reads it as the new one. Where it is not
   cheap, the old version is refused with the message above, and the
   history line says what to change by hand.

A change that only adds an optional field keeps the version.

These are the data files. The saved world (`world.emberkeep`) has its own
rule: every save form from 18 on loads in every later version, with an
upgrade step and a saved world in `internal/server/testdata/saves` for
each form (see "Saved worlds carry forward" in
[Architecture](architecture.md)).

### fittings/fittings.json

The small things players put on their builds, in the Build Library's order.
Each entry of `fittings` has `id` (1 to 2999, or 3000 to 3999 for a piece
that glows: `world.LitFitting`), `piece` (a file in `data/pieces`, at most
64 voxels a side), `name` (at most 24 letters), `group` (its heading, which also
picks its tab of the Library: Doors and Windows go to Doors & Windows, Garden to
Meadow, every other to Furniture) and `mount`: `floor`, `wall`, `ceiling`, or `doorway` for a door, which goes to the
middle of the opening it is put in. A wall piece has its back at z 0.
`words` is optional: more words that find it in a search ("dog" for the
Puppy), beside its name and its group. No two kinds have the same name.
The entries of a group stand together, and the groups are shown in the order
they are in the file, so a new kind goes where a player should see it, with the
next free ID. A piece glows when its palette says `"glow": true` or names the
material `glass_lit`. The tests of `internal/fitting` seat every kind on its
mount, in the open and in a corner, and refuse one that would tip over or does
not touch its wall or ceiling. Look at its picture first (`-sheet-only`, above).
**An ID is in saves for good: add entries, and never take one out or change
its ID.**

### Version history

| File | Old → new | What changed | Pull request |
|---|---|---|---|
| `effects/impact.json` | 1 → 2 | Debris and dust moved to `emitters.json`: each kind lost `pieces` and `puffs`, and the `debris` and `dust` sections went | #204, part 1 (c089270) |
| `effects/vfx.json` | 1 → 2 | The caps of each effects quality moved to `emitters.json` | #204, part 1 (c089270) |
| `effects/impact.json` | 2 → 3 | The `cracks` section went: the ground really carves (`carve.json`) | #203 (4964b21) |
| `effects/vfx.json` | 2 → 3 | `crack_depth` went; its `lift_blocks` is now `decals.lift_blocks` | #203 (4964b21) |
| `keep/keep.json` | 2 → 3 | The optional `caverns` (K7). A version 1 or 2 file still reads; caverns in it are refused | #433 |
| `keep/keep.json` | 1 → 2 | A part's heights are over its own `base`; the optional `chasm`, `ledges`, `terraces`, `ramps`, `statues` and `hearth`, and `open`, `base` and `foot` on walls, towers and halls. A version 1 file still reads: every new field is optional, and a base of 0 is the Crag's top, as in version 1 | #419 |
| `progress/progress.json` | 1 → 2 | The Twists took the place of the perks: `perk_levels` became `twist_levels`, and a weapon's `perks` and `masteries` went. To bring a file along: rename the first, take the other two out, and put the choices in weapons.json's `twists` and `masteries` | #477 |
| `weapons/weapons.json` | 2 → 3 | Each weapon is a file of its own, `weapons/<id>.json`: what was one of `weapons` is now `weapon` | #469 |
| `weapons/mixes.json` | 1 → 2 | Each mix is a file of its own, `weapons/mixes/<id>.json`, with its place in the list in `order`: what was one of `mixes` is now `mix` | #469 |
| `weapons/weapons.json` | 1 → 2 | The Sword & Shield is the first weapon (no `basic`); each weapon's `skill` became `skills`, a list, the signature first, each with an `id` and a `level` | #371 |

Some changes added required fields and kept version 1, so a version 1
file from before them lacks the fields too:

| File | Version | Fields added | Pull request |
|---|---|---|---|
| `effects/impact.json` | 1 | `ground_shape.release_line_blocks`, `release_hold_ms` and `release_fade_ms` | #167 (9427238) |
| `effects/impact.json` | 1 | The `lights` section, and the kinds `stone`, `creature` and `crystal` | #205 (438378a) |
| `weapons/weapons.json` | 2 | A weapon's optional `twists` and `masteries` ([Weapon skills](skills.md#twists-477)). A file without them reads: that weapon has none to pick | #477 |
| `weapons/weapons.json` | 2 | Optional parts of a skill: a shot's `split` and `rolls`; a spot's `after`, `glow` and `leaves`, and `at_far_end` in its `end`; a ward's `pop` and `mends_share` ([Shared parts](skills.md#shared-parts-480)) | #482 |
| `progress/progress.json` | 1 | `level_power`: `weapon_harm`, `keeper_harm` and `keeper_health` | #367 part 1 |
| `progress/progress.json` | 1 | `level_power.below_enemy` and `least_harm` | #367 part 2 |
| `progress/progress.json` | 1 | `awards.daily_first_clear` | #367 part 4 |
| `gear/gear.json` | 1 | `loot.end_boss.ember_forged_pity` | #367 part 4 |
| `gear/gear.json` | 1 | The ten `slots`, the quality `epic` in place of `ember_forged`, and the `stats` of `helm`, `boots`, `gloves`, `amulet` (its `health`) and `main_hand`. `off_family` is gone. A file from before is refused | #604 |
| `dungeons/spring.json` | 1 | Each dungeon's and the end's `foe_level` (a foe's `level` is optional) | #367 part 2 |
| `movement/fluidity.json` | 1 | `combo.split_ms`, `step_ms`, `slash_back_hit_ms` and `finisher_hit_ms`; `step.finisher_blocks` and `finisher_start_ms`; `cancel.finisher_open_ms`; the `finisher` section | #243 |
| `movement/fluidity.json` | 1 | The `relaxed` section | #270 |
| `movement/fluidity.json` | 1 | The `attack` section (`move_share`) | #339 |
| `movement/fluidity.json` | 1 | The `roll` section (`untouchable_start_ms`, `untouchable_ms`) and the `jump_crit` section (`harm_factor`) | #635 |
| `movement/fluidity.json` | 1 | The `block` section, [its values](movement.md#the-held-block-and-the-perfect-parry) | #635 |
| `effects/vfx.json` | 3 | The `build_pop` section | #280 |
| `effects/emitters.json` | 1 | The move `moves.build_break` | #280 |
| `blending/blending.json` | 1 | The crossfade `build-swing` to `build-swing`, which needs `animation/build-swing.json` | #280 |
| `effects/abilities.json` | 1 | `quality.*.glow` and `decals`; the kinds `ribbon` and `decal`, `when` `always`; `sprite`, `frames_s`, `glow_size`, `glow_share`, `pulse_ms` and `pulse_share` | #354 |
| `effects/abilities.json` | 1 | `across_share`, `bow_blocks`, `lift_blocks`, `after` and `when` `after`; `aim` `down`; the ability `bow_draw`; every ability's effect (the game draws none in code) | #355 |
| `effects/abilities.json` | 1 | `beat` on every emitter; `from_level`, `flash`, `weapon`, `ground`; the kind `pool`; the abilities `gather_sword_shield`, `gather_bow`, `gather_fire_staff` and `gather_ember_censer` | #479 |

There is no migration for these: an older file is refused. For
`fluidity.json`, copy the fields from `data/movement/fluidity.json`.

#243 also made `animation/combo.json` and `animation/combo-broken.json`
required clips, and `slash-back.json` no longer a built-in clip. Copy the
two new files into an older data folder, and delete its `slash-back.json`:
otherwise it loads as a new movement of its own. Bring an old
file to version 3 by hand, as below. Then run `-validate` on the folder.

To bring an `impact.json` from version 1 to 3:

1. Delete `pieces` and `puffs` from each kind.
2. Delete the `debris`, `dust` and `cracks` sections. Tune debris and
   dust in `emitters.json` instead.
3. Add each of these that the file does not have. Copy them from
   `data/effects/impact.json`, then tune them:
   - the `lights` section;
   - `kinds.stone`, `kinds.creature` and `kinds.crystal`;
   - `ground_shape.release_line_blocks`, `release_hold_ms` and
     `release_fade_ms`.
4. Set `"$schema_version": 3`.

To bring a `vfx.json` from version 1 to 3:

1. Delete the `quality` section. Set the caps of each effects quality in
   `emitters.json` instead.
2. Add a `decals` section with `lift_blocks` set to the value of
   `crack_depth.lift_blocks`.
3. Delete the `crack_depth` section.
4. Set `"$schema_version": 3`.

A version 2 file starts at step 2 of each list. A version 2
`impact.json` already has the fields of step 3.

To bring a `weapons.json` from version 2 to 3, put each weapon of the list in
`weapons/<its id>.json` as `{"$schema_version": 3, "weapon": {…}}`.

To bring one from version 1 to 2:

1. Add the Sword & Shield first, with no `basic`: copy it from
   the version 2 file of that time (`git show b8d345b4:data/weapons/weapons.json`).
2. In each other weapon, rename `skill` to `skills` and put its object in
   a list.
3. Give that skill `"id"` (`rain_of_arrows`, `burning_ground`,
   `ring_of_embers`) and `"level": 1`.
4. Set `"$schema_version": 2`.

## What a tool may import

A tool imports only shared packages and data: the rig, the poses and
clips, the creatures, the effects, the carving rules, the world's blocks
and the UI kit. It never imports the game, the server, the network or the
game state. Then a split into a repository of its own stays cheap (see
#221 for when to do that).

The rule is a test: `internal/boundary`. It runs `go list -deps` on
`./cmd/playground/...` and `./tools/...`, and fails when a tool reaches a
denied package. The failure names the chain, for example:

```text
cmd/playground imports internal/hexgrid (who owns which land): cmd/playground -> internal/worldgen -> internal/hexgrid
```

Denied: `cmd/emberkeep`, `cmd/emberkeep-server`, `cmd/launcher`,
`internal/server`, `internal/client`, `internal/host`,
`internal/identity`, `internal/worldgen`, `internal/hexgrid` and
`internal/update`. The list is `Denied` in `internal/boundary`.

`internal/proto` and `internal/wire` are allowed for now. The carving
rules (`internal/carve`) give their results as `proto` events and measure
them with `wire`, and a creature's attacks are named by `proto`'s
numbers. Neither holds a connection or game state.

## Checking a data folder

```sh
./bin/playground -validate DIR
```

It reads every data file in `DIR` with the game's own readers, the same
checks as `-data`, and opens no window. `DIR` is laid out as the source's
`data` folder.

- Each problem prints on its own line, with the file and the field.
- Every required field a file leaves out is named in the same run, each
  on its own line, for example:

  ```text
  problem: tool-data/effects/impact.json: no "lights"
  problem: tool-data/effects/impact.json: kinds: no "stone"
  ```

  A field inside a section that is left out is not named again. A
  misspelt or unknown field, or a value of the wrong type, is named
  first and alone: a misspelling is often the cause of a field left out.
- `viewmodel/viewmodel.json`, from before #641, is ignored, whatever is in it.
- `keep/keep.json` is checked with the Keep's reader (#383).
- `pieces/*.json` are checked with the pieces' reader (#459), each file
  on its own.
- `fittings/fittings.json` is checked with its reader and the folder's
  pieces, or the game's for a piece that the folder does not have.
- `quests/*.json` are checked with their reader (#461), each file and then
  against each other, and with the quest checker (#465, `internal/questcheck`):
  that every name is there and every quest can be finished. A line `look at:`
  is advice about the words and fails nothing. That a keeper can walk to every
  place needs the game's land, which a tool may not reach (above), so
  `go run ./cmd/questtool check -data DIR` checks it, with the rest; and
  `go run ./cmd/questtool map -data DIR -out quests.svg` draws which quest
  opens which. See [Writing a quest](quests.md#writing-a-quest).
- `audio/` is checked as a whole, because its files name each other (docs/audio.md):
  a folder has all of the sound files or none. The sound events that the
  folder's clips name are looked up in them, or in the built-in ones.
- The `vfx` and `cue` names of creatures' clips are looked up in the
  folder's effect files, or in the built-in ones (docs/animation.md,
  "Effects and cues at a bone").
- A part that is not in the folder is skipped and named: the game uses
  its built-in one. A partial folder is fine.
- Versions of a clip (`animation/slash_v2.json`) are read as versions.
- A `.json` file that is not a data file of the game is listed as not
  checked, so a file in the wrong place is seen.
- The last line is `OK: …` and the exit code 0, or `FAIL: …` and 1. A
  folder with no data files fails.

The shipped data is checked on every pull request: each reader's tests
load the shipped files, and a test runs `-validate` on `data/`.

### The design branch

GitHub does not check a `design/**` branch. Before its data files go to
main, run the playground of main with `-validate` on each folder named
`tool-data` under `design/`: `go run ./cmd/playground -validate FOLDER`.

## The server's tests

`internal/server` has the most tests, and each makes a whole server. They
run side by side, so the package takes about a minute on a Mac, not about
19 (#439):

- Every test there starts with `t.Parallel()`. A test holds this
  (`TestEveryTestRunsInParallel`).
- A test that must run alone is named in `alone` in `parallel_test.go`:
  one that measures the process's CPU, or one that changes the whole
  process (`fluidity.Use`, `carve.Use`, `pose.AimFrom` and the like,
  `os.Setenv`, `os.Chdir`). Go runs these before the parallel tests
  start. The same test fails a parallel test or a helper that makes such
  a change: a test beside it would run with the change.
- A test's server starts from a copy of a world generated once for its
  seed and players (`main_test.go`, `world.World.Clone`), not from a new
  one. `TestANewServer` checks a server's world against a fresh one.
- A test changes only its own server: no package variables, environment
  or working folder, and files only in `t.TempDir()`.

## The checks

GitHub runs no checks on a pull request or on main. They run on your own
machine. "How we work" in `CLAUDE.md` says why the small check is the usual one:

| When | What to run |
|---|---|
| Before a merge | `make quick`, five minutes at most: format, vet, build, the tests of the packages that changed, and what a tool may import. Of `internal/server` and `cmd/emberkeep`, which take many minutes, only the tests in changed test files, and those for saved worlds and for joining a game. `QUICK='TestName' make quick` adds a test |
| Once per release | `make gate`: format, spoken lines, vet, all the tests, build |
| On main, before a version is tagged | `make release-check`: every program of a release builds for the Mac, Windows and Linux |
| On a version tag | `release.yml` builds, signs and publishes the release. It runs no tests |

The tests run only on the machine of whoever changes the code, so a fault that
only Windows or Linux has is not found before a release. When a change may work
another way there (files, paths, the network), try the game on Windows before
the tag. `GOARCH=amd64 go test` on a Mac shows a difference in the rounding of
numbers.

`make release-check` needs an Apple Silicon Mac and `brew install mingw-w64`.
See `scripts/release-check.sh`.
