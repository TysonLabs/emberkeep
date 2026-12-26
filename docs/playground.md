# The playground

The playground is a second program. It shows a character on its own, on a
plain stage. It does not load the world, so it starts at once, and the light
is the same every time.

It works in two ways:

- **A window.** The character moves, you turn the camera with the mouse, and
  a character you are making in a voxel editor shows again each time you
  save it.
- **A sheet of pictures.** One PNG file with the character from every side,
  or a movement one moment at a time. Two sheets made from the same commands
  differ only by what changed in the character.

It does not show how movement feels in the world: stopping at a wall, or a
shadow across a step. Use the game for that.

## Build and run

```sh
make build
./bin/playground
./bin/playground -list
./bin/playground -out views.png
```

`make build` builds `bin/playground` beside the game. With no `-out` the
window opens. `-list` prints the characters, the movements and the parts
that can be asked for.

## The window

![The playground's window: a slash on the frame its hit lands, with the skeleton shown](images/playground-window.png)

| Key or mouse | What it does |
|---|---|
| Left, Right | The character before, the character after |
| Up, Down | The movement before, the movement after |
| Space | Stop the movement, or let it go |
| `.` and `,` | Move on by one frame (1/60 s), or back by one, when the movement is stopped. A step stops at a mark on the way, then goes on to the next frame of the 1/60 s grid, so ten steps on and ten back come back to the same frame |
| `]` and `[` | Jump to the next mark, or the mark before: the start, the end of the wind-up, the hit, the end of the strike, the end of the action |
| H | Jump to the frame the hit lands |
| Home | Play from the start |
| Drag the time bar | Go to a time. The movement stops there |
| S | Slow motion, at a quarter of full speed |
| L | Sun or shade |
| F | The part to look at: body, head, torso, hands, legs |
| W | What the character holds: its own items, then each item in turn, then empty hands |
| Drag with the left button | Turn the camera round the character, and raise or lower it |
| Wheel | Bring the camera nearer or take it further |
| 1, 2, 3, 4 | Put the camera in front, at three-quarter, on the right side, or behind |
| C | Put the camera back where it started |
| B | Show the skeleton, then the skeleton with the bones' names, then neither |
| N | Onion skin: the key before and after, then the paths, then neither. See "Onion skinning" |
| Shift N | Set the part of the action the paths trace: press at the start, then at the end; a third press clears it. See "Onion skinning" |
| Shift C | With `-compare` or `-compare-data`: change between side by side and overlaid. See "Comparing two clips" |
| P | Pose by hand: hold the pose shown and set its joints. P again goes back to the movement. See "Posing by hand" |
| Ctrl P | Save the window's picture, as drawn, into the `-pictures` folder. It works in every mode, posing and tuning too. See "Pictures for review" |
| F9 or `/` | Make a note on the moment shown, with its picture. See "Notes while you watch" |
| E | Show the hit as the game does: the dummy, the gold shape, the hold, the shake and what the hit throws up. See "Previewing a hit" |
| G | With E: the next ground block, for the colour of the debris and the floor |
| Q | With E: the effects quality, High, Low, Off and round again (see `-quality`). The hit is thrown again |
| X | With E: the effect counts against their caps, and the lights (see `-counts`) |
| M | With E, or in first person: Reduced motion, as in the game's Settings: no hold and no shake; in first person no sway, a smaller bob and a smaller travel |
| V | First person, first and third person side by side, then third person again. See "The first-person view" |
| O | In first person: show the HUD's safe areas, and the arms' pixels in each |
| F1 | Show or hide the keys' help (hidden in first person) |
| R | Read the models folder again now |
| Escape | Close the window |

A movement with a start and an end, such as a jump or a dodge roll, plays
over and over with a short run between.

### Working on a movement

The window is also a tool for making movements (issue #131).

- **Where the time is.** The top right shows the time in ms from the start
  of the playing, the part of the action (wind-up, strike, recovery, or
  rest after it), and **HIT** on the one frame in which the hit lands. A
  new movement that does not hit shows `move` while it plays, and `held`
  in the rest when it holds its last pose.
- **The time bar** along the bottom shows one playing: the wind-up in blue,
  the strike in gold, the recovery in green and the rest in grey. A dark
  line marks each place `]` and `[` jump to, and the red line is the hit.
  A movement that does not start again, such as a run, shows four seconds
  at a time.
- **Going back.** The window works out the pose at a time from the start of
  the movement, with the game's own animation code. A time gives the same
  pose however you reach it: by playing, stepping, jumping or dragging.
  Stepping frame by frame stops at each mark, so it reaches the hit
  exactly.
- **The skeleton** (B, or `-skeleton`) is drawn through the body: each bone
  as a pale line from its parent's joint, each joint as a gold dot. The
  places come from the same code that draws the character.
- **The planted feet** (J, or `-feet`) are marked with a ring on the
  ground under each ankle: green while the foot is planted, grey while it
  is free or takes a step. Under each ring, and at the bottom left, is how
  far the foot slid in the last frame, in thousandths of a block. A
  planted foot slides 0.0. The feet are planted while the body stands and
  acts, or turns where it stands (see "Planted feet" in
  [animation.md](animation.md)). The movement `turn in place` turns the
  figure half a turn a second, so the steps show. The marks show in
  `-frames-out` frames too.
- A creature's clip (its `attack`, or another of its clips) is laid out
  on the bar in the same way: going back, the marks and posing work on
  it. See "A creature's clips". A creature's `stand`, `walk`, `run` and
  `turn` play and step on, but have no bar.

### Posing by hand

Press **P** to hold the pose on the screen and set it joint by joint. Stop
on the moment you want first, for example with H for the hit. The panel on
the right lists the joints with the names and the signs the design uses in
its tables (`Twist`, `Lean`, `ChestTwist`, `ShoulderUpR`, `ArmR`,
`ArmOutR`, `ElbowR`, `WristBend`, `Wrist`, `HipL`, `KneeL` and so on), in
degrees, `Hips`, the height of the hips, in blocks, and `AutoBendOff`, a
share from 0 to 1. The skeleton shows, with the chosen joint in red.

- The line under the panel's title says what + does to the chosen joint,
  and its least and most: `+ rolls the fist: the tip goes right; -90 to
  90`. The joints of rig v2 (the chest, the shoulder blades, the forearm
  roll and the wrist) are in "Rig v2" in [Clip files](animation.md).
- When the window is too short for every joint, the panel shows the
  joints round the chosen one, and its title says which: `12-30 OF 37`.
  Up and Down, and the mouse wheel over the panel, move through them.

| Key or mouse | What it does |
|---|---|
| Up, Down | Choose the joint before or after |
| Mouse wheel over the panel | Choose the joint before or after |
| Left, Right | Turn it by a degree; with Shift by a tenth, with Control by ten. `Hips` and `AutoBendOff` move by a hundredth |
| Press a row | Choose its joint |
| Press or drag on a slider | Set its joint |
| Enter | Type a value for the chosen joint, then Enter to set it. Escape stops |
| Backspace | Put the chosen joint back where it was when P was pressed. With Shift, every joint |
| Cmd C or Ctrl C | Copy the joints as the design's table, with a line saying what the pose was held from |
| P | Go back to the movement |

- A value that was changed shows in red.
- The pose is drawn by the game's own figure code, so it is the pose the
  game would draw.
- A joint keeps to the limits in "Joints" in [Clip files](animation.md):
  a knee and an elbow never go below 0; an arm out to the side
  (`ArmOut`) goes down to −90, across the body, as in the slash's
  follow-through. A value past a limit is set to the limit.
- Posing a movement that is not an action (a walk, a jump) changes
  nothing and saves nothing. Posing an action can change its clip: see
  "Editing a clip".

### Editing a clip

Pose at a moment of an action (`slash`, `slam`, `cast` and the rest) to
change its clip: its keys, their easing and its timing. The actions play
from the Ready stance, as in the game's fighting mode. Pose in the `ready`
movement to change the stance itself: a loop, so it has keys and an end
(Ctrl 3) but no hit and no phases. Every change plays
at once, with the hit preview (E) and in sheets, and can be taken back.
Start the playground with `-data DIR` to save (see "Trying changes
without building the game" in [Clip files](animation.md)).

The bar shows each key of the clip as a gold diamond above it; the key at
the moment shown is larger. `]` and `[` stop on each key as well as at the
ends of the phases and the hit. While posing an action, the top right says
the key at the moment shown (or the keys either side), its easing, and the
action's timing. In the joints' panel a dot marks a joint the key here
sets, and a grey value a joint it leaves to the movement under the action.

| Key | What it does |
|---|---|
| Tab | Pose the clip's first-person keys, or its own keys again. See "Editing the first-person keys" |
| K | Key the joints set by hand into the key at the moment shown. With no key here, it makes one: a new key holds the pose as it is now, so adding one does not change how the action looks. A new key between two keys that turn a fist or the chest sets all three joints of that turn. If the turn there needs a joint past its limit (the short way between two keys can), the key is refused with a message: key nearer to one of the two keys instead |
| U | Leave the chosen joint to the movement, in the key here |
| Delete | Delete the key here. The first and the last keys stay |
| I | Change the easing from the key before the moment shown: in-out, linear, in, out, hold, curve. A key turned to curve first gets the handles `[0.42, 0, 0.58, 1]`; drag them in the easing graph |
| Alt Left, Alt Right | Move the key here by 10 ms; with Shift by 1 ms. The time goes with it |
| Ctrl H | Move the hit to the moment shown. It stays in the strike |
| Ctrl 1, Ctrl 2, Ctrl 3 | End the wind-up, the strike or the whole action at the moment shown. Ending the wind-up keeps where the strike ends; a hit outside the strike moves into it. Ctrl 3 at a moment of the rest after the action makes the action longer |
| Ctrl 4 | A new movement only: hold its last pose at the end, or not (`hold` in the file). See "New movements" |
| Ctrl F | Change between the upper layer, where leg keys are shifts on top of the movement, and the full layer, where leg keys are absolute. Clear every leg key first |
| Ctrl Z, Ctrl Y (or Ctrl Shift Z) | Undo, redo |
| Ctrl S | Save the clips changed into the `-data` folder |

Cmd works in place of Ctrl on a Mac.

- A change that would make a clip the game cannot read is refused, with
  the reason at the top right, and nothing changes: a key past the next
  one, a hit outside the strike, `Tumble` or `Hips` in an upper layer, and
  so on. Upper-layer keys may shift `HipTwist`, `HipR`, `HipL`, `HipOutR`,
  `HipOutL`, `KneeR`, `KneeL`, `AnkleR`, `AnkleL`, `ToeR` and `ToeL` on
  top of the movement; `Tumble` and `Hips` remain full-layer only.
- The joints' panel lists the neck (`NeckTwist`, `NeckNod`), the feet
  (`AnkleR`, `ToeR`, `AnkleL`, `ToeL`), the grips (`GripTwistR`,
  `GripL`, `GripTwistL`) and the blade's edge (`BladeEdgeR`, −180 to 180,
  "+ spins the blade on its length: edge out") with their limits, like
  every joint. Turn only `BladeEdgeR` with `-onion paths` on: the tip path
  stays and the edge ticks turn. See "The blade's edge" in
  [Clip files](animation.md).
- The time cannot move away from a pose set by hand and not keyed: press
  K to key it, or Shift Backspace to drop it.
- Times are kept to whole milliseconds.
- Changes live in the window until they are saved. The top right lists
  the clips not saved. While any are, the `-data` folder is not read
  again, so a change is never read over.
- Save writes each changed clip whole, as the game reads it, after
  checking it reads back. A `-data` folder with no `animation` folder gets
  one with every clip, as the folder is read whole.
- What an action hits (its reach and its shape) is not in a clip, and is
  not changed here.

#### The easing graph

While a person's clip is posed, a graph at the bottom left shows how the
joints move between the key before the moment shown and the next key.
Along is the share of the time between them, up the share of the way. A
red dot marks the moment shown. Above the graph are the key's number and
its easing. A key with `"ease": "curve"` shows its two handles as gold
dots, with their numbers. The graph follows the first-person keys after
Tab.

To change a curve, drag a gold handle with the mouse (#202):

- The action plays with the new curve at once, in both views.
- A handle stops at the file's limits: along from 0 to 1, up from −1
  to 2.
- One drag is one change: Ctrl Z takes it back, Ctrl Y does it again.
- Ctrl S writes the key's `"curve"` to the `-data` folder, as for any
  change; the file reads back with the game's strict reader.
- It works the same on the clip's own keys and on its first-person keys
  (Tab).

Changing a curve's handles in the clip file also works: with `-data`, the
window reads the saved file and the graph changes at once.

#### New movements

A clip file in the `-data` folder's `animation` folder with a name of its
own is a new movement: an emote, a hit reaction, a death, a combo's next
swing (see "Adding a new movement" in [Clip files](animation.md)). It is
in the list of movements (Up, Down), and is played, stepped, posed, keyed
and saved as any action is, in third person, first person and sheets.

To make one from nothing:

```sh
./bin/playground -data ~/emberkeep-data -new wave
```

- `-new NAME` writes `animation/NAME.json` into the `-data` folder and
  opens the window on it. The clip plays once for 1000 ms, does not hit,
  and its two keys set no joints, so it shows the body standing. A folder
  with no `animation` folder gets one with every built-in clip too.
- Pose (P), set joints and key them (K), as for any clip. Ctrl 3 in the
  rest after the clip makes it longer; at a moment of the clip, shorter.
  Ctrl 4 makes it hold its last pose. Ctrl F changes the layer. Ctrl S
  saves it.
- A file that is there already is not written over.
- A clip that does not hit has no wind-up, strike or hit: Ctrl H, Ctrl 1
  and Ctrl 2 are refused, and `-at` takes `start`, `end` or a time in ms.
- To make a movement that hits, or loops, write `phases` and `hit_ms`, or
  `loop` and `blend_ms`, into its file by hand (the window reads it
  again).
- Adding or taking away a file adds or takes away its movement in the
  window. A movement taken away while shown goes back to `stand`.

#### A creature's clips

A creature's clips are posed and edited in the same way, with the same
keys. Choose the creature (Left, Right), then its `attack` or another of
its clips (Up, Down; a clip that is not the attack is listed by its
name). The clips are in `data/animation/<creature>/`: see "A creature's
clips" in [Clip files](animation.md).

- **The bar** shows one playing of the clip, then the rest before it
  plays again: the phases in colour, the hit in red, a mark at each
  phase end and key, and the keys as gold diamonds.
- **P** poses the creature at the moment shown. The panel lists every
  joint of its clips, in the clip file's names: `head.pitch`, `jaw.pitch`,
  `fore_upper_l.roll`, `root.up` and so on. The second line of the panel
  says what a positive value of the chosen joint does, and its least and
  most: `+ raises the front; -40 to 30`. A joint keeps to the limits in
  `creature.json`; a value past a limit is set to the limit. A left
  bone's `yaw` and `roll` say `(mirrored)`: the same number as the right
  bone gives a mirror image. Turns and `root.squash` are in degrees and
  a scale; `root.up`, `root.forward` and `root.side` in blocks.
- **K, U, Delete, I, Alt Left and Alt Right** key, unset, delete, ease
  and move the creature's keys. **Ctrl 1, 2 and 3** end the wind-up, the
  strike and the clip at the moment shown. **Ctrl Z, Ctrl Y and Ctrl S**
  undo, redo and save, together with any person's clips changed.
- While a creature's attack hits as its wind-up ends, Ctrl H does not
  move its hit: Ctrl 1 moves both. The hit of an attack that hits later,
  as the Staff Bolt does, moves by itself with Ctrl H. The attack the server plays takes the new
  times at once.
- **The telegraph rule.** The top right shows how long the clip winds up
  for, against the rule: a clip that hits winds up for at least 400 ms.
  Under 600 ms it says so in red as a warning. A change that would make
  the wind-up shorter than 400 ms is refused, with the rule as the
  reason.
- **E** shows the attack's ground telegraph, as the game draws it (the
  same as `-telegraph`), with the open cue's stars.
- **N** shows the keys either side as ghosts (keys), or a ghost at every
  key (paths). A creature holds nothing, so it has no paths of a weapon.
- Every change is checked by the creature's own clip reader, as the game
  reads the file, so a refused change gives the reader's message and
  changes nothing.
- Ctrl S writes `DIR/animation/<creature>/<clip>.json` into the `-data`
  folder. A creature with no folder there gets every one of its clips, as
  the folder is read whole; a `-data` folder with no `animation` folder
  gets every person's clip too. The folder is then read again, as for a
  person's clip. A mistake in a file there (one you wrote by hand) shows
  at the top left with the file and the field, and the last good clips
  stay in use.
- A clip added to or taken out of the creature's folder in `-data` is
  added to or taken out of its movements when the folder is read again.
  A joint set by hand and not keyed is kept.
- A clip that hits nothing may move the creature sideways (`root.side`);
  the playground draws it there.

#### Editing the first-person keys

Press **Tab** while posing to work on the clip's `first_person` block
(see "The `first_person` block" in [Clip files](animation.md)) instead of
its own keys. Tab again goes back. A pose set by hand and not keyed must
be keyed (K) or dropped (Shift Backspace) first.

- The view goes to first and third person side by side, if it was third
  person alone. The first-person view shows the pose and placement being
  set.
- The joints' panel lists the joints first person shows (not the legs),
  then the placement of each arm: `R forward` to `R scale`, then the same
  for the left. Placement values are offsets from
  `viewmodel/viewmodel.json` (blocks and degrees), and the scale a
  multiple of the file's. Set them as joints are set: Up and Down to
  choose, Left and Right, the slider, or Enter to type.
- K keys what was set by hand into the first-person key at the moment
  shown, and makes one when there is none. A clip with no block gets one
  on its first K: a start key and an end key that set nothing, and the
  key at the moment shown.
- U, Delete, I and Alt Left or Right work on the first-person keys.
  Ctrl H and Ctrl 1, 2, 3 change the clip's timing, shared by both views.
- The bar shows the first-person keys as blue diamonds above the clip's
  gold ones; the keys being posed are the larger. `]` and `[` stop on
  both.
- Undo, redo and Save take the block with the clip.
- A joint the first-person keys leave is shown with where it comes from
  (#220). Its row has a blue tag at the right: `3P key N` when the
  clip's own key N sets it, `under` when the stance or the movement under
  the clip sets it. With the joint chosen, the line under the panel's
  title says the key, its name and the value, for example *from
  third-person key 5 (hit: wrist snaps): -8*.
- A first-person key that leaves `ChestTwist`, `ChestLean`, `ChestRoll`,
  `ShoulderUpR`, `ShoulderUpL`, `ShoulderFwdR`, `ShoulderFwdL` or `Lean`
  to a third-person key that sets it gets a warning at the top left:
  *warning: first person follows third-person ChestTwist -8 from key 5
  (hit: wrist snaps): set it in the first_person keys*. These joints move
  the first-person arms but are keyed for the third-person body, so a
  third-person change moves the viewmodel. Set the joint in the
  first-person keys (0 holds it still) to clear the warning. The warning
  shows while the first-person view is on or the first-person keys are
  posed, and in `-check`. The shipped slash gets 17 (ChestTwist,
  ChestLean, ShoulderUpR and ShoulderFwdR from its third-person keys 2–7).
  Design keeps them on purpose (#232): clearing them changed the approved
  wind-up and recovery. Ready v2 gets one, standing still: its first
  person follows the third person's `ChestTwist` (0 to 1.5) from key 2.
  No other shipped clip gets one.

### Tuning the effects

Press **T**, or start with `-tune`, to open the effect settings beside the
hit preview: every number and colour of `data/effects/impact.json`,
`vfx.json`, `emitters.json` and `marks.json` (see "Effect settings" in
[Clip files](animation.md)), each with a slider, except a light's `ease`,
which is changed in the file. The hit preview (E) comes on with it. A
change plays at once: replay the hit with Home, step to it with H, or
play it slowly with S. Add `-tune-group "emitters: moves.slam"` to open
the panel on a group.

| Key or mouse | What it does |
|---|---|
| Up, Down, the wheel | Choose the setting before or after; over the panel the wheel chooses, and does not zoom |
| Page Up, Page Down | Go to the first setting of this group, or of the group before or after |
| Left, Right | Change it by a hundredth of its slider; with Shift by a thousandth, with Control by a tenth. A count changes by one, or ten |
| Press or drag on a slider | Set it |
| Enter | Type a value, then Enter. A colour is typed as `#RRGGBB` (or `ground` for an emitter's colour). An on/off is typed as 1 or 0 |
| Backspace | Put the setting back where it was when the panel opened. With Shift, every setting |
| Ctrl Z, Ctrl Y | Undo, redo (shared with the clip editor) |
| Ctrl S | Save the settings into the `-data` folder (`effects/impact.json`, `effects/vfx.json` for the rows marked "(vfx)", `effects/emitters.json` and `effects/marks.json` for the rows of their groups, and `viewmodel/viewmodel.json` for the first-person rows), with any clips changed. A file is written only when its settings changed |
| T | Close the panel |

- A value that changed since the panel opened shows in red.
- A value the game cannot use (a share above 1, a least above its most,
  a time below 0) is refused, with the reason at the top right, and
  nothing changes. A slider can be typed past its end where the file
  allows it.
- The panel and the joints' panel share the right of the window: P closes
  one, T the other.
- Saving the effect settings alone writes only the files that changed,
  for example only `effects/emitters.json` after a change to a puff. A
  file is written as the game writes it, so a saved file differs from
  the one before only in the lines that changed.
- The rows marked "(vfx)" are `data/effects/vfx.json`: the shake's speed,
  how white a struck thing flashes and how fast it rocks, how high
  the flash and the marks lie, and Build Mode's place pop (`build pop
  (vfx)`: its start scale and grow time; see it with `-vfx build-place`).
  A break's bits are the group `emitters: moves.build_break` and its
  emitter (`-vfx build-break`). The group `first person: build hand` places
  Build Mode's empty hand in first person (`-motion build-swing -cam
  first`) (see "Effect settings" in [Clip
  files](animation.md)).
- The rows of `emitters.json` and `marks.json` follow the rows above,
  in the order of the files. Each group is one object of the file,
  named by its place: `emitters` (the numbers at the top of the file),
  `emitters: quality.high`, `emitters: moves.slam` (where the move
  throws from), `emitters: moves.slam.emitters[1] (debris)` (one emitter
  and what it throws), `emitters: materials.stone.slam[1] (spark)`,
  `marks: trail`, `marks: crack_ring.rings[2]`, `marks: embers.emitter
  (ember)`, `marks: quality.low` and so on. In the list a group shows
  short, such as "debris 1"; the line at the top gives the chosen row's
  group whole. A row's name is the field's, such as `life ms [2]` for the
  second number of `life_ms`. Items of a list count from 1, as the
  messages of a refused value do.
- These rows are found in the files' types, not listed by hand: a field
  added to `emitters.json` or `marks.json` shows in the panel with no
  other change. Every number, colour and on/off is a row (an on/off,
  such as `quality.low.ripple`, shows "on" or "off"). A field the file
  leaves out (an emitter's `bias_share` when it has none) shows as 0; set
  it and it is written. The words (`kind`, `from`, `aim`, `extras`, a
  material's `blocks`) and the number of emitters or rings are changed
  in the file.
- A slider's ends come from the unit of its name and the built-in value:
  a share, an opacity or a jitter from 0 to 1, an angle to 180, else from
  0 to a round number at least twice the built-in value. `at_blocks` and
  `up_blocks_s` may go below 0.

### Onion skinning

Press **N**, or start with `-onion keys` or `-onion paths`, to check an
action's spacing and arcs in the third-person view. The second line at
the top left says which.

- **keys**: the poses at the key before the moment shown (blue) and the
  key after (orange), as skeletons over the character. On a key, they are
  the keys either side of it. Step with `.` and `,`, or drag the bar, and
  they follow.
- **paths**: the paths the weapon's tip (blue), the weapon fist (purple)
  and the shield's middle (orange) trace through one playing of the
  movement, with a grey skeleton and a dot on each path at every key. A
  short red tick at each frame (1/60 s) shows the blade's edge: it starts
  at the tip and points along the edge, 0.12 of a block long. Ticks far
  apart show a fast blade; a tick that turns away from the path shows a
  blade that is not aimed where it travels. An action is traced from its
  start to its end; a stance or a stride once round. A blow that steps
  the body forward (#235) also draws the body's path on the ground: a
  thick green line from where the feet began to where the step leaves
  them, with a dot at each end. The body moves with the step, as it does
  in the game, from `step` in `data/movement/fluidity.json`. The hit's
  preview on the ground (`-vfx`) and the dummy stay where they were.
- **Edge against the path** (#220): with paths on, the line under the
  top-left words says the angle between the edge and the way the tip
  travels at the moment shown: *edge vs path: 12°*. 0° is the edge
  leading, 90° the flat leading, 180° the back leading. The way of travel
  is the tip's move over 1/120 s either side of the moment.
  - A tip slower than `still_blocks_per_second` reads *still*: a still
    blade has no way of travel.
  - Past `edge_vs_path_limit_deg` the readout adds *(over 15°)* and is
    yellow, and the frame's tick on the paths is yellow, not red. Yellow
    is kept clear of the orange shield path and the red ticks.
  - Both numbers are in `data/checks/checks.json` (default 15° and 0.5
    blocks a second). A `-data` folder can hold its own
    `checks/checks.json`; it is read again on a save, as the clips are.
  - The first-person view has its own readout, under the shield and fist
    lines, measured on the viewmodel's paths.
- **A part of the action** (#220): `-onion-range 220,410` traces the
  paths and shows the keys only from 220 ms to 410 ms of the action. In
  the window, Shift N at one moment and Shift N at a later moment set
  the range; a third Shift N clears it. The second line says the range,
  for example *onion: paths 220-410 ms*.
- In the first-person view (`-view first` or `both`), the paths mode
  draws the same paths, the fist and the edge ticks there too, as the
  viewmodel traces them. There is no skeleton in first person.
- The keys are those of the clip posed: its own, or its first-person keys
  while those are posed (Tab). They sit where the bar lays them out,
  later by the hold after the hit.
- The paths are worked out again when the clip changes (a key, an undo),
  or the character or what it holds.
- A creature's clip has keys and ghosts at every key, but no paths: see
  "A creature's clips".

### The first-person view

Press **V**, or start with `-view first` or `-view both`, to see the
movement as the player sees it in the game: from the character's eye,
with the game's 70° field of view, and the arms and what they hold drawn
by the game's own viewmodel. **V** goes through first person, first and
third person side by side, and third person again. Both views play the
same moment: play, stop, step, the bar, slow motion, the hit preview (E)
with its hit-stop and shake, and Reduced motion (M) all work in each.

The view is laid out at 16:9, as the game's at 1280x720, with the
crosshair in the middle. It plays each clip's `first_person` block (see
"The `first_person` block" in [Clip files](animation.md)); posing by hand
(P) shows the pose held, with the placement as the file has it. As in
the game, the upper arms are not drawn while `hide_upper_arms` in
`viewmodel/viewmodel.json` is on, as it ships (#275). At its top left,
clear of the arms:

- **Shield on screen**: how much of the shield's box is in the view, and
  how much of its height from the top, for the rule that a medium shield
  shows about its top 30% in Ready.
- **The fist**: whether the left fist pokes out of the shield's outward
  face, seen from the enemy's side, for design's rule (#131, as #275
  restates it, 18 December 2026): the fist never pokes through the
  shield's outward face. Seeing the hand on the shield's back from the
  eye is natural and does not count. It reads *fist hidden from the
  enemy*, or *FIST SHOWS TO THE ENEMY: n of m points*: the fist is the
  box round the left hand's part (see "The hand" in
  [models.md](models.md)), the enemy's eye is 4 blocks (2 m) out from
  the middle of the shield's outward face, along it (see "Which face is
  outward" in [Clip files](animation.md)), points are spread over the
  fist's faces turned toward that eye, and a point counts when the line
  from that eye to it misses the shield's box. The arm and the sword do
  not count as cover. Until #275 the readout looked from the player's
  eye and counted only points on the screen.
- With the safe areas shown (**O**, or `-overlay`): the safe centre, the
  centre third, the fighting bar and the Guide prompt (Tab Guide), outlined
  over the view, and the viewmodel's pixels inside each, counted as at
  1280x720, as in the #124 mask check. The fighting bar and the prompt are
  laid out by the game's own code (`ui.FightBand`, `ui.PromptAbove`):
  the fighting bar is its row of slots, from the mode pill to the names.

The keys' help is hidden in first person, so it does not lie over the
arms: **F1** shows it. It is hidden in a `-snap` too, in every view.

**Missing gear** (#220): when the character holds no sword or no shield
that a readout needs, a warning at the top left says so and names a
character that has one, for example *warning: Wayfarer holds no shield
(needed by the slam): try -model Ironbound*. The edge ticks and the edge
readout need a sword; the slam, the block and the first-person shield
readouts need a shield. The warning shows in the window, in `-snap`, in
`-frames-out` and in `-check`. The playground never changes the
character by itself.

To move the arms, open the effect settings (**T**): the rows "first
person: right" and "first person: left" are the numbers of
`viewmodel/viewmodel.json` (see "The first-person view" in
[Clip files](animation.md)), with the same sliders, typing, undo and Save.
The rows "first person: shield grip" move and turn the shield on the
left hand (`out`, `up`, `side`, then `yaw`, `pitch`, `roll` about the
grip), in first person only (see "The shield grip" in [Clip
files](animation.md)). The rows "first person: motion" are its bob, sway and Reduced motion
numbers; watch them with `ready run`, `ready sprint` or `ready`, and M.
Posing (P) holds the arms still.
Saving the placement alone writes only `viewmodel/viewmodel.json`.

### Previewing a hit

Press **E**, or start with `-effects`, to see an action's hit as the game
shows it. The window frames wider, and a training dummy stands 3 blocks in
front of the character. Every blow of the sword and shield reaches it.

![The window with E on, just after the slam lands on stone](images/playground-effects.png)

- **The gold shape** on the ground is the game's shape of the blow:
  bright when the hit lands, then easing back.
- **On the hit's frame** the hit lands as the server judges it
  (`combat.Lands`, with the dummy's real girth). The basic attack lands
  light and a skill lands heavy, as in the game. A skill, like the slam, is
  also felt in the ground: it throws up pieces in the ground's colour
  (30, times the ground's own share in `beats.json`: 12 on stone, 54 on sand)
  and the ground's extras (dust, grass blades, sparks or splinters), a
  flash and the crack ring over its shape. A swing's blade tip chips the ground
  1.6 blocks in front: a few pieces and the ground's extras. Each piece's
  faces are lit by the sun as the land is (the top shows the ground's
  colour, the sides are darker), with a darker edge, so a piece reads as
  a solid block against the ground it came from. See "Debris and dust"
  in [User interface standards](ui.md).
- **The dummy** flashes white and rocks. Two white puffs are thrown up
  from it.
- **The flash of light:** a hit lights the stage and the character for a
  moment, as the game lights the land and the figures: a swing from the
  dummy, a slam from the middle of its shape. It shows in the window and
  in sheets (`-at`), for example `-at hit,378,420`. See "Combat impact"
  in [User interface standards](ui.md).
- **The hold and the shake:** the body holds at the hit for the game's
  hit-stop (0.05 s light, 0.08 s heavy), and the view shakes. Everything
  after the hit comes that much later: the marks, the time bar and the
  readout show it.
- **G** changes the ground block: grass, dirt, stone, sand, planks or
  brick. The floor and the debris take its colour, and the extras follow
  it.
- **M** is Reduced motion, as in the game's Settings: no hold and no
  shake. Debris, dust, the flash and the marks still show.
- **Q** is the effects quality: High (the game's default), Low or Off.
  Low and Off keep fewer particles, trail pieces, ripples and embers, by
  the caps in `emitters.json` and `marks.json`, and fewer ability motes
  with no glow, by `abilities.json`.
- **X** shows the effect counts at the bottom left: the pieces, the dust
  puffs, the sparks, blades, splinters and sparkles, the embers, and the
  ability effects' motes and ribbon points (`abilities.json`, #354) in
  the air against the caps of the quality, the most pieces a hit, and the
  lights against theirs.
  A count past its cap says how many are shrinking away.
- `-noshake` keeps the hold but not the shake. `-seed N` scatters the
  debris another way; the same seed always throws the same pieces.
- A dodge roll (`-vfx dodge`, or `-motion roll` with E) puffs as the game
  does: 3 puffs behind the feet as the roll starts, 2 at the feet as it
  ends.
- The swing lays its trail from 250 to 400 ms, read from the blade in the
  character's hand (the item `-hold` or H picks). Empty hands lay none,
  and the chip is then thrown from `at_blocks` in front of the feet. The
  slam lays its crack ring and its ripple from its hit.
- The readout says the preview is on, on which ground, and anything not
  as the game plays it: the quality, the seed, no shake, reduced motion.

The look and the numbers are the game's own: the window draws them with
`cmd/internal/impact`, the code the game uses. A change there shows here
at once. Going back in time shows the same hit as playing on to it.

A creature's attack has no hit preview. Its ground telegraph shows with
`-telegraph`, or E: see "Previewing a telegraph". What its attack makes
shows as the game shows it: the Sproutling's 10 pieces in the middle of
its circle and 8 puffs round its edge, from its hit; the Cinderhound's
scorch along its strip from the start of its travel, its 12 pieces where
its lunge ends, sprayed back, and its embers for 1.4 s from its hit,
drawn over the telegraph. `-at` for the Ember Lunge goes on past its recovery until 2 s after
its scorch is gone (9800 ms), so the scorch's fade can be seen: each part
stays 6 s from when it is laid, then fades over 1 s, as in
`-vfx lunge -material sand -at 6000,7000,8000,9000`.

**A player's hit under an enemy's telegraph.** `-telegraph` with the hit
preview (`-vfx slam -telegraph`) lays a Cinderhound's Ember Lunge strip
across the hit, filling over its wind-up from the start of the blow.
Inside it the hit throws less, as in the game: dust at most 30%, 60% of
the pieces, no sparks and no ground flash. The telegraph is drawn over
everything thrown up, so it stays whole. The sheet's title says it is
there.

```sh
./bin/playground -vfx slam -material sand -telegraph -cam top -at 362,400,500,700 -seed 7 -out slam-under-lunge.png
```

`-model`, `-motion` (or `-pose`), `-focus`, `-light` and `-models` choose
what the window opens on.

### Previewing a telegraph

A telegraph is an enemy's ember shape on the ground. It fills in over the
creature's wind-up, so a player can see where the attack lands (issue
#163, "Telegraphs" in [ui.md](ui.md)). The playground draws it with
`cmd/internal/telegraph`, the code the game uses. A change there shows
here at once. It shows in two ways.

**Under a creature's attack.** `-telegraph` with `-motion attack` draws
the attack's own ground (`creature.Attack`) under it. The Cinderhound's
Ember Lunge is a rectangle 6 blocks long and 1.5 wide, from the hound's
middle, the way it faces. The Sproutling's Seedling Hop is a circle of
radius 1.5, 3 blocks ahead, where its leap is drawn to land. The shape
fills over the wind-up and is full when the hit lands (800 ms, 1,000 ms).
Then it holds 80 ms and fades over 120 ms.

- In the window the camera starts higher and frames the whole attack.
  The attack plays over and over, and the telegraph with it.
- In a sheet each cell shows the telegraph at the cell's moment.
- `-at` picks moments of the attack, in a sheet or with `-snap`: `start`,
  `travel` (the travel starts), `hit`, `recover` (the open time ends),
  `end` or a time in ms from the start of the wind-up. Each label gives
  the time, the part of the attack (wind-up, travel, open, recovery), the
  telegraph's fill and HIT on the hit.
- `-ground` gives the floor's colour: `sand` for the training grounds,
  `stone` for a dark ground.
- A wide cell suits the long shape: `-cell 480x300`.

```sh
./bin/playground -model Cinderhound -motion attack -telegraph -ground sand -at 0,200,550,700,800,1200,2000,2400 -out lunge.png
./bin/playground -model Sproutling -motion attack -telegraph -ground sand -angle 60 -at 0,200,600,850,1000,1450,2050,2500 -out hop.png
./bin/playground -model Cinderhound -motion attack -telegraph -ground sand -at 650,hit -snap lunge-window.png
./bin/playground -model Cinderhound -motion attack -telegraph    # the window
```

**Every designed shape, from above.** `-telegraphs FILE` saves a sheet
to set beside the design's review sheets: 44 points a block, seen
straight down, with a line every block. The rows are the Sproutling's
hop (a circle, radius 1.5, 1,000 ms), the Cinderhound's lunge (6 x 1.5,
800 ms), the Brambleback's roll (8 x 2, 1,000 ms), and wave 3's overlap
(a lunge over two hops). The columns are 0%, 50%, 90% (in the flash),
100% (the hit) and 140 ms after the hit (fading). `-at` gives times in
ms from the start of each wind-up in place of those columns. The ground
is sand unless `-ground` names another.

```sh
./bin/playground -telegraphs telegraphs.png
./bin/playground -telegraphs telegraphs-stone.png -ground stone -at 0,400,700,800,900
```

### Working with a voxel editor

1. Start the window on your models folder: `./bin/playground -models models`.
2. Open a part of your character in the voxel editor, for example
   `models/ranger/head.vox`.
3. Change it and save.
4. The window reads the folder again within a second, and shows the change.
   It keeps the same character chosen.

If a character's files have a mistake, the window says what is wrong in red
and leaves that character out. Fix the file and save: the character comes
back. See [Making a character](models.md) for the files a character is made
of.

## Loot on a character

`-wear` puts Design's loot pieces on a character (#604). Later names go on over earlier ones:

```
./bin/playground -wear crag_crystal -out crag.png
./bin/playground -wear bog_hide,bog_walker_boots -motion run -out bog.png
./bin/playground -wear amber_gilt,helm=none -out amber.png
./bin/playground -wear crystal_troll_maul -motion great-axe-sweep -out maul.png
./bin/playground -wear ashen_obsidian -item "Armour stand" -out stand.png
```

- The tiers are `meadow_copper`, `crag_crystal`, `bog_hide`, `amber_gilt`, `ashen_obsidian` and `heartfire_dragonscale`.
- The bosses' pieces are `bog_walker_boots`, `crystal_troll_maul`, `amber_lantern_staff`, `dread_knight_ashen_blade`,
  `heartfire_greatsword` and `heartfire_dragon_scale_shield`.
- The slots are `helm`, `chest`, `legs`, `boots`, `gloves`, `cape`, `main_hand` and `off_hand`. An amulet and a ring do not show.

`-hold` and `-hands` still work, and go over what `-wear` gives. A weapon for both hands
leaves the off hand empty. Look at the maul, the greatsword and the Ashen Blade in the `great-axe-` movements, and at
the staff in the `staff-` ones: in a movement made for another weapon the left hand lets go
when it cannot reach. Reduced motion stops cape sway while keeping the lift from movement.

## The three kinds of sheet

| Sheet | Command | What it shows |
|---|---|---|
| Views | `./bin/playground -out views.png` | One character from the front, three-quarter, right side, back and left three-quarter |
| Movement | `./bin/playground -motion run -out run.png` | One character at several moments of a movement |
| Line-up | `./bin/playground -lineup -out all.png` | Every character side by side |
| Item | `./bin/playground -item "Ember greatsword" -out sword.png` | One weapon or shield on its own, from five sides |

![The starter character from five sides](images/playground-views.png)

![A run, twelve moments 0.05 seconds apart](images/playground-run.png)

![A greatsword on its own](images/playground-item.png)

## Options

| Option | Default | Meaning |
|---|---|---|
| `-out FILE` | none | Save a sheet to this PNG file and exit. With no `-out`, the window opens |
| `-model N` or `-model NAME` | `1` | The character: its number in `-list`, or its name |
| `-models DIR` | `models` | The folder of characters made in a voxel editor. See [Making a character](models.md) |
| `-pose NAME` | `stand` | For views and a line-up: the movement to hold the character in |
| `-motion NAME` | none | Make a movement sheet of this movement |
| `-creature-dir DIR` | none | Show the creature in this folder in place of `-model`: a `creature.json` with its `.vox` parts, and its clips in `DIR/animation`. Nothing is built in. See "A creature from a folder" |
| `-list-anims` | off | Print every name `-anim` takes for the creature of `-creature-dir` or `-model`, one a line, and exit |
| `-anim NAME` | none | Show this movement or clip: `stand`, `walk`, `run`, `turn`, `attack`, a clip by its file's name, or, for a creature, `turntable`. With `-out-gif` or `-out-mp4` it is saved; with neither, the window opens on it. Not with `-motion`. See "A creature from a folder" |
| `-out-sheet FILE` | none | Save the five views to this PNG file, large (`720x720` a view unless `-cell` is given), and exit. A creature is framed by what it fills. `-pose` holds a movement or a clip |
| `-out-gif FILE` | none | With `-anim`, for a creature: save the clip as a GIF that loops, and exit |
| `-out-mp4 FILE` | none | With `-anim`, for a creature: save the clip as an MP4 that joins its start, and exit. It needs ffmpeg |
| `-frames N` | `12` | With `-motion`: how many moments to show, from 1 to 64 |
| `-every S` | `0.05` | With `-motion`: seconds between moments |
| `-angle D` | `90` | With `-motion`, `-lineup`, `-out-gif` or `-out-mp4` (`40` for these two): where the camera stands, in degrees round the character. 0 is in front, 90 is on its right, 180 is behind |
| `-item N` or `-item NAME` | none | Show this item on its own, from five sides. Needs `-out` |
| `-silhouettes WEAPON` | none | With `-out`: save the black shape of the weapon's basic attack and of each skill at its hit, from the side and from in front (#478): `sword_shield`, `bow`, `fire_staff` or `ember_censer`. It opens no window, not even a hidden one. The sheet has no words, so it can test whether the skills can be told apart; the order is printed |
| `-hands N` or `-hands NAME` | none | Every character wears the hands of this character, by its number in `-list` or its name: the hands slot showing its own piece (#193). Not for a creature, and not with `-item`. See "The hand" in [models.md](models.md) |
| `-wear NAMES` | none | Every person wears these pieces of loot (#604), with commas between: a tier for all its pieces, a boss's piece for its own slot, or `slot=name` for one slot, with `none` to leave it out. See "Loot on a character" |
| `-hold N`, `-hold NAME`, `-hold own`, `-hold none` | `own` | What the character holds: an item by its number in `-list` or its name, the items it came with, or nothing. A weapon goes in the right hand and a shield in the left; the Bow (`"Hunter's bow"`) goes in the left hand alone (#341), on the hand's grip: each item is measured from its grip, so a swap keeps the grip in the fist, and a clip that keys the grip joints works for any weapon |
| `-focus PART` | `body` | The part to show: `body`, `head`, `torso`, `hands` or `legs` |
| `-light NAME` | `sun` | `sun` for full sun, or `shade` for no sun |
| `-cell WxH` | `360x480` | The size of one cell, in points, from 64 to 1024 each way |
| `-lineup` | off | Make a line-up. Needs `-out` |
| `-skeleton` | off | With no `-out`: open the window with the skeleton and the bones' names shown |
| `-feet` | off | With no `-out`: open the window with the planted feet marked, and how far each foot slides in a frame (J) |
| `-aim DEG` | none | With no `-out`: turn the upper body toward an aim this many degrees to the right of the body's first facing, in fighting mode (A and D move it). See "The aim twist" |
| `-view NAME` | `third` | With no `-out`: the window's view: `third`, `first` (the game's first-person view, with the arms the player sees) or `both`, side by side. See "The first-person view" |
| `-overlay` | off | With no `-out`: show the HUD's safe areas over the first-person view, as O does |
| `-onion NAME` | none | With no `-out`: onion skin the movement, as N does: `keys` or `paths` |
| `-onion-range A,B` | none | With `-onion paths`: trace only from A ms to B ms of the action, as Shift N does. See "Onion skinning" |
| `-check FILE` | none | With `-motion`: write the window's readouts as JSON to FILE, at each `-at` moment or every frame (1/60 s), and exit. No window shows. Not with `-out`, `-snap` or `-frames-out`. See "Checks as JSON" |
| `-effects` | off | Show a hit as the game does. In the window, as E does. In a sheet, with `-at` |
| `-ground NAME` | `grass` | With `-effects`, `-telegraph` or `-telegraphs`: the ground block: grass, dirt, stone, sand, planks or brick. `-telegraphs` uses sand when it is not given |
| `-material NAME` | none | The ground, as `-ground`, by the design's names: sand, grass, stone, dirt, brick or planks. `snow` is refused (no block yet). With `-ground`, both must agree. See "Reviewing effects" |
| `-vfx NAME` | none | Show an effect with the movement that makes it: `swing`, `slam`, `dodge`, `lunge`, `sproutling-land`, `defeat`, `regrow`, `build-break` or `build-place`, or an ability effect of `abilities.json`: `arrow`, `power-shot`, `volley`, `bow-draw`, `rain-of-arrows`, `fire-bolt`, `arcane-nova`, `burning-ground`, `hearth-mend`, `ring-of-embers`, `weak-glow`, `double-spark` or `level-up`. Not with `-motion`. See "Reviewing effects" |
| `-vfx-sheet FILE` | none | Save a review sheet of every ability effect of `abilities.json`, each in third and then first person at its clearest moment, to this PNG file and exit. Goes with `-quality`, `-reduced`, `-material` and `-data`. See "Reviewing effects" |
| `-carved N` | 0 | Make the floor blocks of the ground, carved by N hits of the movement before it starts (0 to 20) and by the hit itself. See "Carved ground" |
| `-carve-depth` | off | With `-carved`: colour each carved column by its depth, yellow one layer, red two |
| `-protected` | off | With `-carved`: protect the dummy's place and colour the blocks that never carve |
| `-move NAME` | none | Show a movement by the design's name: `swing`, `slam`, `dodge` or `lunge`. Not with `-motion` |
| `-seed N` | `0` | With the hit preview: the seed that scatters the debris. The same seed throws the same pieces |
| `-quality NAME` | `high` | The effects quality: `high` (the game's default), `low` or `off`, as Q does. Particle caps are in `emitters.json`, trail/ripple/ember caps in `marks.json`, ability-effect caps in `abilities.json`, and light caps in `impact.json` |
| `-noshake` | off | With the hit preview: no shake; the hold stays |
| `-counts` | off | With the hit preview in the window or a `-snap`: show the effect counts against their caps and the lights, as X does |
| `-cam NAME` | none | The camera: `first`, `third`, `top`, `low`, `side`, or `yaw,pitch,dist` in degrees, degrees and blocks. Not with `-angle`. `-cam first -out` makes a first-person sheet of a movement; `first` does not go with a sheet of views or a line-up. See "Reviewing effects" |
| `-telegraph` | off | With a creature's attack (`-model Cinderhound -motion attack`): show the game's ember ground telegraph under it, in the window, a sheet or a `-snap`. See "Previewing a telegraph". With the hit preview (`-vfx slam`): lay a Cinderhound's telegraph across the hit. See "Previewing a hit" |
| `-telegraphs FILE` | none | Save a sheet of every designed telegraph from above to this PNG file and exit. Goes only with `-ground` and `-at` (times in ms) |
| `-reduced` | off | With `-effects` or `-view`: Reduced motion, as M does. The ability effects calm down too: fewer motes, less flicker, sway and spin |
| `-tune` | off | With no `-out`: open the window with the effect settings' panel, as T does. See "Tuning the effects" |
| `-tune-group TEXT` | none | With `-tune`: open the panel on the first group that starts with TEXT, such as `emitters: moves.slam` or `marks: scorch`. See "Tuning the effects" |
| `-data DIR` | none | Play the clip files, effect settings and movement values (`movement/fluidity.json`, see [Movement and combat fluidity](movement.md)) in this folder, laid out as the source's `data` folder, instead of the built-in ones. The window plays them again when they are saved, and shows a mistake at the top until it is mended. With `-creature-dir`, only the creature's clips and `effects/abilities.json` are read from it. See "Trying changes without building the game" in [Clip files](animation.md) |
| `-validate DIR` | none | Check every data file in this folder with the game's own readers, print each problem with its file and field, and exit: 0 when all is good, 1 on a problem. No window shows. A part not in the folder is skipped and named. Goes with no other option. See "Checking a data folder" in [Tooling](tooling.md) |
| `-new NAME` | none | With `-data`: make a new movement, `animation/NAME.json` in the folder, and show it. See "New movements" |
| `-at LIST` | none | With `-motion`, and `-out` for a sheet, `-snap` for the window's pictures or `-check` for its readouts: the moments to show, split by commas. A name (`start`, `windup` where the wind-up ends, `hit`, `strike` where the strike ends, `end`) or a time in ms from the start. For a creature, the moments of its attack: `start`, `travel`, `hit`, `recover`, `end` or ms from the start of the wind-up |
| `-snap FILE` | none | Save a picture of the window to this PNG file and exit. With `-at`, at those moments: one moment is one picture, more are a sheet of them. See "Pictures for review" |
| `-pictures DIR` | `.` (the folder the playground runs in) | Where Ctrl P saves pictures. The folder is made if it is not there |
| `-notes DIR` | `playground-notes` | The folder F9 keeps notes in, with their pictures. See "Notes while you watch" |
| `-frames-out DIR` | none | With `-motion`, `-move` or `-vfx`: save every frame of the movement as numbered PNG files in this folder, with `movement.gif` and, when ffmpeg is on the PATH, `movement.mp4`, and exit. Not with `-out`, `-snap` or `-at`. See "Exporting a movement" |
| `-fps N` | `60` | With `-frames-out`, `-out-gif` or `-out-mp4`: frames a second, as the GIF and the video play them, from 1 to 120. A GIF of `-out-gif` has at most 50 |
| `-slow N` | `1` | With `-frames-out`, `-out-gif` or `-out-mp4`: N times as many frames over the same movement, so it plays N times slower, from 1 to 16 |
| `-base NAME` | none | With `-motion`: lay the clip over this movement in place of standing (walk, run, sprint, dodge and others). See "Layers and crossfades" |
| `-then NAME[,NAME...]` | none | With `-motion`: play this movement after it, to see the crossfade. A list plays each in turn, up to 8. Not with `-effects`. See "Layers and crossfades" |
| `-blend MS` | the file's | With `-then`: the crossfade time in ms, from 0 to 2000 |
| `-frame-labels` | off | With `-frames-out`: show the window's words, time, part and HIT, and the time bar, on each frame |
| `-clip CLIP=FILE` | none | Play a clip file as a version of a built-in clip, beside it: `-clip slash=review/slash_v2.json`. Give it again for more. See "Clip versions" |
| `-compare NAME` | none | With `-motion`: show this movement (a version such as `slash_v2`, or any other) beside the movement, at the same moment. See "Comparing two clips" |
| `-compare-data DIR` | none | With `-motion`: show the same movement from this data folder beside it. See "Comparing two clips" |
| `-compare-mode NAME` | `side` | With `-compare` or `-compare-data`: `side` (side by side) or `overlay`, as Shift C does |
| `-set-key CLIP@MS JOINT=V,...` | none | With `-data`: set joints in the key at MS ms of a clip, with no window, and save. See "Changing clips from the command line" |
| `-add-key CLIP@MS`, `-move-key CLIP@MS=TO`, `-delete-key CLIP@MS`, `-ease CLIP@MS=EASE`, `-curve CLIP@MS=X1,Y1,X2,Y2` | none | With `-data`: the other key changes, with no window. See "Changing clips from the command line" |

The movements are the same ones the game's `-pose` option takes: `stand`,
`walk`, `run`, `sprint`, `back`, `strafe`, `jump`, `fall`, `land`, `roll`,
`swim` and `tread`. `ready` holds the fighting stance, and `ready run` and
`ready sprint` move with it held, as in fighting mode: for the
first-person bob. On the move the body holds Ready's first key, so
`ready` shows the loop's tilt and `ready run` does not (#232). The actions are movements too: `slash`, `chop`,
`thrust`, `block`, `slam` and `cast`. Each new movement in a `-data`
folder is one too, by its file's name (see "New movements"). The
scripted previews of grounded movement are movements too: `start`,
`stop`, `strafe start`, `combat run`, `land settle` and `roll exit` (see
"Grounded movement"). So are the open world's relaxed idle and run
(#270): `build idle`, `build run`, `build sprint`, `fight idle`, `fight
run`, `fight sprint`, `mode switch`, `fight idle slash` and `fight run
slash` (see "The relaxed idle and run").

## Reviewing effects

Design can make every review picture and clip of an effect from the
playground, with no server (#207). These options pick by the design's
names (vfx_destruction_v1.md, section 12) and set what the other options
set, so each works with a sheet (`-out`), `-snap`, `-frames-out` and the
window.

```sh
./bin/playground -vfx slam -material stone -at 300,362,450,600 -seed 7 -out slam.png
./bin/playground -vfx slam -cam first -at windup,hit,400,600 -snap slam-first.png
./bin/playground -vfx swing -cam top -quality low -at hit,400 -out swing-top.png
./bin/playground -vfx lunge -at 0,700,800,1200 -out lunge.png
./bin/playground -vfx defeat -frames 6 -every 0.08 -out defeat.png
./bin/playground -vfx slam -cam side -frames-out /tmp/slam -fps 30 -slow 4
./bin/playground -data ~/emberkeep-data -vfx slam -material sand -tune
./bin/playground -vfx fire-bolt -cam first -at 340,380,420 -snap bolt.png
./bin/playground -vfx rain-of-arrows -quality low -reduced -frames-out /tmp/rain -slow 4
./bin/playground -data ~/emberkeep-data -vfx burning-ground
./bin/playground -vfx-sheet abilities.png
```

- **`-vfx NAME`** shows an effect with the movement that makes it:
  - `swing`: the basic attack (`slash`) with the hit preview: the blade
    tip's chip in the ground, a light hit on the dummy, its flash, rock
    and puffs, the hold and the shake.
  - `slam`: the shield slam with the hit preview: a heavy hit, felt in the
    ground: its pieces, the ground's extras, the flash and the crack ring.
  - `dodge`: the dodge roll with its puffs, 3 at the start and 2 at the
    end.
  - `lunge`: the Cinderhound's Ember Lunge with its ground telegraph, the
    scorch along its strip, the furrow its skid carves, the 12 pieces of
    its skid and its embers. The stage is carved ground (as `-carved 0`
    when `-carved` is not given), so the furrow shows growing: from the
    hit at 800 ms, a quarter more at 900, 1000 and 1100 ms.
  - `sproutling-land`: the Sproutling's hop and landing with its ground
    telegraph, the 10 pieces of its landing and 8 puffs round the
    circle's edge.
  - `defeat`: a Sproutling's defeat, played again every 1.5 s: it shrinks
    away over 200 ms, and 8 soft puffs and 6 pale blue sparkles rise
    where it stood. In a sheet, `-frames` and `-every` pick the moments.
  - `regrow`: carved ground growing back, played again every 1.4 s:
    what `-carved N` slams carved (1 if not given) rises over 800 ms, the
    second layer first, under the light-blue mend shimmer. The character
    stands. See "Carved ground".
  - `build-break`: a break in Build Mode (#280): the swing
    (`build-swing`), and 8 bits of the `-material`'s block thrown up from
    a 2x2x2 cube 3 blocks in front of the character as the swing starts.
    No dummy. The bits follow `-quality`: none at Off.
  - `build-place`: a place in Build Mode: the swing, and a 2x2x2 cube of
    the `-material`'s block 3 blocks in front popping in from 85% of its
    size to its whole size over 60 ms as the swing starts, drawn by the
    game's own code. The stage is carved ground with nothing carved, so
    the cube stands on real blocks. With `-reduced` there is no pop: the
    cube shows at its whole size from the start, as in the game. Use `-at 0,15,30,45,60`
    or `-frames-out` to see it grow.
  - The ability effects of `abilities.json` (#355), each played again
    and again as the game plays it, at the weapons' own speeds, sizes
    and lives (`data/weapons`): `arrow` (the Bow's arrow
    flies to the dummy and hits it), `power-shot`, `volley` and `arcane-nova` (#606),
    `bow-draw` (a full draw's star at
    the nock), `rain-of-arrows`, `burning-ground` (each on its circle
    round the dummy, for its whole life), `fire-bolt` (to the dummy),
    `hearth-mend` (through the dummy to its range), `ring-of-embers` (in
    front of the character), `weak-glow` (the Nature Elemental's glow,
    shown on the dummy), `double-spark` (its ×2 spark, twice a
    playing) and `level-up` (#367 part 4: the gold burst round the
    character when a level is gained). The gathers (#479) are
    `gather-sword-shield`, `gather-bow`, `gather-fire-staff` and
    `gather-ember-censer`. The character stands. With `-data`, a change to
    `abilities.json` plays at once. `-cam`, `-quality`, `-reduced`,
    `-at` (ms of a playing), `-snap` and `-frames-out` with `-slow` all
    work with them (`cmd/playground/abilityfx.go`).
  - A name the design gives that is not built yet (`roll`,
    `break-crate`, `break-barrel`, `break-fence`,
    `break-crystal`, `break-wall`) is refused with the list of
    the effects there are. A lane that builds one registers it
    (`registerEffect` in `cmd/playground/vfx.go`).
  - `-vfx` picks the movement, so `-motion` does not go with it. `-model`
    may pick another character for `swing` and `slam`; a creature's
    effect picks its creature.
- **`-vfx-sheet FILE`** saves one sheet of every ability effect, each in
  third person and then first person at its clearest moment, titled with
  the effects quality. Give `-quality` and `-reduced` to review those.
- **`-move NAME`** shows a movement by the design's name, with no effect:
  `swing` (`slash`), `slam`, `dodge` (the dodge roll) or `lunge` (the
  Cinderhound's attack). With `-vfx` it must name the same movement.
- **`-material NAME`** is the ground, as `-ground` and G: `sand`, `grass`,
  `stone`, `dirt`, `brick` or `planks`, each the game's block. `snow` is
  refused: the game has no snow block yet.
- **`-at LIST`** freezes moments, in ms from the start (or by name),
  split by commas. One sheet or `-snap` sheet shows them all.
- **`-seed N`** makes the debris repeat: the same seed throws the same
  pieces the same way each time. Each hit's seed is made from it and the
  move (`impact.HitSeed`), as the game makes one from the realm, the
  striker and its count of strikes.
- **`-quality high|low|off`** is the effects quality (Q in the window,
  Effects in the game's Settings, High by default). Low throws up 12
  pieces a hit, at most 96 at once, 24 puffs and 40 sparks, blades and
  splinters; Off no pieces, no sparks and at most 8 puffs; the flash and
  the carving show at every quality. The caps are in `emitters.json`. The
  flashes of light follow the quality too: at most
  `lights.most_by_quality` in `impact.json` (none at Off). The hit
  preview shows them, in sheets, `-snap`, `-frames-out` and the window.
- **`-counts`** (X in the window) shows the effect counts against their
  caps and the lights, in the window and in a `-snap`.
- **`-reduced`** is Reduced motion: no hold and no shake. **`-noshake`**
  keeps the hold, with no shake, as the game's Screen shake Off does, for
  every kind of hit.
- **`-cam`** places the camera:
  - `first`: the game's first-person view, as `-view first`. With
    `-motion`, `-out FILE -cam first` makes a first-person sheet: the
    window's pictures at the `-at` moments (or `-frames` moments
    `-every` apart), as `-snap` makes them. A sheet of views or a line-up
    draws from outside and does not take `first`.
  - `third`: the window's start camera, a little above and to the side.
  - `top`: from above, 80° down, the character facing right.
  - `low`: low, just under the middle of the body.
  - `side`: level, from the character's right.
  - `yaw,pitch,dist`: degrees round the character (0 in front, 90 on its
    right), degrees above level (−10 to 85), and blocks from the middle of
    what it looks at (0.5 to 200). For example `-cam 30,25,9`.
  - The mouse and the wheel move it on from there; C puts the start
    camera back. `-cam` does not go with `-angle`. In a sheet of views,
    each side keeps its own angle and takes `-cam`'s height and distance.
- **Capture** at real speed and slowed: see "Exporting a movement"
  (`-frames-out`, `-fps`, `-slow`, `-frame-labels`). First person works
  (`-cam first`): the effects draw in it as in the game.
- The effect numbers are read again from a `-data` folder within a second
  of a save (see "Trying changes without building the game" in [Clip
  files](animation.md)). A mistake shows in red at the top of the window,
  and the last good values go on playing.

### Carved ground

The floor can be real blocks of the ground, carved as the training
grounds carve them (#203). It uses the game's rules
(`data/effects/carve.json`) and the game's chunk meshes, so it looks as
the game does.

```sh
./bin/playground -vfx slam -material sand -carved 3 -at 0,362,700 -seed 7 -cam 200,55,9 -out slam-carved.png
./bin/playground -vfx slam -telegraph -material sand -carved 3 -at 200,600 -cam 150,62,13 -out telegraph-carved.png
./bin/playground -vfx regrow -material grass -carved 3 -at 0,200,400,600,800 -cam 200,60,14 -out regrow.png
./bin/playground -vfx slam -material sand -carved 1 -carve-depth -protected -at 0,700 -cam 180,70,10 -out depth.png
./bin/playground -vfx lunge -material sand -at 800,950,1100 -seed 7 -cam 250,30,5 -out lunge-furrow.png
./bin/playground -vfx regrow -material stone -carved 3 -at 0 -cam 200,60,9 -out tint-stone.png
```

- **`-carved N`** (0 to 20) makes the floor blocks of the ground and
  carves it with N hits of the movement before it starts, 2 s apart, all
  from the same place. The hit itself carves too when it lands. It works
  with the swing, the slam, the Sproutling's landing and the
  Cinderhound's skid; another movement is refused. The Cinderhound's
  furrow carves in its steps, as the game does: each prior hit's furrow
  is whole, and the attack's own grows from its hit to 300 ms later.
- The cut faces show the material tint of the game: sand 12% darker,
  dirt 10% darker, stone 8% lighter, and grass the dirt picture
  (`exposed_percent` in `carve.json`). With `-data`, the window shows a
  changed percentage at once. `-vfx regrow ... -at 0` shows the carved
  ground with no hit shape over it, the best view of the tint.
- **`-carve-depth`** (with `-carved`) colours each carved column: yellow
  for one layer, red for two.
- **`-protected`** (with `-carved`) protects the dummy's place, as the
  training grounds protect their target, and colours the blocks that
  never carve. Without it the dummy's place carves, so the slam's crater
  shows whole.
- `-vfx regrow` grows the carving back in a loop (see above).
- The crack ring of a slam lies in the crater, on the carved floor.

**Coming with #204, #205 and #206.** These are not in the playground yet;
they come with the lanes that build what they show: the co-op check as
two views with a frame diff (#203 checks it in a test instead:
`TestTwoGamesCarveAlike` in `cmd/emberkeep`); the `break-*` effects;
point lights.

## Pictures for review

**Ctrl P** saves the window as it is drawn: the character, the overlays,
the readouts and any panel open. Each file is named for what it shows,
so a folder of them sorts and reads without opening them: the
character, the movement (with "posing" while posing), the view and the
time through the movement, for example
`ironbound-mid-game-gear-plate-over-mail-sword-and-shield-slash-first-person-332ms.png`.
A name already taken gets `-2`, `-3` and so on: a picture is never
written over. The note at the bottom of the window says where it went.

To catch an exact moment, stop (Space), step to it (`,` and `.`, `[` and `]`, or H for the
hit), then press Ctrl P.

**Pictures without the window's keys.** `-snap FILE -at LIST` opens the
window, takes its picture at each moment, saves and closes. It shows
whatever the window shows, so it works in **first person** and **side by
side** (`-view`), with the hit preview (`-effects`, `-ground`,
`-reduced`), the safe areas (`-overlay`) and onion skins. The moments
are the ones `-at` takes for a sheet: `start`, `windup`, `hit`,
`strike`, `end` or a time in ms.

- One moment saves the window's picture as it is.
- More save one sheet: the pictures at half size, three to a row, under
  a title, each labelled with its number, time, moment, phase and HIT,
  as action sheets are.

```
go run ./cmd/playground -model 2 -motion slam -view first -effects -at windup,hit,450 -snap slam-first.png
```

A sheet made with `-out` draws the character alone, from outside, with
no window; use it for third-person moments from several sides. With
`-cam first` it is the first-person view's sheet, made as `-snap` makes
one.

## Notes while you watch

One person watches the window while another, or an agent, changes the
creature's files. The window reads the files again when they are saved,
and **F9** (or `/`) sends a note back:

1. Press F9 at the moment you want to change. The movement stops there.
2. Type what should change, and press Enter. Escape leaves the note.
3. The movement goes on.

```sh
./bin/playground -creature-dir DIR -anim attack -notes DIR/notes
```

Each note is one JSON line in `notes.jsonl` in the `-notes` folder
(`playground-notes` unless given, which git ignores), with the window's
picture beside it. The line has the words (`text`), the character or
creature (`model`, `creature_dir`, `data`), the movement and the time into
it (`motion`, `ms`, `phase`), the clip's key there (`key`), and the view
and camera (`view`, `cam`). The note is not in the picture, and nothing is
sent anywhere: it all stays on this computer. `/` does the same as F9, for
a keyboard whose F9 is a media key; it does nothing while a number is
typed.

To see a creature's moment again after a change, give the note's own values:

```sh
./bin/playground -creature-dir DIR -anim walk -snap again.png -at 250 -cam 123.4,10.0,7.25
```

`-at` takes a time in ms in any clip of a creature here, and `hit` in one
that hits.

## Checks as JSON

`-check FILE` writes what the window's readouts say, for a script or a
reviewer to read, and exits (#220). No window shows, and the same
command writes the same file every time.

```
go run ./cmd/playground -model Ironbound -motion slam -view first -check slam.json -at 362
go run ./cmd/playground -model Ironbound -motion slash -view both -data mydata -check slash.json
```

- With `-at`, there is one entry for each moment. With no `-at`, there
  is one for each frame (1/60 s) from the start to the end of the action.
- It goes with `-view`, `-data`, `-model`, `-hold`, `-base` and the other
  window options. The view chooses the readouts: `third` gives the
  third-person ones, `first` the first-person ones, `both` both.
- At the top: the character, the movement, the view, what the character
  holds, the edge limit in use and the warnings (missing gear).
- Each entry has:

| Field | Meaning |
|---|---|
| `ms` | The time from the start of the movement |
| `phase` | `wind-up`, `strike`, `recovery` or `rest`, as the top right says |
| `hit` | True at the hit's frame, as HIT shows |
| `third_person`, `first_person` | The readouts of each view in use |
| `edge_vs_path_deg`, `edge_still`, `edge_over_limit`, `edge_words` | The edge against the path, as the readout says it. No angle when the blade is still or there is no sword |
| `shield`, `shield_on_screen_pct`, `shield_height_from_top_pct`, `shield_words` | First person: the shield readout. `shield` is `on screen`, `off screen` or `none` |
| `fist_hidden`, `fist_points_shown`, `fist_points_tried`, `fist_words` | First person: the fist readout |
| `feet` | Each foot: planted or not, and how far it slid in the frame, in blocks (as J shows) |
| `first_person_follows` | The warnings for first-person keys that follow third-person body joints. See "Editing the first-person keys" |

The values are the window's own: for example the shipped slam at 362 ms
reads *fist hidden from the enemy* and 46% shield on screen in both.

F12 is raylib's own key: it saves `screenshot000.png` and so on in the
folder the playground runs in, with no name for what it shows. Use
Ctrl P.

## Clip versions

A version is another take on a built-in clip (an action or the Ready
stance), kept beside it to play and compare (#220). The game never plays
a version: `slash_v2` never takes the place of `slash`.

- **In a `-data` folder**: a file in `animation/` named after the clip,
  `_` and a tag, that holds the clip's own name, is a version:
  `animation/slash_v2.json` with `"action": "slash"`. The tag is small
  letters, digits, `-` and `_`.
- **A folder of versions alone** plays the built-in clips beside them.
  So `slash_v2.json` needs no copy of every other clip. Saving a built-in
  clip into such a folder writes every clip, as the folder's clips are
  then read whole.
- **From any file**: `-clip slash=path/slash_v2.json`. The version takes
  the file's name when it is named as a version (`slash_v2`). Otherwise it
  is `slash_v2`, or the next free `slash_v3` and so on. The terminal says
  which. The file's `"action"` must be the clip's name.
- A version is a movement of its own name: `-motion slash_v2` plays it,
  `-compare slash_v2` shows it beside `slash`, and Up and Down reach it.
  It hits as its clip does: what an action hits is not in a clip file.
- Edit a version as any clip: posing, keys, Ctrl S. It is saved into the
  `-data` folder as its own file (`animation/slash_v2.json`), never over
  the clip's. A `-clip` version saved there is read from there after.
- A version is read and checked as its clip's file is. A mistake in a
  version in the `-data` folder shows as any other mistake; the game's own
  `-data` leaves version files out, even one with a mistake.

```
go run ./cmd/playground -model Ironbound -motion slash_v2 -data review
go run ./cmd/playground -model Ironbound -motion slash -clip slash=review/rekey/slash.json -compare slash_v2
```

## Comparing two clips

`-compare NAME` shows a second movement beside the first, at the same
moment: a version (`-compare slash_v2`) or any other movement.
`-compare-data DIR` shows the same movement from another data folder.
Both together show NAME from DIR's folder. The first is **A**, the
second **B**; a label over each names it, B with its part and HIT, and
with paths on its edge against the path.

```
go run ./cmd/playground -model Ironbound -motion slash -data review -compare slash_v2
go run ./cmd/playground -model Ironbound -motion slash -compare-data ~/emberkeep-data -view first
go run ./cmd/playground -model Ironbound -motion slash -compare slash_v2 -compare-mode overlay -onion paths -at 290,332,360 -snap compare.png
go run ./cmd/playground -model Ironbound -motion slash -compare slash_v2 -frames-out /tmp/compare
```

- **Side by side** (`-compare-mode side`, the default): A has the left
  half and B the right. With both views (`-view both`) A has the top half
  and B the bottom, each in third and first person.
- **Overlaid** (`-compare-mode overlay`): B is laid at half strength over
  A, in each view. Where the two match the picture is solid; where they
  differ, each shows faint.
- Shift C changes between the two.
- Both play the same time in ms from the start. The time bar, the marks
  and `-at` follow A.
- It works with `-view`, `-snap`, `-frames-out`, `-onion` (each has its
  own paths and ticks), `-effects` and `-base`, which lays both over the
  same movement.
- Posing and editing work on A; B shows its own moment.
- `-compare-data` reads the folder's clips, first-person placement and
  blending once, at the start; the effect settings come from A. A new
  movement only A has plays as A's.
- The skeleton (B) and the planted feet (J) are not drawn while
  comparing. It does not go with `-out` or `-check`, and a creature has
  no versions yet.

## Changing clips from the command line

The clip editor's changes run with no window too (#220), for scripts and
reviews:

```
go run ./cmd/playground -data review -set-key slash@332 WristBend=-30
go run ./cmd/playground -data review -add-key slash@380 -move-key slash@380=390 -ease slash@390=curve -curve slash@390=0.1,0.9,0.2,1
go run ./cmd/playground -data review -set-key fp:slash@332 ElbowR=20,R_forward=0.05
go run ./cmd/playground -data review -delete-key slash_v2@410
```

| Option | What it does |
|---|---|
| `-set-key CLIP@MS JOINT=V,...` | Set joints in the key at MS ms, as typing them in the joints' panel and K do. With no key there, it makes one. The joints may follow as the next words: `-set-key slash@332 WristBend=-30 ElbowR=10` |
| `-add-key CLIP@MS` | Add a key that holds the pose as it is, as K with nothing set does. Refused when a key is there |
| `-move-key CLIP@MS=TO` | Move the key at MS to TO ms, between the keys either side |
| `-delete-key CLIP@MS` | Delete the key at MS. The first and the last stay |
| `-ease CLIP@MS=EASE` | The easing from the key at MS to the next: `in-out`, `linear`, `in`, `out`, `hold` or `curve` |
| `-curve CLIP@MS=X1,Y1,X2,Y2` | The curve handles of the key at MS, and its easing to `curve`. x from 0 to 1, y from −1 to 2 |

- CLIP is a clip, a version (`slash_v2`) or a new movement; MS is a time in
  ms from its start, as the window's top right shows it. `fp:CLIP@MS`
  changes the clip's first-person keys.
- A joint is named as the joints' panel names it. A placement row, such
  as `R forward`, is written `R_forward`.
- The changes run in the order given, through the window's own editor,
  on the `-model` character's body. They are checked as the window checks
  them, with the same words.
- **A refused change** prints why, saves nothing and exits with 1. A
  value past a joint's limits is refused, not cut to the limit.
- When all are good, the changed clips are saved into the `-data` folder
  as Ctrl S saves them, and the terminal says what each did.
- With `-snap`, `-frames-out` or `-check` too, the playground then goes on
  to make them from the changed clips; otherwise it ends. A later run with
  `-data` plays the changed clips, in the window, `-snap` and
  `-frames-out`.
- It does not go with `-out`, `-compare`, `-compare-data` or `-new`.

## Layers and crossfades

`-base` and `-then` preview the layer mask and the crossfades of
`data/blending/blending.json` (issue #202, "Layers and crossfades" in
[animation.md](animation.md)). Each makes a movement of its own, named
after its parts, so the window, a sheet (`-out`) and `-frames-out` show it
as any other, in third person and in first person (`-cam first`).

```sh
go run ./cmd/playground -motion slash -base walk
go run ./cmd/playground -motion slam -base sprint -out /tmp/slam-sprint.png
go run ./cmd/playground -motion slash -base dodge -cam side -frames-out /tmp/roll -fps 30 -slow 4
go run ./cmd/playground -motion slash -then slash -blend 150 -cam first -frames-out /tmp/again
go run ./cmd/playground -motion ready -then walk -data ~/emberkeep-data
```

- `-base NAME` lays the clip over a movement in place of standing: stand,
  walk, run, sprint, back, strafe, jump, fall, land, roll or `dodge` (the
  roll). The body is in fighting mode, as for the attack alone. Over a
  dodge roll, the roll starts as the action's strike starts (a third of
  the way through a clip that does not hit) and lasts 420 ms, as the
  game's roll does. The roll takes the whole body: the action
  crossfades into the roll over the file's time to `roll` (80 ms) and
  is not seen again. The roll starts before the hit, so it cancels the
  hit, as in the game: the sheet marks the moment `CANCELLED` in place
  of `HIT`, and `-effects` shows no hit (no pieces, no hold or shake,
  no light). The swing's trail stops with the tuck.
- `-then NAME` plays another movement when the first ends: an action, a
  stance or a movement such as `walk`. With `-base`, a next clip is laid
  over the same base. One playing is every part and the rest after them.
- `-then` takes a list, up to 8: `-motion slash -then combo,slash` plays
  the slash, the combo and the slash again, each when the one before it
  ends.
- `-blend MS` sets every crossfade of the preview, from 0 to 2000 ms, in
  place of the file's times. With no `-blend` the file's times are used.
- `-motion combo` plays the whole 1-2-3 combo (#243): slash down, slash
  up and the shield finisher, as the game plays three clicks by the
  split. `-motion combo-broken` plays the combo broken after hit 2, as
  the game plays two clicks. `-motion slash` is the combo broken after
  hit 1. The time line marks each hit (332, 832 and 1410 ms) and a sheet
  labels each `HIT`. The ground shows the sword's sweep, then from
  1000 ms the finisher's rectangle, bright for 80 ms from each hit.
  The phase names (wind-up, strike, recovery) are slash down's. The body takes each step's forward step, and
  `-onion paths` draws the whole path. `-view first` shows the clip's
  first-person block, as the game plays it.
- With `-data`, a save of `blending/blending.json` plays at once, as a
  clip does.
- `-then` does not go with `-effects`: the hold at the hit would move the
  next clip's start.

## Grounded movement

Six scripted movements preview the leans and settles of #235
(`locomotion` in `data/movement/fluidity.json`, see [Movement and combat
fluidity](movement.md)). Each asks the body for speeds part after part,
and the body's speed changes toward them as the game's movement changes
it, tick by tick. They are ordinary movements for `-motion`: the window,
a sheet (`-out`, with `-at` or `-frames` and `-every`), `-snap` and
`-frames-out` show them, in third person and in first person (`-view
first`, `-view both` or `-cam first`).

| Movement | What the body does | Shows |
|---|---|---|
| `start` | Stands 0.4 s, then runs forward (9 blocks a second) | The start lean: up to 6° forward over 120 ms from 400 ms, eased back over 200 ms |
| `stop` | Runs 0.4 s, then stops | The stop lean: up to 4° back from 400 ms, settled over 200 ms |
| `strafe start` | Stands 0.4 s, strafes right 0.7 s, then runs forward | The side lean: 5° right into the strafe from 400 ms, and 5° left as it turns forward at 1.1 s |
| `combat run` | In fighting mode: stands 0.4 s, runs 1.2 s, stops | The start lean, the combat run's 4° lean and bent knees with the Ready arms, and the stop lean at 1.6 s |
| `land settle` | Falls at 30 blocks a second for 0.4 s, then lands and stands | The landing crouch, and the body coming up from its deepest over 160 ms |
| `roll exit` | Stands 0.4 s, rolls 420 ms, then stands | The knees bending through the roll and straightening over 150 ms after it, from 820 ms |

One playing is the whole script; then it starts again.

```sh
./bin/playground -model Ironbound -motion start -angle 90 -at 380,450,520,600,720 -out start.png
./bin/playground -model Ironbound -motion "roll exit" -view both -frames-out /tmp/roll-exit -fps 30
./bin/playground -model Ironbound -motion "combat run" -cam first -frames-out /tmp/combat-first
./bin/playground -data ~/emberkeep-data -motion stop -angle 90
```

- In first person the view shows no lean or tilt: the first-person pose
  and its bob are the same with the leans as without them. Landing and
  the roll's exit there use only the viewmodel's own bob.
- With `-data`, a save of `movement/fluidity.json` plays at once. To see
  a movement without its leans, set them to 0 in the file (see "Turning
  the features off" in [Movement and combat fluidity](movement.md)).
- They play alone: not with `-base` or `-then`.
- Other movements lean too, when their speed changes, and `ready run`
  and `ready sprint` show the combat run.

## The relaxed idle and run

The game's third-person body rests relaxed on the open world and in the
training grounds (#270): see "The relaxed idle and run" in [Clip
files](animation.md), and the `relaxed` block in [Movement and combat
fluidity](movement.md). These movements show it. In Build Mode the
playground draws the hands empty, as the game does; in Fighting Mode it
draws the character's own items (`-hold` changes them as usual), where the
game holds the sword and the shield.

| Movement | What the body does | Shows |
|---|---|---|
| `build idle` | Stands in Build Mode | Arms at the sides, empty hands, the breath (3.6 s a breath: use `-at` over a few seconds) |
| `build run`, `build sprint` | Runs (9 blocks a second) or sprints (14) in Build Mode | The stride's runner arm swing with empty hands |
| `fight idle` | Stands in Fighting Mode | The same stand and breath, with the weapon hanging down and back and the shield at the left side facing out |
| `fight run`, `fight sprint` | Runs or sprints in Fighting Mode | The Build Mode run with the weapon and the shield held; no Ready guard and no combat-run lean |
| `mode switch` | Stands in Build Mode 0.6 s, Fighting Mode 0.8 s, then Build Mode 0.8 s | The B switch's crossfade both ways (Ready's `blend_ms`, 150 ms), the items showing and going at the halfway point |
| `fight idle slash`, `fight run slash` | A slash from the fighting idle, or from the fighting run | The arms coming up into the clip over `relaxed.blow_in_ms`; the clip itself is the approved slash |
| `bow idle`, `bow run`, `bow sprint` | Stands, runs or sprints holding the Bow (#341) | The Bow's own rest: `bow-idle.json`, the bow low in the left hand, angled forward. Use `-hold "Hunter's bow"` |
| `staff idle`, `staff run`, `staff sprint` | Stands, runs or sprints holding the Fire Staff (#342) | The staff upright at the side standing, carried forward on the run. Use `-hold "Fire staff"` |
| `staff-bolt`, `staff-cast`, `staff-ring`, `staff-line`, `staff-fireball`, `staff-meteor` | Lantern Bolt, Burning Ground, Fire Ring, Flame Line, Fireball and Meteor (#342, #478), from the staff's rest | A push, a lift, a stamp, a scratch and a lunge, a throw, and a pull that ends sitting down. Each can be told from its black shape |
| `staff-nova` | The Fire Staff's Arcane Nova (#606) | Fire Ring's stamp, quicker: the hit at 300 ms |
| `censer idle`, `censer run` | Stands or runs holding the Ember Censer (#343) | The censer held ahead at the side, swaying. Use `-hold "Ember censer"` |
| `censer-mend`, `censer-pulse` | Hearth-Mend and Sanctuary Pulse (#606) | A short swing, and a whirl overhead. Use `-hold "Ember censer"` |
| `censer-swing`, `blessing`, `censer-hug`, `censer-spin`, `censer-blow`, `censer-set` | The old Ember Wave, Ring of Embers, Warm Glow, Ember Shield, Drowsy Smoke and Rekindle (#343, #478) | A swing, a whirl overhead, a hug, a spin with open arms, a blow, and the lantern set down. Use `-hold "Ember censer"` |
| `spin`, `shield-bang`, `shield-charge` | Spin Slash, Shield Bang and Shield Charge (#371 S5), from Ready | A whole turn on one toe with the arms out; sword and shield crossed above the hat; one long line behind the shield at the hit (#478) |
| `bow-leap` | Leap Back (#371 S5), from the Bow's rest | A squash, a hop with the toes up and the bow overhead, a skidding landing (#478). The body stays in place: the move is the game's |
| `bow-triple`, `bow-pierce`, `bow-snare` | Triple Shot, Piercing Arrow and Snare Arrow (#478), from the Bow's rest | Sat wide with the bow laid flat; one long lunge; down on one knee. All three have `bow-shot`'s timing |
| `bow-idle`, `bow-ready`, `staff-idle`, `staff-run`, `staff-ready`, `censer-idle`, `censer-ready` | Each weapon stance alone, in place of Ready | One stance's own keys |
| `bow-volley` | The Bow's Volley (#606) | Triple Shot's body, quicker: the hit at 220 ms |
| `bow-shot`, `volley` | The Bow's draw and shot, and Rain of Arrows (#341) | `bow-shot.json`: nock, draw to the cheek by 700 ms, loose on the hit at 730 ms, the string hand following through to 840 ms. `volley.json`: a dip, then the bow raised to the sky and loosed on the hit at 420 ms |

To see a blow go back down after it ends, chain the idle after it with
`-then`. Another blow from a relaxed pose is `-motion NAME -base "build
run"` (or `build idle`, `build sprint`): the blow puts the body in
Fighting Mode over the base, so it starts from the relaxed fighting run.

```sh
./bin/playground -model Ironbound -motion "fight idle" -at 0,900,1800,2700 -out fight-idle.png
./bin/playground -model Ironbound -motion "fight run" -cam side -at 0,100,200,300,400,500 -out fight-run.png
./bin/playground -model Ironbound -motion "mode switch" -frames-out /tmp/mode-switch -fps 60
./bin/playground -model Ironbound -motion "fight run slash" -frames-out /tmp/run-slash -slow 4
./bin/playground -model Ironbound -motion "fight idle slash" -then "fight idle" -cam 300,10,6 -frames-out /tmp/slash-back
./bin/playground -model Emberforged -motion "fight idle" -cam side -at 900 -out greatsword.png
```

- First person does not change: `-cam first` and `-view first` show the
  same pictures for `fight idle` and `fight run` as for `ready` and
  `ready run`. The Build Mode movements show Build Mode's first person:
  the empty right hand alone (#280).

**Build Mode's swing** (#280). `-motion build-swing` plays the short
swing of the right arm the game plays on each place and break, from the
Build Mode stand; `-base "build run"` plays it over the run, to see that
the legs go on. With `-cam first` it shows the empty hand swinging, placed
by `build_hand` in the viewmodel file. The bits of a break and the pop of
a place are `-vfx build-break` and `-vfx build-place` (see "Reviewing
effects").

```sh
./bin/playground -motion build-swing -cam side -at 0,60,120,170,220 -out build-swing.png
./bin/playground -motion build-swing -base "build run" -cam 70,10,8 -at 0,60,120,170 -snap swing-run.png
./bin/playground -motion build-swing -cam first -at 0,60,120,170 -snap swing-first.png
./bin/playground -vfx build-break -material planks -cam 120,30,8 -at 0,60,120,350 -snap break.png
./bin/playground -vfx build-place -material stone -cam 150,20,9 -frames-out /tmp/place
```
- With `-data`, a save of `movement/fluidity.json` plays at once.
- The clip movements (`ready`, `slash` and the others) keep the Ready
  guard, as the clips were made: they are not the game's relaxed rest.

## The aim twist

`-aim DEG` turns the upper body toward an aim (#235, `aim` in
`data/movement/fluidity.json`, see [Movement and combat
fluidity](movement.md)). The aim is in degrees to the right of the way
the body starts facing: 0 ahead, 90 to its right, -90 to its left. The
body is in fighting mode while it aims, as in the game.

- On the move the hips follow the movement and the chest and head turn
  toward the aim, within their limits.
- Standing still the hips turn toward an aim past 45° and stop 20° from
  it, with the planted feet stepping round (`-feet` or J marks them).
- In the window, A and D move the aim 15° left and right, and turn it on
  without `-aim`. The words at the top show the aim.
- It works with `-snap`, `-at` and `-frames-out`, in third person and in
  first person. First person shows no twist. It does not go with `-out`.
- With `-data`, a save of `movement/fluidity.json` plays at once.

```sh
./bin/playground -model Ironbound -motion ready -aim 90 -feet -cam top -at 0,100,300,1500 -snap stand.png
./bin/playground -model Ironbound -motion "ready run" -aim 120 -view both
./bin/playground -model Ironbound -motion slash -aim 60 -frames-out /tmp/slash-aim -fps 20
```

## Exporting a movement

`-frames-out DIR` with `-motion` (or `-move`, or `-vfx`) saves every frame
of the movement, from its start to its end, as PNG files, an animated GIF
of them (#131, "Clip export"), and an MP4 when ffmpeg is installed. The window opens, takes its picture at each frame as
`-snap -at` does, saves and closes.

```sh
go run ./cmd/playground -motion slash -frames-out /tmp/slash
go run ./cmd/playground -model 2 -motion slam -view both -effects -frames-out /tmp/slam -frame-labels
go run ./cmd/playground -model Cinderhound -motion attack -telegraph -frames-out /tmp/lunge -fps 30
go run ./cmd/playground -vfx slam -cam side -frames-out /tmp/slam-slow -fps 30 -slow 4
```

- **The frames.** One a 1/60 s (`-fps N` for another rate, from 1 to
  120), named `frame-0000.png`, `frame-0001.png` and so on, from 0: four
  figures, or more when there are 10000 frames or more. The first frame
  is the start; the last is the end, or the last frame before it.
- **How long.** An action from its start to the end of its recovery
  (later by the hold, with `-effects`). A stance, or a creature's loop,
  once round. A creature's clip, such as its attack, from its start to its
  end. A chain (`-then`) from the start of the first clip to the end of
  the last. Another movement that starts again (a jump) for one playing; one
  that does not (a run, a creature's walk) for one second. At most 3600
  frames.
- **What is in a frame.** What the window shows, without its words, keys
  and bar: the view (`-view first`, `-view both`), the hit preview
  (`-effects`, `-ground`, `-reduced`), the safe areas (`-overlay`), the
  telegraph and onion skins. `-frame-labels` adds the window's words, the
  time, the part (wind-up, strike, recovery) and HIT, at the top right,
  and the time bar.
- **HIT.** The hit is rarely on a frame exactly: HIT is on the frame that
  crosses it, as in the window while it plays. The slash's hit at 332 ms
  is on `frame-0020.png`, at 333 ms.
- **Slowed** (`-slow N`, up to 16): N times as many frames over the same
  movement, played at `-fps`, so the GIF and the video last N times as
  long. `-fps 30 -slow 4` takes a frame each 1/120 s of the movement and
  plays them at 30 a second.
- **The GIF**, `movement.gif`, is the frames at half size, in 256 colours,
  looping. A GIF frame lasts a whole 1/100 s, so above 50 frames a second
  it keeps every other frame (at 60, a GIF of 30 frames a second).
- The same movement gives the same files each time, on the same computer.
- **The video**, `movement.mp4`, is made when `ffmpeg` is on the PATH:
  the frames at full size, H.264, at `-fps`. It is optional: with no
  ffmpeg, or when ffmpeg fails, the playground says so and the PNGs and
  the GIF are still all saved. No test needs ffmpeg.
- A folder that holds frames, a GIF or a video already is refused: give
  an empty one, so frames of two movements never mix.

## Actions

An action is a swing, a block or a spell. It has three parts:

1. **Wind-up.** The body draws back. This is what tells an enemy, or
   another player, what is coming.
2. **Strike.** The body goes through. At one moment of the strike the hit
   lands.
3. **Recovery.** The body comes back to rest.

```sh
./bin/playground -motion slash -frames 8 -angle 60 -out slash.png
```

![A slash, eight moments from start to end](images/playground-slash.png)

- The sheet shows the action from its start to its end, so `-every` does
  not change it. One moment is exactly when the hit lands.
- The label under each cell gives the time, the part of the action, and
  `HIT` at the moment the hit lands.
- The red shape on the ground is what the hit reaches: how far, and how
  wide. It is bright at the moment the hit lands. A longer weapon reaches
  further: try `-hold "Ember greatsword"`.
- A block and a cast hit nothing yet, so they have no red shape.
- In the window, an action plays over and over with a short rest between.

| Action | Wind-up | Strike | Recovery | Reach |
|---|---|---|---|---|
| `slash` | 0.22 s | 0.14 s | 0.30 s | Wide: 65 degrees to each side, 4.5 blocks with the arming sword |
| `chop` | 0.30 s | 0.13 s | 0.38 s | Narrow: 25 degrees to each side, 4.0 blocks with the arming sword |
| `thrust` | 0.20 s | 0.10 s | 0.28 s | Long and thin: 15 degrees to each side, 5.0 blocks with the arming sword |
| `block` | 0.12 s | 0.50 s held | 0.20 s | None |
| `slam` | 0.26 s | 0.12 s | 0.42 s | A straight strip from the body's middle, 6 blocks long and 3 wide. A longer weapon does not change it |
| `cast` | 0.35 s | 0.16 s | 0.40 s | None yet |

These are first drafts of the shapes and times. The times and the poses
are in the clip files in `data/animation/` (see [Clip files](animation.md));
the shapes are in `internal/pose/action.go`. The game uses two of them, in fighting mode: the
slash is the basic attack of the sword and shield, and the slam is its
first skill (see "Fighting" in the README). The server works out what a
blow lands on at its hit moment.

A dodge roll is shown from its start to its end across the moments asked
for, so `-every` does not change it.

## Creatures

A creature is a body that is not a person. There are two: the
Cinderhound, a hound on four legs, and the Sproutling, a small hopping
plant. The Sproutling is the design's **stand-in model**: it changes when
the real model is made. They come after the characters in `-list`, and
are chosen as they are, with `-model`.

```sh
./bin/playground -model Cinderhound -out hound.png
./bin/playground -model Cinderhound -motion attack -frames 8 -angle 60 -out lunge.png
./bin/playground -model Sproutling -motion attack -at 0,600,850,hit,1450 -out hop.png
./bin/playground -lineup -out everyone.png      # the hound beside the characters
./bin/playground -model Cinderhound             # the window
```

![The Cinderhound from five sides](images/playground-creature.png)

- A creature has its own movements: `stand`, `walk`, `run`, `turn` and
  `attack`. It has none of a character's, and a character has no
  creature's attack.
- At a walk each paw lands in turn. At a run the fore pair land nearly
  together and then the hind pair: a gallop.
- `attack` is the creature's sparring attack, from its clip file
  (`data/animation/<creature>/`): the Cinderhound's Ember Lunge, which
  replaced its old bite, and the Sproutling's Seedling Hop. Its sheet runs
  from the start of the wind-up to the end of the recovery and marks the
  moment the hit lands. The creature travels along the attack's path,
  squashes and stretches, and shows the open cue's stars while it is
  open. `-at` picks moments of it, to set beside the design's sheets
  (`design/animation/creatures/review/`), and `-telegraph` shows its
  ground telegraph (see "Previewing a telegraph").
- A creature stands in a line-up when it has the movement asked for.
- In the window, left and right go through the characters and then the
  creatures. Going from one to the other keeps the movement when both have
  it, and stands otherwise.
- A creature holds nothing, so leave out `-hold`; the W key does nothing
  while it is shown. It is looked at whole: `-focus` takes only `body`.

The creatures are read from their files: `models/creatures/<creature>/`
(the skeleton and the parts; see "Creatures" in [models.md](models.md))
and their clips in `data/animation/<creature>/` (see "A creature's clips"
in [animation.md](animation.md)). They are built into the playground: to
see a change, build it again, or show the creature's folder with
`-creature-dir` (see "A creature from a folder"). When it starts, the playground warns of a
clip that hits and winds up for less than 600 ms. The game draws both in
a sparring run (see "Creature cues" in [ui.md](ui.md)).

## A creature from a folder

`-creature-dir DIR` shows a creature that is not in the game yet (#556).
Nothing is built in and no code changes. The playground does not change the
creature's files.

```sh
./bin/playground --creature-dir DIR --list-anims
./bin/playground --creature-dir DIR --out-sheet hound.png
./bin/playground --creature-dir DIR --anim turntable --out-gif turntable.gif
./bin/playground --creature-dir DIR --anim attack --out-gif attack.gif
./bin/playground --creature-dir DIR --anim special --out-mp4 special.mp4
./bin/playground --creature-dir DIR --anim special      # the window
```

The folder is laid out as `models/creatures/<creature>/` is, and is read
with the game's own reader, so every rule in "Creatures" in
[models.md](models.md) holds:

```
my_hound/
  creature.json
  body.vox, head.vox, ...
  animation/
    attack.json, special.json, ...
```

**Which clips are read.** With `-data`, the clips in its
`animation/my_hound/` (the name of the creature's folder), when that is
there; otherwise those in the creature's own `animation` folder. The two
are not mixed. A creature with no clips still has its movements.

**The names `-anim` takes.** `-list-anims` prints them. They work for a
built-in creature too, with `-model`.

- `stand`, `walk`, `run` and `turn` are made by the creature's gait. A
  creature from a folder that has a clip of one of these names plays the
  clip.
- `attack` is the creature's attack. For the Sproutling and the Brambleback
  that is the older one, `hop` and `roll` (#570). To see the meadow's, show
  the folder: `-creature-dir models/creatures/sproutling -data data -anim
  attack`. A creature from a folder has no
  attack in the game's rules yet, so it is the clip called `attack`, or
  else its one clip with a `hit`. With several such clips and none called
  `attack`, the playground stops and names them: ask for one by its name.
- Any other clip has the name of its file, which is its `action` too:
  `lunge`, `special`, `hit`. Nothing is guessed: `special` has to be a
  clip called `special`. An unknown name prints the names there are.
- `turntable` turns the creature once round, in 4 seconds, in the stance
  of `-pose` (`stand` unless given, and any clip can be named).

**The GIF and the MP4** play one round and join their start.

- A movement or a looping clip plays a whole number of rounds. Any other
  clip plays once, holds its last moment for 0.8 seconds and starts again.
- The length is the clip's own: it is not rounded to the frame rate. A
  GIF counts in 1/100 s, so its length is the nearest of those.
- The camera stands still, as far off as it must be to hold the creature
  in every frame. `-angle` and a named `-cam` choose the side it looks
  from; a `-cam` of `yaw,pitch,dist` chooses the distance too. `-cam
  first` is refused.
- The picture is `640x480` unless `-cell` is given. `-fps`, `-slow` and
  `-light` work as in "Exporting a movement".
- The GIF has one set of 255 colours for all its frames, picked from the
  clip, so that colours do not shimmer.
- With no ffmpeg on the PATH, `-out-mp4` alone stops with exit code 1.
  With `-out-gif` too, the GIF is saved, the missing MP4 is told, and the
  exit code is 0.
- A clip's effects and cues at a bone (see "Effects and cues at a bone" in
  [animation.md](animation.md)) are drawn, each with its small pink mark at
  the bone. A creature from a folder may use effects of its own: put them in
  `creatures` in the `effects/abilities.json` of a `-data` folder. A name
  that no effect has is refused, and the names there are are listed.
- The game's effects (dust, stars) are drawn on a built-in creature's
  attack. A creature from a folder has none until the game has its attack.

`-frames-out` works with `-anim` and `-creature-dir` as with `-motion`, for
the numbered pictures. An option that has no meaning with these is refused
by name.

**In the window** the creature comes last in the list. It is read again
when its files are saved, and a mistake is shown at the top while the last
good one stays. Its clips cannot be changed with the window's own editor:
change the files.

A mistake in the folder, a missing part, an unknown clip or a file that
cannot be written stops the command with the reason, and exit code 1.

## A creature's reel

```
go run ./cmd/playground reel DIR [FRAMES-DIR [SCENE]]
```

It shows all that a creature with a [life](models.md#life) can do, one thing after another, on the move. `DIR` holds its
`creature.json`, its parts, and its clips in `animation`. The left and right keys choose a scene, L held stays in it, R plays it
again, S is slow motion, the space bar stops it, and the mouse looks round. With `FRAMES-DIR` it opens no window: it saves twelve
pictures a second there, of all the scenes or of the one numbered `SCENE`.

## Reading a sheet

- The ground has a line at every block. A block is half a metre.
- The character faces +X. In a view from 90 degrees it faces the right of the
  picture.
- The title along the top says what the sheet shows. The label under each
  cell names its side, its moment, or its character.

## Examples

```sh
# The face of the starter character, large.
./bin/playground -focus head -cell 400x400 -out face.png

# A sprint from the front, 16 moments.
./bin/playground -motion sprint -frames 16 -angle 0 -out sprint.png

# The second gear set, mid-jump, from every side, in shade.
./bin/playground -model 2 -pose jump -light shade -out jump.png

# Every character with the same shield.
./bin/playground -lineup -hold "Keep shield" -angle 40 -out shields.png

# The slam on dirt, as the game shows the hit, at its marks and at 400 ms.
./bin/playground -motion slam -effects -ground dirt -at start,windup,hit,400,strike,end -out slam.png

# A character from your own models folder.
./bin/playground -models my-models -model Ranger -out ranger.png
```

## Limits

- The light is the game's sun or its shade. The game has no sunset and no
  lamp light on a character yet, so the playground has none.
- It shows characters, the items they hold, and creatures. Blocks and
  decorations are not in it yet.
- A creature's voxel parts can be made in an editor, but its source files are
  built into the program. The playground does not load creatures from
  `-models`. `-creature-dir` shows one creature from its folder, and reads
  its skeleton, parts and clips again when they are saved. A built-in
  creature's clips are read again from a `-data` folder, as a person's are.
- An item is a weapon or a shield. Armour is still part of a character's
  body: a helmet cannot be moved to another character yet.
- It needs a graphics card and a desktop session, as the game does. For a
  sheet it opens a window that is not shown.
- The window sees a change by a file's size and the time it was written. It
  looks about three times a second, and waits for the files to stop changing
  before it reads them.

## The silhouette sheet

A skill has to be told from its shape alone (#478). This saves the Bow's
and the Sword & Shield's skills as pictures, with no window and no graphics
card:

```
SILHOUETTES_OUT=/tmp/shapes go test -run TestSilhouetteSheet ./cmd/internal/figure
```

- `bow.png`, `sword-shield.png`: each skill in black, the basic attack
  first, then in level order. The top row is the end of the draw for a
  shot and the hit for the rest; the row under it is 0.1 s after the hit.
- `bow-clips.png`, `sword-shield-clips.png`: a row for each skill, nine
  moments of its clip in colour.
- `bow-first.png`, `sword-shield-first.png`: the same in first person.

The folder must exist. The sheet draws the built-in clips.

For the black shapes of any one weapon at the hit alone, use
`-silhouettes WEAPON -out FILE` (above).
