# How to build a weapon

For who builds one of the weapons after the first four (#469). Every weapon
is a set of files named after it. They put themselves on the lists. **You edit
no file that another weapon edits**, so many weapons can be built at once.

- **ID** is the weapon's id in `data/progress/progress.json`, with `_`:
  `great_axe`. Go names it `progress.GreatAxe`.
- **DASH** is the same with `-`: `great-axe`. Clips and boards use it.
- What the weapon does is on its board, `docs/storyboards/DASH.md`. The words
  and numbers there are the start; the rules are in `docs/storyboards/BRIEF.md`.

**Built:** the first four, the Herb Satchel (#468), and eleven of #469: Great Axe, Spear, Twin Daggers, Crossbow, Throwing Axes, Sling,
Frost Staff, Storm Rod, Stone Wand, Warding Bell and War Drum, each with its five skills, eight Twists and mastery.

A weapon is **built** when `data/weapons/ID.json` is there. Nothing else turns
it on: the menus, the bar, the server, gear and the Codex all follow that file.

## The files you make

| File | What is in it | Needed |
|---|---|---|
| `data/weapons/ID.json` | Its name, basic attack, combo, five skills, Twists and masteries | yes |
| `data/codex/weapons/ID.json` | Its page in the Codex | yes |
| `data/effects/weapons/ID.json` | How its hits feel, and its effects | yes |
| `cmd/emberkeep/weapon_ID.go` | Its look: models in hand and on the body, words, which effect each skill plays, its own drawing | yes |
| `cmd/emberkeep/weapon_ID_test.go` | Tests of that | when it has code of its own |
| `internal/server/weapon_ID.go` | What the server does for the parts only this weapon has | only with such a part |
| `internal/server/weapon_ID_test.go` | What each skill, Twist and the mastery does, in a real fight | yes |
| `internal/combat/weapon_ID.go`, `weapon_ID_test.go` | The data of the parts only this weapon has, and their checks | only with such a part |
| `internal/madelook/ID.go` | The boxes a player sculpts its look in | yes |
| `cmd/skillicons/weapon_ID.go` | Its six icons, as code | yes |
| `cmd/emberkeep/art/ID_basic_48.png`, `art/<skill id>_48.png` | The icons, written by `go run ./cmd/skillicons` | yes, 6 |
| `tools/twists/DASH.json` | Which panels of its board are its Twists' pictures | yes |
| `cmd/emberkeep/art/twists/<twist id>.jpg` | Those pictures, written by `python3 tools/twist_pictures.py DASH` | yes, one for each choice |

Made already, and yours to change: its clips `data/animation/DASH-*.json`, its
model in `cmd/internal/figure`, its picture `art/weapon_ID_48.png`, and its
sounds `data/audio/*/ID.json` ("The sounds", below).

**Leave these alone**; tell the orchestrator if you need a change:
`internal/proto`, `internal/wire`, `internal/server/save.go`, every list with
the first four in it, `docs/skills.md`, `docs/storyboards/README.md`, and any
file above with another weapon's name. On your board's page, change the line
"Concept, not built" to say what is built and which numbers changed.

Go looks at what is left out: a weapon with no look, icon, page, effect,
boxes or Twist picture fails a test that names the missing file.

## 1. The data: `data/weapons/ID.json`

```json
{
  "$schema_version": 3,
  "note": "Great Axe (docs/weapons.md; every field is in docs/skills.md).",
  "weapon": {
    "id": "great_axe",
    "name": "Great Axe",
    "family": "Melee",
    "length_blocks": 1.7,
    "basic": {"name": "Sweep", "note": "Swing it wide!", "clip": "great-axe-sweep",
      "fan": {"reach_blocks": 4.5, "arc_deg": 140}, "harm": 14, "wait_s": 0},
    "combo": [{"clip": "great-axe-sweep-back"}],
    "skills": [
      {"id": "big_chop", "level": 1, "name": "Big Chop", "note": "Lift it high and bring it down!",
        "clip": "great-axe-big-chop", "size": {"length_blocks": 5, "width_blocks": 2.5}, "harm": 30, "wait_s": 7},
      {"id": "round_and_round", "level": 6, "name": "Round and Round", "note": "Hold on and spin! Wider and wider!",
        "clip": "great-axe-round-and-round", "self": true, "around": {"radius_blocks": 3},
        "held": {"most_s": 3, "every_s": 0.5, "walk_share": 0.6, "grow_blocks": 0.4, "grow_to_blocks": 5}, "harm": 7, "wait_s": 12}
    ],
    "twists": [
      [{"id": "slosh", "skill": "big_chop", "name": "Slosh", "line": "The wave brings them home!", "change": {"pull_to_blocks": 2}},
       {"id": "fork", "skill": "big_chop", "name": "Fork", "line": "Three waves at once!"}]
    ],
    "masteries": [{"id": "biggest_spoon", "skill": "big_chop", "name": "The Biggest Spoon", "line": "As tall as a house!",
      "change": {"clip": "great-axe-biggest-spoon", "size": {"length_blocks": 10, "width_blocks": 4}, "toss_blocks": 3}}]
  }
}
```

- Five skills at levels 1, 2, 4, 6 and 8; four pairs of `twists` for levels 3,
  5, 7 and 9; one of `masteries`. A Twist with no `change` shows "Coming
  soon!" and cannot be picked.
- **Every id of a skill, a Twist and a mastery is unique in the whole game**:
  3 to 32 of `a` to `z` and `_`, no digits. If an id is taken, put the weapon
  before it.
- **A later weapon's clip reaches nothing by itself.** The skill's data says what is
  hit: a `size` (a strip ahead), a `fan` (a sector), an `around`, a `shot`,
  a `spot`, a `wave`, or an own part.
- A weapon starts at half the keeper's level. Numbers are for level 1.
- Only the Sword & Shield makes enemies attack its user: no `taunt_s`.

### Shapes to use

All fields of a skill are in [Weapon skills](skills.md): "New primitives",
"Shared parts" and the Twists' parts. These came with #469 for two weapons or more
(`internal/combat/weaponshapes.go`, `internal/server/weaponshapes.go`):

| Field | What it does | Rules | Boards that need it |
|---|---|---|---|
| `fan`: `{"reach_blocks", "arc_deg"}` | The blow hits a sector ahead | Aimed; not with a shot, spot, around, move or guard. 1.5 to 16 blocks, 20 to 360° in all | Axe, drum, frost staff, spear |
| a spot's `fan` | The same ground for a spot that lasts, from where the body stood | No `radius_blocks`, `at_self` or `strip` | Crossbow, bell |
| `held`: `{"most_s", "every_s", "walk_share", "grow_blocks", "grow_to_blocks", "shots"}` | It goes on while the button is held: a hit at the clip's hit and each `every_s`. The clip goes round between its keys "loop from" and "loop to". `shots` stops or turns back enemies' thrown shots meanwhile | With a `fan`, or with `around` and `self`. Make a held skill `self`: its key starts it at once | Axe, drum, spear |
| `again`: `{"within_s", "change"}` | A second press inside that time does the skill once more, changed as a Twist changes it, with no aim and no wait | A press has no third. The first press's hit starts the time | Daggers, stone wand, frost staff, spear |
| `skips`: `{"count", "apart_blocks", "every_s", "radius_blocks", "seeks"}` | Circles one after another along a line. With `seeks` each is on the next enemy | With harm, no other shape. With a `move` the body goes along | Sling, drum, crossbow, stone wand |
| `mark`: `{"seconds", "harm", "radius_blocks", "knock_blocks", "stop_s", "friend_hit"}` | Each enemy hit wears it. It goes off after its time, or sooner by `sets_off` or a friend's hit | For enemies only | Frost staff, daggers, storm rod |
| `sets_off: true` | This skill's hits set off its keeper's marks | | Storm rod, daggers |
| `stop_s` | An enemy hit stands still and loses its wind-up. A boss is only slowed | 0.3 to 4 | Frost staff, spear, axe, daggers |
| `wander_s` | An enemy hit walks about and forgets its target | 0.3 to 5 | Axes, daggers |
| `shot` | It flies to the place under the reticule, up or down too (#505). A weapon's own part that sends a shot takes `blow.way`, and what lands on the ground uses `shot.ground` | | All that shoot |
| `move.to`: `"aim"` | It goes to the reticule, no farther than `blocks`. With `around` the circle hits where it lands | | Axe, spear, sling |
| `move.to`: `"home"` | For a second press: back to where the first began | | Spear, daggers |
| `move.width_blocks` | How wide a dash that harms is | 1 to 6 | Spear, daggers |
| a move or a shot's `trap` | It leaves a thing that holds (`pin_s`) or harms (`harm`, `blast_blocks`, `knock_blocks`) the first enemy to touch it | On a shot, where it ends | Crossbow, storm rod |
| `raise.ring`, `raise.walks`: `{"blocks_s", "blocks"}` | The wall goes all round; the wall walks ahead and pushes, and harms each enemy once | A walking wall is not solid. **It is never blocks of the land** | Spear, frost staff |
| `knock_blocks` on a shot, `knock_blocks` and `toss_blocks` on a spot with `first_harm` | It pushes, or throws up | | Crossbow, sling, stone wand |
| `sip`, a spot's `pin_s`, `gather_blocks`, `clings` and `cups`, a raise's `friends_pass` | Mend as you walk, hold on the ground, a smell that clings, cups for friends, a wall keepers pass | [Weapon skills](skills.md), "Herb Satchel" | Satchel, daggers, spear |
| the weapon's `combo`: `[change, …]` | One or two more blows of the basic attack, each a change of it. A click within 0.6 s of the last one's end does the next | Not for a basic that is drawn or held | Axe, spear |

There since the Twists (#480): `size`, `pull_to_blocks`, `wave` (a parade, a
gong, a wind), `haste`, `parry`, `stars`, `recall` with `sticks` (cleavers), shots
that hop, return, split, roll or bounce, and spots that follow, end in
something, wait, hide, push or put to sleep. `leap` up is `move.up_blocks`.

**Rule 9:** a spot, a shot and an own part either heal or ward friends, or act
on enemies. Never both. Haste, hiding and stopped shots go with either.

### A part only your weapon has

If the board needs what no field above does, it is your weapon's **own part**.
No shared file changes.

1. `internal/combat/weapon_ID.go`: a struct with JSON names, `Check` for its
   limits and `Scaled` for its harm and heals. Put it on the list with
   `var _ = OwnPart("spring_boot", springBoot{})`.
2. In the data, in the skill or in a Twist's `change`:
   `"own": {"spring_boot": {"blocks": 4}}`.
3. `internal/server/weapon_ID.go`: what it does.

```go
var _ = doesOwn("spring_boot", ownHooks{
	Hit: func(s *Server, p *player, b blow) bool {
		k, _ := combat.Own[combat.SpringBoot](b.skill)
		…
		return true // this is all the blow does
	},
	Drop: func(s *Server, p *player) { delete(keeps[bootsKept](s).of, p) },
})
```

(The struct's name then starts with a capital, so that the server can use it.)

**A part that does something before the clip's hit** also has `SpentAt` (`combat.EarlyPart`): the
moment it does. A dodge roll before the hit gives a skill's wait back, and without this it would be free.
**End every picture the part drops** (`Drop`: its keeper fell or left) with `endShown`, or friends go on seeing it.

| Hook | When |
|---|---|
| `Hit` | At the blow's hit. `true` ends the blow; `false` lets its shapes go on |
| `Touch` | For each creature the skill's hit reached and did not beat |
| `LetGo` | A held skill ended |
| `Struck` | A creature hits any keeper: give back what is left of the harm |
| `Strikes` | A blow of any keeper starts: give back the skill as it is to be, a copy of it if it changes (March!) |
| `Stops` | A shot of a skill with the part stopped: `true` says that it flew on (Leapfrog over water) |
| `Hurts` | Any keeper's hit took harm from a creature, with the harm and what it came of: a copy of it (Little Boo), a count (Static Socks) |
| `Asked` | Any keeper pressed the Tab key at a thing they were told of by its id (Take My Hand) |
| `Tick` | Each tick |
| `Drop` | A keeper fell or left: forget them |

- A skill with an own part may have an `around` and harm 0: a circle that is shown and held, and hits nobody.
- `keeps[T](s)` is what your part keeps on one server. Never use a package variable.
- Use the server's own helpers, so that rules and messages stay right:
  `hurt`, `mayHurt`, `knock`, `toss`, `pull`, `stop`, `showArea`, `fire`,
  `place` and `leavePickup` (a thing the next friend picks up).
- Tell the games with the messages there are: `Spot` (`Patch` for a picture
  with no harm), `Shot`, `Laid`, `Status`, `ShotTurned`. No new message.
- No `time.Now` and no random number that is not seeded from the blow.
- `TestEveryOwnPartIsDone` fails when only one half is there.

## 2. The look: `cmd/emberkeep/weapon_ID.go`

```go
var _ = lookAs(weaponLook{
	of:    progress.GreatAxe,
	tag:   "Spin & Chop · Up Close",
	about: "The Smith wanted a spoon. This is better.",
	make: func(n figure.Grown, upload bool) weaponMade {
		return weaponMade{main: figure.GreatAxe(n, upload).Main}
	},
	skills: map[string]skillLook{
		"big_chop":        {burst: "axe_chop"},
		"round_and_round": {burst: "axe_round"}, // each turn
	},
	swings: []string{"great-axe-second-helping"}, // clips that lay the blade's trail
})
```

| Field | Leave it out for |
|---|---|
| `make` | Never. `Outfit` models give `main` and `worn` (the drum, the satchel); the others give items: `weaponMade{main: items[0], off: items[1]}` |
| `holds` | A weapon that looks the same all the time. It changes what is held while a clip plays: a pot, a second beater, no weapon at all |
| `skills` | Never. For each skill a `skillLook`: `shot`, `spot`, `burst` (a shot's burst, a held skill's turns and `skips`' circles), `around`, `move`, `fall`, `pin`; `rounds` lets `drawSpot` draw the circle round the body |
| `shot`, `spot` | A basic attack that throws nothing |
| `faces` | Its circles have no front. A teapot has: it looks back at who put it there |
| `sounds` | A weapon that is heard as its data says ("The sounds", below) |
| `drawShot`, `drawSpot`, `drawLaid` | Things whose plain look will do. Say `true` for what you drew |
| `hears` | A weapon with no state of its own on the screen |
| `moves` | Nothing of the weapon's changes how the player's own body jumps or walks |
| `away` | A weapon that is always in the hands. It says that a body's is not: a rod that is planted |
| `uses` | Nothing of the weapon's that a player can take or use with Tab. It gives the prompt's word and what the key does (Take My Hand) |
| `show` | A skill whose shapes in the data show it well with `-skill-fx` |

Models: `figure.GreatAxe`, `FrostStaff`, `WarDrum` (an `Outfit`, by `Grown`);
`SlingItems`, `WardingBellItems`, `TwinDaggersItems`, `ThrowingAxesItems` (by
`StageAt`: 0, 1 and 2 are `StagePlain` on, as `Grown` is); `CrossbowItem`, `SpearItem`,
`StoneWandItem`, `StormRodItem` (one look). Do not call raylib from `make`
but through `upload`, and never give raylib a pointer into a struct that holds
Go pointers. Other keepers' weapons show the plain look: their level is not told.

What needs no code of yours: the body and the arms play the skill's clip, a
held clip goes round, the second press, the combo, the leap and the dash, the
gold ground while aiming, the wait on the bar, and all the shared shapes'
plain pictures.

### The sounds

`<ID>.<name>_<moment>` in `data/audio/events/ID.json`, where the name is a skill's id, or the basic attack's name in small letters with `_`. They
play by themselves, from what the skill's data says (`cmd/emberkeep/audio_later.go`):

| Moment | When |
|---|---|
| `_start` | The blow begins |
| `_hit` | A swing, a `wave`, a held skill, or a shot that has an `_end` too: on each it hurts. A `spot`, an `around` and `skips`: as they land. Another shot: where it stops |
| `_hit_1`, `_hit_2`, … | In place of `_hit`: a row, each a moment after the last |
| `_travel` | A shot or a `wave` on its way |
| `_loop`, `_end` | While its ground lies there, and as it goes; or while a held skill is held |
| `_release` | Its shot leaves |
| `_stop_hit` | Its spot stops a thrown thing. A `parry` plays its `_hit` |

What only your weapon does goes in `sounds` of its look: `onHurt` (a skill that hits the other way), `laid` (what it raises, which is heard as stone without it),
`turned` (a shot that sticks or is caught), `flies` (skills that take the body somewhere, heard as it lands), `shot` and `spot` (other events for one of
its shots or grounds), `hears` (what the server says) and `after` (what follows the basic attack: a crank). A Twist goes on with its skill's
sounds; one in a list of `audio_twists.go` adds to them. `TestEveryLaterWeaponIsHeard` fails for a sound that nothing plays: tell in it
what your own part's messages are, or put the event on `neverHeard` with the reason.

## 3. The effects: `data/effects/weapons/ID.json`

```json
{
  "$schema_version": 1,
  "feel": {"basic": {"hold_ms": 60, "shake_px": 4, "shake_ms": 120}, "skill": {"hold_ms": 90, "shake_px": 6, "shake_ms": 200}},
  "abilities": {
    "axe_chop": {
      "about": "The wave of the Big Chop",
      "stage": {"where": "self", "radius_blocks": 3, "best_s": 0.3},
      "emitters": []
    }
  }
}
```

An ability's `emitters` are written as those of `abilities.json`
([Clip files](animation.md)); copy the nearest one there and change it. `stage` is how the
playground shows it: `self`, `dummy`, `front`, `dash`, `shot`, `fall` or `gather`.
A `gather_ID` is the light at the hand while a skill winds up; it may be left out.
Names are unique in the whole game: begin them with the weapon. You may use the
effects of `abilities.json` too. A colour shows who gains: gold for the keepers' harm,
sky blue for health and wards; orange and red are the enemies'. Never colour alone: each has a shape.

## 4. Icons, pictures and boxes

- `cmd/skillicons/weapon_ID.go`: `var _ = iconsOf("great_axe", …)`, six
  `weaponIcon`s: `great_axe_basic`, then each skill's id, with the names of the
  data in the same order. Draw as the files beside it do. A new colour goes in
  the icon's `tint`, not in the palette. Then `go run ./cmd/skillicons`.
- `tools/twists/DASH.json`: `{"rows": [184, 592, 1000, 1409], "panels": [["fork", 1, "slosh", 3], …], "mastery": ["biggest_spoon", 494]}`.
  `rows` is the top of each level's row on `art/DASH-twists.webp`, in pixels,
  and the number after an id is its panel, from 0. The last number is how tall the
  mastery's panel is; a third is its top, when that is not 1053. **Look at the pictures**: rows differ from board to board,
  and no words may show.
- `internal/madelook/ID.go`: `var _ = boxesOf(progress.GreatAxe, Box{46, 70, 5})`,
  in 32nds of a block. The most colourful look must fit in 20 kB; a test says so.

## 5. The Codex: `data/codex/weapons/ID.json`

Copy `ember_censer.json`. Its `id` and `unlock.target` are ID and its `unlock.type` is
`hold_weapon`. `order` is 10 and the weapon's place in `progress.json`, counted from 0 (great axe:
16). `see_also` names only pages that are there. The page lists the Twists by itself.
Write for a child of 6: short words, nothing frightening.

## 6. Clips

A weapon's clips are found by their names: `DASH-idle` and `DASH-ready` are its
rest, `DASH-run` its run when it has one, and every other is a movement its
data may name. They need no code. Each starts and ends in `DASH-ready`, and
moves its own feet, so no foot is planted.

- `great-axe-round-and-round` goes round from 561 to 1061 ms, and
  `war-drum-drum-roll` from 250 to 750 ms. A held skill's clip needs both keys.
- A held skill that ends in a blow has a key `let go`: the clip goes on from there when the button is let go
  (`crossbow-windup`, `pose.Action.LetsGo`). It comes after "loop to". A clip with none runs on from where it is.
- `great-axe-sweep` and `great-axe-sweep-back` take turns (`combo`), as `spear-jab`, `-2` and `-3`.
- The Herb Satchel's props (`figure.NewProp`): the teapot from 330 to 560 ms of `tea-time`, the cup all of
  `quick-sip`, the jar from 130 to 400 ms of `stinky-cloud`. The drum's second
  beater: 100 to 1400 ms of `drum-roll`. Use `holds`.
- The drum rises on its straps when a knee comes up: it is done for you.

`OUTFIT_SKILL_SHEETS=/tmp/sheets go test -run TestDrawOutfitSkillSheets ./cmd/internal/figure`
draws the clips of four weapons with no window.

### The view through its keeper's eyes

In first person a weapon may not stand in the way of the game. These are the limits, for a weapon and its
arms at level 1 and at level 10. They lie a little above the starters, whose largest is the sword and shield.

| | Limit | Sword and shield |
|---|---|---|
| Of the view, at rest (`DASH-ready`) | 12% | 11.0% |
| Of the view, at any moment of any clip | 24% | 23.2% (Shield Bang) |
| Of an enemy straight ahead, at rest | 10%, and never the aim point | 0% |
| The aim point, or half that enemy, hidden without a break | 0.2 s | 0 s |

`TestWeaponsLeaveTheView` measures them for every built weapon, with no window. It says which clip is above
a limit, and when. It counts the arms and what they hold or wear, with a bow's
limbs and arrow and the censer's chain and lantern, not effects. One thing is let off: a drawn bow is aimed over the hand
that draws it, which hides an enemy below the aim point for up to 0.6 s. To look at every clip, a small picture each 0.1 seconds, make the folder first:

```
WEAPON_VIEWS=/tmp/views ONLY=great_axe go test ./cmd/emberkeep -run WeaponsLeaveTheView -v
```

**To set the view of your weapon**, change only your own clips. Each key of a clip's `first_person` block can
have a place for each arm: `"right": {"forward": 0.37, "up": 0.08, "out": 0.01, "scale": 0.71}`, in blocks from
the usual place in `data/viewmodel/viewmodel.json`. Leave that file alone: the starters use it too.

- **Start with `DASH-ready`.** A key at the start or the end of a clip with no joints and no place takes its place from there.
- **`scale` makes the arm and the weapon smaller** about the shoulder. So that the hand stays where it is, move
  the shoulder toward it as well: by 1 minus the scale, of the way from shoulder to hand.
- Two hands on one weapon need the same `scale`, and to move together.
- Do not go below about 0.6 for long: the hand looks like a doll's. If the weapon hides the aim point, move it `out` first.
- The cut end of an arm must stay outside the view: look at the strips.
- A thing worn on the front (the War Drum) has its view in its outfit: `drum.View = inView(ahead, up, right, yaw, tip, size)`.

**Glows.** Light does not change a colour made with `glow`, and nothing shades it, so a large pale one is
a blank patch. Draw in it with two or three tones: `dimmed(ice, 0.84)` for a rim, `dimmed(ice, 0.6)` for the sides.
Keep pure white out. `TestPaleGlowsKeepTheirDrawing` allows no square of more than 3 voxels of one pale glow.
Effects have no shading either: draw a pale spike with `cutSpike` and a pale ball with `paleBall` (`cmd/emberkeep/paledraw.go`).

## 7. The tests

`internal/server/weapon_ID_test.go` plays the weapon as it is in the game:

```go
func TestBigChop(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.GreatAxe) // or with picks: playWeapon(t, progress.GreatAxe, 1, 0, 2, 0, 1)
	r.use(1, [3]float64{})                 // the skill in place 1, facing foe, 2 blocks off
	if got := hurtBy(r.foe); got != 30 {
		t.Errorf("it took %d, want 30", got)
	}
}
```

The picks are 1 or 2 for each of the four places, then the mastery. `r.other`,
`r.by`, `r.stand`, `r.press` (the second press) and `r.lob` (an enemy's throw) set the scene.
Test each skill, each Twist, the mastery and each own part: what it does, and
what it must not do. `TestEverySkillOfEveryWeapon` uses all of them once.

```
go build ./... && go vet ./cmd/emberkeep ./internal/server ./internal/combat
go run ./cmd/playground -validate data
go test ./internal/combat ./internal/madelook ./internal/codex ./cmd/skillicons ./cmd/internal/impact
go test ./internal/server -run 'GreatAxe|EverySkill|OwnPart'
go test ./cmd/emberkeep -run 'LaterWeapon|OwnLook|TwistHasAPicture|SlotIcons|IconInTheCodex|AttackSlows|LeaveTheView|PaleGlows'
```

## 8. Try it, and look at it

A weapon stays locked until its quest gives it. The Weapons menu shows a locked one as its picture, dark,
with a padlock, "Not yours yet" and its quest, or "Its quest is still to
come!" ([Quests](quests.md)). Until then there are two ways to hold it:

- **The training grounds lend it.** There, the Weapons menu (U) has "Try it here!" on a
  locked weapon. It is lent at its own level, normally 1, gains nothing, and goes back when the keeper
  picks another, starts Sparring or leaves the grounds.
- **`-all-weapons 10`**, playing alone, gives a new keeper every weapon at that level, for all
  five skills and the Twists.

A picture, with no window (`-weapon` with a later weapon gives them all at level 10):

```
go run ./cmd/emberkeep -screenshot big-chop.png -hour 11 -fight -third -weapon great_axe -skill-fx big-chop
```

`-skill-fx` takes any skill's id with dashes. Take one for each skill, in third
and in first person, and **look at it**. `go run ./cmd/playground -vfx axe-chop -at 300 -out chop.png` shows an
effect alone ([The playground](playground.md)).

## Which board needs what

What each skill and Twist can be made of. "Own" is for that weapon's own part. This was the plan; the parts
that were built are in the list under it, and the data says which skill has which.

| Weapon | With the shared shapes | Own |
|---|---|---|
| Great Axe | Sweep `fan`+`combo`; Big Chop `size`; Hook and Haul `size`+`pull_to_blocks`; Round and Round `held`; Ground Breaker `move` to `aim`+`around`+`knock_blocks`; Slosh `pull`; Stir the Pot `pull` | Mend for each enemy hit (Second Helping, Pass the Bowl), Fork's three strips, Third Helping, Over the Shoulder, Reel Me In, Let Go! |
| Spear | Jab `size`+`combo`; Straight Through `move`+`width_blocks`; Vault Back `move` back, up; Hold the Line `raise`; Pinwheel `fan`+`held`+`shots`; Sky Drop `move` to `aim`+`around`; There and Back `again`+`home`; Ring Fence, Walking Fence `raise`; Staring Contest and the mastery `stop_s`; Big Breeze `wave` | Perch, Slingshot, Propeller |
| Twin Daggers | Behind You `move`; Button Toss `spot`; Calling Card `mark`; One More Thing, Forgot My Hat `again`; Boo! `wander_s`; Lucky Button `leavePickup` | The coat that takes blows, Little Boo's late cuts, Burglar's Dance, one slip for each enemy |
| Crossbow | Skewer `pierce`; Pin Down `pin_s`; The Other Boot `knock_blocks` on a shot; Everything at Once a spot's `fan`; Hop, Hop, Hop `skips`; Jack-in-the-Box a shot's `trap`; Back in Stock `leavePickup` | Tent Pegs (a `split` holds nobody), Big Wind-Up's three clicks (see the Bow's `draw`), Washing Line, Lost Property, Hitch a Ride, All Hands |
| Throwing Axes | Toss `sticks`; Come Back! `recall`; Chop Chop `count`; Bouncer `hops`; Kitchen Storm `follow`+`end`; Sunny Side Up `wander_s`; Coat Hooks `pin_s` | A slide to the side with a throw or a tray, Toss the Salad (`toss` from `Touch`), Butterfingers, Long Way Home, Out Again |
| Sling | Splat Pot `spot`+`first_harm`; Smoke Pot `hide_s`; Bouncy Ball `skips`; Sticky Jam `slow`; Giant Marble `shot`+`rolls` or `wave`; Whoops-a-Daisy `toss_blocks`; Cloud Hop `move` to `aim`; Hop On `skips`+`move`; Pot in a Pot `after`; Jam Sandwich `end` | Puppies, Ants at the Picnic, the clod by its ground |
| Frost Staff | Frost Path `strip`+`haste`; Cold Snap `around`+`stop_s`; Shush! a spot's `fan`+`shots`+`slow`; Snow Globe `slow`; Overdue `shot`+`mark`, Final Notice `spot`+`mark`; Shake It `again`; Bookshelf `raise`; Roll Away `follow` | A slip once for each enemy, Snowman, Catching Cold, Indoor Voices, Ski Jump |
| Storm Rod | Leapfrog `hops`; Blink `move`; Join the Stars `stars`; Round Trip `returns`; You're It `mark`; Forgot Something `trap`; Static Socks' hit `mark`+`sets_off`; Windy Day `knock_blocks`; Catch! `shots` | More reach over water, stars gathered by walking, the vane's one strike a tick, Take My Hand, Hair-Raising, Pass the Spark |
| Stone Wand | Brick `shot`; Up You Go, Stepping Stones, Little Wall `raise`; Stone Teeth `spot` `strip`+`toss_blocks`; One Brick Short `again`+`wave`; Domino Day `skips`; Big Bite `pin`/`stop_s` | Catapult, Follow Me, steps only keepers climb |
| Warding Bell | Big Bell, Evening Song `ward`; My Own Bell `at_self`+`ward`; Ring Back `parry`; Lullaby `sleep` | The echo (a second Ding, more ward), Sing Along, Room for Two, Finders Keepers, Off to Bed |
| War Drum | March! `follow`+`haste`; Back Off! `around`+`knock_blocks`; Drum Roll `held`+`around` with no harm; Stomp `stop_s`, `toss_blocks`; Grand Parade `wave`+`aside`; Hopscotch `skips`+`move`; Louder, Louder! `grow_blocks` | `on_beat` for Boom, friends' waits that run faster (Drum Roll), Lay a Trail, Big Boots, Everybody Drum |

The own parts there are (`internal/combat/weapon_ID.go`):

| Weapon | Own parts |
|---|---|
| Great Axe | `axe_ground`, `axe_bites`, `axe_hook`, `axe_flies` |
| Spear | `spear_waits`, `spear_stare`, `spear_face`, `spear_perch`, `spear_slings`, `spear_fence`, `spear_floats`, `spear_breeze` |
| Twin Daggers | `second_cut`, `after_images`, `empty_coat`, `coat_on`, `little_boo`, `buttons`, `needle`, `gold_buttons`, `burglars_dance` |
| Crossbow | `washing_line`, `back_in_stock`, `lace_pegs`, `lost_property`, `wind_up`, `lost_boots` |
| Throwing Axes | `cleaver_way`, `cleaver_slide`, `cleaver_chop`, `cleaver_pan`, `cleaver_sink` |
| Sling | `sling_lob`, `sling_puppies`, `sling_ants`, `sling_cloud` |
| Frost Staff | `overdue_stamp`, `ski_ramp`, `snowman`, `catching_cold`, `ice_shelf`, `indoor_voices`, `ice_blocks`, `globe_shake`, `globe_rolls` |
| Storm Rod | `leap_water`, `leap_home`, `leap_star`, `take_hand`, `static_socks`, `hair_raising`, `pass_spark`, `vane_strikes`, `vane_wind`, `vane_catch`, `star_poke` |
| Stone Wand | `wand_dust`, `wand_catapult`, `wand_lookout`, `wand_flop`, `wand_steps`, `wand_teeth`, `wand_tower` |
| Warding Bell | `bell_echo`, `bell_swell`, `bell_door`, `bell_cover`, `bell_bed`, `bell_yawn`, `bell_song` |
| War Drum | `on_beat`, `in_step`, `footprints`, `boot_stamps`, `hurry`, `small_drums`, `soft_ground` |

## Mixes

A mix belongs to who builds its `first` weapon, once both weapons are merged: `data/weapons/mixes/<id>.json`, with
the `order` of its page, which is there already in `data/codex/mixes`.
A mix of a weapon that is not built, or with no rules in `data/weapons/mixes` yet, is left out of the game. The fields of a mix are in
[Weapon skills](skills.md#mixes-484); `longer`, `kick`, `grow`, `parade`, `round`, `cloud`, `flower`, `lids`, `tuck` and a pillar's `roll` came with these weapons.
Its picture goes in `cmd/emberkeep/mixes.go`, `mixes_later.go` or `mixes_herb.go`, with a stage for `-skill-fx mix-NAME`.

- **Built with a weapon of #469:** The Long Slide, Bowling, The Giant Snowball, The Ghost Parade, Ding-a-Zap, Rocket Boot and Little Thundercloud.
- **Built with the Herb Satchel:** The Garden Fence (Hold the Line + Vine Hug), Room Service (Tea Time + Kitchen Storm)
  and Tucked In (Lullaby + Vine Hug).

## The checklist

- [ ] The files of "The files you make", and no other but the board's page
- [ ] The five skills do what the board says, or the page says what changed and why
- [ ] Four pairs of Twists and the mastery; one not built has no `change`
- [ ] No spot, shot or own part heals and harms (rule 9)
- [ ] Nothing here changes blocks of the land, draws enemies to its user, or stops a boss for good
- [ ] The words are for a child of 6: nobody is blamed, nothing is frightening
- [ ] A test in a real fight for each skill, Twist and own part; `t.Parallel()` first
- [ ] `go build ./...`, `go vet`, `playground -validate data` and the tests of part 7 pass
- [ ] A picture of each skill in third and first person, looked at
- [ ] In first person it is under the limits of part 6, and its pale glows keep their drawing
- [ ] Reported: numbers you changed, shapes left out, what needs a message or a saved field
