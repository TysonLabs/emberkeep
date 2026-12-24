# The synth and the sound tool

How to make and check a sound without the game and without a loudspeaker. [Sound](audio.md) is the contract: the recipe's
fields and the rules for every sound. This page is about `internal/synth`, which makes the samples, and `cmd/soundtool`, which
shows them.

## Making a sound

1. Write the recipe in your family's file, and its event.
2. `go run ./cmd/soundtool check hits` finds what is wrong in numbers.
3. `go run ./cmd/soundtool sheet -out sheet.png hits` draws it. Look at the picture: is the hit at the start, does the ring fade, is
   there hiss that you did not ask for?
4. `go run ./cmd/soundtool listen -out hits.html hits` writes the page on which a person listens and votes.

A change of a recipe needs no build: `-data data` reads the folder as it is on disk.

## The commands

Each takes names: a recipe (`hits.stone`), a family (`hits`), a pattern (`'hits.s*'`), one variation (`hits.stone@2`, from 0) or a
`.wav` file. No name is every recipe. `-variations N` makes N of each; left out, it is as many as the recipe's event plays.
None of them opens an audio device or a window.

| Command | What it does |
|---|---|
| `render -out DIR` | Writes each sound as a 16-bit `.wav`, `hits.stone@0.wav` |
| `sheet -out FILE.png` | A panel for each sound: name, length, loudness, wave, and its pitches from 40 Hz to 20 kHz over time, brighter is louder. Each panel has its own time scale and its own brightest point. More than 20 go on to `FILE-2.png` |
| `check` | Fails (exit 1) on any fault below. `-v` lists each sound's numbers too. A test runs it over all built-in sounds |
| `compare A B` | Two sounds side by side in numbers; `-out FILE.png` draws them too |
| `compare -against DATA` | Lists every sound that differs from an older data folder, with before and after |
| `listen -out FILE.html` | One page that holds the sounds. It works from the disk, with no server and no network. A scene file (`.json`) may be one of the names |
| `scene -out DIR FILES` | Plays scene files (below), each to a `.wav` of the same name |

On the page each sound has its variations, "All in turn", Keep, Redo and a note. The browser keeps the votes; "Copy votes" and
"Save votes" give them as JSON. A vote is for the take that was heard: when the sound changes, it counts as not voted. "As loud as in
the game" uses the event's gain; without it every sound plays at its recipe's peak.

## Scenes

A scene file is a small play for the ears: a walk, a fight. `scene` plays it through the game's own stage, library and mixer
(`internal/soundstage`, `internal/audio`), as loud as the game before anyone moves a slider. So it shows how sounds sit together, which one
sound alone does not. It does not run the game: the file says what happens, and when.

```json
{"title": "By the fire", "about": "A few steps to the hearth", "seconds": 12, "seed": 1,
 "path": [{"at": 0, "pos": [0, 3, 20], "yaw": -90}, {"at": 8, "pos": [0, 3, 4], "yaw": -90}],
 "changes": [{"at": 0, "zones": ["land"], "hour": 7, "mood": "calm"}, {"at": 5, "zones": ["hearth", "land"]}],
 "loops": [{"event": "places.fire", "pos": [0, 1, 0]}],
 "repeats": [{"event": "movement.step_grass", "from": 0.3, "to": 8, "every": 0.42, "off": [0, -3, 0]}],
 "cues": [{"at": 9, "event": "wildlife.crow_call", "pos": [20, 12, -10]}]}
```

- `path` is where the ears go, in straight lines; `yaw` is the way they look, in degrees: 0 looks along +X, and 90 along +Z.
- `changes` set the zones (the smallest first), the hour, the mood and how much wall is in the way (`muffle`, 0 to 1). What is left out stays.
- A thing has a `pos` in the world, or an `off` from the ears. `gain` is optional. A cue with `who` and `line` is a spoken line.
- `seed` sets the birds. The same file gives the same sound but for the smallest differences.

## What check looks for

| Fault | Limit |
|---|---|
| Clipping, true peak | A sample at full scale, or the wave between the samples above −0.5 dB. A sharp noise goes over its recipe's `peak` by up to about 1 dB: lower `peak` |
| Clicks | It starts or stops at more than 5% of its peak. A loop: the step at the seam is over 3 times the sound's usual largest one. Clicks in the middle are not looked for: see the sheet |
| DC | It stands more than 0.01 off the middle |
| Silence | Under −60 LUFS as a whole; silent for its first 120 ms or its last second (not in a loop) |
| Length | Under 20 ms, or a loop that does not last as long as its recipe says |
| Loudness | Its loudest 400 ms, with the event's (bed's, stem's) gain, is outside its family's band: `bands` in `cmd/soundtool/check.go`. The bands are first guesses, to be set again when the whole game is mixed. A recipe that nothing plays has none |
| Alike | Two variations of a recipe are less than 0.5 dB apart. Give it more `vary` |

"Apart" is the mean difference of what is heard in half octaves and steps of 40 ms. The same sound is 0; another take of the same
noise is about 1 to 2. Numbers and pictures find faults. They do not say that a sound is good: people decide that.

## What the synth does that the contract leaves open

- **The same on every computer.** The synth has its own random numbers. `internal/synth/testdata/golden/golden.json` holds samples of test recipes,
  and Windows, Linux and Mac must come within 0.00001 of them. `go test ./internal/synth -update` writes it again: only when every sound of
  the game may change a little.
- **Vary.** `semitones` moves a layer's pitch and its filters together, and not its length; only a `recipe` layer, which is played
  faster, gets shorter. All notes of a layer move by the same `semitones` and `gain`, so a tune stays in tune, and each note by its own
  `at_ms`. Every note has random numbers of its own, so one more note at the end leaves the others as they were.
- **Ends.** What still rings when its length is over fades over its last quarter. Noise and tones get 3 ms. Noise with no envelope starts at once,
  which `check` calls a click: give it an attack.
- **Overtones** above 22 kHz are left out, so no false low ones come back.
- **Grains** ring on a little after the layer's length. The first one is at its start.
- **Pan** keeps a layer as loud wherever it sits. A layer that has two ears of its own is turned down on one side.
- **A sound with no `length_ms`** ends when it is 60 dB under its peak.
- **Strings** are tuned to within 4 cents, and each pluck is as strong as the next.

**Cost.** On one core of an M3 Max, one second of sound takes 1 to 25 ms to make, most for voices, rooms and recipes that are played at
another pitch (measured 23 December 2026: `go test ./internal/synth -run xxx -bench .`). No slower computer has been measured.

## The base recipes

`data/audio/recipes/base.json` has parts that several families use as layers: `thump`, `whoosh`, `pop`, `knock`, `clank`, `rustle`, `rubble`, `crackle`,
`sparkle`, `drips`, `puff`, `creak`, and one note at middle C (note 60) of a `chime`, a `bell` and a `horn`, so that a layer's `notes` play them in tune.

```json
{"recipe": {"name": "base.thump", "speed": 0.8}, "gain": 0.7}
```

They change under everyone who uses them, so a new sound is a new name.
