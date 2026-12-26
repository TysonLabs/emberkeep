# Sound

How Emberkeep sounds, and the contract between the parts that make it. Every sound is made by code from recipe files: no
recordings, and no AI model for effects or music. People speak by [Spoken lines](speech.md).

**Built now:** the file formats, their readers and checks, the types and interfaces below, the synth and the sound tool
([The synth and the sound tool](soundtool.md)), the mixer, the library, the player and the director. The game plays sound.
**Not built yet:** marks in the clips: no clip has `events` yet, so a swing follows the blow's
hit time. A creature's clip may start sounds, and none does yet (see [Sounds in a clip](#sounds-in-a-clip)). Nobody has judged most of the sounds by ear.

## The parts

```text
data/audio/recipes ──► synth.Maker ──► audio.Library ──┐
data/audio/events, places, music, voices ──────────────┤
game code ──Cue──► director ──Play, Listen──► audio.Mixer ──Mix──► cmd/internal/sound ──► loudspeaker
clip "events" ────►                                          └──► a WAV file (cmd/soundtool)
```

| Part | Where | What it does | What it gives the others |
|---|---|---|---|
| Synth | `internal/synth` | Makes samples from a recipe. The same recipe and variation give the same sound | `synth.New(bank) Maker` |
| Mixer | `internal/audio/mixer.go` | Lays playing sounds together: distance, left and right, walls, water, rooms, groups, limits | `NewMixer() Mixer` |
| Library | `internal/audio/library.go` | Makes the sounds in the background and keeps them | `NewLibrary(tables, maker, lines) Library` |
| Player | `cmd/internal/sound` | The one raylib stream, reading the spoken lines' MP3s, a computer with no device | It calls `Mixer.Mix` |
| Stage | `internal/soundstage` | The part of the director that needs no window: loops, beds, calls, walls and the music's states | `audio.Cues`, `Loop` and `Frame`, for the director and for scenes |
| Director | `cmd/emberkeep/audio_*.go` | Turns what happens in the game into sounds; steps, places and music | Nothing: it watches the game |
| Tool | `cmd/soundtool` | Renders to files, checks numbers, draws spectrograms | |

The types and interfaces are in `internal/synth/doc.go` and `internal/audio/engine.go`; their comments are part of this
contract. Work against the interface: a worker whose neighbour is not ready writes a small fake in a test.

- `internal/` never imports raylib.
- `Mix` runs on the audio thread. It never allocates, never waits for the game and never reads a file or a table. All other
  methods are called by the game's thread and return at once.
- A `synth.Sound` is never changed after it is made.
- A sound that is not made yet is silent. The game never waits for one.
- Tests, `-screenshot` and `-bench` have no director: `g.snd` is nil, and its methods then do nothing. The playground, uisheet and the
  launcher have none either. None of them opens an audio device.

## Names and files

Every name is `family.thing`, in small letters, digits and `_`: `hits.stone`. **The family is the file's name**, so
`hits.stone` can only be in `hits.json`. Each worker owns whole files, two workers never share one, and no two files hold the
same name. An event and a recipe may have the same name; they are in different folders.

| Folder of `data/audio/` | Holds |
|---|---|
| `recipes/` | How each sound is made |
| `events/` | Which recipe each game event plays, how loud, how far, how many variations |
| `places/` | What each place sounds like by the hour |
| `music/` | Pieces and when they play |
| `voices/` | How each character's spoken lines are heard |

Families of recipes and events, one owner each:

