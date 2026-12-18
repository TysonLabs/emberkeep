# Movement and combat fluidity

Issue #235 makes third-person movement and combat feel fluid: a
one-button combo, a short input buffer, late-recovery cancels, a small
forward step on each blow, the upper body aiming apart from the legs, and
leans and settles when the body starts, stops and lands.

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

Built so far: the combo, the next-blow buffer and the late-recovery
cancels (`combo`, `buffer`, `cancel`), the forward step (`step`), the
leans and settles (`locomotion`), and the upper body aiming apart from
the legs (`aim`). The other sections say "not used yet" until the step
of #235 that uses them lands.

## The file

```json
{
  "$schema_version": 1,
  "combo": { "enabled": true, "window_start_ms": 400, "window_end_ms": 660, "buffer_ms": 140, "crossfade_ms": 100 },
  "step": { "slash_blocks": 0.5, "slash_back_blocks": 0.4, "slam_blocks": 0.8,
            "slash_start_ms": 120, "slam_start_ms": 150, "max_drop_blocks": 1,
            "curve": [0.4, 0.5, 0.7, 1] },
  "cancel": { "slash_open_ms": 420, "slam_open_ms": 460, "blend_ms": 120 },
  "buffer": { "next_blow_ms": 140, "roll_end_buffer_ms": 0 },
  "aim": { "chest_max_deg": 60, "neck_max_deg": 30, "stand_turn_start_deg": 45, "stand_turn_stop_deg": 20,
           "hip_turn_deg_s": 360, "upper_turn_deg_s": 540, "upper_smooth_ms": 80, "blow_turn_ms": 100 },
  "locomotion": { "lean_start_deg": 6, "lean_stop_deg": 4, "lean_side_deg": 5,
                  "lean_build_ms": 120, "lean_ease_ms": 200, "stop_lean_ms": 150, "stop_settle_ms": 200,
                  "combat_run_lean_deg": 4, "land_settle_ms": 160, "roll_settle_ms": 150,
                  "roll_settle_knee_deg": 8 }
}
```

Distances are in blocks (1 block is 0.5 m). Times are in ms from the
start of the action. Angles are in degrees; `deg_s` is degrees a second.
Each key's name ends in its unit.

Every key is required. A key that is missing, unknown or misspelt is
refused with the file and the key. Each value has a range; the ranges are
in the tables. The blows' own times come from their clips: the slash hits
at 332 ms and ends at 660, the slam hits at 362 and ends at 800. The file
is checked against the clips in use, so a `-data` folder with a changed
clip checks the file against that clip.

### `combo`: the one-button combo

The attack button chains the slash into slash-back, and slash-back into
the slash. Built. Only one click is kept; more do nothing. A roll,
going down, leaving fighting mode and a late-recovery move cancel drop
it. The shield slam does not chain. The game and the server are told
the combo step (protocol 6), so other players see slash-back too. In
first person the body replays the slash, as slash-back has no
first-person clip yet. Try it with `playground -motion slash -then
slash-back`.

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `enabled` | true | | true or false | Turns the combo on. Off, every click starts a slash, as today. |
| `window_start_ms` | 400 | ms | 0 to `window_end_ms` | A click from here to `window_end_ms` of a slash or slash-back queues the next blow of the combo. |
| `window_end_ms` | 660 | ms | up to the end of the slash and slash-back | The window's end. The queued blow starts when the blow ends. |
| `buffer_ms` | 140 | ms | 0 to `window_start_ms` | A click this long before the window is kept and counts as a click at the window's start (260 to 400 ms). An earlier click is dropped. |
| `crossfade_ms` | 100 | ms | 0 to 2000 | How long the body blends from one blow of the combo into the next. |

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
- First person: no camera motion is added. The view moves only as the
  body does.
