# Clip files and effect settings

An action's timing and poses, or a looping stance's timing and poses, are
kept in a clip file: one JSON file per action or stance, in
`data/animation/`. The game, the server and the playground are all built
with the same files, so they play the same animation. This is phase 2 of
issue #131.

What an action hits (its reach, and the arc or width of its shape) stays
in the code (`internal/pose/action.go`), not in the file. Walking,
running, jumping and the dodge roll stay as code too: clips are for
actions and stances. So do the open world's relaxed idle and run (#270):
see "The relaxed idle and run".

## The files

| File | Clip |
|---|---|
| `slash.json` | The sword's sweep: the basic attack of the sword and shield. Slash v2 (#232): a diagonal forehand cut, hips first. Wind-up 220 ms, strike 140 ms, recovery 300 ms; the hit at 332 ms, back to Ready at 660 ms |
| `chop.json` | An overhead chop |
| `thrust.json` | A thrust straight ahead |
| `block.json` | Raise Shield. A `full` clip from the storyboards (#478): the shield a wall in front of the chest and the body sunk in behind it, the sword out behind. Wind-up 120 ms, strike 500 ms, recovery 200 ms; the hit at 120 ms. The guard lasts longer (2.5 s) than the clip (820 ms), so the game holds the body at the end of the strike until the guard ends, or a blow or a roll takes over (`holdGuard`). In first person the shield stands well up in the view, at the left |
| `combo.json` | The sword and shield's 1-2-3 combo (#243), all three blows on one clock: slash down (hit 332 ms), slash up (hit 832 ms), a clockwise spin and the shield finisher (hit 1410 ms), back to Ready at 1880 ms. Design's approved `combo_123_slash_slashup_finisher.json`, copied byte for byte with only its `"action"` changed to `combo`. It has a `first_person` block. Its `hit_ms` is slash down's; the later hits are in `movement/fluidity.json` (see [Movement and combat fluidity](movement.md)) |
| `combo-broken.json` | The combo broken after hit 2 (#243): the same as `combo.json` up to 910 ms, then a recovery to Ready at 1160 ms. Design's approved clip, copied the same way with its `"action"` changed to `combo-broken`. The game plays it when no click comes after slash up |
| `slam.json` | Shield Slam. A `full` clip from the storyboards (#478): the shield goes up over the hat like a lid, slowly, then its edge is driven into the ground and the body stops dead over it. Wind-up 260 ms, strike 120 ms, recovery 420 ms; the hit at 362 ms, the end at 800 ms. Its `first_person` block does the same: the shield high in the view, then driven down across it |
| `cast.json` | A spell cast with both hands |
| `ready.json` | The Ready stance: a stance that loops, not an action (see "The Ready stance"). Ready v2 (#232): a 2.4 s loop with a slow tilt of the blade |
| `bow-shot.json` | The Bow's basic attack (#341): the archer turns side-on and tall, nocks, draws the string to the cheek, and looses, the string hand flying back past the cheek. An `upper` clip: the feet stay where they are. Wind-up 700 ms (the full draw), strike 80 ms, recovery 380 ms; the hit (the loose) at 730 ms, its contact key since #356. The game holds the clip in its wind-up while the player draws, and goes on from the end of the wind-up on release. It has a `first_person` block, and keys `StringDraw` (see "The bow's string") |
| `volley.json` | Rain of Arrows (#341). A `full` clip from the storyboards (#478): a dip with the bow low, then the whole back bends and the arrow goes at the sky; the back stays bent after it. Wind-up 380 ms, strike 120 ms, recovery 420 ms; the hit (the loose) at 420 ms. It has a `first_person` block (#356): the bow raised at the left of the view |
| `bow-triple.json` | Triple Shot. A `full` clip from the storyboards (#478): a small hop to a wide, low stand, the bow laid flat with three arrows on the string; only the arms move at the loose. The timing of `bow-shot.json`. It has a `first_person` block |
| `bow-volley.json` | Volley (#606). The body of `bow-triple.json`, quicker: wind-up 200 ms, strike 60 ms, recovery 340 ms; the hit (the loose) at 220 ms. A stand-in until Design's own clip. It has a `first_person` block |
| `bow-pierce.json` | Piercing Arrow. A `full` clip from the storyboards (#478): a long stand that sinks onto the back leg over the draw, then all the weight goes to the front leg at the loose and the empty hand flies out behind and stays there. The timing of `bow-shot.json`. It has a `first_person` block |
| `bow-snare.json` | Snare Arrow. A `full` clip from the storyboards (#478): down on one knee before the string moves, the eye along an arrow aimed a little down, the head still through the loose. The timing of `bow-shot.json`. It has a `first_person` block |
| `bow-idle.json` | The Bow's rest (#341): a stance that loops, the bow low in the left hand and angled forward (see "A weapon's own rest") |
| `staff-bolt.json` | Lantern Bolt (#342, #478, quicker since #606), a push: the staff drawn back level at the hip, then driven ahead with both hands in a long step. Wind-up 140 ms, strike 80 ms, recovery 300 ms; the hit at 180 ms. This clip and the six below are full layers that move the feet (see "Planted feet"), and each has a `first_person` block, with the staff in the right hand alone |
| `staff-cast.json` | Burning Ground (#342, #478), a lift: a deep squat with both hands under the staff, slow to 430 ms, then up over the head on the hit. Wind-up 700 ms (the cast bar), strike 120 ms, recovery 400 ms; the hit, when the flames start, at 700 ms |
| `staff-ring.json` | Fire Ring (#478), a stamp: up on tiptoe with the staff high until 380 ms, then down into a deep squat on the hit and held for 160 ms. Its phases and hit are `cast.json`'s |
| `staff-nova.json` | Arcane Nova (#606). The body of `staff-ring.json`, quicker: wind-up 260 ms, strike 90 ms, recovery 400 ms; the hit at 300 ms. A stand-in until Design's own clip. It has a `first_person` block |
| `staff-line.json` | Flame Line (#478), a scratch: the staff's head dragged behind, scraped past the feet from 240 ms like a match, then a long low lunge on the hit. One hand holds the staff. Its phases and hit are `cast.json`'s |
| `staff-fireball.json` | Fireball (#478), a throw: leaned back on one leg with the staff behind the head, flung over on the hit, then on one leg with the other up behind and a wobble. Its phases and hit are `cast.json`'s |
| `staff-meteor.json` | Meteor (#478), a pull: a star hooked on tiptoe, 200 ms of leaning back that does not give, then it gives on the hit and the keeper sits down with a bump and gets up. Its phases and hit are `staff-cast.json`'s |
| `staff-idle.json` | The Fire Staff's rest (#342): the staff stands upright at the right side, one hand on the shaft |
| `staff-run.json` | The Fire Staff's run (#342): the staff carried forward across the body, its head up and ahead |
| `staff-ready.json` | The Fire Staff's Ready (#342): its `first_person` block holds the staff up at the right of the view |
| `censer-mend.json` | Hearth-Mend (#606). A short swing, a stand-in made from `censer-swing.json` until Design's own: wind-up 160 ms, strike 90 ms, recovery 440 ms; the orb leaves at 200 ms |
| `censer-pulse.json` | Sanctuary Pulse (#606). A stand-in made from `blessing.json`: wind-up 210 ms, strike 120 ms, recovery 570 ms; the ring at 250 ms |
| `censer-swing.json` | The old Ember Wave (#343, #478), kept, no skill plays it now: the lantern swung back behind, then low and through on a long lunge. Wind-up 300 ms, strike 130 ms, recovery 380 ms; the hit at 330 ms. Full layer, with a `first_person` and a `chain` block |
| `blessing.json` | Ring of Embers (#343, #478): the lantern swung back low, then whirled once overhead, the other hand pointing at the spot from the start. Wind-up 350 ms, strike 160 ms, recovery 400 ms; the hit at 446 ms, as `cast.json`. Full layer, with a `first_person` and a `chain` block |
| `censer-hug.json` | Warm Glow (#478): the lantern up to the chin, the knees bend and both arms close round it. Timings and blocks as `blessing.json` |
| `censer-spin.json` | Ember Shield (#478): wound up tight, one spin on one toe, the arms wide open at the hit and for 200 ms after. Timings and blocks as `blessing.json` |
| `censer-blow.json` | Drowsy Smoke (#478): a huge breath in, then a deep lunge that blows over the lantern. Timings and blocks as `censer-swing.json` |
| `censer-set.json` | Rekindle (#478): a kneel, the lantern stood on the ground, one breath, both arms up at the hit, then the handle taken again. Timings and blocks as `blessing.json` |
| `herb-satchel-seed-toss.json`, `-tea-time`, `-quick-sip`, `-stinky-cloud`, `-vine-hug`, `-big-bloom`, `-whole-garden` | The Herb Satchel's attacks (#468): a hand to the elbow in the bag, then the throw, the pot put down, the sip with the head right back, the jar held away, a real bow, and up on the toes. Hits at 300, 500, 350, 400, 450, 850 and 1150 ms. The trowel is the main hand's; the hands reach for the bag by `internal/pose/satchel.go` |
| `herb-satchel-idle.json`, `herb-satchel-ready.json` | Its rest and its Ready (#468) |
| `censer-idle.json` | The Ember Censer's rest (#343): the censer held ahead at the side, swaying softly on a 1.8 s loop |
| `spin.json` | Spin Slash (#371 S5). A `full` clip from the storyboards (#478): the body winds up tight, then turns a whole way round on one toe with the other knee up and both arms out (`HipTwist` and `Twist` wrap at 240 ms, as the combo's spin), and ends in a wobble. Wind-up 160 ms, strike 240 ms, recovery 320 ms; the hit at 300 ms. It hits nothing itself: Spin Slash's circle round the body is the skill's `around` |
| `shield-bang.json` | Shield Bang (#371 S5). A `full` clip from the storyboards (#478): the arms go as wide as they can, then sword and shield meet crossed above the hat. Wind-up 180 ms, strike 120 ms, recovery 300 ms; the hit at 240 ms. It hits nothing itself: the circle is the skill's `around` |
| `shield-charge.json` | Shield Charge (#371 S5). A `full` clip from the storyboards (#478): down like the start of a race, the shield leaves first, and at the hit the body and the back leg are one line behind it; then a long skid. Wind-up 150 ms, strike 250 ms, recovery 300 ms; the hit at 360 ms, near the dash's end (0.4 s). Its shape is the slam's strip, 6 blocks by 3: the dash's width. In first person the shield is held ahead, low in the middle of the view, for the whole dash |
| `bow-leap.json` | Leap Back (#371 S5). A `full` clip from the storyboards (#478): a squash with both knees folded, the heels kick off, and at the top the toes are up and the bow is overhead, about 1.1 blocks off the ground; then a skidding landing. Wind-up 60 ms, strike 290 ms, recovery 250 ms; the hit at 200 ms, the top of the hop. The move is the skill's (`move`), so the body is not lifted for the physics |
| `censer-ready.json` | The Ember Censer's Ready (#343): its `first_person` block holds the censer up at the right of the view, the hand high enough that the hanging censer shows (#356) |
| `bow-ready.json` | The Bow's Ready (#341): the bow raised on the left, for after a shot. Its `first_person` block holds the bow upright at the left of the view |

**The contact key (#356).** Every attack clip of the four starter
weapons has a key on the moment the server lands its hit (the contact),
a key before it (the anticipation) and a key between it and the end (the
follow-through), in its own keys and in its `first_person` block, which
every attack clip of theirs has. The
server's moment is the clip's `hit_ms` (for the combo's later blows,
their moments in `movement/fluidity.json`; for a drawn arrow, the end of
the draw and then the loose), so moving `hit_ms` without moving the
contact key fails `TestAttackClipContactIsTheServerHit`
(`internal/server/contact_test.go`), which reads the shipped clips.

There is one file for each of these actions and stances. The game will not
start if one is missing. A folder made before #243 needs `combo.json` and
`combo-broken.json` added. An old `slash-back.json` in it is no longer a
built-in clip: it loads as a new movement of its own, so delete it. The
slash and Ready are design's final
melee v2 clips (#232), copied byte for byte from design's review; the
server's hit moment and the game's come from the same file, so they are the
same. In these two clips the left hand has no wrist joint: the shield
stays square to the forearm. A file with a name of its own is a new movement,
such as a wave, a hit reaction or a death: see "Adding a new movement".

The ten `echo-*.json` are the bodies of the [Echoes](echoes.md) (#486): emotes
on the whole body. The other new movement is `build-swing.json`, Build Mode's
short swing of the right arm on each place and break (#280). It plays on
the upper body and does not hit (no `phases`, no `hit_ms`): 0 to 60 ms
the arm rises, to 120 ms it strikes down, back to rest at 220 ms. Its
`first_person` block swings the empty hand in first person. The blending
file restarts it over 60 ms (`build-swing` to `build-swing`), so a quick
second place or break blends instead of snapping. The game swings only the
player's own body: another player's edit reaches the game as changed
chunks, with no player named. A folder made before #280 that has an
`animation` folder and no `blending/blending.json` needs `build-swing.json`
copied in, as the built-in blending names it. Without the file the game
plays no swing.

These files are for a person's joints. A creature's clips are in a
folder of their own, named after the creature, in the same format with
its own joints: see "A creature's clips".

## A clip

```json
{
  "$schema_version": 1,
  "action": "slash",
  "layer": "upper",
  "phases": {
    "windup_ms": 220,
    "strike_ms": 140,
    "recover_ms": 300
  },
  "hit_ms": 332,
  "keys": [
    {
      "ms": 0,
      "name": "start",
      "ease": "in-out",
      "joints": {}
    },
    {
      "ms": 220,
      "name": "wind-up ends",
      "ease": "in-out",
      "joints": {
        "Twist": 42.97183463481174,
        "ArmR": 28.64788975654116
      }
    },
    {
      "ms": 660,
      "name": "end",
      "joints": {}
    }
  ]
}
```

| Field | What it is |
|---|---|
| `$schema_version` | The version of this format: `1` |
| `action` | The action or stance's name. The file is named after it: `slash.json` |
| `layer` | `upper`: the clip is laid over the movement; arm and torso values replace it, while permitted leg values are shifts added to it. `full`: every permitted value replaces the movement |
| `phases` | How long the wind-up, the strike and the recovery last, in milliseconds. Each is above 0 |
| `hit_ms` | When the hit lands, in milliseconds from the start. It is in the strike. Every built-in action has it, even one that reaches nothing, such as the block |
| `hold` | Only in a new movement, and only as `true`: the body stays in the last key's pose after the end (see "Adding a new movement"). Left out, the movement under the clip comes back |
| `events` | Optional: the sounds the clip starts, `[{"ms": 120, "sound": "weapons.sword_swing"}]`, in time order, at most 32. `ms` is from the start of the clip and not after its end; in a loop it is before the end. `sound` is a sound event's name. Written before `keys`. See "Sounds in a clip" in [Sound](audio.md). A person's clip has sounds only: `vfx`, `cue`, `bone` and `at` are for [a creature's clip](#effects-and-cues-at-a-bone) |
| `keys` | The body at chosen moments, in time order. At least two |

Each key has:

| Field | What it is |
|---|---|
| `ms` | When, in milliseconds from the start. The first key is at 0 and the last at the end of the action (the three phases added). In a clip with no phases (a stance, or a new movement that does not hit), the last key's time is the clip's length |
| `name` | What the design calls this moment. It can be left out |
| `ease` | How the joints move from this key to the next: `in-out` (slow at both ends, the game's easing), `linear`, `in` (slow at the start), `out` (slow at the end), `hold` (stays until the next key) or `curve` (the key's own curve, below). The last key has none |
| `curve` | Only with `"ease": "curve"`, and then required: the curve's two handles, `[x1, y1, x2, y2]` (see "Curves") |
| `joints` | The joints the key sets. Write `{}` for a key that sets none |

## Joints

Joints have the names, the signs and the units of the playground's pose
editor and of the design's tables: degrees, and `Hips` in blocks. A pose
copied from the editor goes straight into a key.

| Joint | Least | Most | Layer |
|---|---|---|---|
| `Twist`, `Roll`, `HeadYaw`, `HeadPitch`, `ArmR`, `ArmL`, `Wrist` | −180 | 180 | upper or full |
| `ChestTwist`, `ChestLean`, `ChestRoll` | −35 | 35 | upper or full |
| `NeckTwist` | −40 | 40 | upper or full |
| `NeckNod` | −25 | 25 | upper or full |
| `GripTwistR`, `GripTwistL`, `GripL` | −90 | 90 | upper or full |
| `BladeEdgeR` | −180 | 180 | upper or full |
| `ShoulderUpR`, `ShoulderUpL` | −10 | 20 | upper or full |
| `ShoulderFwdR`, `ShoulderFwdL` | −15 | 25 | upper or full |
| `ForearmRoll`, `ForearmRollL` | −60 | 60 | upper or full |
| `WristBend`, `WristBendL` | −70 | 70 | upper or full |
| `WristSide`, `WristSideL` | −25 | 25 | upper or full |
| `WristRoll`, `WristRollL` | −90 | 90 | upper or full |
| `AutoBendOff` | 0 | 1 (a share, not degrees) | upper or full |
| `Lean` | −180 | 180 | upper or full. Added to the lean of the movement under the action, so an action leans on top of a run. In a `first_person` block it replaces the lean instead (see there) |
| `ArmOutR`, `ArmOutL` | −90 | 180 | upper or full. Below 0 the arm crosses in front of the body, as in the slash's follow-through. Only a key sets it there: the walk never does |
| `ElbowR`, `ElbowL` | 0 | 180 | upper or full |
| `HipTwist`, `HipR`, `HipL` | −180 | 180 | full; in upper, a shift of −180 to 180 |
| `HipOutR`, `HipOutL` | −90 | 90 | full; in upper, a shift of −90 to 90 |
| `KneeR`, `KneeL` | 0 | 180 | full; in upper, a shift of −180 to 180 |
| `AnkleR`, `AnkleL` | −30 | 30 | full; in upper, a shift of −30 to 30 |
| `ToeR`, `ToeL` | −20 | 50 | full; in upper, a shift of −50 to 50 |
| `Tumble` | −360 | 360 | full only |
| `Hips` | 0 | 2.5 blocks | full only |
| `StringDraw` | 0 | 1 (a share, not degrees) | upper or full |
| `ArrowFan` | 0 | 30 | upper or full |

**Legs in an upper layer are added.** In an `upper` layer, `HipTwist`,
`HipR`, `HipL`, `HipOutR`, `HipOutL`, `KneeR`, `KneeL`, `AnkleR`,
`AnkleL`, `ToeR` and `ToeL` are shifts
added to the walk or the stand under the action, as the design's tables
write them: `KneeR: 10` bends the knee 10 degrees more than the stride
does. In a `full` layer they are the joint's own value. `Tumble` and
`Hips` are full only. The editor changes the layer (Ctrl F) only while no
key sets a leg joint, as the same number means something else in each.

**A joint left out of a key is not set.** It follows the movement under
the action: the walk, the stand, or the Ready stance. So an action
whose first and last keys set no joints starts from whatever the body was
doing and goes back to it. Between two keys a joint moves from its value
in the first to its value in the second, with the first key's easing.

An action takes over an arm when any key sets one of that arm's joints:
`ShoulderUp`, `ShoulderFwd`, `Arm`, `ArmOut`, `Elbow`, `ForearmRoll`,
`WristBend`, `WristSide`, `WristRoll` or the grip joints (`GripTwistR`,
`BladeEdgeR`; `GripL`, `GripTwistL`).

### Curves

`"ease": "curve"` moves the joints from this key to the next along the
key's own curve: a cubic bezier from (0, 0) to (1, 1), as a drawing
program makes it. Along is the share of the time between the keys; up is
the share of the way from one key's value to the next. `curve` gives the
two handles: `[x1, y1, x2, y2]`.

```json
{"ms": 0, "ease": "curve", "curve": [0.1, 0.9, 0.2, 1], "joints": {"ArmR": 0}}
```

- `x1` and `x2` are from 0 to 1, so the curve always goes on in time.
- `y1` and `y2` are from −1 to 2. Above 1 the joint goes past the next
  key's value and comes back (an overshoot); below 0 it first moves back.
- `[0.42, 0, 0.58, 1]` is near `in-out`. The editor gives a key these
  handles when the I key first turns its easing to `curve`.
- A `first_person` key takes `curve` the same way.
- A creature's clip has no `curve`: its keys take the other easings.

### Turning past half a turn

`Twist` and `HipTwist` may turn a whole way round, as the combo's spin
does (#243). Key the joint to 180 with `"ease": "hold"`, then key it to
−180 a millisecond later: the joint stays on the same side and goes on
turning the same way. The game plays it so: in the clip, and in every
blend while the clip plays (a crossfade into or out of it, a dodge roll
that takes it over, and the movement under it), the joint never turns
back the long way. In `combo.json` both joints keep +180 at 1100 ms and
are −180 at 1101 ms.
- The playground's clip editor draws the curve of the keys the moment is
  between, and its handles can be dragged there within these limits (see
  playground.md, "The easing graph"). Ctrl S writes `curve`. Save the
  file by hand with `-data` and the graph changes at once.

### Rig v2: the neck, the feet and the grips

#202 adds a neck, ankles, toes and the grip joints. A clip that does not
set them plays exactly as before: the same tests draw every shipped clip,
the walk, the run and every character, and compare each block.

| Joint | Bone | + does this |
|---|---|---|
| `NeckTwist` | neck | turns the neck, and the head, right |
| `NeckNod` | neck | nods the head down at the neck |
| `AnkleR`, `AnkleL` | foot_r, foot_l | lifts the toes at the ankle |
| `ToeR`, `ToeL` | toe_r, toe_l | bends the toe up |
| `GripTwistR` | grip_r | turns the held edge out: the item turns about the grip's length, so the blade's aim swings (see "The blade's edge") |
| `GripL` | grip_l | turns the held shield up |
| `GripTwistL` | grip_l | turns the held shield about its length |

- **The neck** is a bone between the chest and the head, at the top of
  the torso. `HeadYaw` and `HeadPitch` still turn the head on the neck. So
  a clip can turn the neck one way and the head back, and keep the head
  level while the chest leans.
- **The foot** is cut from the boot at the ankle, `Foot` (2/16 of a block)
  above the sole. It turns about the ankle. The front of the foot is the
  toe, cut 2.5/16 of a block in front of the ankle: about the front third
  of the foot on every character. It turns about the cut, at the sole.
- **The grips** carry what the hands hold. Every item is measured from its
  grip, so any weapon sits with its grip in the fist, and one clip that
  keys the grip joints works for every weapon. `Wrist` (right) and `GripL`
  (left) turn the item up; `GripTwistR` and `GripTwistL` turn it about the
  grip's length, the line of the fist. They do not move the fist. A sword
  held across that line swings its aim; to spin a blade about its own
  length, set `BladeEdgeR`.

### The bow's string

The Hunter's bow bends (#478). Its model is a grip, two limbs of four
pieces each, a string and an arrow (`cmd/internal/figure/bow.go`), and the
pose draws it:

- `StringDraw` 0 leaves the string straight between the tips. At 1 the
  string is in the right hand, wherever the clip has put that hand. The
  limbs bend as far as the string needs to keep its length, up to a limit.
- An arrow lies on the string while the hand holds it and is behind the
  bow, and points over the grip. With `ArrowFan` above 0 there are three,
  that many degrees apart.
- A shot keys `StringDraw` 1 where the arrow is nocked, 1 at the full draw
  and 0 at the loose, in its own keys and in its `first_person` block. So
  every view, every other player's archer and the playground show the same
  draw, and the game has no drawing of its own for it.

### Planted feet

The game keeps a foot that stands on the ground from sliding (#202).
While the body stands still on the ground and an action plays, or the
body turns where it stands, each foot is planted where it was. A two-bone
solve sets the hip, the hip out and the knee so the ankle stays on its
spot, and the ankle so the foot keeps its tilt. The hips sink a little
if a foot would be out of reach.

- In a turn where it stands, the body turns over the planted feet. A
  foot that falls more than 0.18 blocks from where the pose puts it takes
  a short step there (0.16 s, lifted 0.06 blocks), one foot at a time.
- Walking, running, a jump, swimming and a roll let the feet go at once.
  When the action or the turn ends, they are let go over 0.15 s.
- A pose whose feet stay where they were is not changed. No shipped upper
  clip moves the feet while the body stands, so each looks the same. A
  test checks this.
- **A `full` clip is not planted** (#478): its keys place the legs, so a
  skill can kneel, lunge and stand on one toe. On foot the legs keep the
  stride, as under every clip but the two that carry the body along
  (`data/blending/blending.json`). What puts the feet on the ground:
  - A clip that keys `Hips` places them itself, so that the feet meet the
    ground: `TestSkillClipsStandOnTheGround` checks the Bow's and the
    Sword & Shield's.
  - A clip that keys the legs and not `Hips`, as the Ember Censer's do,
    has its hips put where the lowest foot or knee touches the ground
    (`internal/pose/ground.go`).
  - The Fire Staff's six set `Action.Steps` in the code
    (`internal/pose/staffskills.go`): between their keys the hips are
    lifted as far as needed so that no sole goes into the ground.
- `STAFF_SHEET=/tmp/staff.png go test -count=1 -v -run TestStaffSheet
  ./cmd/internal/figure` draws the Fire Staff's silhouettes to a picture,
  from the side, from ahead and from behind, with no window.
- A clip of the whole body that hits nobody (an Echo) is one of these: it
  hops, rolls and stands on one toe.
- Only the drawing changes. The server and the messages do not.
- The playground marks the planted feet and how far each slides in a
  frame (`-feet`, the J key). The movement `turn in place` turns the body
  half a turn a second, to see the steps.

### Rig v2: the chest, the shoulder blades and the wrists

Rig v2 (#201) adds joints to the body. A clip that does not set them plays
exactly as before rig v2: a test draws every shipped clip, the walk, the
run and every character, and compares each block with the old rig.

What + does, as the pose panel says it:

| Joint | Bone | + does this |
|---|---|---|
| `ChestTwist` | chest | turns the chest right of the belly |
| `ChestLean` | chest | tips the chest forwards over the belly |
| `ChestRoll` | chest | tips the chest to its right |
| `ShoulderUpR`, `ShoulderUpL` | shoulder_r, shoulder_l | lifts the shoulder |
| `ShoulderFwdR`, `ShoulderFwdL` | shoulder_r, shoulder_l | takes the shoulder forwards |
| `ForearmRoll`, `ForearmRollL` | forearm_r, forearm_l | twists the forearm, thumb out |
| `WristBend` | hand_r | tips the fist up: the blade rises |
| `WristBendL` | hand_l | tips the fist up |
| `WristSide`, `WristSideL` | hand_r, hand_l | bends the fist out to its side |
| `WristRoll` | hand_r | rolls the fist: the tip goes right |
| `WristRollL` | hand_l | rolls the fist, thumb out |
| `Wrist` | grip_r | turns the blade up in the fist |
| `AutoBendOff` | grip_r | 1 turns off the grip's auto-bend |
| `StringDraw` | hand_r | 1 puts a bow's string in the string hand; 0 lets it go |
| `ArrowFan` | hand_r | above 0 lays three arrows on the string, this far apart |

- **The chest** is a bone above the belly. It turns about the middle of
  the torso, 8/16 of a block above the waist. `Twist`, `Lean` and `Roll`
  still turn the whole upper body; the chest joints turn the top half on
  top of them.
- **The shoulder blades** carry the upper arms. They move each shoulder a
  little, up or forwards, before the arm swings.
- **The fist is its own block.** The forearm is cut at the wrist line,
  10/32 of a block below the elbow. The part below the line is the fist,
  on the bone `hand_r` or `hand_l`. It turns about a point 3/16 of a block
  above the end of the forearm. `WristRoll` is applied first, then
  `WristBend`, then `WristSide`. `ForearmRoll` turns the forearm, and the
  fist with it, about the forearm's length.
- **`Wrist` is the grip, as before.** It does not move the fist. It turns
  what the hand holds, about the grip, on the bone `grip_r`. Every shipped
  clip sets it, so it keeps its name, its sign and its range. Items are
  held on `grip_r` and `grip_l`, 1.5/16 of a block below the hand's pivot.
  To turn the real wrist, set `WristBend`, `WristSide` and `WristRoll`.
- **The auto-bend.** As before, the grip turns the blade down a little
  while the elbow is straight, so a straight arm in the run or a swing
  does not hold the blade up stiffly. It fights a wrist snap: through a
  cut, the elbow opens from about 75° to 10° and the auto-bend gives back
  about 44° of the snap. It stays on the grip, for the old clips and the
  run; the new wrist never gets it. A clip that keys the wrist sets
  `AutoBendOff` to 1 to turn it off. Between keys it moves like any joint,
  so it turns off smoothly.
- **Turns are blended as one turn.** Between two keys, the three chest
  joints move as one turn of the chest, and the three joints of each fist
  (`WristRoll`, `WristBend`, `WristSide`) move as one turn of the fist.
  The turn goes the short way at an even speed, so a fist does not flip
  over on the way. Every other joint moves on its own, as before. A key
  that sets only some joints of a group uses the movement under the
  action for the others.
- **First person** can set every new joint in its `first_person` block,
  as it can the arms. `FistSight` follows the fist on its own block.

### The blade's edge

`BladeEdgeR` (#220) spins what the weapon hand holds about its own
length. The blade keeps its aim, its tip and its pommel stay where they
are, and the fist does not move: only the way the edge faces turns. Use
it to bring the edge in line with the path of a cut.

- Range: −180 to 180 degrees. **+ turns the edge out**, to the arm's own
  side: with the arm hanging and the blade pointing ahead, the edge faces
  down, `BladeEdgeR: 90` turns it to face right, and `-90` left.
- It is keyed as any joint: in a clip's keys, in its `first_person` block,
  in the pose panel and in the clip editor. It is read again from a
  `-data` folder at a save.
- A clip that does not set it plays exactly as before: tests check every
  shipped clip and movement, at every frame in both views, and every
  character. The slash sets it since #232 (third person −20° at the hit,
  first person −60°).
- In `-onion paths` the tip path does not change when only `BladeEdgeR`
  changes; the red edge ticks turn.
- There is no `BladeEdgeL`. The left hand holds a shield, which
  `GripTwistL` turns about its length already.

**Which axis each wrist joint turns about.** The joints turn the same
axis of the arm in third person and in the first-person viewmodel: the
viewmodel only places the arm in the camera's view, it does not change
the joints. The table says which line of the arm each joint turns about,
where that line points while the character stands (third person, the
character facing ahead) and at rest in first person (on the screen), and
what the sword does. The numbers are for Ironbound's sword, turned 20°
from the stand; a test measures them (`TestTheWristAxesTable` in
`cmd/internal/figure`) in both views, at the stand and at 360 ms in the
slash with the wrist straight. With the wrist bent (`WristBend` or
`WristSide` not 0), `ForearmRoll` and `WristRoll` move the fist a
little too, as the fist is then off the forearm's line.

| Joint | Turns about | Third person, standing | First person, at rest | The blade |
|---|---|---|---|---|
| `ForearmRoll` | the forearm's length, elbow to wrist | up and down | up and down: the forearm stands nearly upright on the screen | **re-aims**: the tip swings round the arm (17.5° for 20°); the edge turns 10°; the fist stays |
| `WristRoll` | the forearm's length, at the wrist | up and down | up and down | **re-aims**, as `ForearmRoll` |
| `WristBend` | the knuckle line, across the fist | left and right | left and right, a little into the screen | **re-aims**: the tip rises or drops by the full turn; the fist moves a little (0.03 of a block), as it turns at the wrist |
| `WristSide` | the line from the wrist out through the front of the fist | ahead and back | into and out of the screen | **re-aims** partly: at the stand the line is about 30° off Ironbound's blade (`Wrist` changes that), so the blade spins and swings (10° for 20°); the fist moves a little |
| `Wrist` | the knuckle line, at the grip | left and right | left and right, a little into the screen | **re-aims**: the tip rises or drops by the full turn; the fist stays |
| `GripTwistR` | the grip's length: the forearm's length, tipped by `Wrist` | up and down (with `Wrist` at 0) | up and down (with `Wrist` at 0) | **re-aims**, as `WristRoll` |
| `BladeEdgeR` | the blade's own length | along the blade | along the blade | **spins only**: the tip and the fist stay; the edge turns by the full value |

A weapon sculpted at another raise (`weapon_raise` in a character file)
is at another angle to the forearm, so the numbers of the re-aiming
joints change with it. Which joint spins only does not.

## Legs of a clip's own

A `full` clip that keys a thigh and leaves out `Hips` stands on the ground
by itself (#478, `internal/pose/ground.go`): at every moment the hips sit
where the lowest foot or knee just touches the ground, and the feet are
not planted, so a kneel or a lunge keeps its own legs. A clip that keys
`Hips` places them itself. While the body walks or runs, the layer mask
gives the legs and the hips back to the stride, as for every clip.

## The Ember Censer's chain

The lantern hangs from the handle on three links that bend
(`internal/pose/chain.go`, #478). The chain is worked out from the hand's
own movement in small fixed steps, for any body that rests as the censer's
does: it hangs, trails a swing by two or three frames, swings on about
once, keeps off the legs, and lies slack over the lantern while that
stands on the ground. It is drawn only; no hit reads it. First person shows
the same swing from its own hand, and hides the lantern while it stands on
the ground.

A clip guides it with an optional `chain` block after `first_person`:

```json
"chain": {"keys": [
  {"ms": 0, "ease": "in-out", "turn": 180, "up": -90, "pull": 0},
  {"ms": 160, "ease": "in", "up": -35, "pull": 0.8},
  {"ms": 425, "ease": "out", "turn": 540, "up": 38, "pull": 1}
]}
```

| Field | What it is |
|---|---|
| `ms` | When: the first key at 0, each after the one before, none after the clip's end. After the last key its values stay |
| `ease` | `in-out` (when left out), `linear`, `in`, `out` or `hold` |
| `turn` | The way the lantern is thrown from the hand, in degrees to the right of the way the body faces. It may go past a full turn: a whirl goes the way it is written |
| `up` | That way's height above level, in degrees: -90 is straight down |
| `pull` | How hard it is thrown that way: 0, it only hangs, to 1 |
| `stand` | How far it is stood on the ground, 0 to 1 |
| `ahead`, `right` | Where it stands, in blocks from the body's middle |
| `free` | `true`: the fist lets go of the handle from this key to the next, while the lantern stands. A moving body never sets it down |

A number left out keeps the key before's (at first: `up` -90, the others
0). The playground's editor keeps the block and writes every number, but
does not edit it.

## The Ready stance

`ready.json` is the fighting stance: the sword up and the shield in
front. The body takes it in fighting mode (the weapon out), standing or
walking, and leaves it in the water, in the air and in a dodge roll. Other
players' bodies take it when their weapon is out. Since #270 the game's
third-person body takes it only around a blow: between blows it rests in
the relaxed idle and run (see "The relaxed idle and run"). First person,
and every playground movement but the relaxed ones, show Ready as before.

**The loop plays only while the body stands still** (#232). While the body
walks, runs or sprints, it holds the loop's first key, the still Ready,
and the loop waits at its start. So the walk keeps a still Ready over its
stride, and the tilt of the blade does not play. The change between the
loop and the first key takes the crossfade between `ready` and `walk` in
the blending file (150 ms), and the body standing still again plays the
loop from its first key. This is code in the animator
(`internal/pose/action.go`), not part of the clip, and it holds for any
stance that loops.

```json
{
  "$schema_version": 1,
  "action": "ready",
  "layer": "upper",
  "loop": true,
  "blend_ms": 150,
  "keys": [ ... ]
}
```

| Field | What it is |
|---|---|
| `loop` | `true`: the keys play round and round while the body stands still; while it moves on foot, the stance holds its first key. It has no `phases` and no `hit_ms` |
| `blend_ms` | How long the body takes to go into the stance and out of it, from 0 to 2000 |
| `keys` | As in an action. The first is at 0; the last is the loop's length, and it should be the same pose as the first, so the loop has no jump |

Actions are laid over Ready. **A joint an attack's key leaves out follows
Ready**, so an attack whose first and last keys set no arm joints starts
from Ready and goes back to it, with no blend of its own. An attack that
ends somewhere else fades back to Ready over the crossfade time, and while
the body moves Ready's leg shifts give way to the stride (see "Layers and
crossfades"). The shipped
Ready is design's Ready v2: keys at 0, 1200 and 2400 ms, in which the
elbows, the chest and the sword wrist turn a little and back. Its first
key is the still Ready.

## The relaxed idle and run

On the open world and in the training grounds (#270), the third-person
body rests relaxed in both modes, for the player's own character and for
other players:

| State | What the body does |
|---|---|
| Build Mode, standing | Arms at the sides, hands empty, a slow breath: the shoulders rise and settle, the chest lifts a little, and the arms open with it. The feet stay planted, the hips do not move and the head keeps its angle |
| Build Mode, running | The stride's runner arm swing, unchanged: each arm with the opposite leg, bent at the elbow, larger from a walk to a sprint. Hands empty. The breath fades out as the stride takes over (the blending file's crossfade between `stand` and `walk`) and back in on stopping |
| Fighting Mode, standing | The Build Mode stand and breath, with the sword in the right hand, hanging down and back, and the shield in the left, at the side and facing out. No Ready guard |
| Fighting Mode, running | The Build Mode run, with the sword and the shield held. The sword keeps its angle through the swing; the shield follows the left arm. No combat-run lean or knee bend (see "Grounded leans and settles") |

A clip that does not hit, such as Build Mode's swing (#280), plays in
the relaxed rest with the hands empty: it brings no Ready guard, and the
stride under it goes on.

A blow still plays its approved clip from Ready and back to it. When it
starts, the arms come up from the relaxed pose into the clip, with the
Ready guard coming in under it, over `relaxed.blow_in_ms`; the joints
the clip's first key sets come in over the same time, and so do the
planted feet. The guard stays `relaxed.blow_hold_ms` after the blow, so
the next blow goes on from it, and goes back down over
`relaxed.blow_out_ms`. The clip's clock, and so its hit, is not changed.
The **B** switch crossfades between the two modes over Ready's
`blend_ms` (150 ms); Build Mode hides the held items and Fighting Mode
shows the sword and the shield.

The amounts are values, not clips: the `relaxed` block of
`data/movement/fluidity.json` (see [Movement and combat
fluidity](movement.md)). The code is `internal/pose/relaxed.go`. The game
chooses the rest by the weapon in hand (`pose.RestFor`, by the held
item's family id): the sword and shield rest relaxed, and a starter
weapon with its own clips rests in them (see "A weapon's own rest").
A body whose input gives no rest (`pose.RestGuard`) holds the Ready guard
as before: the playground's clip previews and every tool.

Preview the states in the playground: `build idle`, `build run`, `build
sprint`, `fight idle`, `fight run`, `fight sprint`, `mode switch`,
`fight idle slash` and `fight run slash` (see "The relaxed idle and run"
in [the playground](playground.md)).

## A weapon's own rest

A starter weapon may have its own idle, run and Ready (#341). They are
stance files named after the rest: `<rest>-idle.json`, `<rest>-run.json`
and `<rest>-ready.json`, where the rest is `bow`, `staff` or `censer`
(`pose.WeaponRests`), or a later weapon's id with dashes, as `herb-satchel`.
`pose.RestFor` gives the rest of the weapon in hand by its id.

- **Idle**: the body's carry while it stands, in place of the relaxed
  hang of the sword. It loops on the stance's own clock.
- **Run**: the carry while it runs, blended in with the stride. Without
  a run file the idle's first key is held through the run.
- **Ready**: the guard after a blow, and the first-person hold (its
  `first_person` block), in place of `ready.json`.

A weapon with no file for a part uses the relaxed rest or `ready.json`
for it. The Bow has `bow-idle.json` and `bow-ready.json`; the Fire Staff
has `staff-idle.json`, `staff-run.json` and `staff-ready.json`; the Ember
Censer has `censer-idle.json` and `censer-ready.json`, and the Herb Satchel
the same two.

## Grounded leans and settles

Under every clip, third person draws the leans and settles of grounded
movement (#235): the body leans into a change of speed, leans forward in
the combat run, comes up out of the landing crouch over a set time, and
rises out of a dodge roll. They are values, not clips:
`locomotion` in `data/movement/fluidity.json` (see [Movement and combat
fluidity](movement.md)). They are added to the movement's `Lean` and
`Roll`, and the knees and thighs, before the hips find the ground, so the
feet stay on it. A clip that plays owns the upper body: the leans give
way to it over its crossfades. First person draws none of them. The
combat run's bent knees are a placeholder until design authors the
posture. The relaxed rest (#270) has no combat run: its lean and knee
bend show only while the Ready guard is up for a blow.

## The aim twist

In fighting mode in third person the upper body turns toward the aim
apart from the legs (#235): the chest up to 60° and the neck and head up
to 30° more, never past 90°. The twist is added to the pose's `Twist`
and `NeckTwist` after the clip, so the hips and the feet keep the
movement's way. A clip that plays owns the upper body: the twist gives
way to it over its crossfades. First person draws none of it. The values
are `aim` in `data/movement/fluidity.json` (see [Movement and combat
fluidity](movement.md)).

## Layers and crossfades

`data/blending/blending.json` (issue #202) says how a clip is laid over
the movement while the body moves, and how one clip gives way to the
next. The game, the server and the playground are built with it; the
server only uses clip timing, which the file does not change.

```json
{
  "$schema_version": 1,
  "masks": {
    "default": {"root": 0, "pelvis": 0, "thigh_r": 0, "shin_r": 0, "thigh_l": 0, "shin_l": 0, "torso": 1, "chest": 1, "head": 1, ...},
    "combo": {"pelvis": 1}
  },
  "crossfades": [
    {"from": "*", "to": "ready", "ms": 120},
    {"from": "*", "to": "roll", "ms": 80},
    {"from": "ready", "to": "walk", "ms": 150},
    {"from": "slash", "to": "slash", "ms": 100}
  ]
}
```

### The layer mask

A mask gives each bone (the names in "Joints") a weight from 0 to 1: how
much of the clip the bone takes **while the body moves**. 1 is the clip as
keyed. 0 is the movement under it.

- The body moves when it walks, runs or sprints, is in the air, or is in
  a dodge roll. The weight goes from 1 standing to the mask's weight at
  full speed (2 blocks a second and more).
- **Standing still, every bone takes the whole clip, whatever the mask
  says.** So every clip looks the same standing as it did before masks.
  A test checks this for every shipped clip, in third and first person.
- The shipped default gives the legs, the pelvis and the root 0, and the
  rest 1. So an attack plays on the chest, the arms and the head, and the
  legs keep the stride. The leg shifts of an upper layer (the swing's
  `HipR`, `KneeR`, `HipTwist`) and of Ready give way to the stride. A
  full layer's `Hips` and `Tumble` give way too.
- The shipped file gives the combo its own mask, `"combo": {"pelvis": 1}`
  (#274). While the body moves, the combo's `HipTwist` is laid on top of
  the stride, so the hips and the legs turn with the torso through the
  third hit's clockwise spin. The thighs, the shins and the feet keep 0,
  so the legs keep the walk or run cycle. Hits 1 and 2's small hip turns
  (up to about 24°) show while moving too, as they do standing.
- `bow-leap` and `shield-charge` have masks that give them the root, the
  pelvis and the legs (#478): the skill itself moves the body, so its legs
  are the clip's and not the stride's. Every other clip takes the default
  mask.
- A dodge roll takes the whole body, arms included (#202). An action
  that is playing when a roll starts crossfades into the roll over the
  `roll` crossfade (80 ms), and is not seen again: after the roll the
  body shows the stance until the action ends. A roll that starts
  before the attack's hit **cancels the hit**: it lands nothing (see
  "Fighting" in [design.md](design.md)). A roll after the hit changes
  nothing that landed. The swing's trail stops when the roll takes it
  over. In first person the arms leave the attack in the
  same 80 ms and tuck as they do in a roll with no attack. Walking,
  running, sprinting and jumping are unchanged: the attack plays on the
  upper body and the legs keep the stride.
- The mask is laid on the Ready stance too.
- `"default"` names every bone. A mask named after a clip changes only
  the bones it names, for that clip.

### Crossfades

When one clip gives way to another, the body blends from the first, held
where it was left, to the second over `ms`, with the in-out easing. With
no entry for the pair it snaps, as before crossfades.

| From, to | When |
|---|---|
| an action, the stance (`ready`), `stand` or `walk` | An action ends (or is stopped) and the body goes back to the stance, or to standing or walking with no stance |
| an action, an action | An action starts while the last one fades out: a second swing straight after the first |
| the stance or `stand`/`walk`, an action | An action starts from rest. The shipped file has none of these, so attacks start as before |
| an action (or `*`), `roll` | A dodge roll starts while an action plays, and takes the whole body. `roll` is a `to` only. The shipped file has `*` to `roll` at 80 ms |
| the stance or `stand`, `walk`; `walk`, the stance or `stand` | The body starts moving or stops. This is the time the leg mask takes to go from standing to walking |

- `*` matches any name. The most exact entry wins: both names, then the
  `from` with `*`, then `*` with the `to`, then `*` with `*`.
- `ms` is from 0 to 2000. A pair is listed once.
- A clip that ends with a key that sets no joints already ends where the
  stance is. Its fade back changes nothing to see.

### What is checked

The file is read strictly, as a clip file is: an unknown field, a bone or
clip that is not there, a weight outside 0 to 1, `ms` outside 0 to 2000,
a pair twice, `walk` to `walk`, or `roll` as a `from` stops the program with a message. With
`-data` a mistake keeps the last good file in use. A mask or crossfade may
name only the clips of the same data folder.

## Adding a new movement

A clip file in `data/animation/` (or in a `-data` folder's `animation/`)
whose name no built-in action or stance has is a **new movement**:
`wave.json` is the movement `wave`. No code is needed to make one. The
playground lists it with the other movements, plays it, scrubs and steps
it, and edits it with every tool of the clip editor: keys, easing, undo,
Ctrl S, the onion skin, sheets and first person. `playground -data DIR
-new wave` makes its first file (see "Editing a clip" in [the
playground](playground.md)).

A new movement is any clip this format allows:

| What it is | How it is written |
|---|---|
| Plays once and does not hit: an emote (a wave, a cheer), a hit reaction, a death | No `phases` and no `hit_ms`. Its length is its last key's time |
| Plays once and hits: a combo's next swing, a later weapon's move | `phases` and `hit_ms`, as a built-in action |
| Loops: an emote held, a later weapon's stance | `loop` and `blend_ms`, as `ready.json` |
| The whole body, or the upper body over the movement under it | `layer`: `full` or `upper`, as in every clip |
| Stays down at the end: a death | `"hold": true`, after `hit_ms` (or after `layer` in a clip with no hit). Not in a loop, which never ends |

```json
{
  "$schema_version": 1,
  "action": "fall-down",
  "layer": "full",
  "hold": true,
  "keys": [
    {
      "ms": 0,
      "ease": "in",
      "joints": {}
    },
    {
      "ms": 900,
      "name": "down",
      "joints": {
        "Tumble": -90,
        "Hips": 0.4
      }
    }
  ]
}
```

- `phases` and `hit_ms` go together: a clip that hits has both, a clip
  that does not hit has neither.
- The name is written in small letters, digits, `-` and `_`, and starts
  with a letter. It is not one of the code's movements (`stand`, `walk`,
  `run`, `ready run` and the rest of "Options" in [the
  playground](playground.md)).
- The built-in actions (slash, chop, thrust, block, slam, cast) and Ready
  keep their rules: phases, `hit_ms`, no `hold`.
- The playground shows a new movement that does not hit from standing,
  one that hits from the Ready stance, as the built-in attacks are, and a
  loop held as a stance in place of Ready. A held movement holds its last
  pose through the rest before it plays again.
- A new movement that hits shows its hit moment (`HIT`, the red line) but
  lands on nothing: what an action reaches is code.

**The game plays a new movement only when gameplay code starts it.**
This is not part of #131. For a new gameplay move, the code still needs:

1. **What starts it.** The input, the event or the server message that
   starts the clip: a key or a skill for an emote or a combo, a blow
   landing for a hit reaction, health at 0 for a death. The animator
   plays a clip that plays once with `Animator.Start(pose.Moves["wave"])`.
   A held clip stays until `Animator.Stop()`, which gameplay calls (for
   example on getting up).
2. **What it hits.** For a move that hits: its reach and shape on an
   `Action` in `internal/pose/action.go`, and its place in a weapon's
   skills in `internal/combat`. The server lands the hit at `hit_ms`.
3. **The network.** For a move other players see: a protocol message in
   `internal/proto` and `internal/wire`, and the server's rules for when
   it may play (`internal/server`).
4. **A looping stance.** The game's animator holds only Ready
   (`Input.Ready`), and in third person between blows the relaxed rest
   (`Input.Rest`, #270). Another stance needs a way to choose it in the
   game: `pose.RestFor` is where a weapon's own would be chosen.
5. **A file that must be there.** A built-in move, whose file the game
   needs to start, goes in `Actions` or `Stances` in
   `internal/pose/action.go`; then it keeps a built-in action's rules.

## What is checked

A clip file is checked when the program starts. Anything wrong stops the
program with a message that names the file and the key:

- a field that is missing, misspelled, unknown, or written twice;
- no `$schema_version`, or a version other than 1, checked first (see
  [Tooling](tooling.md));
- an action that does not match the file's name; a new movement's name
  that is a movement of the code, or not written in small letters,
  digits, `-` and `_`;
- `phases` without `hit_ms`, or `hit_ms` without `phases`; a built-in
  action without them, or with `hold`; `hold` not `true`, or in a loop;
- a time that is not above 0, a hit outside the strike, keys out of
  order, or a first or last key in the wrong place;
- a joint that does not exist, or a value outside the joint's least and
  most (for a leg shift in an `upper` layer, outside its shift);
- a stance with phases or a hit, without `blend_ms`, or with `loop` not
  `true`; an action with `loop` or `blend_ms`; `ready.json` written as an
  action, or an action's file written as a stance;
- a sound in `events` out of order, after the clip's end, or with a badly
  written name; an empty `events`; a `vfx`, a `cue`, a `bone` or an `at` in a
  person's clip. That the sound exists is checked by a
  test of `internal/audio` and by `playground -validate`;
- a missing `ease`, an unknown one, or an `ease` on the last key;
- anything after the clip.

A file is never half used.

## Readable in git

The playground writes a clip the same way every time: the fields in the
order above, the keys in time order, each key's joints in the order of the
table above, and two spaces for each level. Each number is written as
short as it can be while reading back exactly as it was held. A test
checks that reading each file and writing it back gives the same bytes.
The slash, the combo and Ready are the exception: they are design's files
as design wrote them (#232), with design's joint order and no newline at
the end. A Save in the playground writes them in the order above; what
they hold does not change.

The first files hold the actions exactly as the code held them before.
Their angles were in radians, so most have many decimals. A value typed in
the pose editor is written as typed.

## A creature's clips

A creature's actions and looping stances are clip files too, one per
clip, in `data/animation/<creature>/`: the Cinderhound's Ember Lunge is
`data/animation/cinderhound/lunge.json`, the Sproutling's Seedling Hop
`data/animation/sproutling/hop.json`. The folder is named after the
creature's folder in `models/creatures` (see "Creatures" in
[models.md](models.md)). The game, the server and the playground are
built with the same files.

Two names mean something to the game (#639); a creature without them does
as it did before they came:

- **`hurt`** is its flinch when a blow does harm. The game plays the whole
  clip in 250 ms, whatever its length, and adds what it turns away from
  its first key to what the body does: the legs walk on, and an attack's
  recovery goes on. The last 30% fades out. So start it on the zero pose.
  It never shows in an attack's wind-up, nor after it, nor with Reduced
  motion.
- **`death`** is its fall, before a defeated creature shrinks away. It
  plays at its own speed. The creature lies as the last key has it while
  it shrinks.

Neither may loop, and the game does not use their `root.forward` and
`root.side`.

The format is a person's clip, with these changes:

- **Joints are named by bone and axis**: `<bone>.<axis>`, as
  `head.pitch` or `fore_upper_l.roll`, in degrees. A bone has the axes
  its `turns` give it, and a value outside a turn's limits is refused.
  `pitch` raises the front, `yaw` turns to the right, `roll` tips the
  right side down; on a mirrored left bone `yaw` and `roll` are flipped,
  so the same number on both sides is a mirror image.
- **The whole creature moves** by four joints of the root:

  | Joint | Least | Most | What it is |
  |---|---|---|---|
  | `root.up` | −8 | 8 | Blocks above where it stands: a leap, a crouch, sinking under water |
  | `root.forward` | −16 | 16 | Blocks forward. In an attack it is the travel: see below |
  | `root.side` | −16 | 16 | Blocks to the right. Not in a clip that hits |
  | `root.squash` | 0.25 | 2 | A scale up and down, about the ground: below 1 squashed, above 1 stretched |

- **`layer`** is `full` (every bone) or one of the creature's `layers`.
  A key may set only the bones of its layer, so a wings loop can play
  under a bite.
- **`hit`** (optional, after `hit_ms`) is the ground the hit covers:
  `{"shape": "circle", "radius": 1.5}` (up to 16 blocks), or
  `{"shape": "strip", "length": 6, "width": 1.5}` (a strip from the
  creature's middle, up to 32 blocks long and 16 wide).
- **`leap`** (optional, `true`, after `hit`): the creature lands on the
  middle of a circle, wherever its target stood. Its `root.forward` keys
  are drawn for a leap as long as their last value, and stretched.
- **`hides`** (optional, before `events`) are bones that do not show for a
  part of an action, with all that hangs on them:
  `{"bones": ["sling"], "from_ms": 170, "to_ms": 3370}`. It is for what the
  creature has put away to have its hands free.
- **The telegraph rule.** A clip with a `hit` winds up for at least 400
  ms (`windup_ms`), or it is refused. The playground warns under 600 ms.
  An attack with `Unmarked` (`internal/creature/attack.go`) shows nothing on the ground: its wind-up and what it throws are the
  warning. It is for an ordinary attack only. The Acorn Slinger's Acorn Lob is the first.
- **`events`** are written before `keys`, as a person's. An event is a
  sound, or an effect or a cue at a bone: see
  [below](#effects-and-cues-at-a-bone).
- What a key leaves out follows what is under the clip, as for a person:
  the creature's gait. The built-in attacks set every joint in every key,
  as the design's key lists did: each key is a whole pose.
- A bone's turns are made in the order its `turns` give them.
- A looping stance is written as a person's (`loop`, `blend_ms`), with no
  `hit` and no `leap`.

```json
{
  "$schema_version": 1,
  "action": "lunge",
  "layer": "full",
  "phases": {
    "windup_ms": 800,
    "strike_ms": 1400,
    "recover_ms": 400
  },
  "hit_ms": 800,
  "hit": {
    "shape": "strip",
    "length": 6,
    "width": 1.5
  },
  "keys": [
    {
      "ms": 0,
      "name": "stand, the telegraph appears",
      "ease": "out",
      "joints": {
        "root.up": -0.0005,
        "root.forward": 0,
        "body.pitch": 0,
        "head.pitch": 0
      }
    }
  ]
}
```

### A creature's attack

The clip of a creature's sparring attack is its one source of timing: the
server runs the attack, and the game draws it, from the same file
(`creature.Attack`, filled from the clip when the program starts). Which
clip is a creature's attack, and the attack's range, harm and cooldown,
are in `internal/creature/attack.go`.

- The hit is at `hit_ms`: the server's hit, and the moment the ground is
  full. It is the end of the wind-up (`windup_ms`) or a little later,
  inside the strike: the Bog Goblin Mage's Staff Bolt winds up for 650 ms
  and hits at 760 (#567).
- The creature is open (the stars) from the hit to the end of the strike;
  the recovery follows.
- `root.forward` is the travel: the server moves the creature along it.
  It moves at one speed between two keys, whatever their `ease`. It is 0
  until it starts, after 0 ms and before the hit, and it may go on a
  little after the hit, as the Lunge's skid does. A key that leaves it
  out is at 0.
- The ground is the clip's `hit`: a strip runs from the creature toward
  where its target stood, a circle is centred there.
- Changing the clip changes what the server does; the protocol is not
  changed.

The shipped clips hold the Ember Lunge and the Seedling Hop exactly as
the design's key lists in code did (#131): each joint the design's list
left out is written at rest, and a height is written as `root.up`, the
height less the design's standing height. A test checks that the
creatures still draw so, until their files change.

### Effects and cues at a bone

A creature's clip may start an effect or a cue at one of its bones
(#557). They are timed events, in `events` with the clip's sounds:

```json
"events": [
  { "ms": 120, "sound": "creatures.hound_growl" },
  { "ms": 300, "cue": "glint", "bone": "head" },
  { "ms": 780, "vfx": "barf_lob", "bone": "jaw" }
],
```

- An event has one of `sound`, `vfx` and `cue`. For two things at the same
  moment, write two events with the same `ms`.
- `ms` follows the same rules as for a sound: in time order, not after the
  clip's end (in a loop, before it), at most 32 events.
- `bone` names a bone in the creature's rig. Every `cue` and every `vfx`
  except a ground effect needs one. A sound has none. The effect starts at the bone's
  joint, as the bone is posed at that moment. To start it at another
  place, such as the middle of the mouth, give the creature a bone there.
- **`"at": "ground"`** in place of `bone` starts a `vfx` in the middle of
  the circle that the attack hits, a little above the ground:
  `{ "ms": 1250, "vfx": "bog_hex", "at": "ground" }`. It is for a hit far
  from the creature's body. Only a clip whose `hit` is a circle may have
  one, at `hit_ms` or later: until the hit, the telegraph is the only thing
  that shows on that ground. If another attack reuses the clip, it plays
  the ground effect only if that attack also hits a circle.
- **`vfx`** is the name of an effect of
  [abilities.json](#ability-effects) or of a weapon's effect file. It plays
  what that effect shows at its hit, once, and leaves out what it draws on
  the ground. An effect that shows nothing in the air at its hit has no
  name here.
- A creature's own effects are in the optional `creatures` section of
  `abilities.json`, after `abilities`: a name, and its `emitters`. Each
  emitter has `"attach": "socket"`, `"socket": "bone"` and
  `"when": "cast_start"`, or `"when": "after"` to follow another. With
  `"aim": "facing"` it flies the way the bone's +X points: the creature's
  front, turned with the bone. No name of `abilities` may be used again,
  and nothing may lie on the ground. The shipped file has the bog
  creatures' five (#567), in toxic lime, the Mossy Meadowlands' nine
  (#570), in chestnut, gold, meadow green, stone and pastels, the Goblin
  Crags' six (#575), in grey stone, dark iron and crystal cyan, the
  Whispering Amberwood's five (#576), in pale gold, honey, bark brown and
  deep russet, and the mountain's six (#578), in amber, pale blue and the
  grey of stone. Only the lit fuse of `bomb_lob` has danger orange:

  | Effect | What it shows | Made for |
  |---|---|---|
  | `barf_lob` | clots of slime thrown forward, that arc over and fall | Barf Hound's special, at three jaws |
  | `blob_spit` | one wet glob with drips | Barf Blob's special, at the jaw |
  | `bog_bolt` | a thin, fast, straight bolt | Bog Goblin Mage's attack, at the staff's tip |
  | `bog_hex` | a cloud that bursts out all round | Bog Goblin Mage's special, on the ground of its circle |
  | `bog_slam` | slime, clods of peat and mist | Swamp Bear's special, at both paws |
  | `acorn_shot` | one acorn thrown straight, with a gold trail | Acorn Slinger's attack, at the sling's tip |
  | `acorn_scatter` | three acorns that fly off on different sides | Acorn Slinger's special, at the sling's tip |
  | `ruin_stomp` | stone chips, moss, dust and pale gold sparkles all round | Mossy Ruin Golem's special, at both forearms |
  | `pollen_pop` | a ring of gold and green pollen | Sproutling's special, at the body |
  | `bramble_burst` | leaves and dry thorns all round | Brambleback's special, at the body |
  | `prism_dart` | a small glowing pastel orb with a trail | Glasswing Moth's attack, at the head |
  | `prism_dust` | a ring of pastel glass panes and sparkles | Glasswing Moth's special, at the body |
  | `vine_snap` | a small crack of leaves and petals | Vine Lash's attack, at the right vine |
  | `petal_whirl` | a ring of petals and leaves | Vine Lash's special, at the body |
  | `crag_slam` | dust, slate and pebbles all round, 3.5 blocks | Crag Troll's special |
  | `crystal_slam` | cyan crystal shards and dust all round, 4 blocks | Crystal Troll Boss's special |
  | `bomb_lob` | one iron bomb with a lit fuse, thrown in a low arc | Goblin Sapper's attack, at the bomb |
  | `big_bomb` | a pale burst, smoke and iron scraps all round, 3 blocks | Goblin Sapper's special, where it hits |
  | `crystal_bolt` | one cyan shard, fast and straight, that breaks at the end | Goblin Shaman's attack, at the staff's tip |
  | `crystal_hex` | cyan mist, shards and stars all round, 3 blocks | Goblin Shaman's special, where it hits |
  | `ember_spark` | a golden bolt with a short trail, that bursts 6 blocks ahead after 120 ms | Shrine Wisp's attack, at the body |
  | `lure_flash` | a pale gold ring and sparkles, out to 3 blocks | Shrine Wisp's special, at the body |
  | `root_slam` | bark, soil, roots and a ring of dust, out to 4 blocks | Amber Treant's special, on the ground of its circle |
  | `spore_flash` | a puff and a ring of glowing honey spores, out to 2.5 blocks | Lantern Myconid's special, at the cap |
  | `wing_gust` | leaves, feathers and a ring of wind, out to 3.5 blocks | Elder Owlbear's special, on the ground of its circle |
  | `ember_bolt` | one small amber fire-bolt, fast and straight, that bursts at the end | Skeleton Mage's attack, at the staff's tip |
  | `lava_ring` | a ring of amber flames within a 3-block radius | Skeleton Mage's special, on the ground of its circle |
  | `chill_pulse` | a pale-blue ring of mist and stars within a 3-block radius | Keep Phantom's special, at the body |
  | `spark_breath` | a narrow cone of amber sparks | Cinder Hatchling's special, at the jaw |
  | `stone_slam` | stone chips and dust all round, 3.5 blocks | Obsidian Gargoyle's special, on the ground of its circle |
  | `dread_slam` | heavy ash, slabs and amber sparks all round, 3.5 blocks | Ashen Dread Knight's special, on the ground of its circle |

  An emitter has no way to spread its pieces evenly. `acorn_scatter` has
  two unseen motes that each choose a way (`alpha` 0, for 1 ms). Two acorns
  follow the first, one `facing` and one `back`, and the third acorn
  follows the second.

  The Crags' four bursts fill the circle of their hit and do not leave it,
  if they start in its middle, as `"at": "ground"` does. The two shots do
  not pass the far end or the sides of a strip of 6 x 1.5 blocks. A shot
  flies the way the bone points as it starts, and a swinging arm turns
  fast: `bomb_lob` starts at 780 ms and `crystal_bolt` at 730 ms of their
  clips, just before the hit, while their bones point ahead and level. At
  the hit itself both bones already point down.

  The five of the amberwood are made for one attack each. `ember_spark`
  starts 120 ms before its hit, so that it arrives with the hit, and flies
  straight along the strip that the telegraph shows. The others start at the
  hit and stay inside its circle. Reduced motion halves the speeds, so there
  the spark bursts halfway and the rings are smaller.


  The mountain's rings and slams spread out within the listed hit radii
  when started at the centre. `ember_bolt` stays in a strip
  of 6 x 1.5 blocks and `spark_breath` in one of 4 x 2.5. Both fly the way
  the bone points as they start, and at the hit itself both bones point at
  the ground. So `ember_bolt` starts at 730 ms and `spark_breath` at 988 ms
  of their clips, just before the hit: do not round them. Low quality draws fewer motes.
  Reduced motion halves their launch speed, so the rings and shots travel
  less far and the bolt bursts closer to the staff.
- **`cue`** is one of a short list: `glint`, a small pale star, and
  `flare`, a warm glow with a few sparks. It says "watch this part". Its
  look is in the `cues` section of `abilities.json`: always in the air, no
  flash, and at most 1.5 blocks from the bone, so it is never taken for
  the ground of a hit. The ground telegraph stays the only sign of where
  and when a hit lands, and a cue never changes it.
- The effect stays where it started; it does not follow the bone. For a
  creature that runs, put a cue in the part of the wind-up where it stands.
- It is drawn a little nearer the eye than the bone, so the body does not
  hide it.
- It follows the player's effects quality (off draws none) and Reduced
  motion, as other effects do.

**What plays in the game.** Only the clips of a creature's attack and of
its [special](#a-creatures-special) show their effects and cues in the
game: the special's when it makes its special, the attack's
for every other attack. An event after the hit plays too. When the game stretches
the clip to a longer wind-up, or to another attack of the creature, their
times stretch with it. Each starts once in an attack. A cancelled attack
and a defeated creature start no more. One that a slow frame misses by more
than 250 ms is left out. The events of a creature's other clips show only
in the playground. The sounds of a flinch and a fall play too: see
[Sound](audio.md#sounds-in-a-clip).

The server reads these events with the clip and does nothing with them: no
hit, harm, time, message or saved world changes.

**In the playground**, the window plays the effects and cues of the
creature's clip, marks the bone with a small pink cross that fades in 250
ms, and lists the clip's events with their times on the right. The crosses
and effects are in every picture of the window (`-snap`, `-frames-out`) and
in a sheet of the attack (`-motion attack -out`). They are hidden while the
creature is posed by hand. The same moment always shows the same picture.
The clip editor keeps the events, and undo brings them back.

`playground -validate` checks the names of effects with the effect files
in the folder, or the built-in ones, and lists the names there are.

### A creature's special

A creature may have a second attack with a clip of its own, by habit
`special.json` (#567). The four of the Bubbling Bog have one, six of the
Mossy Meadowlands' seven (the Meadow Snake has none), the five of the Goblin
Crags (#575), the five of the Whispering Amberwood (#576) and the mountain's
six (#578). It takes three lines of code beside the clip:

- its `Attack` in `internal/creature/attack.go`: name, number, `Range`,
  `Harm` and `Cooldown`. Its ground and times come from the clip, as an
  attack's do. A circle is centred where the target stood; with
  `Around: true` it is centred on the creature;
- its row in `specialClips` there: the attack, the creature's folder and the
  clip's name. `Kind.Special` and `Kind.SpecialClip` are set from it;
- `special` in the creature's `manners` row (`internal/server/brain.go`).

**When the server starts it** (`pickSpecial`; Design confirmed the rule).
When the creature's next attack may start, it starts
its special if all of these hold, and otherwise the attack it would have
started anyway:

1. It has made another attack since its last special. So it never opens a
   fight with its special, and never makes two in a row.
2. The special's `Cooldown` is over. It counts from the end of the last
   special's recovery, and a special that was broken off is used up too.
3. The target is within the special's `Range`, in a dungeon too.
4. It is not a lob while the creature is held from throwing.
5. If it is a leap, nothing is in its way (`canLeap`): no wall, no raised
   thing, and no edge the creature may not cross (#578). The Obsidian
   Gargoyle's Stone Slam is the only one. A wall that comes up after it has
   started stops the creature there; the hit stays on its circle.

Nothing is random. The wait before the next attack is the same after a
special as after the creature's attack: a special's `Cooldown` is only its
own. The game knows which clip to play from the attack's number in
`WindUp`. A creature with no special attacks as it always did.

A creature whose next special is `Around` itself walks nearer first when its
target is farther than the special's `Range` (#570): otherwise one that
fights from afar would never make it.

### An attack for the open land alone

The Sproutling and the Brambleback have two attacks each (#570). In sparring,
the dungeons, the wards and the quests they keep `hop.json` and `roll.json`,
as they were. On the open land they are kinds of their own
(`MeadowSproutling`, `MeadowBrambleback`) with the same model, and attack
with `attack.json` and `special.json`. The rows are in `wildClips`
(`internal/creature/attack.go`), which sets `Kind.Wild` and `Kind.WildClip`.
`openLandKind` (`internal/server/meadow_creatures.go`) gives the number a
pack on the open land takes for a folder's name.

The clip editor's changes to `special.json` give the special its new times,
as with the attack's clip.

### What is checked in a creature's clip

Everything that is checked in a person's clip, and:

- a joint whose bone the creature has not got, an axis the bone does not
  turn about, or a value outside its limits;
- a layer the creature has not got, or a joint outside the clip's layer;
- an event with none, or more than one, of `sound`, `vfx` and `cue`; a
  `vfx` with neither `bone` nor `at`, a `cue` with no `bone`, a bone the creature has not
  got; a sound with a `bone`; a cue that is not in the list; an `at` that
  is not `"ground"`, or that is with a `bone`, on a sound or a cue, in a
  clip whose hit is not a circle, or before the hit;
- a `hit` with an unknown shape, a field its shape does not have, or a
  size out of range; a wind-up under 400 ms in a clip with a `hit`;
- a `leap` without a circle, or whose `root.forward` does not end ahead
  of where it starts; a `root.side` in a clip that hits;
- for the clip of an attack: no `hit`, a hit not at the end of the
  wind-up, or a travel that does not start after 0 ms and before the hit.

A creature's clips are written by the same rules as a person's (see
"Readable in git"), each key's joints in the order of the creature's
bones and turns, with the root's moves after the root's own turns.

## Effect settings

How a hit looks and feels is kept in the files of `data/effects/`:

- `impact.json`: the hit-stop, the camera shake, the ground flash, the
  shape on the ground and the training dummy and the flash of light,
  tuned per kind of hit. Version 3 (#203) dropped `cracks`: the ground
  really carves.
- `vfx.json`: the other effect numbers, which the code held until #207:
  how fast the shake turns, how white a struck thing flashes and how fast
  it rocks, and how high the flash and the marks lie. Version 3 (#203)
  dropped `crack_depth` and added `decals`.
- `emitters.json` (#204): what each hit throws up (debris, dust, sparks,
  grass blades, wood splinters), per move and per ground, and the caps of
  each effects quality.
- `marks.json` (#204): the swing's trail, the slam's crack ring and
  ripple, the Cinderhound's scorch and embers, a creature's defeat, and
  what each effects quality keeps of them.
- `abilities.json` (#353): the effects of the weapons' abilities, see
  "Ability effects" below.
- `beats.json` (#479): the rules every effect shares, see "The four
  beats" below.
- `loot.json` (#604): the light over a dropped piece of loot, per rarity, see
  "Loot on the ground" in [ui.md](ui.md#loot-on-the-ground).
- `feel.json` (#356): the hit-stop and the camera shake of the Bow's,
  the Fire Staff's and the Ember Censer's own hits, per weapon and per
  hit (see "How each weapon's hits feel" below). The Sword & Shield's
  are `impact.json`'s kinds.
- `carve.json` (#203): carving the floor of a combat place: how many
  layers each material gives to a light and a heavy hit (`materials`),
  and how much lighter or darker its cut faces are than its tile
  (`exposed_percent`: sand -12, dirt -10, stone 8; grass shows the dirt
  tile and takes none; any other block is refused one),
  each move's footprint as zones (`moves`: an `ellipse` with `ahead`,
  `right`, `along` and `across` radii, or a `path` with a `width` over
  the `last` blocks of a creature's travel, each with its `layers`; a
  move of paths only may grow in `grow_steps`, 2 to 8, from its hit to
  `grow_ms` later, at most 1000, so every step comes before the attack's
  recovery ends: the Cinderhound's furrow, 4 steps over
  300 ms), the
  caps and protected spots of each place (`grounds`, `dungeon`,
  `most_blocks_per_chunk`), the regrow times and look (`regrow`: after
  `after_ms` with no carve the block heals; it rises over `grow_ms`, 800,
  under the mend shimmer `shimmer_colour`, `#58C4FF`, at
  `shimmer_share`, 0.4, fading in and out over `shimmer_fade_ms`, 120, at
  most half of `grow_ms`), how often grown
  back blocks are told (`healed_batch_ms`) and the network budget
  (`budget`). The server reads it when it starts: the game's own server
  takes it from `-data` then, a separate server always uses the built-in
  file. See "Carving" in [Architecture](architecture.md).

The game and the playground are built with them. "Combat impact" in the
[user interface standards](ui.md) says what each effect does.

Each name ends in its unit: `_ms` milliseconds, `_px` pixels of a 720 high
screen, `_blocks`, `_blocks_s` blocks a second, `_blocks_s2` blocks a
second a second, `_radians`, `_turns_s` turns a second, `_degrees`. A
`_share`, an `opacity` or a `_fill` is from 0 to 1. A pair is the least and
the most, or the start and the end. A colour is written `#RRGGBB`.

| Part | What it holds |
|---|---|
| `kinds` | For `light` (a swing on a target), `heavy` (the slam on a target), `ground` (the slam in the ground), `creature` (a creature's attack: the shake of the player it hurts), and `stone` and `crystal` (the swing's tip on stone and a crystal breaking: in the data, not yet made by the game, #206): the hit-stop (`hold_ms`), the shake (`shake_px`, `shake_ms`) and its ground flash (`flash_ms`, 0 for none) |
| `flash` | The ground flash: its colour and how opaque it starts |
| `ground_shape` | The colour of a friendly shape and its edge, how opaque its fill is while aimed, during a blow and at the hit, how long the hit glows and fades, and the flash of the pale line on release: its width (`release_line_blocks`, above 0, at most 0.25), hold and fade |
| `target` | How long a thing that is hit is drawn white, and how long and how far the dummy rocks |
| `lights` | The flash of light (#205). `most_by_quality`: how many lights shine at once with `high`, `low` and `off` effects (`high` at most 4, the most the shaders take; `low` at most `high`; `off` at most `low`). `kinds`: for each kind above, its light: `colour` at its middle and `edge_colour` at its reach, `radius_blocks`, `lift_blocks` above the place it is lit from, `peak` (0 for no light), and its curve: up over `attack_ms`, held for `hold_ms`, then out to 0 at `length_ms` from its start, as `ease` says (`linear`, `quad` or `cubic`) |

`vfx.json`, with the same rules for names (`_hz` is turns a second,
`_parts` is parts of a block: eighths, one world part each):

| Part | What it holds |
|---|---|
| `shake` | How fast the shaken view turns to the side (`side_hz`, 23) and up and down (`up_hz`, 17). How far and how long is per kind, in `impact.json` |
| `target` | How white a struck thing flashes (`flash_white_share`, 0.8: each colour is mixed this far toward white) and how fast the dummy's rock swings (`rock_wobble_radians_s`, 30) |
| `ground_flash` | How far above the ground the flash lies (`lift_blocks`, 0.02) |
| `decals` | How far above the ground the crack ring and the scorch lie (`lift_blocks`, 0.01). A crack of the ring lies over the carved floor under it |
| `build_pop` | The pop of blocks placed in Build Mode (#280): they grow from `start_scale` (0.85, 0.5 to 1) of their size to their whole size over `grow_ms` (60, 0 to 500), easing out, about the middle of what was placed. `grow_ms` 0 shows no pop; Reduced motion shows none either |

`emitters.json` (`cmd/internal/impact/emitters.go`), with the same rules
for names:

| Part | What it holds |
|---|---|
| `quality` | For `high`, `low` and `off`: at most `debris_per_hit` pieces a hit, `debris_on_screen` pieces at once, `puffs_on_screen` dust puffs and `bits_on_screen` sparks, blades and splinters. Each is at most the one above it. The flash and the carving show at every quality |
| `cap_shrink_ms` | How long the oldest piece takes to shrink away when a cap is passed (300) |
| `debris` | `edge_shade`: how bright a piece's edges are against its faces (0.55) |
| `in_telegraph` | Inside an enemy's active telegraph: the most opacity dust has (`dust_opacity_most`, 0.3), the share of pieces kept (`debris_share`, 0.6), and whether sparks (`sparks`) and the ground flash (`ground_flash`) show (both `false`) |
| `moves` | Every hit by name: `swing` (the blade tip in the ground), `swing_target`, `slam`, `slam_target`, `sproutling_land`, `cinderhound_skid`, `brambleback_roll`, `dodge_start`, `dodge_end` and `build_break` (a break in Build Mode, #280: 8 bits of the broken block from the bottom of what broke, `colour` `ground` being the broken block). Each has `at_blocks` (where it starts, forward and to the right of the hit's place), `extras` (which column of the ground's extras it adds: `swing`, `slam` or `none`) and its `emitters`. Every move must be there; there is no default |
| `materials` | Every ground by name: `sand`, `dirt`, `grass`, `stone`, `brick`, `wood`, `snow` and `metal`. Each has `blocks` (the game's block names it covers; a block is in one list at most) and the emitters it adds to a `swing` and to a `slam` |

An emitter: `kind` (`debris`, `dust`, `blade`, `spark`, `splinter`,
`ember` or `sparkle`; an `ember` only in `marks.json`'s `embers`),
`count`, `from` (`disc` round the hit's place, or `shape`, the squares of
the blow's shape) with `radius_blocks`, `aim` (`away` from the striker,
`facing`, `back`, `sides` or `around`) with `spread_degrees` and, for a
lean toward the aim, `bias_share` within `bias_degrees`; speeds
`out_blocks_s` and `up_blocks_s`, `gravity_blocks_s2`, `bounce_shares`
(one share a bounce; empty for none), `life_ms`, `shrink_ms` (its last
part, shrinking), `spin_turns_s`, `size_blocks` (x, y, z), `grow_blocks`
and `rise_blocks` for dust, `colour` (`ground` or `#RRGGBB`),
`tail_colour` for a spark's or an ember's cooling end, `opacity`, `brightness_jitter`,
`flutter_degrees_s` for blades and splinters, and `delay_ms` with
`wave_blocks_s` for a wave of dust out from the middle.

`marks.json` (`cmd/internal/impact/marks.go`), with the same rules for
names:

| Part | What it holds |
|---|---|
| `trail` | The swing's trail: laid from `from_ms` to `to_ms` of the swing (250, 400), each piece lasting `segment_ms` (120); `tip_width_blocks` (0.18) from the tip along the blade, never past `blade_share` (0.6) of the blade; `inner_colour` and `inner_opacity` (`#FFF4DC`, 0.85) by the hand, `outer_colour` and `outer_opacity` (`#D9A441`, 0.5) at the tip |
| `crack_ring` | The slam's ring: it grows over `grow_ms` from the hit (0 to 60) to `radius_blocks` (1.75); cracks within `stage_2_within_blocks` (1) show the second picture; `rings`, each band's `radius_blocks`, crack `count` and `size_blocks`; `stay_ms` (20000) and `fade_ms` (800) |
| `ripple` | The slam's ripple: `lift_blocks` (0.35), `speed_blocks_s` outward (12), `up_ms` (70, ease-out), `down_ms` (170, ease-in), `bounce_blocks` (0.03, at most the lift) over `bounce_ms` (90); `end_ms` (520): the last square finishes by this long after the hit, so the wave goes out faster than `speed_blocks_s` when it must. It is at least `up_ms` + `down_ms` + `bounce_ms` + 1 |
| `scorch` | The Cinderhound's streak: `colour` and `opacity` (`#3A2A22`, 0.45), `width_blocks` (0.9), `speckles` (24) of `speckle_blocks` (0.08) in `speckle_colour` (`#FF8A24`) that cool over `cool_ms` (1000); each part of the streak stays `stay_ms` (6000) at full strength from when it is laid, then fades over `fade_ms` (1000) after that; the fade is not inside the stay, unlike the crack ring's |
| `embers` | From `from_ms` to `to_ms` after the hound's hit (0, 1400), every `every_ms` (100), its `emitter`, of kind `ember` |
| `defeat` | `shrink_ms` (200), how long a defeated creature takes to shrink away; its `emitters` start `lift_blocks` (0.3) above its feet: 8 cream dust puffs and 6 pale blue sparkles. No embers |
| `quality` | For `high`, `low` and `off`: `trail_share` (the share of the trail's pieces kept: 1, 0.5, 0), `ripple` (`true`, `true`, `false`) and `embers_on_screen` (64, 32, 0). Each keeps no more than the one above it |

### Ability effects

`abilities.json` (#353, `cmd/internal/impact/abilities.go` and
`abilityfx.go`) holds the effects of the weapons' abilities: what
follows an arrow or a bolt, loops over a circle on the ground, sits at
the weapon's tip or the hand, or fires once when an ability is cast,
ends or hits. Same rules for names as above. Since #355 every ability
effect is here: the game draws no effect of light in code, so an ability
the file leaves out shows none. Swing, Shield Slam and Dodge were
already data (`emitters.json`, `impact.json` and `vfx.json`, above). The
arrow's shaft and feathers, the bow's string and the circles' edges are
the things themselves, not effects, and stay in code. In the playground,
`-vfx NAME` shows each and `-vfx-sheet FILE` all of them ("Reviewing
effects" in [playground.md](playground.md)).

| Part | What it holds |
|---|---|
| `quality` | For `high`, `low` and `off`: `motes_on_screen` (1200, 500, 0), the most motes and ribbon points at once of every ability together (past it no new one starts until one ends), `rate_share` (1, 0.5, 0), the share of each emitter's `rate_s` and `count` kept, `glow` (`true`, `false`, `false`), whether the soft halos show, and `decals` (`true`, `true`, `false`), whether the pictures on the ground under an area show. Each keeps no more than the one above it |
| `reduced_motion` | What Reduced motion keeps: `rate_share` (0.6) of the rates and counts, `flicker_share` (0.25) of each flicker, and `sway_share` (0: flames stand still, #479) of each sway and spin. Colours and places stay: they tell the player where an ability is |
| `abilities` | By name: `arrow`, `power_shot` (an arrow drawn past the tap) and `volley` (#606), `rain_of_arrows`, `fire_bolt` (the Lantern Bolt), `arcane_nova` (#606), `burning_ground`, `hearth_mend`, `sanctuary_pulse` (#606), `ring_of_embers`, `weak_glow` (the Nature Elemental's glow while weak: its area is round its body, its socket its core), `double_spark` (the ×2 spark on its weak spot, at `cast_start`), `bow_draw` (the Bow's full draw, at `cast_start`, its socket the nock), and the weapon skills' own (#371 S5, the list in [skills.md](skills.md), "Effects"): `shield_raise` (its area the guard's arc, a `cone`), `shield_bang`, `spin_slash`, `shield_charge` and `leap_back` (they ride with the dash), `triple_shot`, `piercing_arrow`, `snare` (round a held enemy's feet), `fire_ring`, `flame_line` (each circle along the strip), `fireball`, `fireball_burst`, `meteor_fall` (a projectile from the sky to the circle over the cast), `meteor`, `warm_glow`, `ember_shield`, `ember_ward` (a ring round a warded keeper), `drowsy_smoke` and `rekindle`. A skill's circle round the body, shield, ward, dash or hold is an area whose `cast_start` is its start and `cast_end` its end. Each has its `emitters`, at most 16. Another name is refused |
| `creatures`, `cues` | Optional (#557): the effects of creatures' own that a clip's `vfx` may name, and the look of the two cues, `flare` and `glint`. See [Effects and cues at a bone](#effects-and-cues-at-a-bone) |

An ability's emitter:

- `kind`: `ember` (a glowing speck), `mote` (a soft round light with a
  halo), `spark` (a streak along its flight, `stretch` times as long as
  it is wide), `sparkle` (a small star), `flame` (a tongue of flame
  standing up, `stretch` times as tall as it is wide, its tip swaying
  `sway_blocks`), `ring_wave` (a band on the ground, its radius the
  size and its width `stretch` of it), `glyph` (a rune on the ground),
  `ribbon` (#354: a band that faces the eye and follows a projectile or
  a socket; `rate_s` is the points it lays a second and `life_ms[2]`
  how long each lasts, so how long the ribbon is; its `size_blocks`,
  `alpha` and `colour` run from its head to its tail) or `decal` (#354:
  a picture on the ground under an area, `when` `always`, as long as the
  area lasts; its curves run over the area's life, its size as a share
  of the radius; `pulse_ms` and `pulse_share` make it breathe, and
  `spin_turns_s` turns it). All are drawn see-through, so cream and gold
  stay cream and gold over grass (#355); only the halos (Glow, below) add
  light.
  None writes depth: an enemy's telegraph shows over them. A decal lies
  in small squares just over the ability's circle, each on the ground
  under it, so it follows carved ground down.
- **Pictures** (#354). Each kind is drawn with a picture from a small
  pixel-art sheet the game makes in code (`cmd/internal/impact/sprites.go`):
  `dot`, `ember` (2 frames), `star` (2), `ring`, `rune` (3), `flame`
  (4) and `rune_ring`. They are white, so the emitter's `colour` tints
  them. `sprite` picks another than the kind's own; `frames_s` plays its
  frames as a flipbook, so many a second (left out, each keeps one frame
  picked at random). Sparks and ribbons are soft streaks, with no
  sprite.
- **Glow** (#354). `glow_size` (1 to 8) and `glow_share` (0 to 1) draw a
  soft halo round each, that many times as large and that share as
  opaque, adding light; a ribbon's is a wider, fainter band under it.
  Only qualities with `glow` draw them: Low and Off draw none.
- `attach`: `projectile` (it follows the arrow, bolt or wave; with
  `back_blocks`, least and most, it starts that far behind the head;
  with `across_share`, least and most, as shares of half the
  projectile's width from its middle, -1 left and 1 right, it is spread
  across it, and `bow_blocks` sweeps its edges back by that much times
  the share squared: a share of the width, #355),
  `area` (the ability's circle, as large as the ability makes it: `area`
  is `circle`, `ring` or `cone` with `cone_degrees` ahead, and
  `area_share` how far out, as shares of the radius) or `socket`
  (`socket` is `weapon_tip` or `hand`).
- `when`: `loop` (all the time the thing it follows lasts, `rate_s` a
  second; a projectile's loops stop when it hits) or once, `count` of
  them (1 to 500), at `cast_start`, `cast_end`, `hit` (where a
  projectile hits; only a projectile hits) or `after` (#355): where each
  mote of the emitter `after` names (from 1, one of the same ability's,
  of motes, not itself `after`) ends, `count` of them start, `attach`
  `projectile`, their head that place. Rain of Arrows' puffs land so.
- Where and how each moves: `lift_blocks` (least and most, #355: it
  starts this far above where it would, or below under 0),
  `jitter_blocks` (a random way, up to this far), `aim` (`up`, `down`,
  `out` from the middle, `back` against the flight, `facing` along it,
  or `around`) within `spread_degrees`,
  `speed_blocks_s` (least and most), `rise_blocks_s2` (pushed up all its
  life; below 0, down), `drag_s` (it keeps e^(−`drag_s` × seconds) of
  its speed) and `life_ms` (least and most).
- Over its life, each with 2 to 4 stops evenly spaced from its start to
  its end: `size_blocks`, `alpha` (0 to 1) and `colour` (`#RRGGBB`). So
  an ember can cool from cream to amber, and a flame lick upward and
  thin out. `flicker_share` dims it by up to that share, flickering;
  `spin_turns_s` turns a glyph or a sparkle.
- **The colour rule.** A player's ability may not use the enemies'
  danger orange or red: `#FF8A24`, `#FF5A1F`, or any strong bright
  colour of a hue from red to orange (copper too), at a stop or on the
  way between two stops. The amber gold `#D9A441` and the golds are
  fine. The file is refused with the stop, for example
  `abilities.fire_bolt.emitters[1].colour[3] #FF8A24: a player's effect
  may not use the enemies' danger orange or red (#FF8A24 or near it)`.
  Every ability today is the player's; an enemy's may use them.

The game tells the effects where each shot and circle is every frame,
when it hits and, by no longer telling of it, that it is over; the same
for the boss's glow and each ×2 spark (`garden.go`) and a full draw
(`draw.go`). A run's motes are
scattered from its ability and the server's number of the shot alone,
so every keeper sees the same effect, a friend's with fewer of the same
motes and cubes (#479). Each group of pictures is drawn in
one batch. Four keepers fighting (each a Lantern Bolt every 0.4 s, a
Burning Ground and a Ring of Embers) keep at most about 620 motes and
ribbon points on High and 320 on Low, well under the caps
(`TestFourKeepersStayUnderTheCaps`, `BenchmarkFourKeepersCasting`). A `-data` folder's
`abilities.json` is read like the other effect files, and a change to it
takes effect on effects already showing.

### The four beats

`beats.json` (#479, `cmd/internal/impact/beats.go`; the design is
[The effects language](storyboards/effects.md)) holds what every effect
shares, whoever made it.

| Part | What it holds |
|---|---|
| `release_ms`, `hit_ms` | A blow's release starts `release_ms` (100) before its hit; all before it is the gather. The hit lasts `hit_ms` (150) at every level; the leave comes after it |
| `growth` | The stages of the look by the weapon's level: from 1, 5 and 10. Each has `size_share`, `count_share` and `halo_share` for the motes and `cubes_share` for the ground's cubes (1, 2.5, 5). A ring and a decal on the ground never grow: friends have learned the shape |
| `friend` | What is kept of another keeper's effects: `alpha_share` (0.45), `count_share` (0.5), `cubes_share` (0.5), `glow` and `flash` (`false`: no halo, no star, no weapon shape), `fill_share` (0.25) of a circle's fill, `motes_share` (0.5), the most of the motes on screen friends may take, and `mend_full_within_blocks` (4): a friend's mending this near the player keeps its whole fill |
| `flashes` | Bright flashes: at most `most_a_second` (3, and no file may ask for more) start in any second, `kept_for_danger` (1) of them only for creatures' attacks; those within `together_ms` (100) count as one |
| `calm` | What Reduced motion keeps, besides `abilities.json`'s `reduced_motion`: shares of the speed, of the cubes and how high they fly, of the flash's strength, its own most flashes a second (1), and `still`: rings do not run out, cubes do not spin or hop, and the ground does not ripple |
| `cubes` | The share of the ground's cubes at `high`, `low` and `off` (1, 0.34, 0) |
| `grounds` | How each material of `emitters.json` answers: shares of the number, speed, fall, spin and life of the cubes, their `size_blocks` with `size_jitter`, and their `bounce_shares`. Sand gives very many tiny ones low and wide, stone few big ones that hop twice, planks the largest, dirt blobs that stay where they fall |
| `weapons` | The weapon's own shape of light, from level 5 and more from level 10: the Sword & Shield's square plate, the Bow's streak, the Fire Staff's flame, the Ember Censer's curl. Round a wide circle they stand at its edge |

In `abilities.json` each emitter says its `beat` (`gather`, `release`,
`hit` or `leave`); it may have a `from_level`, and at most one in an
ability is marked `flash`, its one star. An ability may name its `weapon`
and a `ground`: the cubes (`cubes`, from `area_share` of its circle, at
`out_blocks_s` and `up_blocks_s`) it throws where it lands, in the colour
of the block there. The kind `pool` is a short light on the ground. An
ability has at most one ribbon.

A skill's blow is told of from its start (`Anchor.Timed`, `Since`,
`HitAt`), so its effect plays in order: `gather_sword_shield`,
`gather_bow`, `gather_fire_staff`, `gather_ember_censer` or
`gather_herb_satchel` at the
weapon's tip (a bow's where its string is held), then its own. A blow given up before its hit lands nothing, and one heard
of late starts at its hit. The other effects start as the thing they
follow does. The game tells whose each effect is and the level of the
weapon (`cmd/emberkeep/beats.go`). **Not yet:** the protocol does not
send another keeper's weapon level, so a friend's effect shows at the
first stage, and it does not say who placed a Snare Arrow's hold, so its
vines show in full.

The cubes are never blocks: they leave no hole and are gone in about two
seconds. A cube under 0.09 blocks has no darker edge, and a cube's shaded
sides are lifted half way to its own colour, so it reads as the ground it
came from.

**How each weapon's hits feel** (`feel.json`, #356,
`cmd/internal/impact/weaponfeel.go`). For each of `bow`, `fire_staff`
and `ember_censer` under `weapons`: `basic` (its basic attack's hit on
an enemy: an arrow, a Lantern Bolt, a Hearth-Mend), `skill` (each tick of
Rain of Arrows or Burning Ground; each heal of Ring of Embers on the
player) and, for the Fire Staff only, `burn` (each tick of a Lantern Bolt's
burn). Each has `hold_ms` (at most 150), `shake_px` (at most 12) and
`shake_ms` (at most 400; above 0 when it shakes). The shipped feel is
crisp for an arrow (30 ms, 1 px for 60 ms), a little harder for a Lantern
Bolt (50 ms, 2 px for 90 ms) and a Hearth-Mend (35 ms, 1.5 px for 80
ms), a faint shake with no hold for Burning Ground's ticks (0.5 px for
60 ms), and nothing for Rain of Arrows' ticks, a burn and a heal. The
Sword & Shield is felt by `impact.json`'s kinds: `light` for the swing
and the combo, `heavy` for the Shield Slam on a target, `ground` for the
slam in the ground. The server's hurt does not say which of the
player's hits it was, so the game works it out: one of the player's
shots whose path so far passes within 1.5 blocks (and half its width) of
the thing, flying or stopped within 0.3 s, is the basic hit of that
shot's weapon; one of the player's harming circles within 1.5 blocks of
the thing is a tick of that circle's weapon's skill; a thing a burning
shot hit is felt as that weapon's burn until the burn's ticks are over,
even after a change of weapon; with none of these, a weapon in hand whose
basic attack burns gives its burn, and any other its basic hit
(`cmd/emberkeep/weaponfeel.go`).
Reduced motion and Screen shake apply as to every hit.

**Effects quality.** The design's Settings, GRAPHICS, "Effects" (High,
Low, Off; vfx_destruction_v1.md section 10) is in the game's Settings,
High by default. The playground picks one with `-quality` or Q
(`impact.SetQuality`). The lights (#205) have their own caps per quality
in `impact.json` (`lights.most_by_quality`).

**Adding to the effect data** (for the lanes of #203 to #207). Keep each
file's shape; add, do not reshape:

- **A later weapon's hits and effects** are its own file,
  `data/effects/weapons/<id>.json` (#469): [How to build a weapon](weapons.md).
- **A new area gets its own file** in `data/effects/` (for example
  `lights.json`, `carve.json`, `debris.json`, `breakables.json`), with its
  own `$schema_version`, a strict reader with checks, and one entry in
  `impact.Files` (`cmd/internal/impact/vfx.go`). The game's `-data`, the
  playground's `-data` and the built-in data then read it the same way,
  and a `-data` folder without it plays the built-in one. A test fails
  when a file in `data/effects` has no entry.
- **Per move:** `emitters.json`'s `"moves"` block has every internal move:
  `swing`, `swing_target`, `slam`, `slam_target`, `sproutling_land`,
  `cinderhound_skid`, `brambleback_roll`, `dodge_start`, `dodge_end`,
  `build_break`. These are emitter keys, not the names `-vfx` takes; there is no default.
- **Per material:** `emitters.json`'s `"materials"` block has every emitter
  material: `sand`, `dirt`, `grass`, `stone`, `brick`, `wood`, `snow`,
  `metal`. These are emitter keys (`-material planks` uses `wood`); there
  is no default.
- **Per quality:** a cap per quality goes in `emitters.json`'s `quality`
  block, as a new field in each of `high`, `low` and `off`.
- Changing a number in `impact.json`, `vfx.json`, `emitters.json` or
  `marks.json` is fine; renaming or
  moving one breaks every `-data` folder design has, so do not.

The files are read as strictly as a clip: a field missing, unknown, twice or
in the wrong case, a time below 0, a share above 1, a least above its most
a colour not written `#RRGGBB`, an unknown `ease`, or a light that has
a peak but no reach or ends before its hold, stops the program with a
message that names the field. Each is written the same way every time,
and tests check that they hold the numbers the code held before (for
`vfx.json`, `TestVFXIsTheCodeAsItWas` checks each moved number gives the
same output as the code did).

## The first-person view

In first person, while the weapon is out, the player sees the character's
own arms and what they hold: the viewmodel. It is drawn from the real arm,
hand, sword and shield parts, not stand-ins.

**How the arms are placed.** Each arm is bent by the body's pose, as in
third person: the same clip files, so an attack's keys move it. The arm
hangs from its shoulder, and the shoulder is put where the view needs it,
in the camera's frame, by `data/viewmodel/viewmodel.json`. So placing the
arms for first person never changes the third-person pose, and an
attack's arm joints keep their whole travel.

```json
{
  "$schema_version": 1,
  "right": { "forward": 0.55, "up": -0.52, "out": 0.95, "yaw": 15, "pitch": 0, "roll": 0, "scale": 0.75 },
  "left":  { "forward": 0.988, "up": -0.71, "out": 1.3, "yaw": 70.3, "pitch": 19, "roll": 10.5, "scale": 0.8 }
}
```

| Field | Least | Most | What it is |
|---|---|---|---|
| `forward` | −1 | 3 | Blocks from the eye along the view to the shoulder |
| `up` | −3 | 3 | Blocks up (below 0, down) |
| `out` | −2 | 3 | Blocks out to the arm's own side: the right arm to the right |
| `yaw` | −180 | 180 | Degrees, about the shoulder: turns the arm in toward the middle of the view |
| `pitch` | −180 | 180 | Degrees: tips the arm down |
| `roll` | −180 | 180 | Degrees: rolls the arm's top out to its own side |
| `scale` | 0.25 | 3 | The arm and what it holds, bigger or smaller |

**The shield grip.** An optional `shield_grip` block moves and turns the
shield on the hand that carries it, in first person only. Third person
keeps the shield where it was. A file without the block moves and turns
nothing.

```json
"shield_grip": { "out": 0, "up": 0, "side": 0, "yaw": 0, "pitch": 0, "roll": 0 }
```

| Field | Least | Most | What it is |
|---|---|---|---|
| `out` | −8 | 8 | Voxels (1/16 block, times the arm's `scale`) along the shield's +z, the face the fist grips (its back): toward the fist and past it. Above about 4 the shield is in front of the fist and the fist pokes out of the outward face |
| `up` | −8 | 8 | Voxels along the shield's face, up the shield as it was sculpted |
| `side` | −8 | 8 | Voxels across the shield's face |
| `yaw` | −180 | 180 | Degrees about the shield's own up, through the grip in the fist: 180 turns the outward face the other way. May be left out (0) |
| `pitch` | −180 | 180 | Degrees about the line across the shield's face, through the grip: tips the face up or down. May be left out (0) |
| `roll` | −180 | 180 | Degrees about the line out of the shield's face, through the grip: spins it in its own plane. May be left out (0) |

The moves come first, then the turns: roll, then pitch, then yaw, each
about the shield's own axes as the turns before it left them. The
turns move only the shield, about the grip: the fist, the arm and the
sword stay where they are (#275).

**Which face is outward.** The shield's outward face, the one the enemy
sees, is the face away from the fist as third person holds it. For the
Keep shield that is −z, the side of its boss. Its gold cross is painted
through the one-voxel plate, so the cross shows on both faces: the boss
and the hand on the back tell the faces apart. The shipped grip (all 0)
holds the shield as third person does, so in every first-person movement
the outward face points away from the player and the player sees the
back, with the hand on it. Until #275 the grip was `out` 7, `up` −5
(#131, #161): that moved the shield in front of the fist, so the camera
saw no fist, but the fist was on the outward side, in the enemy's view,
and the shield looked as if it faced the player.

**The upper arms.** `hide_upper_arms` (`true` or `false`) leaves the upper
arms, shoulder to elbow, out of the first-person view, so no shoulder
piece shows at the screen's edges (#275). The forearms, the fists and
what they hold are still drawn. A file without the field hides them;
third person always draws them.

```json
"hide_upper_arms": true
```

**Build Mode's hand.** In Build Mode first person shows the empty right
hand alone, with no left arm and nothing held (#280). Its shoulder is
placed by the optional `build_hand` block, with the fields and limits of
`right`; a file without it gets the numbers below. The upper arm is
hidden by `hide_upper_arms` as in Fighting Mode. The hand swings on each
place and break by `build-swing.json`'s `first_person` block. Its pose is
the hand's own: it stands still, so the stride's arm swing does not move
it, and the bob and the sway place it as they place the arms. Fighting
Mode's first person does not change.

```json
"build_hand": { "forward": 0.5, "up": -0.68, "out": 0.95, "yaw": 30, "pitch": -100, "roll": -20, "scale": 0.75 }
```

Moving the shield toward the camera makes it bigger on screen, so set the
grip together with the left arm's place: the "shield on screen" readout
shows the result, and the fist readout says whether the fist pokes out of
the outward face, seen from the enemy's side (see "The first-person
view" in [the playground's guide](playground.md)).

The turns are mirrored for the left arm, so the same numbers on both arms
are a mirror image. The camera is the game's: at the eye, 2.69 blocks above
the feet, with a 70° field of view up and down.

The shipped numbers put the sword and the shield on the boxes measured on
the #124 first-person sheet at 1280x720 (shield x 213 to 370, sword x 925
to 1210), with the first-person Ready joints of `ready.json`'s
`first_person` block: the blade's tip up and to the right, the shield's
back, with the hand on it, to the camera (#275). They are a start for design to tune in the playground
(see "The first-person view" in [the playground's guide](playground.md)).

### The `first_person` block

A clip can have a `first_person` block: keys that change only how the
arms look in first person. Both views share the clip's timing and its hit;
a first-person key can sit at a time of its own, so the viewmodel can have
its own in-between moments without moving the hit.

```json
"first_person": {
  "keys": [
    {"ms": 0, "name": "start", "ease": "in-out", "joints": {}},
    {"ms": 220, "name": "wind-up ends", "ease": "in", "joints": {"ArmR": 10, "ArmOutR": 40, "ElbowR": 30, "Wrist": 70}},
    {"ms": 332, "name": "hit", "ease": "out", "joints": {"Wrist": -80}, "right": {"yaw": 15}},
    {"ms": 660, "name": "end", "joints": {}}
  ]
}
```

- It comes after `keys`. Its keys are written as the clip's keys are:
  `ms`, an optional `name`, `ease` (not on the last key) and `joints`. The
  first key is at 0 and the last at the clip's end (for a stance, its
  loop's end), and each key is after the one before.
- `joints` sets arm and body joints, as in an upper layer. Not the legs:
  the legs are not seen in first person.
- Every joint a first-person key sets is put in place, **`Lean` too**: a
  first-person `Lean` replaces the lean under it rather than adding to
  it (design, #131). So `"Lean": 0` holds the arms level through an
  attack whose third-person body leans 22°; no counter-lean is needed. A
  key that leaves `Lean` out follows the third-person lean.
- `right` and `left` move that arm's placement from
  `viewmodel/viewmodel.json`: `forward`, `up`, `out`, `yaw`, `pitch` and
  `roll` are added to the file's numbers (−3 to 3 blocks, −180 to 180
  degrees), and `scale` multiplies the file's scale (0.25 to 3; 1 leaves
  it).
- What a key leaves out follows what is under it: the third-person keys
  of the same clip, and under an action, Ready's own first-person block.
  So `"joints": {}` on a start and an end key means "as the third-person
  clip has it", and an attack goes from first-person Ready and back to it.
- The chest and shoulder joints (`ChestTwist`, `ChestLean`, `ChestRoll`,
  `ShoulderUp*`, `ShoulderFwd*`) and `Lean` move the first-person arms
  too. A first-person key that leaves one of them to a third-person key
  that sets it gets a warning in the playground and in `-check` (see
  "Editing the first-person keys" in [the playground](playground.md)).
  Set it in the first-person keys, 0 to hold it, to keep the viewmodel
  apart from third-person changes. The shipped clips get no warning.
- Ready's block fades in and out with Ready, as its third-person keys do.
- Changing a clip's length in the editor moves its block's last key with
  it. The clip cannot end before the block's last key but one.

The shipped clips are design's signed-off sword-and-shield set (#131,
from `design/ui-pass-1`): Ready, Slash, Chop, Thrust and Slam, in both
views, with the Ready layout in `viewmodel.json` (the shield 30% on
screen, clear of the centre third and the fighting bar) and the shield
grip (`out` 7, `up` −5) that hid the fist from the camera (#131, 6cfaf40); #275 replaced
that grip with the third-person hold (see "Which face is outward" above). Design keyed the first-person `Lean` before it replaced the body's
lean, as counter-leans; on import each was turned into the lean design saw
at that key: the counter-lean plus the body's lean there, under the
third-person clips design posed over (the converted ones, before the
third-person re-poses). Between keys the two leans eased differently, so
the arms can differ from design's view by a few degrees for a frame or
two of a strike (at most 5°, the Chop's at 375 ms). The Slam's first-person hit showed 40% of the
shield with the #131 grip, and 46% with the #275 grip. The playground plays the
blocks in its first-person view, and edits them: press Tab while posing
(see "Editing the first-person keys" in [the playground's
guide](playground.md)).

### Bob, sway and Reduced motion

The arms also move on their own in first person, by the `motion` block of
`viewmodel/viewmodel.json` (#124, 3.4 and 3.5). Movements are in pixels at
1280x720, as the sheet measures them; the game turns a pixel into blocks
at each arm's own distance. A file with no `motion` block gets the
numbers below.

```json
"motion": {"sway_x_px": 4, "sway_y_px": 3, "sway_period_ms": 4000, "bob_x_px": 4, "bob_y_px": 6, "sprint_bob": 1.5, "reduced_bob_px": 2, "reduced_travel": 0.6, "reduced_growth": 0.1}
```

| Field | Least | Most | What it is |
|---|---|---|---|
| `sway_x_px`, `sway_y_px` | 0 | 20 | The idle sway at most, side to side and up and down: a slow figure-eight while standing |
| `sway_period_ms` | 500 | 20000 | Once round the figure-eight |
| `bob_x_px`, `bob_y_px` | 0 | 20 | The bob on foot at most: out to each arm's side once a stride, down once a step |
| `sprint_bob` | 1 | 3 | The bob at a sprint (14 blocks a second), times the bob on foot (9); between, in proportion. Never 10 px or more |
| `reduced_bob_px` | 0 | 20 | With Reduced motion: the bob at most, each way. There is no sway |
| `reduced_travel` | 0.1 | 1 | With Reduced motion: the share of an action's travel in first person, joints and placement |
| `reduced_growth` | 0 | 1 | With Reduced motion: the most a first-person key makes an arm bigger, as a share (the slam's shield: 18%, kept to 10%) |

- The two arms mirror each other: both move out, and both dip.
- The bob fades with the stride, and in the air and the water. An action
  stops the bob and the sway through its wind-up and strike, and lets
  them back in over its recovery. A clip that does not hit, such as
  Build Mode's swing, stops neither.
- Reduced motion is the game's setting. The third-person body is not
  changed by it.

## Trying changes without building the game

Copy the source's `data` folder (or work in it), then start the game or
the playground with `-data` and the folder:

```
./bin/emberkeep -data ~/emberkeep-data -fight -grounds
./bin/playground -data ~/emberkeep-data -motion slash -effects
```

- Both play the clip files in `animation/`, the effect settings in
  `effects/` (`impact.json`, `vfx.json`) and the first-person placement in
  `viewmodel/viewmodel.json`, the layer masks and crossfades in
  `blending/blending.json` and the combo, step, cancel, aim and lean
  values in `movement/fluidity.json` (see [Movement and combat
  fluidity](movement.md)) of that folder. A part the folder does not
  have comes from the program, so a folder can hold only the effect
  settings.
- `animation/` holds a file for every action, as `data/animation` does,
  or none: a folder of versions alone (below) plays the built-in clips.
- A **version** of a clip is a file named after it with a tag, holding
  the clip's name: `animation/slash_v2.json` with `"action": "slash"`.
  The playground plays and compares it beside the clip (see "Clip
  versions" in [the playground](playground.md)); the game leaves version
  files out, so `slash_v2` never takes the place of `slash`.
- `animation/<creature>/` holds a creature's clips, every one of them, as
  `data/animation/<creature>/` does. A creature with no folder there
  plays its built-in clips. A folder named for no creature is a mistake.
  The creature's attack takes its times, ground and travel from the clip
  read, in the game's own server too.
- Save a file and the window plays it a moment later, within a second:
  the folder is looked at three times a second and read once a change has
  stayed the same from one look to the next.
- A mistake at the start stops the program with a message that names the
  file and the field. A mistake in a later save is shown in red at the
  top of the playground's window and written in the log, and the last
  good files go on
  playing until it is mended. Nothing is half used: a good effect change
  beside a bad clip waits for the clip. The joints of rig v2 are read
  again in the same way: `"WristRoll": 95` is refused, as its most is 90.
- `-data` is for design. It is not listed by `emberkeep -h`, and the
  launcher never passes it. It plays alone only: with `-join` it is
  refused, as a server across a network keeps its own clips and its hits
  would not match what is shown.
- An action under way when its file is read again carries on with the new
  keys.

- `checks/checks.json` holds the playground's check limits:
  `edge_vs_path_limit_deg` (0 to 180, default 15), past which the edge
  against the path is marked, and `still_blocks_per_second` (0 to 10,
  default 0.5), under which the blade counts as still. The playground
  reads it as the other files; the game does not use it.

To check a whole folder at once, with no window, run
`./bin/playground -validate ~/emberkeep-data`: it prints each problem with
its file and field (see "Checking a data folder" in [Tooling](tooling.md)).

To keep a change, copy the files back into the source's `data` folder (or
work there to begin with) and commit them.

## Changing a clip or a setting

Edit a clip in the playground and save it into a `-data` folder (see
"Editing a clip" and "A creature's clips" in [the playground](playground.md)),
or edit the JSON by hand, with `-data` to see it at once. Tune the effect settings in the
playground with T and save them the same way (see "Tuning the effects"
in [the playground](playground.md)). A test
(`TestTheClipFilesPlayAsTheGameDid` in `internal/pose`) checks that each
file still plays exactly as the code did before clip files. It compares
only the files that are still as they were converted (a fingerprint of
each, without its `first_person` block); a re-posed clip is design's now
and is left out by itself, with a note in the test's log. `-update` never
writes over one.
