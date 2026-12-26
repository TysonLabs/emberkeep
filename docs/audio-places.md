# The sounds of places, the Keep, animals, and the music

What is in the files `places`, `zones`, `keep`, `wildlife` and `music` of `data/audio`, and when each sound is meant to be heard. The formats are in
[Sound](audio.md). **Built:** the recipes, events, places, and music states, and the game plays them ([Sound](audio.md), "The director").
No one has approved them by ear yet; only the fire, the meadow, the cavern, the stream and the first eight bars of the land's
tune come from test sounds that the owner approved.

## Places

Every zone of `audio.Zones` has a place. Beds are quiet: the birds and the things near by are what a player notices.

| Place | Zones | Bed | Now and then |
|---|---|---|---|
| `land.meadow` | `land` | Wind by day, a lower one at dusk with one cricket, night wind with three | Five birds by their hours, leaves; an owl and frogs at night |
| `land.shore` | `shore` | Small waves, over a softer wind | Fewer birds, frogs from dusk, fish |
| `land.home` | `hearth`, `friend` | The land's, softer: the fire is what is heard | Fewer birds, leaves |
| `land.grounds`, `land.workshop` | `grounds`, `workshop` | Soft wind; a quiet room | Two birds; nothing |
| `land.cavern` | `cavern` | Low air and drops | Drips, a pebble |
| `keep.grounds` | `keep` | Wind along high walls | Banners, a crow, an owl at night |
| `keep.<ward>` | The four wards, `middle_ward`, `spire_court` | Garden: the land's and bees. Barracks: wind. Library: a hush. Forge: cold furnaces that breathe. Higher up: thin, wide wind, and at the Spire the Heartfire | Each ward its own: butterflies; ropes and practice; pages; chains; banners; chimes |
| `keep.great_hall`, `keep.chapel`, `keep.great_cavern` | The same names | A large warm quiet; the hall hums a chord; the Ember Root's hum | Creaks; one small bell; drips |
| `dungeons.<dungeon>` | The four dungeons | Still water; air under glass; wind in a hollow trunk; leaves and a green hum | Drips, glass that ticks, creaks, chimes |

**The day:** the dawn birds sing from 4:30 to 7:30, the day's from 5:00 to 20:00 at the most, the last one from 17:00 to 19:30. The night's bed starts at 19:45.

**Between places** the beds cross-fade in 2 s. At a corner of three zones they stay within 2 dB of one alone. A call whose time ran out while
the player was in another place is not made on the way back: it waits for a new time, so that a place does not call all at once.

**Sources** sound wherever they are: embers, torches, running and falling water (`land.meadow`), and the fountain, great fires, forges and
ovens, kettles, bees and the giants' clock, by their pieces (`keep.grounds`).

### The five leveling zones

**Made, but not played yet** (#607). The recipes are in `recipes/zones.json`. The director gives a zone's id from `data/world/zones.json` on
its hexagons, after a cave and a hearth and before the shore, as soon as `audio.Zones` lists it. That list has none of the five yet. So
there are no events and no places for these sounds, which would only take memory: a zone still sounds like `land`, or like `shore` by open
water.

| Zone | Bed | Now and then |
|---|---|---|
| `mossy_meadowlands` | `zones.meadow_breeze` by day; the land's dusk and night wind | The land's birds, `zones.bee` by day, leaves |
| `goblin_crags` | `zones.crags_wind`: a canyon that whistles softly | `zones.crystal_chime`, `zones.scree`, `zones.goblin_clatter` far off |
| `bubbling_bog` | `zones.bog_muck`; at night `zones.bog_night`, its crickets, over it | `zones.muck_bubble`, drips, creaking wood, frogs from dusk |
| `whispering_amberwood` | `zones.amber_wind`: wind in dry leaves | `zones.lantern_chime`, `zones.leaf_fall`, `zones.wisp_shimmer`, an owl at night |
| `dragons_mountain_keep` | `zones.mountain_rumble`: low, under a thin high wind | `zones.ember_crackle`, `zones.falling_stones`, `zones.far_dragon` |

Each bed is to be played at -30 to -29 LUFS, as the land's by day is (-29.2), and the crickets of the bog at -39. No call is to have a priority, so
that a warning, a voice or a ping always goes before it.

## Events that code asks for

| Event | When |
|---|---|
| `keep.bell` | One toll of the great bell. The director plays it once for each toll of `data/keep/alive.json`, at the Spire. While a quest that the game offers has still to give it back (`told.lasts`), `quests.bell_silent` plays in its place |
| `keep.heartfire`, `keep.arch_hum` | Loops: at the Heartfire; in a dungeon's arch |
| `keep.lever`, `keep.door_open`, `keep.lock_open`, `keep.lock_shut` | A lever goes over; a hidden door slides; a gold lock opens, or has no key |
| `keep.key_take`, `keep.secret_found` | A key is taken; a hidden room is found, or a waystone is lit |
| `keep.chest_open`, `keep.chest_empty` | A chest opens; it is empty for today |
| `keep.board_open`, `keep.bounty_take`, `_count`, `_done`, `_claim` | The bounty board, by the moments of `KeepNote` |
| `keep.cat_purr`, `keep.hen_cluck` | A cat that closes its eyes at you; a hen |
| `wildlife.<animal>_call`, `wildlife.<animal>_flee` | For each id in `data/wildlife/wildlife.json`: now and then, near one that is calm; and as one runs or flies off, or rolls up, as the hedgehog does |

`keep.secret_found`, `keep.board_open` and the bounty's have no place: the player hears them wherever they stand.

## Music

One road of 20 bars in D, at 96 beats a minute, lies under the land's day, its night, the Keep and the deep. So the two fight layers fit over
all four, and a fight never needs a tune of its own.

| Recipe | What | Heard |
|---|---|---|
| `music.land_calm` | Harp, flute and a soft bed | The land, 5:30–9:00, 11:30–14:30, 16:00–18:00 |
| `music.land_night` | Slow harp and a music box | The land, 19:30–23:00 and 1:30–4:00; the Keep at night; the Glasshouse and the Elemental's Garden |
| `music.keep_calm` | Slow horns, a big harp, a bell | The Keep, by parts of the day; its halls always |
| `music.deep_calm` | Few chimes over a hum | Caverns, the Root Cellar, the Old Tree Hollow |
| `music.hearth` | A lute in three | A home, mornings and evenings; the workshop |
| `music.land_fight` | Low strings and soft drums: the first fight layer | Every fight |
| `music.land_fight_high` | Horns, quick strings, a shaker: the second | Fights in the Keep, caverns and dungeons |
| `music.boss` | A round dance in D minor; the land's tune comes in, in major, for its last eight bars | A boss |
| `music.theme` | The land's tune with the whole band | The menu |

- **Between its hours there is no calm music on purpose**: the birds and the wind have the land to themselves for a while.
- To change a tune, change it in every recipe that plays it: the flute of `land_calm`, the horns of `land_fight_high`, and the theme's and the boss's.
- Keep 20 bars and 96 beats in the four calm pieces and the two fight layers. A new stem over them follows the same chords:
  `D Bm G A, D Bm G A, G A F#m Bm, G D Em A, Bm G D A`.
- Finished, a stem of 50 s takes 19 MB of memory, and all the music 173 MB. The library should hold only what is near.

## Tones in a loop

A steady tone in a loop with `cross_ms` must make a whole number of turns in the loop's length (`length_ms` − `cross_ms`), and so must its waves.
If not, it dips where the end is folded over the start. The pitches in these files are rounded for that: 146.7586 Hz and not 146.8.
