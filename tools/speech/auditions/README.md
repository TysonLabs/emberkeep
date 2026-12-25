# Voice auditions

Two voice designs, A and B, for each character. The owner of the game listens on a page and keeps one of each.

| Designs | Who | |
|---|---|---|
| `auditions.json` | The Old Keeper, the ten giants of the quest scripts, the gate guardian with the scarf, the ghost | Chosen on 24 December 2026. These voices are in `../cast.json` |
| `auditions2.json` | The guardian with the beard, the burglar, the onion, the two weeds, the lamplighter | Not chosen yet |
| `auditions3.json` | The Hero and the Narrator, who read the answers of a talk aloud | Not chosen yet |

**A design that was not chosen is not in the game.** The rules of [Spoken lines](../../../docs/speech.md) hold here too, and the tool checks them. Every
voice is made from the written description in the file, never from a real person.

## Make them again

From the repository's root, with the packages that `speech.py` locks:

```sh
uv sync --locked --script tools/speech/speech.py
PY=$(uv python find --script tools/speech/speech.py)
$PY tools/speech/auditions/audition.py --book auditions2.json make OUT
```

`make` writes `OUT/index.html` (the listening page), `OUT/clips/`, `OUT/voices/` (the clip each voice is copied from) and
`OUT/report.json` (seeds and scores). It plays nothing. Without `--book` it is the first page. It fails when a word is wrong, a line is
less than 0.75 like its voice, or a voice is 0.75 or more like any other one of the page or any voice in `../voices/`, both as the model made
them and as they are heard after `speed`. A character's own voice in `../voices/` is not compared, because an audition would replace it.

## Change a design

Change `about` or `speed`, then run `search NAME-a` (it tries new seeds; `--takes 30` tries more), `pick` and `make`.
`pick` chooses the takes that are least alike, and may change the take of other characters too. `pitch` is the band, in Hz, that fits the
description: the model sometimes makes a bass squeak. A whisper has no pitch. Each page has its own `page`, the name under which the
browser remembers the choices.

## When voices are kept

Copy the text of the page's box to a file, and run one command. It puts the voices in `../cast.json` and `../voices/` and makes all their lines:

```sh
$PY tools/speech/choose.py FILE
```

It takes some minutes for each character. It may be stopped and run again, and it names the lines that have no good take. To change a choice later, run it with the
other letter: `echo "The Captain: B" | $PY tools/speech/choose.py -`.
