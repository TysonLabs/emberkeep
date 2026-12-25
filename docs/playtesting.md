# Playtest scenes: the commands

One command starts the game at an exact point, for a try and an honest answer (#624).
It is a throwaway world: it never touches a saved one. For reports, see [Playtesting](playtest.md).

```
make playtest SCENE="troll level=4"       # the Crystal Troll, two levels too soon
make playtest SCENE="troll level=4 weapon=bow gear=best"
make playtest SCENE="bow dummy"           # a weapon at level 5, before the dummy
make playtest SCENE="quest small fire"    # the start of a quest
make playtest SCENE="home 3"              # the Home Keep at a stage
make playtest                             # every scene, and every change
make playtest SCENE="list bog"            # those with a word in them
```

A wrong word starts nothing, and says the nearest names. Each scene prints what to do and
one or two questions. Answer how it **felt**; a fault goes in a report.

| Change | What |
|---|---|
| `level=4` | the keeper's level, and the weapon's; `weaponlevel=2` for the weapon's alone |
| `weapon=bow` | the weapon in hand |
| `gear=usual` | or `best`, or `bare` (below) |
| `creature=swamp_bear count=2 foe=7` | other creatures, how many, and their level |
| `party=3`, `hour=22` | creatures as healthy as for three keepers; the hour |
| `stage=2`, `quest=one_boot step=3` | the Home Keep's stage; a quest and its step |
| `noharm`, `nocooldown` | nothing hurts you; every skill is ready at once |

## The keepers

- **usual**: what a player of the level has. It is counted from the game's files: the quests in order,
  the hardest solo dungeon of their level when a quest wants a higher one, and the drops of each win.
  After a run they wear what is stronger, and craft. The XP is that of `data/progress` and `data/quests`, the
  drops and costs of `data/gear`. It takes about the dungeon runs that a robot took ([Balance](balance.md)).
- **best**: ember-forged in every slot, gilded all the way, and every weapon.
- **bare**: a new keeper's cloth and plain weapon.

All have the first choice of each Twist. Changing the level, weapon or gear dresses the keeper anew, as usual if `gear=` says nothing.

## More scenes

Most are made in code from the game's lists (`internal/playtest/catalogue`): a new zone, boss, weapon or quest has
its scenes at once. For one with its own words or questions, write `data/playtest/ID.json`. Begin with
`go run ./cmd/playtest -print troll level=4`. A file takes the place of the made scene with its id, and one with
no gear in it gets the usual keeper. Flags for the game go behind `--`: `go run ./cmd/playtest troll -- -third`.
