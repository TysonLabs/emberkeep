# Voice auditions

Two voice designs, A and B, for the Old Keeper, the ten giants of the quest scripts, the gate guardian with the scarf, and a
new ghost. Each says two lines from `docs/quests/scripts/`. The owner of the game listens and keeps one of each.

**Nothing here is in the game.** No voice or line of an audition is in `../cast.json`, `../voices/`, `../lines/` or `data/speech/`.
The rules of [Spoken lines](../../../docs/speech.md) hold here too, and the tool checks them. Every voice is made from the written
description in `auditions.json`, never from a real person.

## Make them again

From the repository's root, with the packages that `speech.py` locks:

```sh
uv sync --locked --script tools/speech/speech.py
PY=$(uv python find --script tools/speech/speech.py)
$PY tools/speech/auditions/audition.py make OUT
```

`make` writes `OUT/index.html` (the listening page), `OUT/clips/`, `OUT/voices/` (the clip each voice is copied from) and
`OUT/report.json` (seeds and scores). It takes about four minutes on an M3 Max and plays nothing. It fails when a word is wrong, a line is
less than 0.75 like its voice, or a voice is 0.75 or more like any other one. That covers all 26 auditions and the shipped voices of Pip, the
Captain, the Librarian and the Nature Elemental, both as the model made them and as they are heard after `speed`. A character's own test
voice is not compared, because an audition would replace it. The old ghost goes too, so only the new ghosts are compared with it.

## Change a design

Change `about` or `speed` in `auditions.json`, then run `search NAME-a` (it tries new seeds; `--takes 30` tries more), `pick` and `make`.
`pick` chooses the takes that are least alike, and may change the take of other characters too. `pitch` is the band, in Hz, that fits the
description: the model sometimes makes a bass squeak. A whisper has no pitch.

## When a voice is kept

1. Copy the option's `about` and `speed` and the character's `ref_text` into `../cast.json`, under the character's name.
2. Run `speech.py design NAME --takes 1 --seed SEED`, with the option's `design_seed`. It makes the same clip as the audition. Then run
   `speech.py adopt NAME 0`.
3. When every character has a voice, delete this folder.
