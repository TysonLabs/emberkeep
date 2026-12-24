# The Codex

The Codex is the game's book of what the player has met: weapons, weapon
families, enemies, places, building materials, and later monsters,
dungeons and seasons. Each entry is locked until the player meets what it
is about. A locked entry never shows its name, its picture or its words,
and search never finds it. The design is issue #89.

Built: the entries, the loader, search, finding entries in play, and the
Codex pane of the game menu (Esc, then Codex). How it looks and the keys
are in "Codex" in docs/ui.md.

## Where it lives

| What | Where |
|---|---|
| The entries, one JSON file per category | `data/codex/*.json`, built into the game by `data/data.go` |
| Loading, checking, finding and search | `internal/codex` |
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
| `icon`, `art` | no | An icon name, and a picture for the entry's card. Icons: `play`, `book`, `chart`, `trophy`, `flag`, `gear`, `door`, `sword`, `shield`, `skull`, `target`, `block`, `hexagon`, `flame`, `map`, `lock`, `search`, or `block_<name>` for a block's colour. A test fails on any other. `art` is not drawn yet: the icon stands in |
| `chips` | no | Short labels shown on the entry, and searched |
| `facts` | no | Label and value rows on the entry's card |
| `skills` | no | Skills shown on a weapon's entry: `name`, `note`, `icon`. Not in the design's schema: added for the entry page's skill slots |
| `unlock` | yes | What finds it: see below |
| `locked_hint`, `locked_chips` | no | What a locked entry may show. A hint never names the entry |
| `see_also` | no | Ids of related entries |
| `order` | no | The order in the category; then by name |

### What finds an entry

| `unlock.type` | `target` | Found when |
|---|---|---|
| `start` | none | The game starts |
| `hold_weapon` | the weapon: `sword_and_shield`, `bow`, `fire_staff` or `ember_censer` | The player holds it (every game starts holding the sword and shield). It finds the entry of its Twists too |
| `enter_place` | `land`, `grounds`, `hearth` | The player is in that world, or walks up to the hearth (close enough for the "Tab Guide" prompt) |
| `hit_enemy` | `dummy` | The player's own blow lands on it |
| `place_block` | a block's name: `planks`, `brick`, `stone`, `dirt`, `grass`, `sand`, `log`, `leaves` | The player places it |
| `place_block` | `small_thing`, `mixed_block`, `paint` | The player places any small thing, puts two kinds of block in one, or paints (#459) |
| `see_season` | a season | Nothing yet: there are no seasons |
| `find_secret` | a secret's id in `data/keep/keep.json`: a hidden room's or a key's | The server says the keeper found the room or has the key (#444). The entries are in `data/codex/keep.json`, "Secrets of the Keep"; a test holds that every room and key has one |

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
(`cmd/emberkeep/codextwists.go`). They are read from `weapons.json`, so there
is nothing to write in the entry. The page is one whose `id` and `unlock`
target are the weapon's id there: `fire_staff` and `ember_censer`. Holding the
weapon finds it. An entry with `skills` of its own has no room for them and
shows none. That is so for the Sword & Shield and the Bow, whose Twists have
entries of their own (#481): `twists_of_the_sword` and `twists_of_the_bow`.
Their text is written in the entry, so change it when a Twist changes.

## Found entries are not saved yet

What a player has found lasts for one game. The saved world and the messages
have a place for it since save form 19 (#461): `codex.Known`, told as `Codex`
when a player joins ([Quests: the formats](quests.md#what-is-saved)). Nothing
fills it yet: the game will send `CodexMet` and the server keep it (#483).