| File | What |
|---|---|
| `weapons.json` | Swings, shots and blocks of the first four weapons |
| `skills.json` | The skills of the first four weapons, by the effects' names |
| `herb_satchel.json`, `great_axe.json`, … | A weapon built after the first four: its basic attack and its skills |
| `creatures.json`, `bosses.json` | Creatures; the bosses and their phases |
| `hits.json` | What a hit lands on, healing, burning, downed and up again |
| `movement.json` | Steps, jumps, landings, rolls, water |
| `building.json` | Placing, breaking, chipping, stamps |
| `places.json` | Beds, birds, fires, water |
| `keep.json`, `wildlife.json` | The Keep's things; the animals |
| `menus.json`, `progress.json`, `quests.json` | Menus; XP, levels, loot, party; quests |
| `loot.json` | One chime for each rarity of a piece that lands (#604), from one tap to a bell and a choir |
| `mixes.json` | One sound for each mix that says "it worked", by the mix's id |
| `old_keeper.json` | The party's lantern, the call, and the Old Keeper's visit |
| `echoes.json` | Each Echo's funny moment, by its id; the three leaves; an Echo learned |
| `codex.json` | A new mix for the Codex, and a new page |
| `far.json` | What is heard from the other end of the Keep in a talk: a crash, a splash, a cow, a pebble |
| `music.json` | The stems of the pieces |
| `base.json` | Recipes that several families use as layers. The synth's owner has this file |

What the files `places`, `keep`, `wildlife` and `music` hold, and when each sound is heard: [The sounds of places, the Keep, animals, and the music](audio-places.md).

`places/` and `music/` have one file per area: `land.json`, `keep.json`, `dungeons.json`. `voices/` has only `voices.json`. A new
file needs no code: the readers read every file there.

**Event names say the thing and its moment**, so that code can build them:

- A skill's effect: `skills.<effect>_<moment>`, with the effect's name in `data/effects/abilities.json` and `start`, `travel`,
  `hit`, `loop` or `end`: `skills.fire_bolt_travel`. `_start` begins with the clip, not at the hit: its peak or release falls on the
  clip's `hit_ms`, so a changed `hit_ms` needs a changed recipe. Shield Slam has no effect name and is `skills.shield_slam_<moment>`.
  A weapon built after the first four has its own family in place of `skills`: `herb_satchel.tea_time_loop`, for its basic attack too
  (`laterStem` in `audio_later.go`; the moments are in [How to build a weapon](weapons.md), "The sounds").
- A creature: `creatures.<creature>_<moment>`, with its folder's name in `models/creatures` and `spawn`, `idle`, `move`, `windup`,
  `attack`, `hurt`, `dizzy` or `defeat`: `creatures.sproutling_windup`. The two that lob a seed also have `splat`, for when it lands.
  The Bubbling Bog's four (#567) have no sounds of their own yet and borrow another's: the Barf Blob the Mire Newt's, the Bog Goblin
  Mage the Bloom Spitter's, the Swamp Bear the Brambleback's, the Barf Hound the Cinderhound's (`borrowedVoices` in `audio_fight.go`).
  So do four of the Mossy Meadowlands' (#570): the Mossy Ruin Golem the Old Rootmother's, the
  Meadow Snake the Mire Newt's, the Glasswing Moth the Bloomwarden's, the Vine Lash the Bloom Spitter's. The ducks make no sound yet.
  So do the Goblin Crags' five (#575): the Goblin Scavenger the Sproutling's, the Sapper the Mire Newt's, the Shaman the Bloom
  Spitter's, the Crag Troll the Brambleback's, the Crystal Troll Boss the Old Rootmother's.
  So do the Whispering Amberwood's five (#576): the Lantern-Cap Myconid the Sproutling's, the Hollow-Gourd Scarecrow the
  Drowned Gardener's, the Shrine-Bound Will-o'-Wisp the Bloom Spitter's, the Amber Treant the Old Rootmother's, the Elder
  Owlbear the Brambleback's. The wisp floats and has no footsteps.
  The Acorn Slinger has a voice of his own, and more moments: `notice`, `boast`, `gloat`, `empty`, `panic`, `dig` and `puffed`
  for his moods (`moodWords` in `audio_fight.go`), `bomb`, `fuse` and `bang` for the giant acorn, and `load` and `fwoomp` for the
  bazooka. Hear them all with `go run ./cmd/soundtool listen -data data 'creatures.acorn_slinger_*'`.
  So do the mountain's six (#578): the Skeleton Warrior the Sproutling's, the Skeleton Mage the Bloom Spitter's, the Keep Phantom the
  Bloomwarden's, the Ashen Dread-Knight the Old Rootmother's, the Cinder-Scale Hatchling the Cinderhound's, the Obsidian Gargoyle the
  Brambleback's. The Keep Phantom floats and has no footsteps.
- A boss: `bosses.<attack>_windup` and `_attack`, with the attack's name in `data/dungeons`, `bosses.<boss>_<phase>`,
  `bosses.blossom_mending_<start, loop or end>`, `bosses.fight_start` and `bosses.fight_won`. A boss's attack plays these instead of its
  creature's own `windup` and `attack`.
- What a body does with a weapon: `weapons.sword_swing`, for the marks in clips (below).
- A step: `movement.<step, jump or land>_<ground>`, with `grass`, `earth`, `stone`, `wood`, `sand`, `snow`, `leaves`, `metal`, `cloth`,
  `water`, `tile`, `glass`, `ember`: `movement.step_grass`.
- A block: `building.<place, break or chip>_<ground>`, with the same grounds. Water has no `chip`.
- A hit: `hits.<what was hit>`. `hits.light`, `heavy`, `massive` and `ground` say how strong it was and are laid over that.

A name that no file has is silent, and is logged once. So code may ask for a sound before its worker has made it.

## Recipes

`data/audio/recipes/<family>.json`, read by `internal/synth` (`recipe.go`). Look at the samples there.

```json
{
  "$schema_version": 1,
  "recipes": {
    "hits.soft": {
      "about": "A soft hit on a leafy creature: a thud and a rustle",
      "seed": 210,
      "layers": [
        {
          "noise": {"colour": "pink"},
          "length_ms": 160,
          "filters": [{"pass": "low", "hz": 900, "q": 0.7}],
          "envelope": {"hit": {"attack_ms": 3, "decay_ms": 35}},
          "gain": 1.4
        }
      ],
      "peak": 0.8
    }
  }
}
```

The layers are made and added together. Then, in this order: `drive`, `room`, the cut to `length_ms`, `loop`, `peak`,
`fade_out_ms`.

| Recipe's field | What it is |
|---|---|
| `about` | What it is, for the people who listen |
| `seed` | Its random numbers. Another seed is another take |
| `layers` | 1 to 64 (below). Add a new one at the end: the others then stay as they were |
| `bpm` | The beat of the layers' `notes`. Only with notes |
| `drive` | Warmth: loud peaks are bent, as tanh(x × drive) / tanh(drive). Optional |
| `room` | `seconds` it rings, `size` (0.5 a cupboard, 1.8 a cavern), `damp` (0 bright to 0.99 soft), `wet` (0 to 1). Optional |
| `length_ms` | Cuts the sound. Left out, it lasts until everything has rung out. A loop needs it. At most 120 s |
| `loop` | One of `cross_ms` (the last part is folded over the first with equal power; the loop is that much shorter) and `"ring": true` (what rings on past the length is laid over the start; the length is exact). Music uses `ring` |
| `peak` | The loudest sample, at most 0.89 (−1 dB). How loud it plays in the game is the event's `gain` |
| `fade_out_ms` | Optional, 30 when left out |
| `vary` | How much variations differ as a whole: `semitones` and `gain` (a share), each way. Optional |

A **layer** has exactly one maker:

| Maker | Fields | For |
|---|---|---|
| `noise` | `colour`: `white` or `pink` | Air, wind, fire, a crack |
| `tone` | `hz` (a value, below), `harmonics` (the loudness of the pitch, twice it, three times...) | Thumps, horns, flutes, birds |
| `struck` | `material` (`stone`, `wood`, `metal`, `bell`, `chime`) or its own `modes` `[ratio, loudness, seconds]`; optional `hz`, `ring` (times as long), `twin` (a second one a little off pitch: 1.0022) | Things that are hit and ring |
| `string` | `hz`, `bright` (0.01 to 1), `ring_ms` | A harp, a bow's string |
| `grains` | `of` (`noise` or `bubbles`), `per_second`, `low_hz`, `high_hz`, `grain_ms` | Gravel, leaves, sparks, drips |
| `voice` | `say` (made-up letters), `hz`, `semitones`, `rate`, `tract`, `breath`, `rough`, `wobble` | Creatures. Never words: people speak by [Spoken lines](speech.md) |
| `recipe` | `name`, optional `speed` | Another recipe, of any family, in the variation of the same number. Not a loop; at most 4 deep |

and these, applied in this order: `peak` (made this loud first), `drive`, `filters`, `envelope`, `gain`, `pan`.

| Layer's field | What it is |
|---|---|
| `at_ms`, `length_ms` | When it starts and how long it is. `noise`, `tone` and `grains` need a length; the others last until they have rung out |
| `filters` | Up to 4, one after the other: `pass` (`low`, `band`, `high`), `hz` (a value), `q` (0.7 is plain, 3 narrow) |
| `envelope` | Its loudness over time: one of `hit` (`attack_ms`, `decay_ms`), `swell` (`top`, the share of the length where it is loudest, and `sharp`) and `points` (a value from 0 to 1), and optional `waves`. For `grains` it is how loud a grain is by when it starts |
| `gain` | 0 to 4 |
| `pan` | −1 left to 1 right. Any `pan` or `room` makes the sound stereo. Two layers of wind at −1 and 1 make a wide bed. A sound with a place in the world is heard as one point: its two sides are added |
| `vary` | `semitones` (moves pitch and filters together, not the length), `gain` and `at_ms` (drawn for each note), for this layer |
| `notes` | `[[note, beat, beats], ...]`: plays the layer once for each. The MIDI note sets the pitch, so leave `hz` out; a tone's `hz` is then a multiple of the note's pitch, 1 for the note itself. A recipe as a layer is played as written at note 60. `beats` of 0 leaves the length to `length_ms` or the maker. A swell stretches with each note |

A **value** is a number, or changes while the layer sounds:

```json
{"points": [[0, 260], [350, 1500], [1000, 300]], "ratio": true, "waves": [{"hz": 5, "depth": 0.02, "in_ms": 400}]}
```

`points` are `[ms, value]`; `"share": true` makes the times shares of the layer's length, 0 to 1; `"ratio": true` moves as the ear hears
pitch; `"drop": {"by": 1.6, "ms": 18}` starts higher and falls, as a drum does; `waves` swing it. The code that works values and
envelopes out is `Curve.At` and `Envelope.At`, so every maker hears them the same.

**Variations.** Variation 0 has no `vary`: it is the sound as written. Each other one draws its `vary` from its own seed. The
grains and noise differ in every one. `synth.LayerSeed` gives each layer's seed.

A kind of sound that the makers cannot make is a wish to the synth's owner. Nobody adds a second synth.

## Events

`data/audio/events/<family>.json`: `{"$schema_version": 1, "events": {"hits.soft": {...}}}`.

| Field | What it is |
|---|---|
| `recipe` | What it plays |
| `group` | `effects`, `menus`, `voices` or `places`: whose loudness it follows |
| `variations` | 1 to 16. At least 4 for steps, hits and swings. The library never gives the same one twice running |
| `gain` | 0 to 2 |
| `distance` | `near` and `far`, in blocks: all of it up to `near`, nothing from `far` on (at most 400). Left out, it is heard the same everywhere, as a menu is |
| `loop` | `true`: it plays until it is ended. Its recipe is a loop too |
| `most` | How many at once; the oldest gives way. Left out: 8 |
| `gap_ms` | The least time between two starts |
| `priority` | 0 birds, 50 most things, 100 what a player must hear, such as an enemy's wind-up. The lowest gives way when the mixer is full |
| `duck` | How far music and places step back while it plays, 0 to 1 |

## Places

`data/audio/places/<area>.json`: `{"$schema_version": 1, "places": {"land.meadow": {...}}}`.

| Field | What it is |
|---|---|
| `zones` | Where it is, from the list `audio.Zones`. The director gives the zones the player is in, the smallest first, and the first one that a place has decides. Two places never share a zone |
| `room` | How it echoes, as a recipe's room. Left out: open air |
| `beds` | Loops that lie under it: `recipe`, `gain`, optional `hours` |
| `calls` | Sounds now and then around the player: `event`, `every_s` `[least, most]`, `away` `[least, most]` in blocks, optional `hours` |
| `sources` | Sounds that things in the world make: `event` (a loop with a distance), `blocks` (by name, and `running water` and `falling water`; `audio.BlocksNamed`) and `pieces` (of `data/pieces`). They sound in every zone. The nearest `most` are heard |

`hours` is `{"from": 21, "to": 5}` on the game's clock (`internal/daytime`) and may go over midnight. One part of the day gives way to
the next over half an hour of the game (`Hours.Share`).

## Music

`data/audio/music/<area>.json` holds `pieces` and `states`.

- A **piece** has 1 to 6 `stems` (each a recipe that loops with `ring`), `bpm` and `beats` in a bar. Every stem has the same
  `length_ms`, and they start on the same sample, so a layer can come in at any moment. `"once": true` plays it one time.
- A **state** says when: a `mood` of `audio.Moods` (`menu`, `calm`, `fight`, `boss`, `won`, `feast`, `lullaby`), optional `places` and
  `hours`. The state that fits with the highest `priority` plays; two states of one mood never have the same. It gives the
  `piece` and each of its `stems`' gain. `start` is `now` or `bar`; `fade_in_ms`, `fade_out_ms` and `hold_ms` (the least time it stays) make the change soft.
- Two states of one piece only move its stems: this is how a fight comes in over the calm bed.

## Voices

`data/audio/voices/voices.json`: `voices.<character>`, with the character's id in `data/quests/cast.json`, or `hero`, who reads the answers: `gain`, `duck`, optional `distance` and
`room` (its own echo: a ghost). The lines themselves are `data/speech/<character>/<id>.mp3`, made by [Spoken lines](speech.md). Creatures have recipes, not
voices.

## Sounds in a clip

A clip, a person's or a creature's, may start sounds:

```json
"events": [
  {"ms": 120, "sound": "weapons.sword_swing"}
],
```

- `sound` is an event's name. The times are in order, and not after the clip's end; in a loop they are before it. At most 32.
- A creature's clip may also start effects and cues at a bone, in the same `events`:
  [Effects and cues at a bone](animation.md#effects-and-cues-at-a-bone).
- The playground's clip editor keeps them, and refuses to end a clip before its last sound.
- The director plays a mark when the clip's time passes it: `pose.SoundsBetween(marks, before, now)`. Use the clip's own time. The bow's clip
  waits in its wind-up while the player draws, and its loose is not heard before it is let go.
- **The sounds in a creature's clip** (#639, `cmd/emberkeep/audio_clips.go`) play in the clips the game plays: its attacks and specials, its
  flinch (`hurt.json`) and its fall (`death.json`). They sound from the middle of its body, with the event's own distance, volume and `most`.
  Each starts once, also when one frame passes several; one that comes more than `audio.Late` after its time is left out. An attack
  stretched to a longer wind-up stretches its marks, and the flinch, played in 250 ms, draws its marks together.
- The game plays some sounds of a creature by itself: `creatures.<folder>_windup`, `_attack`, `_splat`, `_hurt` and `_defeat`, or its boss
  attack's `bosses.<name>_windup` and `_attack`. A mark in the same clip that names one of them for that moment is left out, so it is
  not heard twice. Name another event in the clip to add to it.
- A clip that is stopped starts no more sounds, and ends those that loop.
- Marks are for what the body does: a swing, a grunt, a foot. What a hit lands on comes from the server's event, not from the clip.
- The server reads the marks with the clip and does nothing with them. The network and the saved world do not change.

## The mixer

`internal/audio/mixer*.go`. The game's thread and the audio thread never wait for each other: each sound has a mailbox that holds
the newest wish of the game, and the audio thread takes it at the start of a block.

- **How far.** All of a sound is heard up to `near`; from there it is (near / away)^0.7 × (1 − t²), with t from 0 at `near` to 1 at `far`
  (`audio.Carries`). It also gets duller with distance.
- **Left and right** follow `Listener.Yaw` (0 looks along +X, and +Z is then on the right). A sound is as loud on whatever side it
  is, and is never in one ear alone.
- **Walls and water.** `Muffle` 1 lets only the low part through, at 40% of the loudness. Under water, effects and places are dull.
- **Rooms.** Sounds with a place, and effects without one, go into the place's room, more of them the farther off they are. Menus and
  music never do. The echo of a room that was left fades in 0.4 s.
- **Too many.** 64 sounds play at once (`audio.MaxVoices`). Then one that is fading out anyway goes first, then the lowest `priority`, then
  one that plays once before a loop, then the oldest. When everything matters more than the new sound, `Play` gives 0.
- **`Play.At`.** Sounds of the same `At` start on the same sample when it is still to come, so give it 0.05 s from `Now` or more. A **loop**
  whose `At` has gone by joins in where it would be by now: a stem of music can start late and is in step.
- **`Gain`** takes the place of `Play.Gain`; the event's own gain stays. `Stop` twice: the shorter fade counts.
- **Ducking** follows the loudest `duck` of what is heard now. A sound far off pushes music back less, and one out of hearing not at all.
- **Never too loud.** A limiter turns the whole mix down above −1 dB and lets go in about 0.2 s.
- Nothing jumps: every change of loudness, side or dullness takes at least a few ms.

**What it costs.** `go test ./internal/audio -run xxx -bench Mix` gives the share of the time that the audio callback has (10 ms for 480 samples).
With 64 sounds, all pitched, filtered and in a room, it is about 2% on an M3 Max, with no allocations. Other computers are not
measured yet: `Player.Load()` gives the usual and the worst share while the game runs, and how many blocks were late.

## The library

`internal/audio/library*.go`. `OpenLibrary` makes every variation of every event in the background: what was asked for first, then each
event's variation 0, then the others, and in each the highest `priority` first. Beds, music and spoken lines are long, so they are only in
memory after they were asked for: ask with `Recipe` or `Line` until it is not nil. `Take` gives nil until a variation is there. The sounds in memory
take about 256 MB. Above that, those not asked for in the last 30 s go and come back when they are asked for: first the long ones, then the
variations that matter least. Each event's first variation always stays (157 MB for all of them), so no event is silent when it is first needed.

**The cache.** The player keeps the finished sounds in the user's cache folder: `~/Library/Caches/Emberkeep/sound` on a Mac,
`%LocalAppData%\Emberkeep\sound` on Windows, `~/.cache/Emberkeep/sound` on Linux. It may be deleted at any time.

- A file's name is made from the recipe with the recipes inside it, the variation, the game's version, `CacheVersion`, and what the synth makes of
  a few short recipes. So a changed recipe or synth never plays an old sound. Raise `CacheVersion` when a change of the synth is not found that way.
- Each file has a checksum. One that is broken is logged and made again.
- A sound that no game asked for in 14 days is deleted.
- With a folder that cannot be written, everything is made at each start.

## The player

`cmd/internal/sound`. `sound.Start(tables, maker, lines, log)` opens the device and the library; `Stop` fades out in about a tenth of a second and closes
both. `sound.Speech(fsys)` reads `speech/<character>/<id>.mp3`. With no audio device, `Start` gives a mixer and a library that play nothing, so the
director needs no other path; `Heard()` says which it is, and the Sound page says so. A device that is plugged in later is heard after the next start. In a Go test the real
device never opens.

## The director

`g.snd`, a `*director`, starts in a game that is played (`startSound`). It is called from four places: each frame, after the shots and
circles are placed; `hear`, with each event of the server before the game takes it; `tell`, with each thing the player asks for;
and the end. **The game's code does not call it for each sound.** It watches what the game already keeps, so what is seen is heard:

| File | Hears | From |
|---|---|---|
| `audio_body.go` | Steps, jumps, landings, water, rolls, blows, the bow's draw, of the player and the others | How each body is drawn: a foot is heard at each half stride |
| `audio_fight.go` | Skills in the world, creatures, bosses, and the mood | The shots and circles as drawn; the creatures' times |
| `audio_events.go` | Hits, healing, XP, gear, loot, parties, runs and their waves, clean dodges, secrets, chests, bounties | The server's events |
| `audio_twists.go` | Twists, masteries and the shared skill parts (below) | The spots as drawn; the blows; the server's events of the parts |
| `audio_together.go` | Mixes, the lantern, the Old Keeper, Echoes and the Codex (below) | The server's events; the Echoes as they are drawn |
| `audio_quests.go` | Quests, talks and charms (below) | The server's notes, things and cast; the talk on the screen |
| `loot_drops.go` | The chimes of loot: of a fountain the best one in full, at most two others softly ([Loot on the ground](ui.md#loot-on-the-ground)) | What was dropped in this frame |
| `audio_menus.go` | Menus and settings, and building | What is open and what changed; `ui.Kit.Heard`; `tell`; the blocks that friends change |
| `audio_voices.go` | The spoken lines (below) | The bubble on the screen |
| `audio_answers.go` | The answers of a talk, read aloud (below) | The answer that is pointed at |
| `audio_places.go` | Zones, walls, fires, water, the Keep's things, the bell, animals | Where the ears are, and the blocks round them |

To add a sound: a new block needs a line in `grounds`, a new piece of the Keep that is heard one in `keepThings`, a new boss's attack one in
`bossAttack`. Tests fail when one is missing or a name is no event. A new skill, creature, ward or dungeon needs only its sounds,
with names made as above.

- The server also tells of `Motioned` and `Built`. The director does not use them: it hears bodies and blocks as they are drawn.
- What is there when the player comes is not news: it makes no sound by being there.
- A blow that is given up before it hits ends its sound.
- The blocks round the ears (26 each way, 12 up and down) are looked through a little each frame, 40 frames for all of them.
  Of the fires in a cube of 8 blocks, the nearest is heard. The Keep's own waterfalls are heard whole, from any distance.
- **Moods:** `boss` while the boss's bar shows; `won` for 9 s after a run is won; `fight` until 5 s after a creature within 26 blocks last struck
  or was struck, and in a fight of a run; `menu` while the land is read and on the Sound page; else `calm`.
- **What it costs.** `go test ./cmd/emberkeep -run xxx -bench DirectorFrame`: about 0.011 ms a frame in the Hearthyard, and
  `go test ./internal/soundstage -run xxx -bench .` 0.002 ms for the stage (M3 Max, 23 December 2026). In a real game it has not been measured.
- **The first start** makes all 1700 or so sounds in the background in about 6 s, and a later one reads them in about 0.4 s (M3 Max, busy with other work).
  Until a sound is made it is silent.

### Twists and shared parts

A skill with a Twist keeps its body clip and all of its own sounds. What the Twist adds is heard over them, with sounds that are there
already: no Twist has a recipe of its own. Four lists in `audio_twists.go` name every Twist and mastery of the first four weapons, and a test fails
when one is in none. A later weapon's Twist may be in them; else it goes on with its skill's sounds:

| List | How it is heard | For example |
|---|---|---|
| `twistLayers` | One more sound with the blow, from its hit | Come Here: a swish as it pulls. Hiccups: three hops, a second apart |
| `twistShows` | What it leaves on the ground: as it comes, while it is there, as it goes | Fuse: the fire catches and runs. Pocket Ember: a small hum |
| `twistParts` | What the server says of a shared part | Low Wall: stone goes up and comes down. Ricochet: a ting |
| `twistKeeps` | Its skill's own sounds, on the move or more often | Walking Ring, Spinning Top, Popcorn |

The shared parts, for any skill that uses them:

| Part | Sound |
|---|---|
| A wall or a pillar rises, falls | `building.place_stone`, `break_stone`; a hedge that friends pass, `place_leaves`, `break_leaves` |
| A parcel is put down, is set off | `building.place_small`, `hits.pin` |
| A cup is put down, is drunk | `herb_satchel.quick_sip_end`, `quick_sip_start` |
| A shot flies home, is caught, bounces, is turned back | `weapons.staff_swish`, `building.take_small`, `hits.metal`, `weapons.shield_block` |
| A keeper parries a blow (#635) | `weapons.shield_block` with `quests.anvil_strike` |
| A thrown seed is turned back, burns up | `weapons.shield_block`, `hits.burn` |
| A state comes over somebody | `stateSounds`: staggered (`hits.weak_spot`; the held and open that come with it are silent), held, open, hidden, haste, safe, a caught shot kept. A creature that wanders giggles in its own `idle`. The others show and do not sound |

### Mixes, the lantern and Echoes

| Heard | When |
|---|---|
| `mixes.<id>` | Two skills mix. The sound has a colour of both weapons' families. One of two friends is at 60% |
| `old_keeper.pane_1` to `pane_4` | A pane of the lantern lights: a match, and a note, each higher than the last |
| `old_keeper.lantern_full` | The fourth pane: all the notes at once |
| `old_keeper.call`, `friend_joins` | The first keeper holds up their key; each friend who holds theirs too |
| `old_keeper.arrives`, `part_comes` | He comes; one part of him comes to a keeper alone |
| `old_keeper.aims`, `great_arrow` | The great move: the bow is drawn, and the arrow lands |
| `old_keeper.shield`, `light`, `light_loop` | His shield comes down; the mending light opens; it hums while it shines |
| `old_keeper.bang`, `twang`, `thump` | What his shield, his bow and his heart do alone. The heart beats twice |
| `old_keeper.leaves`, `part_goes` | He goes home |
| `echoes.<id>` | The funny moment of an Echo (`pop_ms`), at its keeper. One that is stopped before it is silent. A friend's is at 75% |
| `echoes.leaf_1` to `leaf_3` | A leaf lights, each a step higher |
| `echoes.learned` | An Echo is learned. It takes the place of `codex.found` |
| `codex.found` | A mix is new to the Codex, 0.9 s after the mix, so that both are heard; also a waypoint reached, and fast travel |
| `codex.page` | Any other new entry of the Codex |

In lesson 5 the lantern and the Old Keeper sound as in a fight. How full the lantern is when a keeper comes, the visit that is under way,
and what the Codex held before are no news and make no sound; the hum of his light goes on. A new mix or Echo needs a recipe and an event with
its id; `TestEveryMixAndEchoHasASound` fails without them. Nobody has judged these sounds by ear yet.

### Quests

| Heard | When |
|---|---|
| `quests.taken`, `step_count`, `step_done`, `done` | The server's notes. A friend's help counts too |
| `quests.note_wrong` | A wrong one of an order or a match. It blames nobody |
| `quests.prop_take` | One of a quest's things is picked up, or a lesson's weapon is taken from its place |
| `quests.brazier_lit` | A cold brazier or a lantern catches. Other things that are done sound by their model's name (`propSounds`) |
| `quests.giant_wakes` | One of the cast who slept wakes |
| `quests.memory_found` | A Memory comes into the journal |
| `quests.keepsake` | The end of a quest shows a weapon or a keepsake; and "I know all this!" |
| `menus.open`, `tab`, `confirm`, `close` | A talk opens, turns to its next line, is answered, closes. An answer that leads to another talk does not close and open. A small bubble is a soft `menus.tab` |
| `far.crash`, `far.splash`, `far.cow`, `far.pebble` | The `cue` of a quest's line, 0.8 seconds into the pause before it ([Talk and people](quests.md#talk-and-people)). Any event may be one |
| `quests.charm_boo`, `lullaby_charm`, `charm_whistle` | The Borrowed Boo, the Lullaby (three times in its ten seconds) and the Captain's Whistle, from their keeper |

**The lullaby.** Each giant hums their part in their own voice, made by the synth: `quests.sung_captain`, `sung_smith`, `sung_gardener`,
`sung_librarian`, `sung_giant_child` and `sung_bell_ringer`. `sung_all` is the six together and `sung_small` the very small one at the feast.
`lullaby_answer` is the hum from below. The `cues` of the quest's things say when each is heard and what is seen with it
([How a thing looks](quests.md#how-a-thing-looks)); they also give the mood `feast`, which plays `quests.feast`, from the seat of the
last guest until the soup is over. `quests.dragon_breath` is heard with each breath of the dragon, eight a minute, `egg_tap` and
`egg_wobble` with the egg, and `egg_warm` near it (`cmd/emberkeep/quest_dragon.go`). The owner has not heard them yet.

The rest of `quests.json` waits for its quests: the anvil and the spoon, and `brazier_loop`. `quests.lullaby` has no state, and `TestTheBuiltInTables` checks that nothing plays it.
The other eleven later weapons' sounds are on the branch `feat/snd-later`.

### Spoken lines

As a bubble of a talk opens, its line is heard (`audio_voices.go`). So are the small bubbles: small talk and Pip's hints.

- **One voice at a time.** Only the bubble on the screen speaks. The next bubble, Skip, an answer, a menu or the end of the talk stops
  the line in 0.06 s. A talk that waited for a menu or a fight says its line again when it is back.
- **Where from.** From the speaker's head, up to 20 blocks away. Farther, or when they are not in sight of the game, as if beside the keeper:
  the words must be clear.
- **Loudness.** Every line is made as loud as every other, and follows the voices slider. Music and places step back (`duck` in `voices.json`).
- **Read ahead.** As a bubble opens, the library reads the lines that may come next: the next bubble, "Tell me more", and the first line after
  each answer. Nothing is read in a frame. A line that is not there after a second is not spoken.
- **Nothing waits for sound.** A line with no recording is silent, and is not logged. A bubble of a talk stays until the player goes on. A small bubble
  turns by itself, and stays until its line was said when that takes longer than reading it; it goes by its own clock, not the mixer's.
- The ids of the recordings are worked out from the quest, the talk and the line ([Spoken lines](speech.md#where-the-lines-come-from)).

### Answers read aloud

For players who cannot read yet (`audio_answers.go`). It is off until "Read answers to me" is turned on, on the Reading page of Settings.
The voice is the **Hero**, a brave boy: the player's own character says it.

- **What is read:** the answers of a talk, "Tell me more", and the lesson pictures with "I know all this!". Next, Bye! and Skip are not read.
- **When:** 0.2 s after the pointer comes to it, or the keyboard's ring. Going to another one stops it. Going back reads it again.
- **One voice at a time.** Pointing at an answer stops whoever talks. But when the pointer already lies there as the bubble comes, where the
  button before it was, the line is said to its end first and then the answer.
- An answer with no recording is silent and stops nobody.
- It is heard everywhere, as a storyteller is: `voices.hero` has no `distance`. It follows the voices slider.
- Only the player who points hears it.

## The director's rules

- **The ears are the character's head**, not the camera, in both views. Left and right follow the way the view looks.
- **Server moments use the server's clock.** An event the server stamped is heard at that moment (`g.sclock`), with `Cue.Delay`. One more than
  0.25 s old (`audio.Late`) is dropped, so joining a game never plays old events as new.
  What is told on the way into a world (raised walls, states, spots, the journal, a quest's things, the cast, a charm at work, the lantern, the Old Keeper's visit) begins with no sound; its loop goes on.
- Going to another world stops every sound with a short fade.
- Settings: everything, effects, voices, music, places; mute; mute in the background. Menus follow the effects slider.

## Rules for every sound

- Age 6 and up. Nothing scary, sudden or harsh. Creatures pop; they do not scream.
- Danger has its own sound: an enemy's wind-up is low and rough. Players are bright and warm.
- Nothing depends on sound. Every sound that matters also has a light, a colour or a shape.
- Nothing is copied from another game or a recording.

## Checking

```sh
go test ./internal/synth ./internal/audio
go run ./cmd/playground -validate data
go run ./cmd/soundtool check
```

The first two read every sound file and name each mistake with its file. They check that every recipe, event, place, piece, stem, zone and block that
is named exists, and that clips name real events. The third makes
every sound and finds faults in numbers, such as clipping, clicks and silence; `go test ./cmd/soundtool` runs it too. See
[The synth and the sound tool](soundtool.md). None of them hears: the owner of the game approves sounds by ear.

## Who owns which file

| Owner | Files |
|---|---|
| Contract | `docs/audio.md`, `internal/soundname`, `internal/synth/{doc,curve,recipe}.go`, `internal/audio/{doc,engine,tables}.go`, `internal/pose/soundmark.go`. Ask for a change; do not make it |
| Synth | Every other file in `internal/synth`, `data/audio/recipes/base.json` |
| Mixer and library | `internal/audio/{mixer,library}*.go` and new files there |
| Player and settings | `cmd/internal/sound`, the sound part of `cmd/emberkeep/settings.go`, the slider in the UI kit |
| Director | `cmd/emberkeep/audio_*.go`, and the lines that call it; `internal/soundstage`; `cmd/internal/ui/heard.go` |
| Tool | `cmd/soundtool` |
| A family | Its own files in `data/audio/` |
