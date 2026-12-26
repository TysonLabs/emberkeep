# Movement and combat fluidity

Issue #235 makes movement and combat feel fluid: a
one-button combo, a short input buffer, late-recovery cancels, a small
forward step on each blow, the upper body aiming apart from the legs, and
leans and settles when the body starts, stops and lands. Issue #243
makes the combo three blows: slash down, slash up and a shield finisher.
Issue #270 gives the open world a relaxed idle and run in Build Mode and
Fighting Mode. Issue #339 slows the walk while an attack plays.

Every timing, distance, angle and blend of these is in one data file:
`data/movement/fluidity.json`. Design tunes it without code.

- `playground -validate DIR` checks it (see "Checking a data folder" in
  [Tooling and data formats](tooling.md)).
- The game's and the playground's `-data DIR` read `DIR/movement/fluidity.json`
  and read it again within a second of a save, as they do
  `blending.json` (see "Trying changes without building the game" in
  [Clip files](animation.md)).
- The reader is `internal/fluidity`. The game, the server and the tools
  share it.

## What is built

Built so far: the 1-2-3 combo with the shield finisher (`combo`,
`finisher`), the next-blow buffer and the late-recovery cancels
(`buffer`, `cancel`), the forward step (`step`), the leans and settles
(`locomotion`), the upper body aiming apart from the legs (`aim`), and
the relaxed idle and run (`relaxed`, #270), and the slower walk while
an attack plays (`attack`, #339). A key that is not used yet
says so in its table.

## The file

```json
{
  "$schema_version": 1,
  "combo": { "enabled": true, "window_start_ms": 400, "window_end_ms": 660, "buffer_ms": 140, "crossfade_ms": 100,
             "split_ms": 410, "step_ms": 500, "slash_back_hit_ms": 832, "finisher_hit_ms": 1410 },
  "step": { "slash_blocks": 0.5, "slash_back_blocks": 0.4, "slam_blocks": 0.8, "finisher_blocks": 0.6,
            "slash_start_ms": 120, "slam_start_ms": 150, "finisher_start_ms": 1310, "max_drop_blocks": 1,
            "curve": [0.4, 0.5, 0.7, 1] },
  "cancel": { "slash_open_ms": 420, "slam_open_ms": 460, "finisher_open_ms": 1508, "blend_ms": 120 },
  "buffer": { "next_blow_ms": 140, "roll_end_buffer_ms": 0 },
  "aim": { "chest_max_deg": 60, "neck_max_deg": 30, "stand_turn_start_deg": 45, "stand_turn_stop_deg": 20,
           "hip_turn_deg_s": 360, "upper_turn_deg_s": 540, "upper_smooth_ms": 80, "blow_turn_ms": 100 },
  "locomotion": { "lean_start_deg": 6, "lean_stop_deg": 4, "lean_side_deg": 5,
                  "lean_build_ms": 120, "lean_ease_ms": 200, "stop_lean_ms": 150, "stop_settle_ms": 200,
                  "combat_run_lean_deg": 4, "land_settle_ms": 160, "roll_settle_ms": 150,
                  "roll_settle_knee_deg": 8 },
  "finisher": { "damage": 10, "length_blocks": 3, "width_blocks": 3, "knockback_blocks": 0, "stagger_ms": 0 },
  "relaxed": { "breath_ms": 3600, "breath_shoulder_deg": 2.5, "breath_chest_deg": 1.5, "breath_arm_deg": 1.5,
               "blade_drop_deg": 75, "blade_steady": 0.8, "weapon_out_deg": 6, "shield_out_deg": 10,
               "shield_turn_deg": 0, "blow_in_ms": 100, "blow_hold_ms": 250, "blow_out_ms": 200 },
  "attack": { "move_share": 0.45 },
  "roll": { "untouchable_start_ms": 100, "untouchable_ms": 220 },
  "jump_crit": { "harm_factor": 1.25 },
  "block": { "harm_share": 0.5, "arc_deg": 120, "move_share": 0.45, "parry_ms": 200, "parry_rest_ms": 600,
             "reel_ms": 1000, "counter_ms": 4000, "counter_harm_factor": 1.5 }
}
```

Distances are in blocks (1 block is 0.5 m). Times are in ms from the
start of the action. Angles are in degrees; `deg_s` is degrees a second.
Each key's name ends in its unit.

Every key is required. A key that is missing, unknown or misspelt is
refused with the file and the key. Each value has a range; the ranges are
in the tables. The blows' own times come from their clips: the slash hits
at 332 ms and ends at 660, the slam hits at 362 and ends at 800, the
combo ends at 1880 and the combo broken after hit 2 at 1160. The file
is checked against the clips in use, so a `-data` folder with a changed
clip checks the file against that clip.

### `combo`: the 1-2-3 combo

The attack button plays the sword and shield's combo (#243): slash down,
slash up, then the shield finisher. Built. The three blows are one motion
on one clock, the combo's, in ms from its start:

| Step | Starts | Hits | Clip with no next click |
|---|---|---|---|
| 0: slash down | 0 | 332 | `slash` (slash v2), to Ready at 660 |
| 1: slash up | 500 | 832 | `combo-broken`, to Ready at 1160 |
| 2: the shield finisher | 1000 | 1410 | `combo`, to Ready at 1880 |

Three clips share this clock: `combo` (all three blows), `slash` and
`combo-broken` (the combo broken after hit 2). They are the same up to
the split: `combo` and `slash` up to 410 ms, and `combo` and
`combo-broken` up to 910 ms. See [Clip files](animation.md).

- **A click by the split** (260 to 410 ms of slash down, or 760 to
  910 ms for the finisher) continues the combo exactly as authored. The
  body changes to the `combo` clip at that moment, with no crossfade: up
  to the split the clips are the same.
- **A click after the split**, up to `window_end_ms` of the step (410 to
  660 ms, or 910 to 1160 ms), still continues the combo. The body blends
  from where it is into `combo` at the same moment of the combo, over
  `crossfade_ms`.
- **No click**: after hit 1 the body plays the slash to Ready; after
  hit 2 it plays `combo-broken` to Ready.
- The next step starts at its time in the table, or at the click if the
  click is later. Its hit stays at its moment on the combo's clock.
- The finisher does not continue. After it, and after a break, the next
  click starts slash down. A click in the finisher's last 140 ms is the
  next-blow buffer's (see `buffer`).
- Only one click is kept; more do nothing. A roll, going down, leaving
  fighting mode and a late-recovery move cancel drop it. The shield slam
  does not chain.
- The game tells the server each step and where the combo's clock is as
  the step starts (protocol 7). The server lands the hit at the step's
  moment. Other games learn of a step only when it starts, after the
  split, so they blend into it over `crossfade_ms`.
- Try it with `playground -motion combo`, `-motion combo-broken` or
  `-motion slash -then combo`.

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `enabled` | true | | true or false | Turns the combo on. Off, every click starts a slash, as in 0.5.3 and before. |
| `window_start_ms` | 400 | ms | 0 to `window_end_ms` | A click from here to `window_end_ms` of slash down or slash up, from the step's start, continues the combo. |
| `window_end_ms` | 660 | ms | `split_ms` to the end of the slash, and with `step_ms` to the end of `combo-broken` | The window's end, from the step's start. |
| `buffer_ms` | 140 | ms | 0 to `window_start_ms` | A click this long before the window is kept and counts as a click in the window (260 to 400 ms). An earlier click is dropped. |
| `crossfade_ms` | 100 | ms | 0 to 2000 | How long the body blends into the combo after a click after the split. |
| `split_ms` | 410 | ms | 0 to where the clips part: `combo` and `slash` at 410, and `combo` and `combo-broken` at 910 less `step_ms` | Where a step's clips part, from the step's start. A click by then continues with no seam. |
| `step_ms` | 500 | ms | `split_ms` and the slash's hit to the slash's end | How far apart the steps start: slash up at 500, the finisher at 1000. |
| `slash_back_hit_ms` | 832 | ms | `step_ms` to `step_ms` and `split_ms`, and a key of `combo` and `combo-broken` in both views | When slash up hits, on the combo's clock. The clip files keep one hit each, slash down's, so the later hits are here. |
| `finisher_hit_ms` | 1410 | ms | twice `step_ms` to the end of `combo`, and a key of `combo` in both views | When the finisher hits, on the combo's clock. |

The combo's clips are checked against the slash: `combo` and
`combo-broken` must hit at the slash's 332 ms, and part from it where
`split_ms` says. A `-data` folder that changes the slash's first 410 ms
changes `combo.json` and `combo-broken.json` the same way, or the folder
is refused.

### `finisher`: the shield finisher

The combo's third blow (#243). The sword and shield's "Shield finisher":
its own harm and its own ground, a rectangle as the Shield slam's. The
Shield slam does not change. It has no wait. It carves nothing in the
training grounds, and it shows no ground effect yet.

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `damage` | 10 | | 0 to 100 | The harm it does. |
| `length_blocks` | 3 | blocks | 0.5 to 12 | How far in front of the body its rectangle reaches. |
| `width_blocks` | 3 | blocks | 0.5 to 12 | How wide its rectangle is. |
| `knockback_blocks` | 0 | blocks | 0 to 4 | Not used: the game pushes ([Pushes and poise](architecture.md#pushes-and-poise-639)), but the combo is locked and stays at 0 until Design decides (#606). How far it would push a target back. |
| `stagger_ms` | 0 | ms | 0 to 2000 | Not used, as `knockback_blocks`. How long it would stagger a target. |

### `step`: the forward step

Each blow moves the body forward into the hit, through the same collision
as walking:

- The step goes along the blow's yaw: the aim in fighting mode in third
  person (see `aim`), and otherwise the way the body faced as the blow
  began. That yaw is the one `Strike` sends, and the blow's landing
  effects and ground shape use it too, however the body turns after.
- It is made in the body's fixed ticks (1/60 s), as part of the
  movement (`physics.Input.Push`), so the position the game reports to
  the server includes it.
- A wall stops it, and it slides along the wall as walking does. It
  never climbs, not even a step walking climbs.
- It never carries the body off a drop taller than `max_drop_blocks`:
  at such a ledge it stops at the edge. Off a lower drop the body goes
  down as walking does.
- It happens only on the ground: not in water, in the air or during a
  roll, nor wading in shallow water. A roll, going down and leaving fighting mode stop it where the
  body is. A roll that cancels the blow before the hit stops it too.
- No camera motion is added. The view moves only as the
  body does.
- The playground's body takes the step too, and `-onion paths` draws its
  path on the ground (green). See [playground.md](playground.md).
- A skill's dash (#371 S4: Shield Charge, Leap Back) moves the same way,
  in place of the blow's step: the skill's `move` in
  its weapon's file in `data/weapons` gives its blocks and seconds, at an even
  speed from the blow's start (`combat.MoveStep`), forward or back. It
  has the step's wall, drop, ground and stop rules above. See
  [Weapon skills](skills.md), "Built in S4".

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `slash_blocks` | 0.5 | blocks | 0 to 2 | How far the slash steps. 0 is no step. |
| `slash_back_blocks` | 0.4 | blocks | 0 to 2 | How far slash up steps. |
| `slam_blocks` | 0.8 | blocks | 0 to 2 | How far the shield slam steps. |
| `finisher_blocks` | 0.6 | blocks | 0 to 2 | How far the shield finisher steps. |
| `slash_start_ms` | 120 | ms | 0 to the hit of slash down and slash up, from the step's start | When the step of slash down and slash up starts, from the step's start: 120 and 620 ms on the combo's clock. It ends at the hit. A step that starts late steps only the rest of its way. |
| `slam_start_ms` | 150 | ms | 0 to the slam's hit | When the slam's step starts. It ends at the hit. |
| `finisher_start_ms` | 1310 | ms | the finisher's start (twice `combo.step_ms`) to its hit | When the finisher's step starts, on the combo's clock. It ends at the hit. |
| `max_drop_blocks` | 1 | blocks | 0 to 2 | The highest drop the step may carry the body off. At a taller ledge the step stops at the edge. |
| `curve` | [0.4, 0.5, 0.7, 1] | | each 0 to 1, and y1 at most y2 | How the distance grows over the step's time: a cubic Bézier `[x1, y1, x2, y2]`, as CSS writes `cubic-bezier`. The default eases out: about two thirds of the distance in the first half, settling into the hit. The step's top speed is then about 5 blocks/s for the slam, less than a walk. y1 at most y2 keeps the step from going back. |

### `cancel`: the late-recovery cancel

After the hit, a roll or a new movement input ends the blow early.
Built. A movement input that starts moving or changes direction ends
the blow; a key already held, or letting keys go, does not. A roll in
the window ends the blow once it has taken the blow over (within the
80 ms crossfade to the roll). Neither undoes the hit. A press kept for
the next blow is dropped.

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `slash_open_ms` | 420 | ms | the hit of slash down and slash up to the end of the slash and of `combo-broken`, from the step's start | When the cancel window of slash down and slash up opens, from the step's start: 420 and 920 ms. It closes at the blow's end. At the blow's end, there is no cancel. |
| `slam_open_ms` | 460 | ms | the slam's hit to its end | When the slam's cancel window opens. |
| `finisher_open_ms` | 1508 | ms | the finisher's hit to the end of `combo` | When the finisher's cancel window opens, on the combo's clock: 98 ms after its hit. |
| `blend_ms` | 120 | ms | 0 to 2000 | How long the upper body blends from the cancelled blow to the movement or Ready pose. |

### `buffer`: keeping a press

`next_blow_ms` is built; `roll_end_buffer_ms` stays 0 and is not used.
A press during a roll is dropped.

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `next_blow_ms` | 140 | ms | 0 to 1000 | A blow press this long before the next blow is allowed is kept, and starts the blow as soon as it is allowed. |
| `roll_end_buffer_ms` | 0 | ms | 0 to the roll's 420 | Off, and stays 0 until the owner decides. A player cannot start a blow during a roll, and presses during a roll are dropped. Above 0 it would keep a press this long before a roll ends. |

### `aim`: the upper body aiming apart from the legs

In fighting mode the legs follow the movement and the
upper body turns toward the aim. Angles are yaw from the hips' facing.

- **The aim.** It is the way the camera looks: where the reticule in the
  middle of the screen points (#284). In fighting mode the
  mouse is captured, as in build mode, and turns the character and the
  camera together; with the mouse free (Left Alt held), A and D turn them. The aim
  is taken from the camera every frame, after the mouse and the keys have
  turned it and before the body is steered, so it is never older than the
  view on the screen and nothing snaps back after a turn (#271's
  guarantee).
- **The twist.** The chest turns toward the aim up to `chest_max_deg`,
  and the neck and head up to `neck_max_deg` more. Never more than 90° in
  all. An aim past the limit, or behind the body, holds the upper body at
  the limit on the side it is on: it does not flip to the other side
  until the aim comes round in front again. The upper body turns at up to
  `upper_turn_deg_s`, smoothed over `upper_smooth_ms`.
- **Standing still**, the hips turn toward an aim more than
  `stand_turn_start_deg` off, at up to `hip_turn_deg_s`, with the planted
  feet stepping round as for any turn where the body stands. They stop
  when the aim is within `stand_turn_stop_deg`. On the move the hips
  follow the movement keys. Turning the mouse while standing still follows
  the same rule (#284): a small turn twists only the upper body, and past
  `stand_turn_start_deg` the hips turn round after the camera. The body
  does not snap to the camera's way at once.
- **A blow** goes toward the aim: the `Strike` the game sends carries the
  aim's yaw, and the server judges the hit that way. A blow more than 20°
  off turns the body to face the aim over `blow_turn_ms`. The body then
  holds that way until the blow ends, also on the move. A blow's clip
  owns the upper body, so the twist gives way to it over the blow's
  crossfades. The ground shape of an aimed skill faces the aim too.
- **Other players.** `Moved` carries the aim's yaw (protocol 6), and
  every game draws another player's twist from it, with the same limits
  and rates. Out of fighting mode the aim is the way the body faces.
- Out of fighting mode and in flight nothing changes.

The playground shows it with `-aim DEG` and the keys A and D (see "The
aim twist" in [The playground](playground.md)).

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `chest_max_deg` | 60 | deg | 0 to 90 | The most the chest and torso turn toward the aim. |
| `neck_max_deg` | 30 | deg | 0 to 40, and with `chest_max_deg` at most 90 | The most the neck and head turn on top of the chest. The body never twists backward. |
| `stand_turn_start_deg` | 45 | deg | `stand_turn_stop_deg` to 180 | Standing still, the hips turn toward an aim more than this from them. |
| `stand_turn_stop_deg` | 20 | deg | 0 to 180 | The hips stop turning when the aim is within this. |
| `hip_turn_deg_s` | 360 | deg_s | 1 to 3600 | How fast the hips turn standing still. |
| `upper_turn_deg_s` | 540 | deg_s | 1 to 3600 | How fast the upper body turns toward the aim. |
| `upper_smooth_ms` | 80 | ms | 0 to 300 | Smooths the upper body's turn, so a quick mouse turn does not snap the torso. |
| `blow_turn_ms` | 100 | ms | 0 to 300 | How long the body takes to face the aim when a blow starts. |

### `locomotion`: leans and settles

Pose only: these never change where the body is, and the feet stay on
the ground. The camera does not lean or tilt with them.

- **The leans follow the change of speed.** The body leans into it:
  forward as it speeds up ahead, back as it slows down, and to the side
  the speed changes toward, in a strafe or a change of direction. The
  game gives the body its own movement's change of speed, each 1/60 s
  tick.
- **They scale with how hard the speed changes.** A walk's start from
  standing (9 blocks a second, the first tick closing 30% of the gap: 162
  blocks a second per second) gives the whole lean. A walk to a sprint
  gives a little over half of it.
- **A lean builds all the way, then eases back.** It builds toward the
  strongest change of speed it meets, over the build time for the whole
  lean, and eases back over the ease time once the speed stops changing.
  A short change of speed still shows its whole lean.
- **Only on foot.** A new lean starts only on foot: not in the air, in the
  water, in a dodge roll, or during the roll's settle after it. A lean
  under way fades out as the body leaves the ground or enters the water,
  and a roll's tuck takes it over, so nothing snaps.
- **A blow owns the upper body.** While a blow plays, its clip owns the
  torso, as decided on #202: the leans give way to it over the blow's
  crossfades and come back after it.
- **The combat run.** In fighting mode on the move, the body leans
  forward by `combat_run_lean_deg` over the stride, with the Ready arms
  held, and the knees bend 1.5 times as far (6° for 4°). This is a
  placeholder until design authors the posture. The game's relaxed run
  (#270, see "The relaxed idle and run") drops it: the lean and the knee
  bend show only while the Ready guard is up for a blow. The playground's
  `combat run` keeps the guard and shows it.
- **The landing settle.** The landing crouch goes as deep as before. From
  its deepest the body comes up again over `land_settle_ms`. At 0 the
  crouch fades slowly, as before.
- **The roll's exit.** The knees bend through the roll, under its tuck,
  to `roll_settle_knee_deg`, and straighten over `roll_settle_ms` after
  it.
- **Other players** lean from the speed their reports give. Their
  reports come in steps, so their start and stop leans are about a sixth
  of the player's own; the combat run, the settles and a blow's ownership
  are the same.

Design sees all of them in the playground's scripted previews: `start`,
`stop`, `strafe start`, `combat run`, `land settle` and `roll exit` (see
"Grounded movement" in [The playground](playground.md)).

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `lean_start_deg` | 6 | deg | 0 to 20 | The forward lean on starting to move. |
| `lean_stop_deg` | 4 | deg | 0 to 20 | The lean back on stopping. |
| `lean_side_deg` | 5 | deg | 0 to 20 | The side lean on a change of direction or a strafe. |
| `lean_build_ms` | 120 | ms | 0 to 1000 | How long the start and side leans take to build. |
| `lean_ease_ms` | 200 | ms | 0 to 1000 | How long the start and side leans take to ease back once at speed. |
| `stop_lean_ms` | 150 | ms | 0 to 1000 | How long the stop lean takes to build. |
| `stop_settle_ms` | 200 | ms | 0 to 1000 | How long the stop lean takes to settle. |
| `combat_run_lean_deg` | 4 | deg | 0 to 20 | The forward lean of a run in fighting mode. |
| `land_settle_ms` | 160 | ms | 0 to 1000 | How long the body settles after the landing crouch. |
| `roll_settle_ms` | 150 | ms | 0 to 1000 | How long the body rises and settles out of a roll. |
| `roll_settle_knee_deg` | 8 | deg | 0 to 45 | How far the knees bend coming out of a roll. |

The spec's section 6 names every key but these, which it gives as values
in its sections 4 and 5: `aim.upper_smooth_ms` (about 80 ms),
`locomotion.lean_build_ms`, `lean_ease_ms`, `stop_lean_ms`,
`stop_settle_ms` and `roll_settle_knee_deg`. The crossfades between clips
stay in `blending.json`.

### `attack`: moving while attacking

Issue #339 (Season 1 polish). Built. While an attack clip plays, the
body keeps only a share of its speed: walking, sprinting and steering in
the air. An attack clip is one that hits: a blow, a shot or a cast, the
basic attack's or a signature skill's, with any of the four weapons, and
the combo's clips. An aimed skill plays no clip until it fires, so aiming
keeps full speed. The build swing does not hit and is not slowed.

- A dodge roll (`Shift`) takes the attack over and rolls at full speed.
- Swimming is not slowed: a body that walks into deep water while an
  attack still plays swims at its usual speed.
- Full speed comes back the moment the clip ends, a move cancel
  (`cancel`) stops it, or a roll takes it over.
- The game reads the share each frame from the clip going
  (`combat.MoveShare`) and hands it to the body's fixed ticks
  (`physics.Input.AttackShare`), so the movement stays free of frame
  time and of anything random. The server takes the client's position,
  so it needs no copy of the slow.

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `move_share` | 0.45 | share | 0.4 to 1 | The share of its speed the body keeps while an attack plays: 0.45 makes the 9 blocks/s walk about 4. Design tunes it from 0.4 to 0.5; 1 turns the slow off. |

## The relaxed idle and run

The `relaxed` block (#270). On the open world and in the training
grounds the body rests relaxed in both modes: arms at the
sides with a slow breath standing, and the stride's runner arm swing
running. In Build Mode the hands are empty. In Fighting Mode the sword
hangs from the right hand and the shield from the left, and a blow comes
up into the Ready guard its clip starts from and goes back down after.
The B switch between modes crossfades over Ready's `blend_ms` (150 ms,
in `data/animation/ready.json`). The arm
swing and the elbow bend of the run are the stride's own (code,
`internal/pose/pose.go`), unchanged. See "The relaxed idle and run" in
[Clip files](animation.md) for what each state shows.

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `breath_ms` | 3600 | ms | 1000 to 10000 | How long one breath takes, in and out. |
| `breath_shoulder_deg` | 2.5 | deg | 0 to 6 | How far each shoulder rises on a full breath in, and drops on a full breath out. |
| `breath_chest_deg` | 1.5 | deg | 0 to 6 | How far the chest tips back on a full breath in. The neck takes it back, so the head keeps its angle. |
| `breath_arm_deg` | 1.5 | deg | 0 to 6 | How far the arms open from the sides on a full breath in. |
| `blade_drop_deg` | 75 | deg | 0 to 180 | How far the weapon turns down in the fist from the way the plain stand holds it. 75 hangs the sword down and back, about 45° behind straight down. |
| `blade_steady` | 0.8 | share | 0 to 1 | How much of the arm's swing the fist takes back in the run: 1 keeps the blade at its hanging angle, 0 lets it turn with the forearm. |
| `weapon_out_deg` | 6 | deg | 0 to 30 | How far the weapon arm opens out from the side, so the blade clears the leg. |
| `shield_out_deg` | 10 | deg | 0 to 30 | How far the shield arm opens out from the side, so the shield clears the hip and thigh. |
| `shield_turn_deg` | 0 | deg | -90 to 90 | How far the shield turns about the grip from facing out from the body. 0 faces it straight out, with the fist behind it. |
| `blow_in_ms` | 100 | ms | 0 to 2000 | How long the arms take to come up from the relaxed pose into a blow, with the Ready guard under it, and the planted feet to take hold. |
| `blow_hold_ms` | 250 | ms | 0 to 2000 | How long the Ready guard stays after a blow, so the next blow goes on from it. |
| `blow_out_ms` | 200 | ms | 0 to 2000 | How long the arms take to go back down to the relaxed pose after that. |

The breath fades out as the stride takes over, over the blending file's
crossfade from `stand` to `walk`, and back in on stopping; it fades out
too as a blow brings the guard in. Other players show the same states,
from the fighting flag the server sends (`Stanced`). The weapon is chosen
with the rest (`pose.RestFor`), so a weapon's own idle and run can be
added later; every weapon uses this block now.

Design sees the states in the playground: `build idle`, `build run`,
`build sprint`, `fight idle`, `fight run`, `fight sprint`, `mode
switch`, `fight idle slash` and `fight run slash` (see "The relaxed idle
and run" in [The playground](playground.md)).

With every value 0 the stand does not breathe, the weapon is held as the
plain stand holds it, and a blow snaps into the Ready guard. The tools
that show the clips (`ready`, `slash` and the others) keep the Ready
guard whatever the values.

## The dodge roll

A roll takes 420 ms (`pose.RollTime`), and the next may start 1.3 s after
the last one did (`physics.RollGap`). No attack of a creature touches the
keeper in its middle (`roll`, #635): from `untouchable_start_ms` for
`untouchable_ms`. The first and the last 50 ms are always open; the data
is refused if they are not.

- **It counts at the moment an attack lands.** A keeper who is in the
  shape then, and in the middle of a roll, dodged it cleanly: it counts as
  every clean dodge does (Sparring, quests, Echoes).
- **It is not for ground that lasts.** A roll through it ends, and then
  the ground is as before. No creature leaves such ground yet.
- **The server decides** (`internal/server/dodge.go`). The game tells it
  each roll (`Motion`, `MotionRoll`). The last reported position must
  support a roll, on ground or a raised thing and out of deep water.
  A roll told sooner than
  `physics.RollGap` less 0.2 s after the last that counted gives nothing.
  It does not pull the keeper back. The 0.2 s are for words that come late.
- `Roll` is another word: it says that a blow, a channel or a tune is given
  up. A Leap Back sends it too, and has no untouchable middle.

## The jump strike

A melee hit that lands while the keeper falls from a jump does
`jump_crit.harm_factor` times the harm, and its number is gold with a `!`
(#635, `Hurt.Crit` is `CritJump`). It is for the swing, the slam and a
spin of the blade of the four melee weapons. It is not for shots, for spots
on the ground, for burns, or for a dash.

The server knows a jump from where the game says the keeper is
(`internal/server/dodge.go`). All of this must hold:

- They stood on ground of the world, and are off it now. Water, and a thing
  raised by a skill, start no such jump.
- They went up by more than a step (`physics.StepHeight`), and their last
  word took them down. So a step down or a fall off a ledge is none.
- They are no higher than a jump would be by then (`physics.JumpHeight`),
  with 0.15 s and 0.1 blocks to spare. So nobody hangs in the air for it.

The server takes the game's word for where a keeper is, as it does for
every blow. A changed game could still tell a whole jump that nobody made.

**Rolling through a blow** (#635). A keeper who was in the shape at their last
report and is in it as the blow lands, untouchable, drains `poise.roll_share`
of the poise of a strong creature or a boss, once for each blow. A roll out
of the shape drains nothing.

## The held block and the Perfect Parry

Holding the right mouse button with the Sword & Shield in hand raises the
shield, from level 1 (#635, `block`). A right click with a skill aimed only
puts the skill away. The rules are in `internal/server/block.go`, the game's
side in `cmd/emberkeep/block.go`.

- **Block.** Every hit of a creature from the front `arc_deg` takes
  `harm_share` of its harm: blows, slams and thrown shots. The body turns to
  the aim and walks at `move_share`, which the game applies in the body's
  fixed ticks. A block costs nothing and never breaks.
- **It ends** on letting go, a roll, a blow, a skill, going down, another
  weapon, build mode, a menu, a journey, deep water and a lost window. With
  the button still down it comes up again after a blow or a roll, and only
  then.
- **With Raise Shield** the better share counts, never both. The walk is the
  slower of the two.
- **Perfect Parry.** A shield raised at most `parry_ms` before a blow lands
  takes no harm from it. Only blows from the front that are marked for it
  count ([which](skills.md#what-can-be-parried)). A tap holds the shield for
  as long, so a tap parries as well as a held button.
- **Tapping gives no parry that never ends.** A press less than
  `parry_rest_ms` after the last one only blocks. So does a shield that comes
  up again by itself. Nothing else is lost by a miss.
- **Time.** The server counts the press from when it hears it, as it does a
  dodge roll. A press heard before the tick that lands the blow counts. There
  is no allowance for a slow line beyond that. The game shows its own shield
  at once.
- **What a parry gives.** A common creature reels for `reel_ms`. A strong one
  or a boss goes on, and loses `poise.parry_share` of its poise
  ([Pushes and poise](architecture.md#pushes-and-poise-639)). The keeper's next
  swing or slam that hits within `counter_ms` does `counter_harm_factor` times
  its harm (`Hurt.Crit` is `CritCounter`), in gold, and drains
  `poise.counter_share`. A miss does not use it. It counts in place of a jump
  strike's factor. Shield Bang, Spin Slash and Shield Charge do not take it.
  Going down, leaving the run or changing worlds ends the counter.
- **In a friendly duel** a block and a parry both halve the harm. A parry
  slows the rival for a moment, with the rest of every slow in a duel, and
  gives no counter.
- It counts as using the shield for the challenge "Brave and bold".
- **With potions and rest** (#670). A blow that is blocked or parried is a
  fight: no rest starts for 5 s after it. A drink (`Q`) leaves the shield up.

## Turning the features off

These values turn each feature off, and the game then plays as it did
before #235 (with `combo.enabled` false there is no slash up and no
finisher: every click starts a slash, as in 0.5.3):

- `combo.enabled` false;
- each `step` distance 0;
- `cancel.slash_open_ms` 660, `cancel.slam_open_ms` 800 and
  `cancel.finisher_open_ms` 1880 (the blows' ends);
- `buffer.next_blow_ms` 0;
- `attack.move_share` 1 (#339);
- `roll.untouchable_ms` 0 and `jump_crit.harm_factor` 1 (#635);
- `block.harm_share` 1 with `block.move_share` 1 for the block. The parry has
  no such value: `parry_ms` is refused outside 180 to 220;
- `aim.chest_max_deg` and `aim.neck_max_deg` 0;
- each `locomotion` lean 0 (`lean_start_deg`, `lean_stop_deg`,
  `lean_side_deg` and `combat_run_lean_deg`), `land_settle_ms` 0 and
  `roll_settle_knee_deg` 0. A test checks that every movement then draws
  as before.