- The playground's body takes the step too, and `-onion paths` draws its
  path on the ground (green). See [playground.md](playground.md).

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `slash_blocks` | 0.5 | blocks | 0 to 2 | How far the slash steps. 0 is no step. |
| `slash_back_blocks` | 0.4 | blocks | 0 to 2 | How far slash-back steps. |
| `slam_blocks` | 0.8 | blocks | 0 to 2 | How far the shield slam steps. |
| `slash_start_ms` | 120 | ms | 0 to the hit of the slash and slash-back | When the slash's and slash-back's step starts. It ends at the hit. |
| `slam_start_ms` | 150 | ms | 0 to the slam's hit | When the slam's step starts. It ends at the hit. |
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
| `slash_open_ms` | 420 | ms | the hit to the end of the slash and slash-back | When the slash's and slash-back's cancel window opens. It closes at the blow's end. At the blow's end, there is no cancel. |
| `slam_open_ms` | 460 | ms | the slam's hit to its end | When the slam's cancel window opens. |
| `blend_ms` | 120 | ms | 0 to 2000 | How long the upper body blends from the cancelled blow to the movement or Ready pose. |

### `buffer`: keeping a press

`next_blow_ms` is built; `roll_end_buffer_ms` stays 0 and is not used.
A press during a roll is dropped.

| Key | Default | Unit | Range | What it controls |
|---|---|---|---|---|
| `next_blow_ms` | 140 | ms | 0 to 1000 | A blow press this long before the next blow is allowed is kept, and starts the blow as soon as it is allowed. |
| `roll_end_buffer_ms` | 0 | ms | 0 to the roll's 420 | Off, and stays 0 until the owner decides. A player cannot start a blow during a roll, and presses during a roll are dropped. Above 0 it would keep a press this long before a roll ends. |

### `aim`: the upper body aiming apart from the legs

In fighting mode in third person, the legs follow the movement and the
upper body turns toward the aim. Angles are yaw from the hips' facing.

- **The aim.** In third person it is the point on the ground under the
  cursor: the top of the block the cursor's ray meets, or where the ray
  crosses the level of the feet. While the right mouse button is held,
  the character faces the camera and the aim is the camera's way, so a
  left press attacks straight ahead. While the left button alone turns
  the camera, the last aim holds. In first person the aim is the middle of
  the screen, the way the body faces, and the view shows no twist.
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
  follow the movement keys.
- **A blow** goes toward the aim: the `Strike` the game sends carries the
  aim's yaw, and the server judges the hit that way. A blow more than 20°
  off turns the body to face the aim over `blow_turn_ms`. The body then
  holds that way until the blow ends, also on the move. A blow's clip
  owns the upper body, so the twist gives way to it over the blow's
  crossfades. The ground shape of an aimed skill faces the aim too.
- **Other players.** `Moved` carries the aim's yaw (protocol 6), and
  every game draws another player's twist from it, with the same limits
  and rates. Out of fighting mode the aim is the way the body faces.
- Out of fighting mode, in first person and in flight nothing changes.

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
| `upper_smooth_ms` | 80 | ms | 0 to 300 | Smooths the upper body's turn, so a quick cursor move does not snap the torso. |
| `blow_turn_ms` | 100 | ms | 0 to 300 | How long the body takes to face the aim when a blow starts. |

### `locomotion`: leans and settles

Pose only: these never change where the body is, and the feet stay on
the ground. They are drawn in third person only. First person has no
camera lean or tilt from them, and its pose and bob are as before:
landing and coming out of a roll there use only the viewmodel's own bob,
and Reduced motion keeps it as before.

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
  placeholder until design authors the posture.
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

## Turning the features off

These values turn each feature off, and the game then plays as it did
before #235:

- `combo.enabled` false;
- each `step` distance 0;
- `cancel.slash_open_ms` 660 and `cancel.slam_open_ms` 800 (the blows'
  ends);
- `buffer.next_blow_ms` 0;
- `aim.chest_max_deg` and `aim.neck_max_deg` 0;
- each `locomotion` lean 0 (`lean_start_deg`, `lean_stop_deg`,
  `lean_side_deg` and `combat_run_lean_deg`), `land_settle_ms` 0 and
  `roll_settle_knee_deg` 0. A test checks that every movement then draws
  as before.
