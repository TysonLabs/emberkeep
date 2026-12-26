# The Codex

The Codex is the game's book of what the player has met: weapons, weapon
families, enemies, places, building materials, and later monsters,
dungeons and seasons. Each entry is locked until the player meets what it
is about. A locked entry never shows its name, its picture or its words,
and search never finds it. The mixes and the Echoes are different: they show
black shapes and a riddle from the start, so nothing is totally secret
([below](#the-mixes-and-the-echoes)). The design is issue #89.

Built: the entries, the loader, search, finding entries in play, and the
Codex pane of the game menu (Esc, then Codex). How it looks and the keys
are in "Codex" in docs/ui.md.

## Where it lives

| What | Where |
|---|---|
| The entries, one JSON file per category | `data/codex/*.json`, built into the game by `data/data.go` |
| Loading, checking, finding and search | `internal/codex` |
| The Codex as this game has it: no mix that is not built, and which skills go into a mix | `internal/hints` |
| What each keeper found, kept by the server | `internal/server/codex.go`, `codex.Known` |
| What the server said, and the Mixes and Echoes pages | `cmd/emberkeep/codexhints.go` (state), `codexhintsdraw.go` (drawing) |
| What finds an entry in play | `cmd/emberkeep/discover.go` and the places that call `g.meet` |
| The pane in the game menu | `cmd/emberkeep/codexpane.go` (state and keys), `codexdraw.go` (drawing) |

## The file format

```json
{
  "$schema_version": 1,
  "category": {"id": "weapons", "name": "Weapons", "icon": "sword", "order": 1},
  "entries": [
    {
      "id": "sword_and_shield",
      "name": "Sword & Shield",
      "icon": "shield",
      "art": "codex/sword_and_shield.png",
      "chips": ["Melee", "Weapon"],
      "summary": "The weapon for the front of a group.",
      "body": "The weapon for the front of a group. ...",
      "facts": [{"label": "Family", "value": "Melee"}],
      "skills": [{"name": "Swing", "note": "A sweep of the sword in front of you."}],
      "unlock": {"type": "hold_weapon", "target": "sword_and_shield"},
      "locked_hint": "Every player starts with one.",
      "locked_chips": ["Melee"],
      "see_also": ["family_melee"],
      "order": 1
    }
  ]
}
```

| Field | Needed | Meaning |
|---|---|---|
| `$schema_version` | yes | 1. A file with another version is left out |
| `category.id`, `category.name` | yes | The id is snake_case and in one file only |
| `category.icon`, `category.order` | no | The list is in `order`. A category with no entries is hidden |
| `id` | yes | snake_case, used once in the whole Codex, never shown |
| `name`, `body` | yes | Shown text. `summary` is for search and lists |
| `icon`, `art` | no | An icon name, and a picture for the entry's card. Icons: `play`, `book`, `chart`, `trophy`, `flag`, `gear`, `door`, `sword`, `shield`, `skull`, `target`, `block`, `hexagon`, `flame`, `map`, `lock`, `search`, or `block_<name>` for a block's colour. A test fails on any other. `art` may be a painted picture of the quests (`egg_blankets`); with any other the icon stands in |
| `struck` | no | An old line that somebody crossed out, shown over the body |
| `chips` | no | Short labels shown on the entry, and searched |
| `facts` | no | Label and value rows on the entry's card |
| `skills` | no | Skills shown on a weapon's entry: `name`, `note`, `icon`. Not in the design's schema: added for the entry page's skill slots |
| `unlock` | yes | What finds it: see below |
| `locked_hint`, `locked_chips` | no | What a locked entry may show. A hint never names the entry |
| `mix`, `echo` | for a mix or an Echo | What goes into it, or whose move it copies: see [below](#the-mixes-and-the-echoes) |
| `see_also` | no | Ids of related entries |
| `order` | no | The order in the category; then by name |

### What finds an entry

| `unlock.type` | `target` | Found when |
|---|---|---|
| `start` | none | The game starts |
| `hold_weapon` | the weapon: `sword_and_shield`, `bow`, `fire_staff` or `ember_censer` | The player holds it (every game starts holding the sword and shield). It finds the entry of its Twists too |
| `enter_place` | `land`, `grounds`, `hearth` | The player is in that world, or walks up to the hearth (close enough for the "F Hearth" prompt) |
| `hit_enemy` | `dummy` | The player's own blow lands on it |
| `place_block` | a block's name: `planks`, `brick`, `stone`, `dirt`, `grass`, `sand`, `log`, `leaves` | The player places it |
| `place_block` | `small_thing`, `mixed_block`, `paint` | The player places any small thing, puts two kinds of block in one, or paints (#459) |
| `see_season` | a season | Nothing yet: there are no seasons |
| `find_secret` | a secret's id in `data/keep/keep.json`: a hidden room's or a key's | The server says the keeper found the room or has the key (#444). The entries are in `data/codex/keep.json`, "Secrets of the Keep"; a test holds that every room and key has one. A world with no giant Keep (`#549`) shows, counts and searches no category with such an entry (`codexOf`) |
| `find_mix` | the entry's own id | The server says so: this keeper, or a friend with them, made the mix (#484) |
| `learn_echo` | the entry's own id | The server says so: the keeper learned the Echo (#486) |
| `quest_opens` | a lasting thing of `quest.Lasting` | The journal says that a quest gave it: the true page (#473) |

A new weapon, world or thing needs its name added where the game calls
`g.meet`, or its entry can never be found.

### What is checked

When the game starts, each file and entry is checked. A wrong one is left
out and the rest load; the game log has a `codex: left out:` line for
each. Checked: the JSON, the version, the category, ids (snake_case, not
used twice), that `name` and `body` are there, that `unlock.type` is known
and has a target, and that every `see_also` id is in the Codex. A test
(`TestTheGamesCodexLoadsWhole`) fails if a shipped file has any of these.

## What the Twists do

A weapon's page says what each of its Twists and masteries does (#482): the
skill, the name and the choice screen's own sentence
(`cmd/emberkeep/codextwists.go`). They are read from its file in `data/weapons`, so there
is nothing to write in the entry. The page is one whose `id` and `unlock`
target are the weapon's id there: `fire_staff`, `ember_censer` and each later weapon (`data/codex/weapons/<id>.json`). Holding the
weapon finds it. An entry with `skills` of its own has no room for them and
shows none. That is so for the Sword & Shield and the Bow, whose Twists have
entries of their own (#481): `twists_of_the_sword` and `twists_of_the_bow`.
Their text is written in the entry, so change it when a Twist changes.

## The mixes and the Echoes

`data/codex/mixes/<id>.json` has each of the twenty mixes of
[the storyboards](storyboards/mixes.md), and `echoes.json` all ten
[Echoes](storyboards/echoes.md) (#483). The parts of the game that make them
happen (#484, #486) name only the entry's id.

```json
"mix": {
  "first": {"weapon": "fire_staff", "skills": ["burning_ground"]},
  "second": {"weapon": "bow", "skills": ["basic", "triple_shot", "piercing_arrow", "snare_arrow", "volley"]}
},
"unlock": {"type": "find_mix", "target": "golden_arrow"},
"locked_hint": "I am an arrow. I flew through something hot. What colour am I now?"
```

- **A mix's halves** name a weapon type and its skills, by their ids in
  `data/weapons`; `basic` is the basic attack. Any of the skills will do, and
  the first is the one drawn. An Echo has `"echo": {"creature": "sproutling"}`,
  the creature's folder.
- **A mix that is not built has no tile**, and is not in the count: its weapon
  or a skill is not there, or it has no rules in `data/weapons/mixes`. It comes
  by itself when they do. A test fails if the weapon
  has another id for the skill.
- **The riddle** is `locked_hint`, and is needed. Tests hold that it never
  says the name, has only short words, and can be recorded as it is: at most
  160 characters, no digits, and a `.`, `!` or `?` at its end
  ([Spoken lines](speech.md)).
- **What shows:** a mix, its two skills' pictures from the fighting bar; an
  Echo, its creature, drawn from its own model at the moment its riddle
  speaks of. Black on parchment while it is not found, and in colour with a
  violet edge when half known: for a mix, each half whose skill the keeper has
  seen; for an Echo, once one leaf was lit. A found one has its picture, its
  name, how to do it, and who in this world found it first.
- **The pictures** of found ones are in `cmd/emberkeep/art/codex`, by the
  entry's id, cut from the storyboards by `tools/codex_pictures.py`. A mix
  with none shows its two skills large: Flock of Arrows, Puddle Jump, Warm
  Blanket, One-Keeper Band, Little Thundercloud and Tucked In today.
- **Not built:** "Read it to me". It needs the recorded lines and the game's
  sound layer.

## What is kept

The server keeps what each keeper found in the saved world
(`codex.Known`, save form 19, #461), and who in the world found each mix and
Echo first (`codex.Firsts`):

- The game sends `CodexMet` for each entry it finds itself, and once more on
  joining for what it met before the server spoke. The server keeps one that
  is in its Codex, and never a mix or an Echo from a game.
- Other code of the server says what it finds: `foundMix(p, with, id)`,
  `learnedEcho(p, id)` and `triedEcho(p, id, leaves)`. They may be called every
  time; only a first time or a better try does something. Both keepers of a mix
  have found it, and the first is kept as "Ann, with Bob".
- A skill that goes into a mix is seen by who does it and by every keeper
  within 32 blocks. A straw keeper's skill in the training grounds counts for
  who asked and for those near. `Known.Half` holds such skills, as `fire_staff_fireball`,
  not entries: one skill can be half of many mixes.
- A joining keeper is told `Codex` and `Firsts`; after that a `CodexNote` tells
  each change. The game shows "New mix! Golden Arrow" once, for a note of a new
  mix or Echo; a mix's `line` (`data/weapons/mixes/<id>.json`) stands in the toast. Nothing says a try was missed.
- **One word for a new one.** A mix or an Echo that is found shows one banner
  and one toast, and has one sound (`codex.found`, `echoes.learned`). The toast
  of an Echo says who was first, and "Press Y to do it."
- **Leaves** last for the whole run, and the Codex says so on an Echo's page:
  "Dodge its move three times, then win. Each dodge lights a leaf. They stay
  lit for the whole run."
