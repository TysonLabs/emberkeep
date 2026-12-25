# Spoken lines

Every person and boss in Emberkeep speaks aloud. The lines are made on a Mac by an open voice model, with the tool in
`tools/speech/`, and kept in the repository. The game plays them as the bubbles of a talk open ([Sound](audio.md#spoken-lines)). This page is how to make a line again, and the rules every line follows.

## How a voice stays the same

A character's voice is made **once**, from a written description. The clip that was kept is that character's voice
from then on: `tools/speech/voices/<character>.wav`. Every line is spoken by copying that clip. Never make a line from the
description alone. In the first test (4 lines for each of 5 characters), copied lines were 0.77 to 0.90 like the kept
clip, and lines from the description were 0.52 to 0.86.

## What you need

- A Mac with Apple silicon, `uv` and `ffmpeg`. Tested on an M3 Max.
- About 7 GB of disk. The first run downloads three models from Hugging Face. No account or key is needed.

| Job | Model | Licence |
|---|---|---|
| Make a new voice | Qwen3-TTS 1.7B VoiceDesign, 8 bit | Apache-2.0 |
| Speak a line in a kept voice | Qwen3-TTS 1.7B Base, 8 bit | Apache-2.0 |
| Hear the words back, as a check | Whisper large v3 turbo | MIT. A check only; nothing of it ships |

`speech.py` names the exact revision of each model and `speech.py.lock` the exact version of every package. Run `reproduce`
after changing either. A new model means every line is made again. A new package version does not: lines already
approved stay as they are.

## Commands

Run from the repository's root.

| Command | What it does |
|---|---|
| `python3 tools/speech/speech.py check` | Checks the rules below, and that every line's file matches its text and voice. No model. `make gate` runs it. It names the characters who have no voice yet, and does not fail for them |
| `uv run --locked --script tools/speech/speech.py render` | Makes the lines that are new or changed, of everyone who has a voice. `--only ID` makes one, `--who NAME` a character's, `--force` makes all. `--turns` works in turns of nine minutes under this Mac's `mac-heavy` lock. It may be stopped and run again: it goes on where it was. A line with no good take is named at the end, and tried again with `--retry` |
| `python3 tools/speech/speech.py list` | Every line with its id, and whether it is recorded. `--who NAME` lists a character's |
| `python3 tools/speech/speech.py size` | How large the recordings are, and about how large they will be |
| `$PY tools/speech/choose.py FILE` (`PY=$(uv python find --script tools/speech/speech.py)`) | Gives characters the voices kept on an audition page, and makes all their lines ("Add a character") |
| `uv run --locked --script tools/speech/speech.py reproduce` | Makes the 20 test lines again and compares them, sample for sample. Run it first on a new computer. `--renew` keeps the new ones, after a voice has changed |
| `uv run --locked --script tools/speech/speech.py design NAME` | Makes four tries at a new character's voice in `bin/speech/design/` |
| `uv run --locked --script tools/speech/speech.py adopt NAME TAKE` | Keeps one of those tries as the character's voice |

## Where the lines come from

**The quests are the script.** Every bubble of every talk in `data/quests` is a line, and so is every hint, which Pip says, and every joke Pip tells. Nothing is written down
twice. The tool and the game (`internal/quest/speech.go`) work out the same id for each:

| Line | Id | For example |
|---|---|---|
| Line 2 of the talk `cold` of `small_fire` | `<quest>-<talk>-<line>` | `small_fire-cold-2` |
| The hints of its step `logs` | `<quest>-<step>-nudge`, `-show` | `small_fire-logs-nudge` |
| The other words of one of these in a Home world ([Quests](quests.md#words-for-a-home-world)) | its id and `-home` | `polite_weeds-sun-nudge-home` |
| Pip's jokes (`data/jokes/pip.json`, [Pip](pip.md)), and the answer of a riddle | `joke-<id>-1`, `-2` | `joke-riddle_stick-2` |
| What the game itself has Pip say (`tools/speech/lines/wake.json`) | `wake-…` | `wake-hello-1` |
| An answer of the talk `gossips` of `polite_weeds`, by the reader | `<reader>-<quest>-<talk>-<answer>` | `hero-polite_weeds-gossips-hello` |
| The game's own answers and pictures (`tools/speech/lines/answers.json`), by the reader | `<reader>-…` | `hero-lesson-bow` |

A line that moves in its talk gets another id. `render` then finds its recording by its words and voice, and does not make it again.

**Answers read aloud.** A reader, `hero`, says every answer, for players who cannot read yet
([Sound](audio.md#answers-read-aloud)). He is in `tools/speech/cast.json` and not in the cast of the quests. A new answer needs his recording: `render` makes it.
The owner chose his voice on 24 December 2026, though it is 0.76 like the rude weed's, a little over the 0.75 that two characters should stay under.

**When a line is not said as it is written**, add it to `tools/speech/spoken.json`, by its id. `text` is the text it was written for: when the quest's words
change, `check` fails until somebody has looked at it again.

| Field | What it is |
|---|---|
| `say` | What the model is given in place of the text: "Ah!" for "AAAH!" |
| `heard` | What the listener writes for it when that is right too: "I'm" for "I am" |
| `seed` | Another take, when the acting is wrong |
| `alike` | The least likeness to the voice, for a line of one word or a hum: the score says little of a sound that short |

## Add a line

1. Write it in its quest. A line that is in no quest goes to a file in `tools/speech/lines/`: `{"lines": [{"id": "gardener-hello-1", "who": "gardener", "text": "Mind the roots."}]}`.
2. Run `render`. It makes `data/speech/<character>/<id>.mp3` and `data/speech/manifest.json`.
3. Listen to it. The checks know the words and the voice, not the acting.
4. If the acting is wrong, give the line another `"seed"` in `spoken.json` and run `render` again.
5. Commit the line, its MP3 and the manifest together.

## Add a character

The owner of the game approves each new voice by ear, from two designs on a page ([Voice auditions](../tools/speech/auditions/README.md)). The page gives a text
such as `The Captain: A`. Save it and run `choose.py` with it: it makes the kept voices again, puts them in `cast.json`, renews the test lines
and makes every line of those characters. It may be stopped and run again.

A character's name here is their id in `data/quests/cast.json`, except for the reader, `hero`. `"test": true` in `cast.json` marks a voice that speaks only test lines, because nobody approved it.

By hand, without a page:

1. Add it to `tools/speech/cast.json`: `about` (age, size, pitch, pace, mood; say "for a children's story"), `ref_text` (a sentence of
   about 4 seconds that sounds like them) and `speed`.
2. Run `design NAME`. It warns when a try is too like a character who already has a voice.
3. Listen, choose a take whose words are `ok`, and run `adopt NAME TAKE`. `adopt` refuses a take with bad words or one
   whose WAV changed after it was checked.

`speed` moves pitch and pace together, after the voice is made: under 1 sounds larger and slower. The Nature Elemental uses 0.6,
because the model did not make a voice deep enough by itself.

## Rules for every line

- **Record a line only when its words are final.** `check` fails when the text and the recording no longer agree.
- **The text stays on the screen.** Nothing depends on sound.
- **Never a player's name, and never a number that changes.** Write numbers as words.
- At most 160 characters, ending with `.`, `!` or `?`. Two short sentences is best.
- Words for age 6 and up, and nothing scary, as in the rest of the game.
- **Never copy a real person's voice.** Every voice comes from a written description made for this game.
- A line passes when the words heard back are the words written and it is at least 0.75 like the kept voice. The tool tries
  six seeds and keeps the first that passes.
- Only speech is made by an AI model. Effects and music are not.
- If the game is sold in a shop that asks about AI content (Steam does), say that its speech is made by an AI model.

## Known limits

- The same computer and versions gave the same samples twice. Another kind of Mac may give slightly different ones. `reproduce`
  says so; a line that passes its checks is still good.
- The likeness score compares voices roughly. It is a filter, not a judge.
- English only.
