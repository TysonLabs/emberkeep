# Spoken lines

Every person and boss in Emberkeep speaks aloud. The lines are made on a Mac by an open voice model, with the tool in
`tools/speech/`, and kept in the repository. The game does not play them yet: it has no sound layer (roadmap step I,
#189, #474). This page is how to make a line again, and the rules every line follows.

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
| `python3 tools/speech/speech.py check` | Checks the rules below, and that every line's file matches its text and voice. No model. CI runs it |
| `uv run --locked --script tools/speech/speech.py render` | Makes the lines that are new or changed. `--only ID` makes one, `--force` makes all |
| `uv run --locked --script tools/speech/speech.py reproduce` | Makes the 20 test lines again and compares them, sample for sample. Run it first on a new computer |
| `uv run --locked --script tools/speech/speech.py design NAME` | Makes four tries at a new character's voice in `bin/speech/design/` |
| `uv run --locked --script tools/speech/speech.py adopt NAME TAKE` | Keeps one of those tries as the character's voice |

## Add a line

1. Add it to a file in `tools/speech/lines/`, one file for each quest or place: `{"lines": [{"id": "gardener-hello-1", "who": "gardener", "text": "Mind the roots."}]}`.
2. Run `render`. It makes `data/speech/<character>/<id>.mp3` and `data/speech/manifest.json`.
3. Listen to it. The checks know the words and the voice, not the acting.
4. If the acting is wrong, set `"seed"` on the line to another number and run `render` again.
5. Commit the line, its MP3 and the manifest together.

## Add a character

1. Add it to `tools/speech/cast.json`: `about` (age, size, pitch, pace, mood; say "for a children's story"), `ref_text` (a sentence of
   about 4 seconds that sounds like them) and `speed`.
2. Run `design NAME`. It warns when a try is too like a character who already has a voice.
3. Listen, choose a take whose words are `ok`, and run `adopt NAME TAKE`. `adopt` refuses a take with bad words or one
   whose WAV changed after it was checked. The owner of the game approves each new voice by ear.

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
- Pip and the ghost are too alike (0.79). The ghost needs a new voice before its real lines are made.
- English only.
