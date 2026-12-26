# Weapon skills: levels 2, 4, 6 and 8

**Status: S1 built (#381): a file for each weapon since #469 (version 3), the loadout and the
four-slot bar, the server's checks and Piercing Arrow. S2 built (#382):
the shapes, and Spin Slash, Fire Ring, Warm Glow, Flame Line, Triple Shot
and Meteor. S3 built (#401): the states, and Raise Shield, Shield Bang,
Snare Arrow, Ember Shield, Drowsy Smoke and Fire Ring's push; heals and
wards grow with the weapon level. S4 built (#402): moves, bursts and
revives, and Shield Charge, Leap Back, Fireball and Rekindle; every
family has its five skills. S5 built (#415): the four new clips, the
sixteen icons and every skill's own effect (protocol 21). Every starter
skill has its own body movement (#478).** Issue #371, part 3 of the progression epic #367. Design and content leads were out; the calls here were made by
engineering with a Codex tiebreak (recorded at the end), for design to
review. When a part is built, its section here says "Built" and the
matching sections of [design.md](design.md) and [ui.md](ui.md) change in
the same pull request.

Each of the four starter weapon families gets a new skill at weapon levels
2, 4, 6 and 8 (`skill_levels` in `data/progress/progress.json`). S1 builds
the Bow's level-6 Piercing Arrow; that level-up names it and puts it on the
first empty fighting-bar slot. Skills from later parts still say "New skill:
Coming soon!" at their levels and have padlocked "Coming soon!" tiles in
Talents & Abilities. This spec names the sixteen skills, gives every number,
the data shape, the code each one needs, and the build order.

## How skills work today (the ground this builds on)

- A weapon is a basic attack and a list of skills (`combat.Weapon`,
  `internal/combat/combat.go`). Place 0 is the basic attack, places 1+
  are the skills (`Weapon.Pick`). The Sword & Shield, Fire Staff and Ember
  Censer each have their signature skill; the Bow has Rain of Arrows and
  its level-6 Piercing Arrow.
- All four weapons and their skills are read from
  `data/weapons/<id>.json`, a file each (#469). The Sword & Shield's basic attack, combo and
  finisher remain in code (`combat.SwordAndShield`) and its file entry must
  omit `basic`.
- The skill primitives that exist:
  - **Melee shape**: a sector or a rectangle from the body, from the clip
    (`pose.Action` Reach/Arc/Wide; `combat.Lands`, `combat.go:135`).
  - **Shot**: speed, range, width, aim assist, an optional burn, an
    optional pierce (`combat.Shot`, `families.go:33`; flown by the server in
    `internal/server/weapons.go:132` and `:221`).
  - **Draw**: a held shot (`internal/combat/draw.go`), the Bow's Quick Shot
    and power shot.
  - **Cast**: a cast bar over the clip's wind-up (`Skill.Cast`,
    `combat.go:38`), cancelled by a roll.
  - **Spot**: a circle at the reticule that harms enemies or heals friends
    every tick (`combat.Spot`, `families.go:60`; `spotTick`,
    `weapons.go:507`), never both (rule 9, `families.go:240`).
  - **Knock** (`Server.knock`, `weapons.go:493`), **slow** in a sticky
    patch (`Server.slowAt`, `weapons.go:474`), **mend** (`weapons.go:531`),
    the creature-hurt path (`Server.hurt`, `weapons.go:185`) and the
    player-hurt path (`Server.harm`, `internal/server/spar.go:512`).
  - **Forward step** of a blow, with wall and drop checks
    (`internal/combat/step.go`).
  - **Help up** a downed keeper (`Server.delveUp`,
    `internal/server/downed.go:130`).
- The clips a skill may play are listed in `families.go:102-109`. Their hit
  moments today: block 120 ms, censer-swing 330, slam 362, volley 420,
  chop 417, cast 446, staff-bolt 180 (#606), blessing 446, thrust 290, staff-cast
  700, bow-shot 730, and the censer's own (#478): censer-hug, censer-spin
  and censer-set 446, censer-blow 330.
- Every attack clip slows the walk to 45% (`attack.move_share`,
  design.md rule 7).
- Twists and the mastery change a skill by its id ("Twists" below; when
  this was written, perks changed the signature by its place).

## Decisions

1. **Six skills, four on the bar.** A weapon type's six skills
   (design.md, "A weapon type has six skills, and four are in use") are
   its basic attack, its signature skill and the four new ones. The basic
   attack is always on the left mouse button and the Dodge roll always on
   Shift. The bar has **four skill slots, keys 1 to 4**. Up to level 7 a
   keeper has at most four skills, so every skill is on the bar. At level
   8 the fifth arrives and the keeper chooses four of the five.
2. **The level-2 skill is the family's survival skill.** It is the one the
   weapon table in design.md names ("How it survives alone"): Raise Shield,
   Leap Back, Fire Ring and Warm Glow. Before level 2 the Dodge roll is
   every weapon's way out. Design.md's "the survival skill ... is there
   from level 1" changes to say so.
3. **The loadout is chosen outside a fight**, on the Talents & Abilities
   screen (K), under the same rule as weapons
   (`Server.mayPick`, `internal/server/progress.go:46`). A new skill goes
   into the first empty slot by itself; at level 8, with no empty slot,
   the level-up says "New skill: Snare Arrow! Press K to put it on your
   bar".
4. **Skills are sidegrades, levels are the power.** A new skill is a new
   thing to do, not a bigger number than the signature skill. A skill
   whose job is harm gives at most about the signature's harm for each
   second of its wait (Meteor's 2.9/s is just under Burning Ground's 3.2/s); a guard,
   control, movement or revive skill trades harm for its effect (table
   below). The power gain comes from the weapon level
   (#367 part 1: about +6% harm a level, ×1.54 at 10) and from gear.
5. **The weapon-level factor scales every amount a skill gives**: harm,
   burn harm, first-hit harm, burst harm, heal and ward. It never scales
   sizes, ranges, durations or waits. The enemy-level penalty (#367 part
   2: −15% a level of difference, never below 25%) applies to harm only,
   never to heals and wards. The numbers below are at weapon level 1,
   before gear. The keeper level's small harm bonus (+1% a level) stays
   harm only: on a heal it would round away (decided on #367, 20–21
   December 2026). **Built:** `combat.Levelled` (#375) scales harm, burn
   harm (a shot's and a skill's own) and first-hit harm (S2) by
   `Tuning.Harm`, and a spot's heal and ward (S3) by `Tuning.Heal`: 1 +
   `weapon_harm` × (weapon level − 1), so Ring of Embers' 4 a tick is 6
   at weapon level 10. Gear's damage does not make heals more.
6. **Perks and masteries stayed on the signature skill** in Season 1.
   Since #477 Twists take their place, one pair for each of four skills
   ("Twists" below).
7. **Every skill keeps the skill-shot rules v1** (design.md): only the six
   shapes, the size floors, ranges up to 32 blocks, player projectiles at
   30 blocks a second, the friendly gold
   outline (sky blue and a plus for a heal or a ward), no friendly fire, no
   skill holding the keeper still for more than 300 ms.

## The sixteen skills

Numbers are starting points to tune in the playtest. "Wait" is the
cooldown. "Value" is the harm (or heal) of one use on one target divided
by the wait, to compare with the family's signature skill on the same
line. "New code" names the primitive from "New primitives" below; "none"
means the existing code does it from data alone.

### Sword & Shield: guards the front of the group

Signature: Shield Slam, a rectangle 6 × 3 blocks, harm 25, wait 6 s
(value 4.2/s).

| Level | Skill (id) | Key line (the note, a tooltip) | Shape and size | Harm / effect | Wait | Value | Clip (S5's own in bold) | VFX | New code |
|---|---|---|---|---|---|---|---|---|---|
| 2 | **Raise Shield** (`raise_shield`) survival **Built (S3)** | "Hold up your shield! Hits from the front hurt much less." | Self, no aim. A gold half-circle of 2 blocks in front of the feet while it lasts | For 2.5 s, hits from the front 120° take 30% of their harm. The walk is the attack share (45%). A roll ends it. With the [held block](movement.md#the-held-block-and-the-perfect-parry) (half) the better one counts, not both | 10 s | guard | `block` (exists, 120 ms) | New `shield_raise`: a gold glint on the shield and the half-circle decal | `self`, `guard` |
| 4 | **Shield Bang** (`shield_bang`) **Built (S3)** | "Bang your shield! Enemies near you come after you." | Circle round the body, radius 6 | Harm 5. Every creature hit makes the keeper its target for 4 s | 12 s | 0.4/s + taunt | **`shield-bang`** (240 ms) | Slam's crack ring and ground flash, gold | `self`, `around`, `taunt` |
| 6 | **Spin Slash** (`spin_slash`) **Built (S2)** | "Spin round and hit everyone near you!" | Circle round the body, radius 4.5 (the Swing's reach) | Harm 18 | 8 s | 2.3/s, all round | **`spin`** (300 ms) | The Swing's blade trail, a full circle | `self`, `around` |
| 8 | **Shield Charge** (`shield_charge`) **Built (S4)** | "Charge ahead behind your shield!" | Rectangle 8 × 3 from the body, the way the camera looks; the keeper moves along it | Moves 8 blocks in 0.4 s, stops at walls and drops over 1 block. Harm 22 to every enemy in the strip, knocked 2 blocks | 12 s | 1.8/s + move | **`shield-charge`** (360 ms; the slam's strip) | Slam's debris and dust along the path | `move`, `knock_blocks` |

Shield Bang is the "skill that makes enemies attack its user" which
design.md gives only to the Sword & Shield. A boss is taunted too; a
rooted creature turns to the keeper but does not walk.

### Bow: long, precise shots

**Built (#606):** a tap is a **Quick Shot**, and a button held longer than
0.2 s draws a power shot, full at 0.8 s, that goes on through two more
enemies. Those after the first take a fifth of its harm (`through_share`), so a crowd
does not make it the only move worth using. Key 1 is
**Volley** (`volley`), the bow's `signature` in its file ("The signature on
key 1" below): three arrows, 15° apart, harm 7 each, range 16, width 1.25, out
220 ms after the press, ready again after 600 ms, wait 6 s, clip
`bow-volley`. Quick Shot, the power shot and Volley's middle arrow lean at
most 6° toward an enemy (`assist_deg`), never behind and never through a wall.

First skill: Rain of Arrows, a spot of radius 2.5, harm 6 every 0.5 s for 2 s
(24), wait 8 s (value 3.0/s, area).

| Level | Skill (id) | Key line | Shape and size | Harm / effect | Wait | Value | Clip | VFX | New code |
|---|---|---|---|---|---|---|---|---|---|
| 2 | **Leap Back** (`leap_back`) survival **Built (S4)** | "Jump back out of danger!" | Self, no aim | Moves 6 blocks backward in 0.35 s, 1 block high at the top. Stops at walls and at a drop over 1 block. Cancels the keeper's own blow before its hit, as a roll does | 8 s | move | **`bow-leap`** (a hop back, 200 ms) | The Dodge's dust puff | `self`, `move` (back) |
| 4 | **Triple Shot** (`triple_shot`) **Built (S2)** | "Shoot three arrows at once!" | Three shots in a fan, 12° apart, each width 1, range 20, speed 30. The middle one has the 12° aim assist, the outer two none | Harm 8 each; one enemy can be hit by more than one | 6 s | 1.3–4.0/s | `bow-triple` (730 ms) | Three `arrow` ribbons | `count`, `spread_deg` |
| 6 | **Piercing Arrow** (`piercing_arrow`) **Built (S1)** | "A mighty arrow that flies through every enemy in a line!" | Cast (bar 0.73 s, the clip's hit), a shot of width 1, range 32, speed 30, assist 12°, pierce | Harm 28 to each enemy in the line | 10 s | 2.8/s, a line | `bow-pierce` | New `piercing_arrow`: the `arrow` emitters, glow ×2 | none |
| 8 | **Snare Arrow** (`snare_arrow`) **Built (S3)** | "An arrow that stops an enemy in its tracks!" | A shot of width 1, range 24, speed 30, assist 12° | Harm 10. The enemy hit cannot walk for 2.5 s; a boss or a rooted creature walks at 50% instead | 12 s | 0.8/s + hold | `bow-snare` | `arrow`, then a new `snare` ring of vines at the enemy's feet | `pin_s` |

### Fire Staff: burning ground, harm over time

**Built (#606):** the basic attack is **Lantern Bolt** (Fire Bolt before):
harm 5, then a burn of 1 twice, 180 ms after the press, ready again after 520 ms,
width 1.5, range 22, aim help 6°. Its pace went from 0.91 s to 0.52 s, so each
bolt does less. Key 1 is **Arcane Nova** (`arcane_nova`), the staff's
`signature` in its file ("The signature on key 1" below): a circle of radius
4.5 round the body, harm 12, that knocks small enemies 3 blocks out, 300 ms
after the press, ready again after 750 ms, wait 8 s, clip `staff-nova`. A
strong or large creature is pushed a quarter of that and a boss not at all
(`resists` in `data/knockback/knockback.json`).

First skill: Burning Ground, cast 0.7 s, a spot of radius 2.5, harm 4 every
0.5 s for 4 s (32), wait 10 s (value 3.2/s, area).

| Level | Skill (id) | Key line | Shape and size | Harm / effect | Wait | Value | Clip | VFX | New code |
|---|---|---|---|---|---|---|---|---|---|
| 2 | **Fire Ring** (`fire_ring`) survival **Built (S2), its push (S3)** | "A ring of fire pushes enemies away from you!" | Circle round the body, radius 3.5 | Harm 8, then a burn of 2 harm every 0.5 s, 3 times. Every enemy hit is knocked 2 blocks out | 10 s | 1.4/s + push | `staff-ring` (#478, 446 ms) | `burning_ground` emitters on the ring's edge, ground flash | `self`, `around`, `knock_blocks`, `burn` on a melee hit |
| 4 | **Flame Line** (`flame_line`) **Built (S2)** | "Draw a line of fire on the ground!" | A strip from the body, 10 long × 2 wide, the way the camera looks | Harm 3 every 0.5 s for 3 s (18) to enemies on it | 8 s | 2.3/s, a line | `staff-line` (#478, 446 ms) | `burning_ground` emitters along the strip | `strip` spot |
| 6 | **Fireball** (`fireball`) **Built (S4)** | "A big ball of fire that bursts where it lands!" | A shot of width 1.5, range 20, speed 30. It bursts on the first enemy, a wall or its range end: a circle of radius 3 there | Harm 20 to every enemy in the burst, then a burn of 2, 3 times | 9 s | 2.9/s, area | `staff-fireball` (#478, 446 ms) | `fire_bolt` at size ×2, ground flash, a new `fireball_burst` | `burst` |
| 8 | **Meteor** (`meteor`) **Built (S2)** | "Call down a falling star of fire!" | Cast (bar 0.7 s), a spot of radius 4 at the reticule within 20 blocks. Its gold circle shows through the cast, so friends see where it falls | Harm 35 (40 before #606) when it lands, then 3 every 0.5 s for 3 s (18) | 18 s | 2.9/s, area | `staff-meteor` (#478, 700 ms) | New `meteor`: a streak from the sky, then slam's debris and crack ring, then `burning_ground` | `first_harm` |

### Ember Censer: mostly heals, and hinders

Signature: Ring of Embers, a spot of radius 3 that heals 4 every 0.5 s for
5 s (40), wait 12 s (value 3.3/s, heal).

| Level | Skill (id) | Key line | Shape and size | Heal / effect | Wait | Value | Clip | VFX | New code |
|---|---|---|---|---|---|---|---|---|---|
| 2 | **Warm Glow** (`warm_glow`) survival **Built (S2)** | "Stand in the warm glow to heal!" | Self: a spot of radius 2 at the keeper's feet (friends next to them heal too) | Heal 5 every 0.5 s for 3 s (30) | 14 s | 2.1/s, heal | `censer-hug` (#478, 446 ms) | `ring_of_embers`, smaller | `at_self` |
| 4 | **Ember Shield** (`ember_shield`) **Built (S3)** | "Wrap your friends in a shield of embers!" | A spot of radius 3 at the reticule within 12 blocks; acts once (`seconds` 0.5, `every_seconds` 0.5: one tick, 0.5 s after it lands) | Each friend inside (the user too) gets a ward that takes the next 25 harm, for 6 s | 16 s | 1.6/s, ward | `censer-spin` (#478, 446 ms) | New `ember_ward`: a warm shell round each warded keeper; it cracks when used up | `ward` |
| 6 | **Drowsy Smoke** (`drowsy_smoke`) **Built (S3)** | "A sleepy cloud that slows enemies down!" | A spot of radius 3.5 at the reticule within 14 blocks, 5 s | Enemies inside walk at 50%, and take 2 harm every 0.5 s (20) | 12 s | 1.7/s + slow | `censer-blow` (#478, 330 ms) | New `drowsy_smoke`: slow grey-violet puffs | `slow` spot |
| 8 | **Rekindle** (`rekindle`) **Built (S4)** | "Heal everyone in the circle, and help fallen friends up!" | Cast (bar 0.45 s), a spot of radius 4 within 12 blocks; acts once (`seconds` 0.5, `every_seconds` 0.5) | Heal 35 to each friend inside; every downed friend inside gets up at once, as if helped up (`delveUp`), then is healed | 40 s | 0.9/s + revive | `censer-set` (#478, 446 ms) | A big `ring_of_embers` burst and rising sparks, new `rekindle` | `revive` |

### Why these, for a six-year-old

- Each name says what happens: a shield goes up, an arrow pierces, a ball
  of fire bursts. No status words (stun, taunt, aggro) on screen.
- Every skill shows its shape before it lands (gold), and heals and wards
  are sky blue with a plus, as the rules say.
- The survival skills come first, at level 2, so a fresh keeper gets a
  real tool within the first hour (about 250 weapon XP, progress.json:5).
- The level-8 skills are the "wow" ones: Shield Charge, Snare Arrow,
  Meteor and Rekindle.

## New primitives

Built in S2 (#382): `self`, `around`, `burn` after an around hit,
`at_self`, `strip`, `first_harm`, `count` and `spread_deg`. How they are
written and played:

- `self: true` on a skill: its key uses it at once (the game never aims
  it). It needs `around` or a spot `at_self`, and is not cast and has no
  shot. A spot `at_self` is always a self skill's.
- `around: {"radius_blocks": r}` on a self skill, with its `harm` and an
  optional `burn` beside it (not in a shot or a spot): every enemy inside
  the circle round the body at the clip's hit takes the harm, then the
  burn. The games show the circle in gold for 0.35 s from the hit, with
  the skill's own effect on it (S5: `spin_slash`, `shield_bang`,
  `fire_ring`).
- A spot `at_self` or a `strip` has no `range_blocks`; a strip has no
  `radius_blocks`. Both are put at the user's feet as the spot lands
  (where they stand then), and a strip runs the way the blow faces. The
  server tells a strip as a `Spot` with `Length`, `Width` and `Yaw`
  (protocol 16) and `Radius` 0; the games draw it as a gold rectangle,
  with Flame Line's own flames (`flame_line`, S5) as circles along it. The aimed
  strip shows from the feet the way the camera looks.
- `first_harm` hurts the enemies inside once as the spot lands, before
  its first tick. A spot of `first_harm` alone (no `harm`) acts on
  enemies too.
- `count` (1 to 5) and `spread_deg` (4 to 30, only with a count of 2 or
  more): the middle shot flies to the place under the reticule and leans with
  the assist; the others fly `spread_deg` apart in one flat sheet, up or
  down as steeply as the middle one, and do not lean. Each is its own
  `Shot` to the games.

Built in S3 (#401): `guard`, `taunt_s`, `knock_blocks` from data, a
shot's `pin_s`, a spot's `slow` and `ward`. How they are written and
played:

- `guard: {"seconds", "share", "arc_deg"}` on a self skill with no
  `around`, shot or spot, and `harm` 0 (Raise Shield): at the clip's hit
  the shield goes up for `seconds`. A creature's hit on the keeper from
  within `arc_deg` of the way their body faces (from where the creature
  stands) takes `share` of its harm after armour, at least 1. Its own
  game slows the walk to the attack share while it is up. A dodge roll,
  putting the weapon away and going down lower it at once; the game
  tells the server of a roll while the shield is up. The server tells
  every game `Guarded{Who, From, Until}` (protocol 18), and a lowered
  shield again with `Until` the moment it went down; the games draw a
  gold half-circle of 2 blocks in front of the keeper while it is up,
  with `shield_raise` (S5): a glint on the shield and gold motes on the
  arc.
- `taunt_s` on an around skill (Shield Bang): each creature the hit
  reaches and does not beat picks the user as its target for that long,
  whoever is nearer; the end boss aims its attacks at them too
  (`bossAim`). It ends when the user goes down or leaves the run, and
  does not come back if they get up before its time.
- `knock_blocks` on an around skill (Fire Ring) or a melee blow pushes
  each creature the hit reaches and does not beat that far away from the
  user (`Server.knock`), less what the creature resists. Bosses and rooted
  creatures stand. It goes past other bodies and stops at the first wall or edge
  ([Pushes and poise](architecture.md#pushes-and-poise-639)). Shield
  Charge pushes. Shield Slam and the Sword & Shield combo do not.
- `pin_s` on a shot (Snare Arrow): the creature it hits and does not beat
  cannot walk for that long; a rooted creature or a boss walks at half
  speed (`combat.PinBoss`). It still attacks. The server tells every
  game `Pinned{Thing, Until}` (protocol 21, S5), and a keeper who arrives
  while it holds; the games draw `snare`'s green vines round its feet
  until then, or until it is beaten. A later pin tells its new end.
- `slow` on a spot (Drowsy Smoke): creatures inside walk at that share
  of their speed from its landing to its end. A spot may slow and harm
  nothing (it then acts on enemies only). When a pin, a sticky patch and
  a smoke hold a creature at once, the slowest wins; they do not
  multiply.
- `ward: {"absorb", "seconds"}` on a spot (Ember Shield): at each tick
  every friend inside (the user too) who is not down gets a ward that
  takes the next `absorb` harm within `seconds`, after their armour and
  raised shield. A new ward keeps the larger of what is left and its
  own absorb, with its own time; a hit from before it was given is not
  taken. Going down, leaving a run or starting a new one ends it, and a
  raised shield too. A keeper who arrives in the world is told of the
  shields and wards still up. The server tells
  every game `Warded{Who, By, Left, Until}` (protocol 18) as it is given
  and each time it takes harm (`Left` 0: used up); a hit it takes whole
  sends no `PlayerHurt`. The games draw a small sky-blue circle at the
  keeper's feet while it holds, with `ember_ward`'s shell of sky motes
  round the keeper (S5), and the player's own as "+n" in sky blue after
  their health.

Built in S4 (#402): `move`, a shot's `burst` and a spot's `revive`. How
they are written and played:

- `move: {"blocks", "seconds", "back"}` on a skill with no shot, spot,
  around or guard, and not cast. The body moves `blocks` at an even
  speed over `seconds` from the blow's start, the way the blow faces
  (or the other way, `back`), through `physics.Input.Push` in the fixed
  ticks (`combat.MoveStep`), so it stops at walls and at a drop of more
  than `step.max_drop_blocks` as a blow's forward step does, the same
  in every game. The game moves the body; the server takes the
  positions it is told, as for walking.
  - A dash forward (Shield Charge) is aimed, has harm and a clip with a
    width. At the clip's hit the server hurts every enemy in the strip
    from where the body started, along the way the blow faced, as long
    as the dash up to the first solid block and as wide as the clip
    (`Server.charge`), and pushes those not beaten by `knock_blocks`.
    The aimed shape is that strip.
  - A dash back (Leap Back) is a self skill with no harm. Its key frees
    the body as a dodge roll does: a draw not let go shoots nothing, and
    a blow whose hit has not landed is given up (no wait, a `Roll` to
    the server); in the late-recovery window the blow just ends. The
    spec's 1-block hop is S5's clip (`bow-leap`): the body stays on the
    ground for the physics, so the move needs no new physics.
- `burst: {"radius_blocks"}` on a shot with no `pierce` and one ball
  (Fireball): the ball bursts on its first enemy, a solid block or its
  range's end. Every enemy within the circle there takes the skill's
  harm, then the shot's burn (`Server.burst`); the ball hits nothing
  else. The server tells the games the circle as a `Spot` with `Patch`
  for 0.35 s (no protocol change), drawn gold with `fireball_burst` (S5).
- `revive: true` on a spot on friends (Rekindle): at each tick every
  downed keeper inside in a dungeon run gets up at once where they
  knelt, as when a friend helps them up (`delveUp`: the revive health
  and safe time), then takes the spot's heal. A keeper down in Sparring
  gets up by themselves on the ring's edge, so Rekindle leaves them.

All in the weapon's file `data/weapons/<id>.json` and checked by the reader in
`internal/combat/families.go`; the server does them in
`internal/server/weapons.go`. Each is small; most reuse code named above.

| Field | Where | Meaning | Checks | Code it reuses |
|---|---|---|---|---|
| `id` | skill | Snake-case id, unique in the weapon. Mastery `skill` names in progress.json use it already (`shield_slam`, `rain_of_arrows`) | `[a-z_]{3,32}` | — |
| `level` | skill | Weapon level that unlocks it: 1 for the signature, then 2, 4, 6, 8 | The first skill at 1, then levels from 2 to 10 in order, one skill a level; every later level is one of `skill_levels` (`combat.CheckLevels`: `playground -validate` against the folder's progress.json, and a test on the built-in data). The built-in weapons have all five (S4). A data folder's weapon may have fewer: a skill level with no skill says "Coming soon!" | `Tuning.SkillLevels` |
| `self` | skill | No aim: the key fires it at once (no gold outline to place) | Not with `spot` unless `at_self`; not with `shot` | `Fighter.UseSkill` |
| `around` | skill | `{"radius_blocks": r}`: a circle round the body, hit once at the clip's hit | r 1.5 to 8 | `combat.Area` Circle (`internal/combat/area.go`), `Server.hurt` |
| `taunt_s` | skill | Creatures hit pick the user as their target for this long | 0.5 to 10 | The brain's target choice (`internal/server/brain.go:15`) |
| `knock_blocks` | skill | Creatures hit are pushed this far away from the user | 0.5 to 4 | `Server.knock` (`internal/server/knockback.go`), less what the creature resists; `Skill.Knock` |
| `move` | skill | `{"blocks": d, "seconds": t, "back": bool}`: the body moves d blocks forward (or back) over t seconds, with the step's wall and drop rules. With a skill shape, the shape is a rectangle along the path | d 2 to 10, t 0.2 to 0.6 | `combat.MoveStep` (`internal/combat/step.go`) in physics ticks, so it stays deterministic. Not with a shot, spot, around, guard or cast; forward: aimed, harm, a clip with a width; back: self, no harm |
| `guard` | skill | `{"seconds": s, "share": f, "arc_deg": a}`: hits from within a° of the facing take f of their harm | s 0.5 to 5, f 0 to 0.9, a 60 to 180 | `Server.harm` (`spar.go:512`) |
| `count`, `spread_deg` | shot | Fires `count` shots in a fan `spread_deg` apart | count 1 to 5, spread 4 to 30 | `Server.fire` (`weapons.go:132`) once each |
| `burst` | shot | `{"radius_blocks": r}`: on its first hit, a wall or its range end, every enemy within r takes the skill's harm (and its burn); the shot itself hits nothing else | r 1.5 to 6; no `pierce`, no `count` | `combat.Area` Circle, `Server.hurt`, `Server.burst` |
| `pin_s` | shot | The enemy hit cannot walk for this long (a rooted creature or a boss: walks at 50%) | 0.5 to 4 | `Server.slowAt` (`weapons.go:474`) gains a per-creature pin |
| `burn` | skill with `around` | A burn after a melee or around hit, as a shot's | as shot burn | `tickBurns` (`weapons.go:542`) |
| `at_self` | spot | The spot is put at the user's feet, not at the reticule (it does not follow them) | not with `range_blocks` | `Server.place` (`weapons.go:161`) |
| `strip` | spot | `{"length_blocks": l, "width_blocks": w}` instead of `radius_blocks`: a rectangle from the body the way the camera looks | l 2 to 16, w 1 to 4 | `combat.Area` Strip |
| `first_harm` | spot | Harm once, as the spot lands, before its ticks | 1 to 1000 | `spotTick` |
| `slow` | spot | Enemies inside walk at this share of their speed | 0.2 to 0.9 | `Server.slowAt` |
| `ward` | spot (friends) | `{"absorb": n, "seconds": s}`: each friend inside gets a ward that takes the next n harm within s | n 1 to 200, s 1 to 15 | `Server.harm` takes from the ward first |
| `revive` | spot (friends) | Downed friends inside get up at once, then take the heal | bool | `Server.rekindle` → `getUp` → `delveUp` (`downed.go`) |

A spot that acts once has `seconds` equal to `every_seconds` (one tick);
the reader's timing checks stay as they are.

Rule 9 in the reader (`families.go`, built in S3; `revive` in S4):
a spot either acts on enemies (`harm`, `first_harm` or `slow`) or on
friends (`heal`, `ward` or `revive`), never both. A spot on friends is
told to the games with `Heal` set, so it is drawn sky blue with a plus.

### Herb Satchel: heals, and kindly gets in the way

**Built (#468).** The fifth weapon type, from the quest The Very Polite Weeds
(`data/quests/polite_weeds.json`). The numbers are those of
[its storyboard](storyboards/herb-satchel.md) and of `data/weapons/herb_satchel.json`: Seed Toss,
Tea Time, Quick Sip (2), Stinky Cloud (4), Vine Hug (6), Big Bloom (8), eight
Twists and the mastery The Whole Garden. By the numbers, with all five skills
used as soon as each is ready, on one friend and one enemy, it mends 8.3 a
second against the Ember Censer's 6.4, and its skills harm 3.3 against 1.7.
It holds enemies; it has no ward, no slowing and, before its mastery, helps
nobody up, which the Censer does. `TestTheSatchelBesideTheCenser` holds it to
that, and [Balance](balance.md) compares all sixteen in play. Whether it plays that way is for the playtest.

It is a set of files with its name, as every later weapon
([How to build a weapon](weapons.md)). What it needed is for any weapon to use
(`weapon_herb_satchel.go` in `internal/combat` and `internal/server`):

| Part | Field | What it does |
|---|---|---|
| Mending as you walk | a self skill's `sip`: `{"heal", "every_seconds", "seconds"}` | Mends the user, wherever they go. `share_blocks` mends the most hurt friend that near too. `hiccups` (`count`, `every_seconds`, `radius_blocks`, `knock_blocks`) push enemies back |
| Holding on the ground | a spot's `pin_s` | Holds each enemy inside once; a boss walks at half speed. `gather_blocks` first pulls those that near to the middle |
| A smell that clings | a spot's `clings`: `{"seconds", "reach_blocks"}` | Enemies that leave carry its harm on, and pass it on once |
| Cups | a healing spot's `cups`: `{"count", "heal", "seconds"}` | A friend who walks up to one takes it, and drinks it by itself when hurt |
| A gate | a `raise`'s `friends_pass` | Keepers walk through the solid thing; creatures do not |

## Shared parts (#480)

**Built, and in use by the Twists ("Twists" below).** Each new kind of skill of the
[combat storyboards](storyboards/README.md) is built once, for the Twists
(#481, #482) and the new weapons (#469). Each is an optional field of a
weapon's file. `internal/combat/parts.go`
holds the types and the checks on load, and `internal/server/parts*.go`
does them. The tests write each one as a data file would
(`parts_test.go` in both).

| Part | Field | What it does |
|---|---|---|
| A spot that moves | a spot's `follow`: `{"who": "user"}`, or `"enemy"` or `"way"` with `blocks_s` (0.5 to 6) | It stays round its user (an `at_self` spot; where they go down, it rests), drifts after the nearest enemy, or crawls the way the blow faced until a solid block |
| A spot that pushes | a spot's `push_blocks` (0.5 to 4) | Each tick pushes the enemies inside away from its middle (Hoop) |
| Something at a spot's end | a spot's `end`: `{"harm"` or `"heal", "radius_blocks", "knock_blocks", "wave"}` | Once, as its time is over. No `radius_blocks` is the spot's own ground. Downpour is a spot of one second with only an end |
| A shape that travels | a skill's `wave`: `{"length_blocks", "width_blocks", "aside"}` for a strip (aimed) or `{"from_blocks", "to_blocks"}` for a ring (self), with `blocks_s` and `thick_blocks` | Hits each enemy once as it passes. A strip stops at the first solid block. `knock_blocks` pushes along the way, or with `aside` out to the sides |
| A shot that hops | a shot's `hops`: `{"count", "reach_blocks"}` | On to the nearest enemy it has not hit, with no solid block between |
| A shot that returns | a shot's `returns` | From where it stops it flies to where its user is now, through everything, and hits each enemy on the way once more |
| A shot that sticks | a shot's `sticks`: `{"seconds", "most"}`, and a self skill's `recall`: `{"speed_blocks_s", "width_blocks", "most_hits"}` | It leaves a mark in the creature or the ground; the recall flies every mark home, one enemy hit at most `most_hits` times |
| A shot that mends | a shot's `mend`, with `harm` 0 | Heals the first hurt friend it meets, leaning toward them; enemies and whole friends let it pass |
| Pull, toss | a skill's `pull_to_blocks` (1 to 4) and `toss_blocks` (0.5 to 5) | On a blow or an around hit; a toss on a `wave` or a `raise` too. In the air a creature does nothing, and it loses the attack it was winding up |
| A move that goes up | a move's `up_blocks` (1 to 5) | The body leaves the ground (`physics.Input.Hop`, `combat.Step.Hop`), with the way ahead or straight up (`blocks` 0). It may go with `around` |
| A short-lived solid thing | a skill's `raise`: a wall (`width_blocks`, `depth_blocks`) or a pillar (`radius_blocks`), at `range_blocks` or `ahead_blocks`, with `height_blocks`, `seconds` and `shots` (`"enemy"`, `"all"` or none) | Creatures go along it, not through it. One of 1.5 blocks or taller is cover from their blows. It is never a block, so it is never saved |
| Thrown shots met | `{"does": "stop"`, `"turn"` or `"catch"}` as `shots` on a guard or a spot, or as a skill's `parry` with `arc_deg`, `radius_blocks` and `seconds` | A turned shot flies at its thrower for `harm`. A caught one becomes a `ward` for the nearest friend, or is kept (at most `most`) and thrown by the user's next basic shot |
| A triangle | a skill's `stars`: `{"range_blocks", "apart_blocks", "seconds", "delay_s"}` | Each press puts a star down; the third closes the shape, and `delay_s` later all inside take the harm. The wait starts at the third |
| Wander, sleep, no throwing | a spot's `wander_s`, `sleep`: `{"drowsy_s", "slow", "seconds"}` and `no_throw` | One spot makes each creature wander, or sleep, once. A hit wakes a sleeper, and so does a keeper who walks into it |
| Hidden | a spot's `hide_s` | No creature picks a keeper inside as its target, until so long after they leave |
| A speed boost | `haste`: `{"share", "seconds"}` on a spot or an around skill | Friends inside run faster. The fastest haste holds; they do not add up |
| A burst that splits | a bursting shot's `split`: `{"count", "harm", "reach_blocks"}` | Little balls fly slowly from the burst, each to the nearest enemy that no other one goes to; the one the big ball hit comes last. One with no enemy flies 3 blocks and harms nothing |
| A ball that rolls on | a bursting shot's `rolls`: `{"blocks", "blocks_s", "from_blocks", "to_blocks"}` | Where it lands it rolls on and grows. It hits each enemy once and carries it along (not a steady one), and bursts at the end or at a wall |
| Small spots after | a still circle's `after`: `{"count", "harm", "out_blocks", "radius_blocks", "delay_s", "every_seconds"}` | They land round it one after the other, each shown on the ground until it lands |
| A burst at a strip's end | a strip's `end` with `at_far_end` and `radius_blocks` | It goes off at the far end, or at the first solid block |
| A glow that goes with a friend | a healing spot's `glow`: `{"heal", "seconds", "every_seconds", "reach_blocks"}` | With a reach: as the spot ends it goes to the most hurt friend that near, or to its user. With none: everybody in the spot gets one. A second one of the same skill takes the place of the first |
| An ember to pick up | a healing spot's `leaves`: `{"heal", "seconds", "reach_blocks"}` | It lies where the spot was. The first keeper who misses half of its heal or more and comes that near takes it; its own user only once they have stepped away. A keeper has one at most |
| A ward that pops, or soaks in | a ward's `pop`: `{"knock_blocks", "radius_blocks"}`, and `mends_share` (0.1 to 1) | As it is used up it pushes enemies away and harms none; as its time ends, that share of what is left heals its wearer |

Rules that hold for all of them:

- **One spot never both heals and harms** (rule 9), its end counted too,
  and a shot that mends harms nothing. `haste`, `hide_s` and `shots`
  neither heal nor harm, so they go with either: Frost Path speeds
  friends up on the ice that trips enemies, and is drawn as harm is, not
  in sky blue.
- A rooted creature and the end boss are not moved, tossed, muddled or
  put to sleep. A Lullaby slows them while it lasts.
- A shot an enemy has thrown is the seed of an attack with a `Lob`. It is
  followed along the ground from its thrower to its circle. What meets it
  ends that circle, and `Cancelled` when it was the attack's last.
- The keeper's levels and gear change the harm, heals and wards in these
  fields as in the others (`combat.Levelled`, `combat.Stronger`).
- Nothing here is random, and nothing is saved.

### What a game is told and shows

**Built (protocol 29).** The server decides all of the above and tells it
(`internal/server/parts_told.go`). The game keeps it and lets the body act
on it (`cmd/emberkeep/parts.go`) and draws it plainly
(`cmd/emberkeep/partsdraw.go`): gold and cream for friends, sky blue for
what mends. A Twist or a weapon draws its own look over it. The shapes on
the ground write no depth, so a creature's telegraph always lies on top.

| Part | Message | What the game shows and does |
|---|---|---|
| A spot that moves | `Spot.Follow` (its user), `Spot.Vel` (its way), `SpotMoved` (each 0.1 s after an enemy, and where it rests), `SpotEnded` | The spot goes along. One round a user who goes down stays where it is |
| A wave | a `Strip` or `Ring` `Spot` with `Thick`: it runs evenly over its ground from `From` to `Until` | The whole ground faint, its front a bright band with a cream crest |
| A shot that hops, returns or sticks | `ShotTurned` with the shot's own ID | The same shot flies on; it flies to its keeper wherever they are; a gold spike stays in the creature or the ground |
| A shot that mends | `Shot.Mends` | A sky-blue ball with a plus |
| A raised solid thing | `Laid` (`Size`: wide, high, deep), `LaidGone` | Cream stones with a gold rim that rise in 0.25 s and blink for the last 0.8 s. The body stops at it, steps up on a low one, stands on it, and is carried up by one that rises under it (`physics.Input.Solids`) |
| A move that goes up | `Blow`, as before | The body goes up (`physics.Input.Hop`) |
| Stars and their triangle | a circle for each star; a `Triangle` `Spot` while it charges, and one as it strikes; `SpotEnded` for the stars | The stars, and the triangle that fills. While the third is aimed, the triangle it will make |
| A parry | a `Sector` `Spot` with `Patch` that follows its keeper | A see-through curtain of light, no ground that harms |
| A thrown shot stopped | `LobStopped`, with the `Ground` it was thrown at | Its seed and its circle go, the others stay; a cream puff, or a gold one when it is turned back |
| Shots kept | `Status` `StatusKeeps`, `Amount` how many | Gold sparks round the keeper; "Caught 2" by the player's health |
| Haste | `Status` `StatusHaste`, `Amount` how many times as fast | Gold arrowheads at the heels; "Fast 3" by the health. The player's own walk is faster (`physics.Input.Haste`) to the same moment as on the server |
| Slow, of a keeper (#578: the Keep Phantom's chill) | `Status` `StatusSlow`, `Amount` the share of their speed they keep | Icy smoke round the feet; "Slow 2" by the health. The player's own walk is slower (`physics.Input.AttackShare`) to the same moment as on the server |
| Hidden | `Status` `StatusHidden` | Cream smoke round the keeper; "Hidden 2" by the health |
| Wander, drowsy, asleep | `Status` of a creature | A curl, one z, or three over its head |

A keeper who arrives is told all that stands: spots and waves, raised
things, shots in flight and stuck, and the states of keepers and
creatures. A keeper who leaves takes their own parts with them.

`-screenshot … -fight -grounds -hour 12 -skill-fx` with
`parts-raised`, `parts-waves`, `parts-ground`, `parts-states`,
`parts-stagger`, `parts-alert`, `parts-shots` or `parts-danger` takes a picture of each.

**Still open:**

- `Shoved` is not told: a pulled or tossed creature moves to its new place
  as it always did, and a toss does not show its height.
- That a creature cannot throw (`no_throw`) is not told; only the spot
  that does it shows.
- `Laid` does not say which shots a raised thing stops.
- `Twist` on `Spot`, `Shot` and `Laid` says which Twist the skill has
  (`Skill.Twist`, #477), and nearly all have a look of their own:
  `cmd/emberkeep/steeldraw.go` draws the Sword & Shield's and the Bow's
  (#481), `cmd/emberkeep/twistlook_ember.go` the Fire Staff's and the Ember
  Censer's (#482). `Warded` does not say it, so a shield that will pop looks
  like any other until it does. A thrown shot that a keeper turns back or
  sends on says none.

## Twists (#477)

A weapon's file may have `twists`, one pair for each of
`twist_levels` in progress.json, and then has `masteries` too, 1 to 6
(`internal/combat/twists.go`).

| Field | What it is |
|---|---|
| `id` | Snake-case id, unique in the weapon. The choice screen's picture has its name |
| `skill` | The id of the skill it changes. The two of a pair change the same skill, two pairs never do, and the skill comes at a lower level than its Twist |
| `name`, `line` | On-screen words: at most 24 letters, and one short sentence of at most 60 |
| `change` | The fields of the skill that change, written as in the skill. An object is changed field by field; `null` takes a field away (inside the `change` of a second press, `again`, it takes it away from that press); anything else takes the old value's place. `id`, `level`, `name` and `note` stay. None: not built yet, shown as "Coming soon!" |
| `with` | Only on a mastery: by a Twist's id, the change in place of `change` for a skill that has that Twist |

```json
{"id": "fan_of_five", "skill": "triple_shot", "name": "Fan of Five",
 "line": "Five arrows at once, spread out wide!",
 "change": {"harm": 8, "shot": {"count": 5, "spread_deg": 14}}}
```

- **Checked on load:** every skill the Twists and masteries can make is made
  as the file is read, a mastery over each Twist of its skill too, and each is
  held to all the rules of a skill. A change that changes nothing is refused.
- **To build a Twist**, give it a `change`. No code is needed where the shared
  parts do what it says.
- **Built so far:** all of them: every Twist and mastery of the Sword & Shield
  and the Bow (#481), of the Fire Staff and the Ember Censer (#482), and of
  the Herb Satchel (#468).
- **To hear one**, it must be in a list of `cmd/emberkeep/audio_twists.go`: a
  test asks for every Twist and mastery ([Sound](audio.md#twists-and-shared-parts)).

### Sword & Shield and Bow (#481)

The numbers are for a level 1 keeper with no gear; levels and gear raise
harm as for any skill.

| Level | Twist | What the skill does with it | How a friend knows it |
|---|---|---|---|
| 3 | Aftershock | Shield Slam, and 0.5 s later a second slam past its end: 3 × 3 blocks, 12 harm. It stays where the first was slammed | A plate of light stands past the slam, tips over and falls flat |
| 3 | Low Wall | Shield Slam leaves a wall 5 wide, 1 deep and 1 high at its far end for 3 s. Enemies go round it and are pushed to its far side. It is no cover | A low wall of cream stones |
| 5 | Umbrella | Raise Shield for 3 s, and the two nearest friends within 3 blocks behind take no more of a hit from its front than its keeper would | A roof of plates from before the keeper to behind them |
| 5 | Boing | Raise Shield, and thrown shots fly back for 12 harm | Two plates with a spring between them |
| 7 | Come Here | Shield Bang pulls enemies to 3 blocks | Squares and arrowheads slide in |
| 7 | Hurrah | Shield Bang makes friends in its circle run 1.4 times as fast for 6 s | Squares hop up from the ground |
| 9 | Spinning Top | Spin Slash turns three times, 0.3 s apart, 3.5 blocks round wherever its keeper is, 10 harm each. They walk at full speed. A dodge roll or putting the sword away stops the turns left; the wait stays | Three rings, narrow at the feet, that go along |
| 9 | Giant Swing | Spin Slash once, 6 blocks round, 24 harm | A sword of light as long as the reach goes round |
| 10 | **The Whole Keep** | Shield Slam is 8 × 5 blocks and 40 harm, and leaves three walls 1.5 high for 3 s, open towards the keeper. They are cover, and stop enemies' thrown shots. With Low Wall or Aftershock picked too, those go on with it: the walls are this one's, and the second slam lands past them | Castle walls with battlements |
| 3 | Following Cloud | Rain of Arrows goes after the nearest enemy, 2 blocks a second | A square cloud over the circle |
| 3 | Downpour | Rain of Arrows waits 1 s, and then takes 24 harm once | The arrows hang in the air, and drop together |
| 5 | Parting Gift | Leap Back leaves a parcel for 8 s. The first enemy within 1 block of it is held for 1.5 s | A parcel with a green ribbon |
| 5 | Eagle Hop | Leap Back goes 3 blocks up too, and the next arrow within 6 s is a full draw however short it was drawn | A pair of wings on the keeper's back |
| 7 | Boomerangs | Triple Shot's arrows fly home and hit each enemy on the way once more | Bent arrows that turn as they fly |
| 7 | Fan of Five | Triple Shot has five arrows, 14° apart, 8 harm each | Five arrows |
| 9 | Ricochet | Piercing Arrow goes on off the first wall or ground it meets, as off a mirror, leaning up to 25° to an enemy, for what is left of its range and at least 12 blocks. It may hit the same enemy again | A star where it turned, and a star at its head |
| 9 | Light Path | Piercing Arrow leaves a road 2 blocks wide under its flight for 4 s. Friends on it, and for 1 s after, run 1.3 times as fast | A road with arrowheads that run along it |
| 10 | **Encore!** | Rain of Arrows is 4 blocks round, and at its end every arrow hits once more for 12 harm | The arrows stand in the ground, and take off again |

The fields they use beside the shared parts (`internal/combat/steel.go`,
`internal/server/steel.go`):

| Field | What it does |
|---|---|
| `size`: `{"length_blocks", "width_blocks"}` on a blow | Its own rectangle in place of its clip's |
| `after`: `{"harm", "length_blocks", "width_blocks", "delay_s"}` on a blow | A second blow where the first ended |
| `edge`: `{"width_blocks", "depth_blocks", "height_blocks", "seconds", "sides_blocks", "shots"}` on a blow | A wall at the far end of its ground, told as `Laid`. `sides_blocks` puts one down each side too |
| `turns` and `every_s` on `around` | It hits so many times, round where its user is by then |
| `shelter`: `{"most", "radius_blocks"}` on `guard` | The nearest friends behind share the shield |
| `trap`: `{"pin_s", "radius_blocks", "seconds"}` on a `move` back | A parcel (`LaidTrap`) where it began; `LaidGone` says who touched it |
| `ready_s` on a `move` back | The next drawn shot is at its full draw |
| `bounces` on `shot` | It goes on off so many walls, told as `ShotTurned` with `ShotBounces` |
| `trail`: `{"width_blocks", "seconds", "haste"}` on `shot` | A road (a strip `Spot`) that speeds friends up |

**Neither pick is the right one.** `TestNeitherTwistOfAPairIsTheRightOne`
(`internal/server/steel_fight_test.go`) plays twelve fights of a minute with
each pick: two simple bots, one with the weapon and all its skills and one
beside it with a basic attack, against a crowd, throwers, a mix and one
Brambleback, all with their own minds. It adds the harm dealt and the harm
spared, and fails when the two picks of a pair are more than 10% apart. Now
the furthest apart are Giant Swing and Spinning Top, by about 6%. The test
also prints the same with no basic attacks, where a skill counts for more:
there Boomerangs is about 13% over Fan of Five and the other pairs are within
8%. Bots are not children: a playtest has the last word, above all on the
Twists that help friends run (Hurrah, Light Path), which bots make little of.

Each shape is drawn in `cmd/emberkeep/steeldraw.go`, over the skill's own
effect, and holds one pose with reduced motion. `-screenshot … -fight
-grounds -hour 12 -skill-fx twist-<id with dashes>` takes a picture,
for example `twist-the-whole-keep`.

### The Fire Staff and the Ember Censer (#482)

**Built, with their looks and their balance.** The numbers are at level 1,
as in their files.

| Skill | Twist | What it does | How to tell it |
|---|---|---|---|
| Burning Ground | Creeping Fire | Harm 8 a tick (4 without it); the circle crawls 1.5 blocks a second the way you faced | Arrowheads before it, small flames behind it |
| | Popcorn | Harm 3 a tick, then 10 at once as it ends | Corn that hops higher and higher, then a big pop |
| Fire Ring | Hoop | Worn for 4 s: harm 4 a tick, and pushes 2 blocks | A thick hoop with flames at the waist |
| | Rocket | The ring as it is, and you go 3 blocks up | A tall flame under the feet |
| Flame Line | Fire Curtain | The line as it is, and it stops what enemies throw, a boss too | A wall of fire 3 blocks tall |
| | Fuse | The line is 6 blocks long and burns nobody. After 0.8 s its end bursts: harm 26, radius 3 | A cord with a spark that runs to a circle, then a star |
| Fireball | Three Little Fires | The burst sends 3 little balls out, harm 3 each, within 7 blocks | Three small balls that part |
| | Snowball Effect | Harm 31. The ball rolls 8 blocks, grows from 1 to 3, and takes enemies with it | A ball with cream swirls, as tall as you |
| Meteor | **Star Family** | Five stars land 5 blocks out: harm 8, radius 1.5, the first after 0.6 s, then every 0.25 s | Five small stars that fall in a row |
| Ring of Embers | Walking Ring | It lands round you and goes with you | Lights that trot round its rim |
| | Late Bloom | Heals 2 a tick (4 without it), then 22 at once | Buds, then nine great flowers |
| Warm Glow | Pass It On | As it ends it goes to the most hurt friend within 8 blocks: 4 health, three times in 1.5 s | A ribbon that hops over, then a loop over their head |
| | Pocket Ember | Leaves an ember for 20 s that heals 14 | A light in a bowl with a plus over it |
| Ember Shield | Pop | Stops 40 (25 without it). Used up, it pushes enemies 3 blocks, radius 3 | A ring of cream puffs thrown out |
| | Keep Warm | Stops 18. At its end a fifth of what is left heals you | Sky rings that close in, and a plus that rises |
| Drowsy Smoke | Giggle Smoke | Each enemy wanders once, for 2 s | Laughing faces that bounce over it |
| | Pea Soup | No enemy inside can throw | Thick green fog higher than you |
| Rekindle | **Good Morning** | Radius 7 (4 without it). Everybody in it gets a sun for 5 s: 4 health a second | A sun that rises, and a small one over each friend |

**Balance.** Neither pick of a pair is more than a tenth better at the
weapon's job. `TestTwistPairsAreBalanced` (`internal/server/twistbalance_test.go`)
plays each skill on the real server in eight kinds of fight: one creature,
throwers, a crowd and a mix, with three keepers who stand or walk, each from
six starts of 45 seconds at weapon level 10. A pick is worth the harm it does
and the health the keepers have more than without the skill. A hurt keeper
steps over to an ember that lies near.

| Pair | Worth | Pair | Worth |
|---|---|---|---|
| Creeping Fire, Popcorn | 296, 316 | Walking Ring, Late Bloom | 363, 336 |
| Hoop, Rocket | 126, 125 | Pass It On, Pocket Ember | 164, 171 |
| Fire Curtain, Fuse | 230, 234 | Pop, Keep Warm | 134, 139 |
| Three Little Fires, Snowball Effect | 375, 405 | Giggle Smoke, Pea Soup | 247, 236 |

After a change to one of these numbers, or to a creature, run it with
`EMBERKEEP_TWIST_TABLE=1 go test ./internal/server -run TestTwistPairsAreBalanced -v`:
it prints each kind of fight too. Two things it does not measure: going up
with Rocket (its worth is the ring's alone), and how well a child aims.

To see one: `-screenshot … -fight -grounds -hour 12 -skill-fx twist-<id>`,
with dashes, for example `twist-late-bloom`.

## Mixes (#484)

Put your skill through a friend's (or your own) and something new comes of
it. The design is [Mixes](storyboards/mixes.md). All its twenty are
built: the ten of the four starter weapons (#484), and ten with the later
weapons (#469). Nothing in the game needs one.

`data/weapons/mixes/<id>.json` holds one each, with its `order` in the list (#469), and `internal/combat/mixes.go` reads
and checks them. A mix has an `id` (its Codex entry's too), a `name`, a
`line`, a `first` that lies on the ground (or a raised pillar or fence), a `second` that goes through it
(each a `weapon` and its `skills`; `basic` is the basic attack), and one
thing it does:

| Field | What the mix does | Uses the first up |
|---|---|---|
| `burn` | The shot leaves a small burn too, one at a time on a creature | No, and both are free to mix again |
| `mend` | Each shot with a hurt friend ahead turns: it harms no one and mends that friend | No, but the first mixes once |
| `follow` | What was left goes along with the shot | Yes |
| `burst` | What was left, in a wider circle; `toss_blocks` throws up, `more` adds a share (at most 0.25) as the second keeper's | Yes |
| `wave` | What was left travels out as a ring; `drowsy` slows whom it passes | Yes |
| `roll` | What was left rolls down its strip and `past_blocks` on | Yes |
| `ward_waits` | A ward given on it runs only from when its keeper leaves it, or it ends | No |
| `wider` with `within_s` | A dash so soon after the first is so many times as wide | The first leaves nothing |
| `longer` | A dash that starts on it, or reaches it, goes so many times as far (1.1 to 2, 16 blocks at the most) | No, and both are free to mix again |
| `kick` | The shot flies `farther` times as far (1.1 to 3), and throws who it hits up by `toss_blocks`, not back (Rocket Boot) | No, but the first mixes once |
| `roll` with `harm`, `knock_blocks`, `blocks_s`, `thick_blocks` | The first is a pillar. It falls and rolls `past_blocks` the way of the blow that hit it, and knocks who it meets aside. `harm` is the first keeper's, at most a quarter of the second skill's: a pillar has none of its own (Bowling) | Yes: the pillar goes |
| `grow` | A strip that travels is `times` as wide (1.1 to 2, 10 blocks at the most) from where it touches, takes the first `carries` it hits along, and sets them down at its end. Its harm is the same, and it never carries a boss or one with roots (The Giant Snowball) | No, but the first mixes once |
| `parade` with `more` | So many ghosts walk behind the drummer (2 to 6) while the called ghost stays, and it copies `more` of a cut (at most 0.25; The Ghost Parade) | No, but the first mixes once |
| `round` with `still_s` | The shot flies on, and one like it runs once round the ring's edge, `blocks_s` fast and `thick_blocks` wide. Each creature takes the shot's harm once, from either. `still_s` is how long the ring counts after it has faded (at most 5): a bell rings for a moment, and a mix is no timing test. Its ring hums on the ground meanwhile (Ding-a-Zap) | No, but the first mixes once |
| `cloud` | A small cloud follows the nearest enemy in `reach_blocks`, and `harm`s it `ticks` times, `every_seconds`: together at most a quarter of the second skill's harm. Who hid in the smoke stays hidden for as long as it would have lain. With nobody near, nothing happens and the smoke stays (Little Thundercloud) | Yes |
| `flower` | The first is a raised fence. It stays, and holds each enemy that bumps into it for `hold_s` (0.5 to 5), once each. Being held already does not count. It takes no more harm than the fence does (The Garden Fence) | No, but a fence flowers once |
| `lids` | A storm that begins on a teapot's ground sends out lids with a cup each: to the hurt friends in sight within `reach_blocks`, the most hurt first, at most `most`, and at `blocks_s`. A lid flies after its guest, touches nobody else and mends them for `mend`: at most a quarter of what the pot gives. The pot and the storm go on. With nobody hurt nothing happens, and the pot may mix another time (Room Service) | No, but the first mixes once |
| `tuck` | The first is a sleep, not the ground: each sleeper, or one that is drowsy on its way to it, that the vines reach gets a blanket. The vines' own harm does not wake it, nor do the first `touches` hits or bumps (1 to 3); then the blanket is gone. The sleep gets no longer. A boss never sleeps (Tucked In) | No, but one sleep is tucked in once |

The reader refuses a file in which a mix does two things, heals with a
skill that harms or the other way round (rule 9), adds more than a quarter,
is smaller than the ground it is given on, or has the same two skills as
another. **A weapon that is planned and not built** (progress's types) may
stand in the file: its mix is checked as far as it can be, and is part of
the game once its weapon is. A result none of these fields gives needs new
code.

The server decides (`internal/server/mixes.go`, `mixes_later.go` and `mixes_herb.go`):

- A skill meets a spot when its shape touches the spot's ground
  (`Area.Meets`) at the moment it hits; a shot, when it flies over it. A
  spot that was over by that moment does not mix; one that ends in the same
  Tick does.
- One spot mixes once and one cast mixes once, the oldest spot first. The
  `burn` mix counts for neither.
- Using a spot up gives what was left in it at once: the ticks to come and
  its end, to every enemy on its ground. The new shape gives the same, once,
  to the others it reaches. It is the first keeper's harm. An enemy that
  stands still takes the same with a mix as without.
- The second skill does all it does anyway, but for a shot that carries a
  mend.
- With a Twist or a mastery a skill is still that skill (a mix finds it by its
  id), in the shape the Twist gives it:
  - A cast is one, however often it hits. The turns of a Spinning Top, the
    second slam of an Aftershock, the balls of Three Little Fires, a Snowball
    that rolls and a Boomerang on its way home are all of it. Any of them may
    be the one that mixes, and only one does (but for `burn`).
  - The Whole Keep and Giant Swing meet what their own, larger ground touches.
    A Hoop meets what lies there as it lands, not what it is carried over.
  - A Fuse that is shoved along gives its burst to those on its line and to
    those in the circle of its end.
  - With `mend` one arrow of a fan always turns to a hurt friend ahead, a Fan
    of Five's too. It is drawn as no Twist's arrow then.
  - A ward that waits does what its Twist does when its time is over at last
    (Keep Warm). A glow that went to a keeper (Pass It On) keeps only that
    keeper's ward waiting.
  - A mix's shape has the mix's look, not the Twist's.

  `internal/server/mixes_twists_test.go` plays every mix with every Twist.

A game is told `Mixed` (which mix, by whom, with whose, where), `SpotEnded`
with `SpotUsed`, and a `Spot` or `Shot` whose `Mix` is the mix's id. A Shot
that goes on as a mix's comes again with the same ID. `CodexNote` comes the
first time to both keepers: only then does the name show
(the Codex's banner, [The Codex](codex.md)). The skills of a mix stand in
`data/codex/mixes/<id>.json` too, and a test of `internal/hints` holds the two
files together. No count is kept.

**The straw keepers** stand in the training grounds, one for each first
skill that lies or stands on the ground (`internal/server/straw.go`). F beside one
("Ask for Burning Ground") sends `Touch`, and it does its skill in front of
itself, as the asker's, so that one player can find every mix. It is seen as a
friend's skill is: its half of the mix's hint in the Codex gets its colour. An arrow
takes one for a hurt friend, and so does a lid with a cup. The Lullaby one rings its bell over the dummy, which nods. They stand aside in a Sparring run.

To see them: `-screenshot … -fight -grounds -hour 12 -skill-fx` with
`mix-` and the id with dashes (`mix-fire-whirl`), or `mix-straws`.

**In the effects language** ([Effects](#effects-s5-built)): a mix the player
had either half of shows in full. One of two friends is as faint as their
other effects and has fewer small pieces, and so has every mix with `-effects
low`. With reduced motion the pieces hold still where they are full. An
enemy's warning shows over all of it. At most two of friends' mixes are drawn
in full at once.

Each mix has [a sound of its own](audio.md#mixes-the-lantern-and-echoes).

**The three with the Herb Satchel** (The Garden Fence, Room Service and Tucked
In) are in `mixes_herb.go`, of combat, the server and the game. What each makes
ends when the keeper who made it falls, leaves or travels: the flowers fade,
the lids come down, the blanket slides off. The fence and the sleep are the
other keeper's, and stay for as long as theirs do.

The five of two later weapons (#469: Bowling to Ding-a-Zap, and Little
Thundercloud) are in `mixes_later.go`, of the server and of the game.

**Still open:** Warm Blanket shows only the flash that every mix has.

## The Old Keeper (#485)

The party's one great move, after
[its storyboard](storyboards/old-keeper.md). Code: `internal/server/lantern.go`
(the lantern and the key), `internal/server/giant.go` (his visit),
`cmd/emberkeep/giant.go`, `giantdraw.go` and `giantdemo.go`. Messages:
`HoldKey`; `Lantern`, `KeyHeld`, `OldKeeper`. His shield, circles and strips
are the shared parts' `Laid` and `Spot` with `Who` 0 and `Skill` 99.

**The lantern** belongs to a party in a dungeon run or in the Keep's wards,
or to one keeper there. Nothing in the game needs it.

| What fills it | How much |
|---|---|
| Help a friend up | 12%, once a minute for the same friend |
| A mix of two keepers' skills | 6%, half for each |
| Dodge just in time | 4% |
| Hits and mending | 1% a second for the party, 0.7% a second alone |

Each keeper fills at most 5% in 10 seconds besides helping up, or 9% when
alone. It never drains in a run, and it is kept for 60 seconds after a keeper
leaves. In a test, hits alone fill it in 143 s for one keeper and about 100 s
for two or four. The server tells how full it is and never who filled it.
A mix (#484) of two keepers fills it through `s.lanternMixed(a, b)`; a mix with
your own skill does not. A skill with a Twist counts as the skill does: its hits
and its mending fill the flow, and three turns through a friend's fires are one
mix.

**The key.** Hold `G` for 1 s when it is full. Friends have 8 s to hold too;
he comes when all do, or when the time ends. A fallen friend and one whose
connection is lost count as holding. A friend may still join while he is
here. If the fight ends before he comes, the lantern stays full; if a boss is
beaten first, he nods at the feast.

**With a party** the great move is one blow of 200 for each keeper who built
him, in a circle of radius 8, and what it hits glows for 5 s and takes double
harm. Shots and enemies stop at his shield, and nothing harms a keeper in his
light (radius 6, 6 s), which mends 15 each half second and stands the fallen
up. **Alone**, the part of the weapon in hand does its own move from the
storyboard's table.

Where this differs from the storyboard:

- He stands beside the party, 9 blocks to the side and at least 4 from every
  keeper, so that he does not hide the fight.
- Under a low ceiling only his arms, shield and lantern come (`Low`).
- He is with one party at a time in one place (the land, or one dungeon run).
  A second party there keeps its full lantern until he is free.
- 200 for each builder is still a first guess. No balance test has set it.
- Not built: spoken lines. He has [sounds](audio.md#mixes-the-lantern-and-echoes).

**In lesson 5** (Better Together) it is he who comes, with the same lantern
and the same key (`internal/server/quest_lantern.go`). Each of the four jobs
lights one pane, and the step `lantern` ([`calls`](quests.md)) is done by holding
`G` beside it. He takes no aim there: he waits until everybody has talked to
him, and then goes home.

**His light** is never as faint as a friend's: he is everyone's. With reduced
motion his rings show at once how far they reach, and his motes go straight
to the hats. `-effects low` has half of the small flames.

## The weapons' files

**Built (S1); a file for each weapon since #469.** How to build a new weapon is in
[How to build a weapon](weapons.md), with the shapes that came with #469.

- `data/weapons/<id>.json` is `{"$schema_version": 3, "note", "weapon": {…}}`.
  The file has its weapon's id for a name, and a weapon is built when its file is
  there (`progress.Type.Built`). No id of a skill, a Twist or a mastery is in
  two of them (`combat.CheckIDs`). What follows is how version 2 came to be,
  when all four were one file.

- The Sword & Shield's `basic` stays out of the file (the reader refuses one): the
  Swing, the combo and the finisher stay in code and in
  `data/movement/fluidity.json`, as today. Its name, family tag and
  length are in the file, as the other weapons'.
- `"skill": {…}` becomes `"skills": [{…}, …]`: one to five skills, the
  signature first, each with `id` and `level`. A basic attack has
  neither.
- Shield Slam moves into the file with today's numbers (clip `slam`,
  harm 25, wait 6, the 6 × 3 rectangle from the clip). The clip list in
  `families.go` gains `slam` and `block` (S1); `spin`, `shield-bang`,
  `shield-charge` and `bow-leap` joined it in S5, and the four skills
  name them in the file. The other new skills keep the clip of their
  family the table gives (Raise Shield `block`, Triple Shot `bow-shot`,
  and so on). Since #478 the Bow's three later shots have clips of their
  own, `bow-triple`, `bow-pierce` and `bow-snare`, with the same timing.

An example, the Bow's level-8 skill:

```json
{
  "id": "snare_arrow",
  "level": 8,
  "name": "Snare Arrow",
  "note": "An arrow that stops an enemy in its tracks!",
  "clip": "bow-shot",
  "harm": 10,
  "wait_s": 12,
  "shot": {"speed_blocks_s": 30, "range_blocks": 24, "width_blocks": 1, "assist_deg": 12, "pin_s": 2.5}
}
```

## The loadout and the bar

**Built (S1).**

- **Saved:** `progress.Character` gains `Loadout [Families][4]uint8`
  (record form 2; a form 1 record reads as all zeroes): for each family,
  the skill in each bar slot by its **level** (1 the signature, else 2,
  4, 6 or 8), 0 for empty. A level names one skill of the weapon and
  stays the same skill while S2 to S4 add skills to the file, where a
  place in the file would move (Codex tiebreak below). The bar is worked
  out from it (`combat.Weapon.Bar`): a kept skill stays in its slot
  while it is unlocked, then each empty slot takes the next unlocked
  skill not on the bar, in level order. So a character that never chose
  gets the default, the first four skills it has unlocked (the
  signature, then levels 2, 4 and 6); a new skill goes into the first
  empty slot by itself; and a keeper at level 8 or more finds the
  level-8 skill off the bar until they put it on (with a `signature`, below,
  the level-6 skill too).
- **The signature on key 1** (#606). A weapon's file may have a `signature`
  beside its `skills`: one more skill, written like them but with no `level`.
  It is open from the start. `combat.Weapon.Signature` is its place, always
  the last, so the places of the others do not move. A loadout names it 10
  (`combat.SignatureNumber`), a level that no skill has. `Bar` puts it on key
  1 for a keeper who never chose, and the others fill keys 2 to 4 in level
  order: Rain of Arrows moves to key 2 of the Bow, then come Leap Back and
  Triple Shot, and Piercing Arrow (level 6) waits in ABILITIES. In the same way
  Burning Ground moves to key 2 of the Fire Staff, and Fireball waits. A keeper who
  chose a bar keeps it as it is, empty slots too, and finds the signature in ABILITIES. While
  an open step in the keeper's journal asks for a skill, that skill takes
  key 1 even if the quest is untracked. If it was off the bar, the old
  key 1 skill is unavailable until the step ends. The saved bar stays intact
  (`quest.Journal.AskedSkill`, `combat.ToKeyOne`, `Server.onBar`).
  To give another weapon its moves, write a `signature`, and for a held
  attack a `draw` on its `basic`. No message and no save changes for it.
- **Protocol 16:** `proto.Strike.Skill` keeps meaning the skill's place in
  the weapon (from 1, file order), not the bar slot. The server refuses a strike of a skill
  that is locked (weapon level below its `level`) or not on the keeper's
  bar (`Server.onBar`). A new message `PickLoadout {Family, Slots
  [4]uint8}`, slots by skill level as saved, sets a loadout under
  `mayPick` when each slot is empty or an unlocked skill and no skill is
  in two (`combat.Weapon.CheckLoadout`); the server answers with the
  keeper's Progress, as for Twists.
- **Waits** stay one for each skill of the weapon (`Fighter.waits`,
  `combat.go:161`); the bar shows the wait of the skill in each slot.
- **The fighting bar** (`cmd/emberkeep/fightbar.go`, docs/ui.md "The
  fighting bar"): Swing, four skill slots (keys 1 to 4), Dodge. Empty
  slots are not drawn, as today. With all four: six slots of 64, 8
  apart, at x 428, 500, 572, 644, 716 and 788, y 616 (at 1280 × 720).
- **Talents & Abilities** (K): ABILITIES shows the signature and the four
  level skills as five tiles: each its icon, name, key line and "Lv n".
  An unlocked tile has "On bar: 3" (gold) or "Put on bar", and a click on
  "Put on bar" then on one of four small slot buttons 1 to 4 sets it: the
  skill that was in that slot goes off the bar.
  Outside `mayPick` the buttons are dim with the same reason Weapons gives.
  A locked tile keeps its padlock and "Reach Level 6", with the skill's
  name and line. A skill level whose skill is not built yet keeps "Lv 2
  Skill" and "Coming soon!" until its part is built.
- **The level-up** (`cmd/emberkeep/levels.go`): "New skill: Fire Ring!"
  when it went on the bar, "New skill: Meteor! Press K to put it on your
  bar" when the bar was full, "New skill: Coming soon!" for a skill not
  built yet.
- **Icons:** sixteen new 48 × 48 icons (`cmd/emberkeep/art`, `iconArt`),
  built in S5: drawn by `cmd/skillicons` (see [ui.md](ui.md), "Action
  bar").

## Build order (one pull request each)

1. **S1 Data and loadout (built, #381).** weapons.json v2 with `id`, `level`, `skills`;
   the Sword & Shield's skills into the file; `Loadout`, `PickLoadout`,
   the server's lock and loadout checks; the four-slot bar; the Talents &
   Abilities tiles; the level-up words. Piercing Arrow comes with it (it
   needs no new code). Tests: the reader's checks, the default loadout, a
   locked skill refused, a strike outside the loadout refused.
2. **S2 Shapes (built, #382).** `self`, `around`, `at_self`, `strip`, `first_harm`,
   `count`/`spread_deg`, `burn` after an around hit. Brings Spin Slash,
   Fire Ring (without its knock until S3), Warm Glow, Flame Line, Triple
   Shot and Meteor.
3. **S3 States (built, #401).** `guard`, `taunt_s`, `knock_blocks` from data, `pin_s`,
   `slow`, `ward`. Brings Raise Shield, Shield Bang, Snare Arrow, Drowsy
   Smoke, Ember Shield, and Fire Ring's push.
4. **S4 Movement, burst and revive (built, #402).** `move` (deterministic, in
   `internal/physics` ticks), `burst`, `revive`. Brings Shield Charge,
   Leap Back, Fireball and Rekindle.
5. **S5 Look (built, #415).** The clips (`spin`, `shield-bang`,
   `shield-charge`, `bow-leap`), the sixteen icons, and an effect of its
   own for every skill of levels 2 to 8 in `data/effects/abilities.json`
   (see "Effects" below). Protocol 21: `Shot.Skill` and `Pinned`.

Each part updates design.md (the weapon sections), ui.md (the bar and
Talents & Abilities), movement.md where a move is added, tooling.md for the
data format, and `docs/playtest.md` with what to try.

## What can be parried

A Perfect Parry ([the rules](movement.md#the-held-block-and-the-perfect-parry),
#635) turns away a blow of a creature's body or weapon from the front:
`Attack.Parry` in `internal/creature/attack.go`. A held block still halves
everything else from the front: a slam, a burst round the body, a shot. Every
creature that no push moves has something to parry (`TestWhatCanBeParried`).

| Boss | Parried | Only blocked |
|---|---|---|
| Drowned Gardener | Watering Can Splash, as it is all he does | |
| Bloomwarden | Thorn Ring | Bloom Burst |
| Old Rootmother | Root Sweep | Root Slam |
| Nature Elemental | Root Sweep | Root Slam, Thorn Walls, Bloom Blast, Falling Petals |
| Barf Hound | Triple-Bite | Slime-Lob |
| Crystal Troll | Maul Chop | Crystal Slam |
| Elder Owlbear | Claw Combo, Second Swipe | Wing Gust |
| Obsidian Gargoyle | Obsidian Rake | Stone Slam |

The Swamp Bear, the Crag Troll, the Amber Treant, the Mossy Ruin Golem and the
Ashen Dread Knight are the same: their ordinary blow can be parried, and their
slam cannot. Of the rest, those who only throw or cast give nothing to parry:
the Mire Newt, the Bloom Spitter, the Acorn Slinger, the Barf Blob, the
Shrine Wisp, and the mages, shamans and sappers.

## Effects (S5, built)

Every skill of levels 2 to 8 plays its own effect from
`data/effects/abilities.json` on top of the gold and sky shapes that
show what it reaches; the shapes stay, so a child still sees where a
skill hits. The effects keep to the player's colours: golds, steel
white, sky blue, vine green and smoke violet. Fire is gold, as orange
and red are the enemies' danger colours. The game picks them in
`cmd/emberkeep/skilllook.go` (`skillLooks`, by skill id).

| Skill | Effect | What it shows | Where the game puts it |
|---|---|---|---|
| Raise Shield | `shield_raise` | A square of gold light opens out of the shield, big as a door, stands ahead while it is up (faint, so the next attack shows through it), and folds up small | The raised shield (`Guarded`) |
| Shield Bang | `shield_bang` | Two squares open above the hat, a star, then square rings of noise run out over the ground | The circle round the body, at the hit |
| Spin Slash | `spin_slash` | Four bars of light turn like a mill round the body, sparks fly off the edge; then four small stars over the hat | The circle round the body, at the hit |
| Shield Charge | `shield_charge` | A plate of light runs ahead of the shield, streaks and dust behind; at the end three plates stack, with a star | Rides with the keeper for the dash |
| Leap Back | `leap_back` | Dust and cubes where the heels kick off, a cream arc behind the body, a small skid where it lands | Rides with the keeper for the dash |
| Quick Shot | `arrow` | A thin cream trail with a gold glow, gone in 150 ms | The shot |
| Power shot | `power_shot` | The same, a little thicker | The shot, when it flies faster than a tap's |
| Volley | `volley` | Three such trails, and a small gold ring at the bow as they leave | Each shot (`Shot.Skill`) |
| Triple Shot | `triple_shot` | Three gold lines that open like a hand, a star where each lands | Each shot (`Shot.Skill`) |
| Piercing Arrow | `piercing_arrow` | One bright line with gold rings along it; it hangs in the air as a thread for 0.9 s and fades | The shot (`Shot.Skill`) |
| Snare Arrow | `snare` | The arrow, then pale green vines curl up out of a dark ring round the held enemy's feet | The held enemy (`Pinned`) |
| Arcane Nova | `arcane_nova` | The lantern flares cool white, a gold ring and a cream one run out to the edge, and cream sparks rise along it (#606) | The circle round the body, at the hit |
| Fire Ring | `fire_ring` | Small tongues at the feet as the staff stamps, then a wall of gold tongues with cream hearts at the ring's edge, a wave out to it, the ground's cubes; low flames and a little smoke stay a moment | The circle round the body, at the hit |
| Flame Line | `flame_line` | Tall tongues all along the strip as it is drawn, then low flames until it ends in puffs of smoke. No rune circles: the strip's own line is its shape | Circles along the strip |
| Fireball | `fireball`, `fireball_burst` | A big ball with a cream heart and a thick trail; one star and a crown of tongues where it bursts, then a few low flames and smoke | The shot (`Shot.Skill`); the burst's circle |
| Meteor | `meteor_fall`, `meteor` | A falling star, bigger than a keeper's body, through the cast; then one big star, the tallest tongues, and the ground jumping up in a ring. The star glows in the middle while the circle burns | The aimed circle through the cast; the landed circle |
| Warm Glow | `warm_glow` | A hoop of cream smoke that climbs round the body like a blanket; then gold embers along the circle's edge, curls of smoke and sky pluses that rise | Its circle |
| Ember Shield | `ember_shield`, `ember_ward` | A hoop of smoke that opens over the circle, curls and sky pluses; then a warm scarf, hoops of smoke that climb round each warded keeper, which breaks into flying sky plates | Its circle; each ward (`Warded`) |
| Drowsy Smoke | `drowsy_smoke` | A cloud of violet smoke that rolls out and lies low, with slow curls; its rune circle is gold, as it harms enemies | Its circle |
| Rekindle | `rekindle` | One tall column of cream light with a smoke hoop that climbs it, a wave and a hoop out to the circle's edge, curls, embers and many sky pluses | Its circle |

The first skills and the basic attacks have the same looks: Burning
Ground's tongues leap up at the hit and burn low until they go out in
smoke, and Ring of Embers' hoop of smoke drops round the spot and leaves
gold embers along its edge. A Lantern Bolt lands with one star, sparks and
three small tongues, and an Ember Wave trails curls of smoke.

What tells the two weapons apart is the shape: the Fire Staff's is a
tongue of flame, gold with a cream heart, and the Ember Censer's a curl
or a hoop of cream smoke. A curl means help or sleep, a tongue means
harm. Sky pluses rise only from what mends or wards.

**The four beats (#479).** Each skill's blow gathers light at the hand,
lets go, lands with one flash, and leaves cubes of the ground's own
colours. The look grows with the weapon at levels 5 and 10; the shape on
the ground never does. A friend's effect is fainter than the player's
own, and an enemy's telegraph is drawn over them all. The numbers are in
`data/effects/beats.json` ("The four beats" in [Clip files](animation.md)).

**The Twists speak the same language** (`cmd/emberkeep/twistlight.go`). Their
own shapes stay as they are, and:

- A friend's are as faint as their other effects. The line of a reach stays
  whole, and so do things: a wall, a parcel, a boomerang. A friend's mending
  shows in full near the player.
- While an enemy's warning shows, none of them hides it.
- `-effects low` and off, and a friend's, have half of the small pieces.
  Reduced motion keeps them still.
- A second blow has its own hit: Aftershock throws up the ground again,
  Downpour's and Encore!'s last arrows hit as the rain does, and Late Bloom's
  flowers open as a Ring of Embers. The server tells of the ground of a spot
  that heals as it ends, for that.
- **They do not grow** with the weapon's level: only their skill's own light
  does. The Herb Satchel's effects have the beats and a gather, but no shape
  of light at levels 5 and 10 yet.

The server tells every game which skill fired a shot (`Shot.Skill`, the
skill's place in the weapon; 0 the basic attack) and which enemy a Snare
Arrow holds (`Pinned`), both protocol 21; the rest come from the events
the games already had (`Blow`, `Spot`, `Guarded`, `Warded`). A skill
from a data folder with another id plays its family's effects.

![Each skill's effect a moment after its hit, in the training grounds (`-grounds -orbit 15`)](images/skill-effects-day.png)

![The same at night, on the land (`-hour 21`)](images/skill-effects-night.png)

The Sword & Shield's looks are square plates and crossing bars, the Bow's
thin lines and falling streaks (#479, after their
[storyboards](storyboards/README.md)). Their signatures: **Shield Slam**
throws the ground up in square slabs, row after row (the ripple in
`marks.json`, docs/ui.md), and **Rain of Arrows** falls in gold streaks,
each leaving an arrow of light that stands about a second. A shot that
passes through an enemy tells the game nothing until it stops, so Piercing
Arrow's rings lie evenly along its line, not at each enemy.

To check them: `-screenshot … -fight -skill-fx <skill>` with the
skill's id in dashes (for example `spin-slash`, and `meteor-cast` for
Meteor's cast) in the game; `-vfx <name>` and `-vfx-sheet` in the
playground (docs/playground.md). `-bench S -bench-skills` measures the
frames with the effects firing (docs/playtest.md). `-casters 4` shows or
measures four players casting at once, and `-cast-level 1`, `5` or `10`
shows how the look grows (#479).

### What effects cost

Measured on an M3 Max with four casters over two telegraphs (`-casters 4`):

- **Flushes cost, not cubes or sparks.** Each change of blending, depth
  or picture group sends what is queued to the graphics card. raylib wrote
  every one into the same buffer, which the card was still drawing from:
  about 30 more flushes a frame cost 4 ms, in a small window as in a large
  one, and Effects on Low saved almost nothing. The two telegraphs alone
  were most of it (about 3.5 ms when only they were left out).
- **The game draws with a ring of buffers** (`cmd/internal/batchring`), so
  a flush is cheap. Nothing is drawn differently, on any setting.
- **A new effect joins a group that is there** (a batch in
  `DrawAbilities`, a pass of the telegraphs). It must not flush once for
  each mote, circle or creature.
- `-bench` prints the flushes a frame: 40 with nobody casting, about 70
  with four casters. The ring has 192 buffers and must hold a frame.
  `-bench-parts` and `-bench-skip` tell what each part costs.

## Open

- A choice of which skill to master at level 10: `masteries` takes up to
  six, and each weapon has one.
- Whether a skill's harm should scale with the party size in an end
  dungeon (today only enemy health does).

## Decision log

- Engineering calls (S5, leads out): the four new clips and the sixteen
  icons are engineering's, drawn to the spec's words for design to
  review. The icons are made by code (`cmd/skillicons`) in the approved
  icons' palette and outline, so a change is a reviewed diff. Spin
  Slash's and Shield Bang's clips hit nothing themselves (their circle is
  the skill's `around`); Shield Charge's keeps the slam's strip, the
  dash's width. Leap Back's hop lifts the drawn hips only; the physics
  body stays on the ground. The other skills keep their family's clip,
  as the spec's table says. Effects: the shapes that show a skill's
  reach stay, and each skill's effect plays on top; fire is drawn in
  golds, not orange (the enemies' danger colour). The server now tells
  which skill fired a shot and which enemy a Snare Arrow holds
  (protocol 21), rather than games guessing. Codex tiebreak: protocol 21 over client-side guessing — it identifies shots and holds for every game; guessing from timing and movement cannot be reliable.

- Engineering calls (S4): Leap Back's hop is left to S5's clip (the body
  stays on the ground); Leap Back ends a blow as a roll does; Shield
  Charge's strip runs from where the dash started and ends at the first
  solid block; Fireball's burst is shown as a gold circle for 0.35 s;
  Rekindle gets keepers up in dungeon runs only (Sparring has its own
  getting up). The new skills first played shared clips (`slam`, `block`,
  `staff-bolt`, `blessing`). S5 gave four of them their own, and #478
  gave every Bow, Fire Staff and Ember Censer skill its own body movement.

- Codex tiebreak (2026-12-21, S3): a new ward keeps the larger of what
  is left and its own absorb, with the new time — a recast never wastes
  protection, and two censers cannot stack an unbounded shield.
- Codex tiebreak (2026-12-21, S3): when a pin, a sticky patch and a
  smoke slow a creature at once, the slowest wins — each skill's number
  stays what it says, and two 50% slows never make a near-stop.
- Codex tiebreak (2026-12-21, S3): a guarded hit is at least 1 harm, as
  the enemy-level penalty keeps it — every hit still reads as a hit.
- Engineering calls (S3): taunt_s is for an around hit only (Shield
  Bang); a pinned creature still attacks; a ward ends when its keeper
  goes down; the raised shield's front is judged from where the hitting
  creature stands; the Ember Censer's level-up says "Damage and
  Healing".

- Codex tiebreak (2026-12-20, S1): the loadout keeps each slot's skill by
  its level, not its place in the file — a place moves as S2 to S4 add
  skills, so a saved bar would silently point at another skill; a level
  names one skill for good.
- Codex tiebreak (2026-12-20, S1): the reader takes one to five skills in
  level order, with `skill_levels` checked across files
  (`combat.CheckLevels`), so no placeholder skills ship before their part.
- Codex tiebreak (2026-12-20, S1): Piercing Arrow has the 12° aim assist
  of the Bow's other single arrows — kinder to a young player's aim, and
  the arrow still flies straight through the line once leaned.

- Codex tiebreak (2026-12-20): the level-2 skill is each family's survival
  skill — it keeps each family's documented survival identity and makes
  level 2 a real, early power gain.
- Codex tiebreak (2026-12-20): four skill slots and a loadout chosen
  outside a fight — it matches design.md's "six skills, four in use",
  keeps the bar readable for a young player and reuses `mayPick`.
