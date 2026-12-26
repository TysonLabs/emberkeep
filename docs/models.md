# Making a character in a voxel editor

A character is a folder of files. You can make and change those files in
[MagicaVoxel](https://ephtracy.github.io/), a free voxel editor, with no
programming.

## Start from a character the game already has

1. Write the built-in characters to a folder named `models`:

   ```sh
   ./bin/emberkeep -export-models models
   ```

2. Open a part, for example `models/wayfarer/head.vox`, in the editor.
3. Change it and save it.
4. Start the game from the folder that holds `models`. Press **M** to step
   through the characters. Yours come after the three built-in ones.

To see each change as you save it, without starting the game again, keep
the playground's window open while you work: `./bin/playground`. It reads
the `models` folder again when a file in it changes. See
[The playground](playground.md).

To make a new character, copy a folder inside `models`, give the copy a new
name, and change the `name` in its `model.json`.

The export does not write over a character that is already in the folder.

## What is in a character's folder

| File | What it is |
|---|---|
| `model.json` | How the parts go together |
| `hips.vox`, `torso.vox`, `head.vox` | The middle of the body |
| `thigh.vox`, `shin.vox`, `upper_arm.vox`, `forearm.vox` | The right-hand limbs, from the hip and the shoulder to the ankle and the wrist. The game mirrors them for the left |
| `hand.vox` | The right hand, bare or in a glove, from the wrist down. The game mirrors it for the left. It is a part of its own, so the hands slot can show its own piece (#193). Leave it out and the hand is the end of the forearm (see "Cuts at the chest and the wrist") |
| `weapon.vox` | The weapon in the right hand. It becomes an item named after the character, for example "Ranger's weapon", that any character can hold |
| `shield.vox` | A shield on the left arm. Leave it out for no shield |

In the editor, the front of a part faces you in the default view, and up is
up. Each file holds one model.

## model.json

```json
{
  "name": "Wayfarer",
  "note": "starter gear: a leather hat, a red tunic and a plain sword",
  "voxels_per_block": 32,
  "vary_shades": true,
  "smooth": ["#dea882"],
  "weapon_raise": 0.5,
  "parts": {
    "head": { "file": "head.vox", "joint": [18, 18, 0] }
  }
}
```

| Setting | Meaning |
|---|---|
| `name`, `note` | Shown on the screen when you switch character |
| `voxels_per_block` | The size of a voxel. 32 makes a voxel about 1.5 cm, which is what the built-in characters use; 16 makes it about 3 cm. From 8 to 64 |
| `vary_shades` | `true`: the game varies the shade of each voxel a little, so one colour looks painted. `false`: every voxel is drawn exactly as you coloured it |
| `smooth` | Colours that vary only a little when `vary_shades` is on. Use it for skin and eyes |
| `weapon_raise` | How far the weapon points up from straight ahead, in radians |
| `parts` | For each part: its file, and its joint |

### Joints

A part turns about its joint: the head about the top of the neck, the shin
about the knee. `joint` is that point, counted in voxels from the corner of
the model along the editor's X, Y and Z axes. Half voxels are allowed.

- If you keep a part's model the same size, keep its joint.
- If you make the model bigger on the low side of an axis, add the same
  number to that axis of the joint.

### The hand

The hand is its own part, `hand.vox`, on the hand bone (`hand_r` and
`hand_l`), which turns at the wrist (#193). What the hand holds is on
the hand bone too, so a weapon or a shield sits where it did whichever
hand is worn.

- **Its joint is the wrist**: the top of the fist, 3/16 of a block above
  its end (6 voxels at 32 to the block). The wrist is 10/32 of a block
  below the elbow joint, so the hand meets the forearm there.
- On the built-in characters the hand is the 6 rows of voxels below the
  wrist. Their `forearm.vox` keeps the empty room below the wrist where
  the hand was, so each forearm voxel keeps its place and its shade.
- Where the hand and the forearm meet, each darkens its creases by the
  other's voxels, as one part would. That needs the same
  `voxels_per_block` and voxels that line up: the joints' distances to
  the wrist in whole voxels. They do on the built-in characters.
- A forearm voxel below the wrist, or a hand voxel above it, stays on
  its own part: a gauntlet's cuff may reach over the forearm.
- Without a `hand.vox`, as for a character made before #193, the game
  cuts the hand from the forearm at the wrist line, as below.
- The playground's `-hands NAME` puts one character's hands on every
  character (see [The playground](playground.md)).

### Cuts at the chest and the wrist

The game cuts two parts in two, so they can turn on their own (rig v2,
#201). You do not cut the files: the game cuts each part as it reads it.
The forearm is cut only when the character has no `hand.vox`.

- **The torso** is cut 8/16 of a block above the waist joint. The part
  above the line is the chest, which turns about that line. The part
  below is the belly.
- **The forearm** is cut at the wrist line, 10/32 of a block below the
  elbow joint. The part below the line is the fist, which turns about a
  point 3/16 of a block above the end of the forearm. The left forearm is
  the mirror of the right, so it is cut in the same place.
- The lines are counted from the part's joint, so a character made in a
  voxel editor is cut at the same lines as the built-in ones. On the
  built-in characters (Wayfarer, Ironbound and Emberforged) the wrist line
  is exactly where the glove or the hand starts: no hand colour is above
  the line, and no sleeve colour is below it. On your own character, put
  the start of the hand on that line, 10 voxels below the elbow joint at
  32 voxels to the block.
- The game closes each cut with a face, so no hole shows when the joint
  turns. The shades and the creases of the voxels are the same as in the
  uncut part.
- What the hand holds goes on the grip, 1.5/16 of a block below the
  fist's pivot, where it was before the cut. Every item is measured from
  its grip, so any item sits with its grip there.

### Cuts at the ankle and the toe

The game also cuts the shin (#202), so the foot and the toe can turn on
their own. The shin model holds the boot and the foot, as before.

- **The ankle** is cut `Foot` above the sole: 2/16 of a block, 4 voxels at
  32 to the block. The part below the line is the foot, which turns about
  the ankle joint, `Shin` below the knee.
- **The toe** is cut across the foot, 2.5/16 of a block (5 voxels at 32
  to the block) in front of the ankle joint. The part in front of the line
  is the toe, which turns about the line at the sole.
- On the built-in characters the toe line is at the start of the front
  third of the foot, within 1/32 of a block. On your own character, keep
  the foot about 14 to 16 voxels long, from the heel, so the cut falls in
  the same place.
- **The neck** is a bone, not a cut part: it carries the head from the top
  of the torso. The head model does not change.

### Size

The body's joints are a fixed distance apart, so that every character runs,
jumps and swims the same way. Keep each part about the length of the part
you started from. A finer character has more voxels in the same length: at
64 voxels to the block, a part is twice as many voxels long as at 32.

## Colours and glow

- A part can have up to 255 colours.
- To make voxels glow, give their colour the **Emit** material in the
  editor. The game draws them at full brightness, in shade too. A
  creature's can have a soft halo as well: see "Soft glow" below.
- The sun, the shade of the land and the dark creases between voxels are
  added by the game. Paint the colours as they look in plain light.

## The loot pieces

`models/gear` holds what a keeper can wear and hold (#604). It is not a character, so the
game does not look for a `model.json` there. The files are part of the program.

- `models/gear/tiers/<tier>/` has `helm.vox`, `chest.vox`, `cape.vox`, `sword.vox` and `shield.vox`.
  `<tier>` is the tier's id in `data/gear/catalogue.json`. Every tier's file of a kind has the same size
  and the same places, so that one fit does for all of them.
- `models/gear/uniques/<id>.vox` is a boss's piece, by its `model` in the catalogue. To add one, add the file, its
  fit in `uniques` (`wear.go`) and its `model` in the catalogue: from then on it drops.
- `models/props/armor_stand.vox` is the armour stand.

`cmd/internal/figure/wear.go` says how each kind fits: how many voxels make a block, and
where the joint is (`helmFit`, `chestFit`, `capeFit`, `swordFit`, `guardFit` and `uniques`). It cuts
the chest at the chest's joint and at the shoulder pieces, and the cape under its collar.
A maul, a staff or a greatsword also has the part of its haft that the left hand takes.

The legs, boots and gloves of the tiers have no file yet. They are the built-in shapes in
the tier's colours (`tierSets` in `weartier.go`), as placeholders. A `Look` names the piece in
each slot, `Dress` puts it on a character, and `NewStand` on an armour stand. A worn shield replaces the
character's own; `Model.Hands` says the same of the things the game gives a weapon type. On the stand, 14 voxels
make a block, the crossbar is cut to end inside the shoulders (`trimBar`), and the weapon leans on the wood (`leanOn`). Nothing in the
game gives a keeper a look yet: only the playground does (`-wear`, see [The playground](playground.md)).

## Limits and errors

- A part is at most 128 voxels along each side.
- A folder holds at most 32 characters.
- A part's file must be in the character's own folder.
- If a character cannot be read, the game prints the reason, leaves that
  character out and starts with the rest.
- `-models FOLDER` reads characters from another folder.

## Creatures

A creature (a body that is not a person) is a folder too, inside a
`creatures` folder: `models/creatures/<name>/`. It holds a
`creature.json` and one `.vox` file for each part. Its clips (its
actions and looping stances) are in `data/animation/<name>/`; see
"A creature's clips" in [animation.md](animation.md). A `props` folder is
skipped too: the source's holds the things of the quests
([Props](quests/props.md)).

The built-in creatures are in the source, `models/creatures/<name>/`,
built into the game and the server: the Sproutling and the Cinderhound,
and for the Spring dungeons (#325) the Brambleback, the Mire Newt, the
Bloom Spitter, the three mini-bosses (the Drowned Gardener, the
Bloomwarden and the Old Rootmother), the Nature Elemental and its
Seedling, and for the Bubbling Bog (#567) the Barf Blob, the Bog Goblin
Mage, the Mossback Swamp Bear and the Three-Headed Barf Hound, for the
Mossy Meadowlands (#570) the Acorn Slinger, the Mossy Ruin Golem, the
Meadow Snake, the Glasswing Moth, the Vine Lash and the Duck Family, for
the Goblin Crags (#575) the Goblin Scavenger, the Goblin Sapper, the
Goblin Shaman, the Crag Troll and the Crystal Troll Boss, for the
Whispering Amberwood (#576) the Lantern-Cap Myconid, the Hollow-Gourd
Scarecrow, the Shrine-Bound Will-o'-Wisp, the Amber Treant and the Elder
Owlbear, and for the mountain (#578) the Skeleton Warrior, the Skeleton
Mage, the Keep Phantom, the Ashen Dread-Knight, the Cinder-Scale Hatchling
and the Obsidian Gargoyle. There is room for 64 (`creature.MaxKinds`). A
test (`TestTheCreaturesDrawAsTheCodeDid` in `cmd/internal/figure`) checks
that the Sproutling and the Cinderhound draw as recorded. To change a
creature, change its files in the source and build again.

- The Mossy Meadowlands' eight are Design's own files, byte for byte, from
  the same branch as the bog's (below). Two of them, the Sproutling and the
  Brambleback, took the place of older models of the same name everywhere
  in the game, with their attacks there unchanged. The Duck Family is one
  model of a mother and her ducklings.
- The #325 creatures are made in the code's style, in cheerful, rounded
  shapes for players 6 and up: the Mire Newt a squat newt; the Bloom Spitter a
  flower bud on a stalk; the Drowned Gardener a mossy gardener in a pot
  hat with a watering can; the Bloomwarden a tall bud with a petal
  skirt; the Old Rootmother a stump with roots and glowing mushrooms; the
  Nature Elemental a great body of bark, leaves and blossom with a gold
  heart, grumpy and never scary; the Seedling a small sprout. Each has
  its clips in `data/animation/<name>/`; their attacks are in
  `internal/creature/attack.go`, and every head sits at least half a
  block ahead of the body (`TestEveryCreatureIsSculpted`). The Seedling
  has no attack, and some have no head or foot bone.
- The Bubbling Bog's four are Design's own files, byte for byte, from
  `models/creatures` and `data/animation` on the branch
  `design/ui-pass-1`. Each has the clips `attack` and `special`. Their
  clips keep the order of fields Design wrote them in, which the
  playground would change when it saves them.
- The Goblin Crags' five have Design's rigs from commit `21e86c4e` on
  `design/ui-pass-1` (#627), with changes. Those of the Goblin Scavenger,
  the Crag Troll and the Crystal Troll Boss are in their weapons and
  clips (`rest_pitch`, below). The Goblin Sapper (20 bones) and the Goblin
  Shaman (21) differ from Design's in `attack.json` and `special.json`, and
  in the Shaman's `staff_tip`, which is at the crystal: their shots leave
  level, the bomb and the staff point at the target at the hit and stay out
  of the ground, and each clip ends in the stance it began in
  (`TestTheGoblinsPointTheirWeaponsAtTheHit`). Neither has a `rest_pitch`:
  the Sapper carries his bomb over his head with both hands, and the Shaman
  stands his staff upright with its butt at the ground.
- The Whispering Amberwood's five are Design's own files too, from commit
  `735c9d16`. Five of their clips have one event more than Design's, which
  starts the clip's effect: `special.json` of the Lantern-Cap Myconid, the
  Amber Treant and the Elder Owlbear, and both clips of the Shrine-Bound
  Will-o'-Wisp. The wisp's `attack.json` also has the key at 20 ms of
  Design's `b27febae`, which holds it still before it drifts back. The
  strips (`hit.length`) in the other four's `attack.json` are shorter than in
  Design's files, by Design's answer on #576
  ([architecture.md](architecture.md)).
- The mountain's six (#578) are Design's own too, from the commit
  `3e506dd7`: their models and 24 of their clips are byte for byte. The
  `attack` and `special` clips have the game's changes: each creature's
  effects, a shorter hit and a longer step where the weapon or claw does not
  reach as far as the strip did (Skeleton Warrior, Keep Phantom, Ashen
  Dread-Knight, Obsidian Gargoyle), the knight's special with no step, the
  hatchling's bite 50 ms later, and the gargoyle's special with a strike
  that holds its hit. Keep these when Design sends new files.
- A `creatures` folder in the folder of characters is not read as a
  character. The game reads only the built-in creatures for now.

```
models/creatures/cinderhound/
  creature.json        the skeleton, the sizes and how it moves
  body.vox head.vox jaw.vox tail.vox ...   one model per part
data/animation/cinderhound/
  lunge.json           its clips
```

### creature.json

```json
{
  "$schema_version": 1,
  "name": "Cinderhound",
  "note": "a lean hound of ash and ember, on four legs",
  "voxels_per_block": 32,
  "vary_shades": true,
  "smooth": ["#e2dac4"],
  "size": {"long": 3.4, "tall": 2.1, "wide": 1, "stand": 1.3125},
  "stars": {"forward": 1, "up": 2.3},
  "bones": [
    {"name": "root"},
    {"name": "body", "parent": "root", "part": "body.vox", "joint": [9, 34, 10], "turns": {"pitch": [-30, 30], "yaw": [-25, 25]}},
    {"name": "head", "parent": "body", "at": [34, 8, 0], "part": "head.vox", "joint": [7, 24, 8], "turns": {"pitch": [-40, 30], "yaw": [-50, 50]}},
    {"name": "fore_upper_r", "parent": "body", "at": [26, -4, 9], "part": "fore_upper.vox", "joint": [4, 6, 19], "turns": {"pitch": [-70, 70], "roll": [-30, 30]}},
    {"name": "fore_upper_l", "mirror_of": "fore_upper_r"}
  ],
  "gait": {"trot": 7, "stride": 2, "legs": [
    {"upper": "fore_upper_r", "lower": "fore_lower_r", "walk": 0, "gallop": 0, "fold": "knee", "rest": [5.73, -11.46]}
  ]}
}
```

| Setting | Meaning |
|---|---|
| `$schema_version` | The version of this format: `1` |
| `name`, `note` | Its name, 1 to 40 letters, and one line about it, at most 120 |
| `voxels_per_block`, `vary_shades`, `smooth` | As in a character's `model.json`. `voxels_per_block` is from 8 to 64; the Cinderhound uses 32 |
| `size` | In blocks. `long`, `tall` and `wide` are the box the creature fits in, for the camera. `stand` is the root's height above the ground when it stands |
| `stars` | Optional. Where the open cue's stars circle: blocks ahead of its middle, and above the ground. Left out, they are over the middle at its height |
| `bones` | Its skeleton, at most 256 bones (below; [how many to use](#how-many-bones-to-use)) |
| `gait` | Optional. How it walks by its legs (below). A creature with no `gait` stands still, and moves only by its clips |
| `layers` | Optional. Sets of bones a clip can move alone, by name: `"layers": {"wings": ["wing_r", "wing_l"]}`. `full` is every bone, and is not written |
| `life` | Optional. Small movement of its own between attacks (below) |
| `looks` | Optional. Looks, such as a boss's phases, by name (below) |

### Bones

Bones are listed parent before child. The first is the root, called
`root`: it is where the creature stands, at `[0, 0, 0]`, and it has no
parent.

| Field | Meaning |
|---|---|
| `name` | Small letters, digits and `_`, starting with a letter, at most 32. The game finds some bones by name: `body` (the trunk the gait rocks; a `gait` needs it), `head` (it looks about), `jaw` (it pants), and `tail` with the line of bones that hang from it (it sways) |
| `parent` | The bone it hangs from. Every bone but the root has one |
| `at` | Where its joint is in its parent, in voxels: forward, up and to the right. Left out, it is at the parent's joint. Half and finer voxels are allowed |
| `part` | The `.vox` file the bone carries, in the creature's folder. A bone with no part is a pivot only |
| `joint` | The point in the part it turns about, as in `model.json`: voxels from the corner along the editor's X, Y and Z |
| `hidden` | `true`: the part is not drawn unless a look shows it |
| `turns` | The axes the bone turns about, in the order the turns are made, at most three, each with its least and most in degrees from −180 to 180. `"spin"` in place of the limits lets it go round and round, as a rolling body does |
| `rest_pitch` | How far the bone is pitched when nothing turns it, in degrees from −180 to 180 (0 when left out). A weapon drawn upright in its part hangs with its head below the hand at about −120 (forward and down) or 120 (behind). The `turns` and the clips' keys count from here, so 0 in a clip is this pose |
| `mirror_of` | A left bone built from a right one, written with only its `name`. It has the same part, mirrored, its `at` across the body, and the same turns. It hangs from the mirror of the right bone's parent, if there is one: `fore_lower_l` hangs from `fore_upper_l` |

`head`, `jaw` and `tail` are the only names that bring idle movement, and
there is one of each. See "Chains of bones" for a creature with more.

The axes and their signs are the same for every bone:

| Axis | A positive turn |
|---|---|
| `pitch` | Raises the front: the nose goes up |
| `yaw` | Turns to the right |
| `roll` | Tips the right side down |

On a mirrored bone `yaw` and `roll` are flipped, so the same number on
both sides is a mirror image: `"fore_upper_r.roll": 20` and
`"fore_upper_l.roll": 20` splay both legs out.

### Chains of bones

A bone carries every bone that hangs from it, and all that hang from
those: turn a neck, and its head and its jaw go with it. A chain can be as
long as you like, within the 256 bones of a creature. The root and the bones
with no part count too. A test (`internal/creature/chain_test.go`) reads
the three shapes below from files and checks where every turn puts them.

**More than one head.** Give each head its own neck and its own jaw. The
numbers here are voxels, as in every `at`:

```json
{"name": "neck",   "parent": "body",   "at": [10, 4, 0],  "part": "neck.vox", "joint": [3, 12, 3], "turns": {"pitch": [-60, 60], "yaw": [-60, 60]}},
{"name": "head",   "parent": "neck",   "at": [8, 0, 0],   "part": "head.vox", "joint": [5, 12, 4], "turns": {"pitch": [-40, 40], "yaw": [-50, 50]}},
{"name": "jaw",    "parent": "head",   "at": [4, -2, 0],  "part": "jaw.vox",  "joint": [4, 8, 2],  "turns": {"pitch": [-45, 0]}},
{"name": "neck_r", "parent": "body",   "at": [10, 4, 6],  "part": "neck.vox", "joint": [3, 12, 3], "turns": {"pitch": [-60, 60], "yaw": [-60, 60]}},
{"name": "head_r", "parent": "neck_r", "at": [8, 0, 0],   "part": "head.vox", "joint": [5, 12, 4], "turns": {"pitch": [-40, 40], "yaw": [-50, 50]}},
{"name": "jaw_r",  "parent": "head_r", "at": [4, -2, 0],  "part": "jaw.vox",  "joint": [4, 8, 2],  "turns": {"pitch": [-45, 0]}},
{"name": "neck_l", "mirror_of": "neck_r"},
{"name": "head_l", "mirror_of": "head_r"},
{"name": "jaw_l",  "mirror_of": "jaw_r"}
```

- The game's own idle movement looks about with the one bone called `head`
  and pants with the one called `jaw`. Give those names to the main head.
- The other heads are still until a clip moves them. Give them a looping
  clip (see "A creature's clips" in [animation.md](animation.md)), with
  keys at different times, so that the heads do not move as one.
- Bones that are to be moved apart from the rest can be a layer
  (`layers`, above).

**An arm that holds something.** Make a shoulder, a forearm and a hand,
each hanging from the one before. Hang a bone with no `part` from the hand,
where the grip is: a socket. Hang the thing held from the socket. The socket
turns the thing in the hand, and the arm carries both:

```json
{"name": "shoulder_r", "parent": "body",       "at": [0, 8, 5],  "part": "upper_arm.vox", "joint": [2, 2, 8], "turns": {"pitch": [-90, 90], "roll": [-30, 60]}},
{"name": "forearm_r",  "parent": "shoulder_r", "at": [0, -6, 0], "part": "forearm.vox",   "joint": [2, 2, 7], "turns": {"pitch": [0, 90]}},
{"name": "hand_r",     "parent": "forearm_r",  "at": [0, -5, 0], "part": "hand.vox",      "joint": [2, 2, 3], "turns": {"pitch": [-45, 45]}},
{"name": "socket_r",   "parent": "hand_r",     "at": [1, -1, 0], "turns": {"pitch": [-90, 90]}},
{"name": "lantern",    "parent": "socket_r",   "at": [0, -3, 0], "part": "lantern.vox",   "joint": [3, 3, 6]}
```

**A long body or tail.** Name the bones `seg_1`, `seg_2` and so on, each
the parent of the next, and each `at` the length of a segment behind it
(`"at": [-3, 0, 0]`). A turn adds up along the chain: twelve segments
turned 5 degrees each point the last one 60 degrees round, so small turns
make a smooth curl. For a chain that sways by itself, call its first bone
`tail`: the game then sways it and every bone in line behind it, up to the
first bone that has two hanging from it.

A clip turns bones. It does not slide a bone away from its parent.

### How many bones to use

256 is the most the game reads. It is there for a colossal boss made of
many parts, and is not a target. Every bone with a part is a draw call of
its own, for every creature in sight, so what a creature should have
depends on how many of it there are and how large it is on the screen
(#627):

| Creature | Bones |
|---|---|
| Swarms and common creatures, such as goblins | 16 to 24 |
| Elites and a zone's boss | 32 to 48 |
| Colossal raid bosses | 96 to 128 |

These are for new and reworked creatures. One with fewer is right as it
is.

**Measuring a creature's bones.** `-bench-herd` stands 100 creatures and a
boss before a still camera, each playing its attack in place and at its own moment, and
`-bench` measures the frames. Give the creatures with commas between them:
the last is the boss, and the others share the 100 places. Each is a
built-in creature's folder name, or a folder with a `/` in its path, laid
out as for `-creature-dir` in [playground.md](playground.md). From a folder
it plays the first clip by name.

```sh
go build -o bin/emberkeep ./cmd/emberkeep
H=cmd/emberkeep/testdata/herd
bench() { ./bin/emberkeep -hour 12 -wildlife off -detail high -effects high -window 1920x1080 -bench 12 "$@"; }
bench -bench-still                                                       # the land alone
bench -bench-herd $H/mob_8,$H/mob_8,$H/mob_9,$H/boss_11                    # the Goblin Crags before #627
bench -bench-herd $H/mob_20,$H/mob_8,$H/mob_9,$H/boss_41                   # with two of them reworked
bench -bench-herd $H/mob_20,$H/mob_22,$H/mob_24,$H/boss_128                # the whole budget
bench -bench-herd goblin_scavenger,goblin_sapper,goblin_shaman,crystal_troll_boss  # the real ones
```

1. Run nothing else heavy meanwhile, and keep the computer on its charger.
   Write down the load (`uptime`) before and after each run.
2. Run every line five times, in turn (A, B, C, A, B, C) and not five of
   one kind together, so that other work slows them all alike. Take the
   middle one of the five.
3. Read the lines that start with `herd` first. The parts drawn a frame,
   the bones and the size of the models do not change with the load, and
   the time the processor takes to pose the herd changes little.
4. Then read `median`, `p95` and `worst`. They are of use only from a quiet
   computer: with a load above its number of cores, claim nothing from
   them. `Go memory` is the whole game's.
5. `-bench-parts` prints `part beasts` too: what drawing the herd takes the
   processor. `-screenshot herd.png` in place of `-bench 12` shows it.

The creatures in `cmd/emberkeep/testdata/herd` are made up and are never in
the game. The name says how many bones. The mobs have about as many faces
as each other, and so have the bosses, so the bones are the difference.
Every bone turns all three ways, more than a real creature's do. They are
written by `go test -tags fixturegen -run TestWriteHerdRigs
./cmd/emberkeep/`.

### Soft glow

An **Emit** colour is drawn at full brightness. In a creature's parts it
can also have a **halo**: a soft light round it, as the ability effects
have, for eyes, embers, crystals and lanterns. You ask for one with the
strength of the colour's Emit material, in MagicaVoxel:

1. Open the part and go to the **Render** view.
2. Choose the colour of the glowing voxels in the palette. Give them a
   colour that nothing else in the part uses.
3. In the **Matter** panel, set the type to **Emit**.
4. Set **Emission** above 0. This is what turns the halo on. 100 is the
   strongest, and about 25 a faint one.
5. Set **Power** for more: at the lowest step the halo has 40 % of the
   strength that Emission gives, and it has all of it from about the
   highest step.
6. Save the part as a `.vox` file. Look at it in the playground, in the
   sun and with `-light shade`.

- **With Emission at 0, or with no strength in the file, there is no halo.**
  The voxels glow as they always did. The built-in creatures have no
  strength in their files, so they look as they did before.
- The strength changes only the halo. It does not change how the voxels, or
  the voxels round them, are drawn, and a halo lights nothing round it.
- The halo has the voxel's own colour. Voxels that touch share one halo,
  so two eyes have one each. A long patch gets several, one for each 0.6
  of a block or so.
- A part has at most 8 halos and a creature at most 32. A part with more
  patches has the nearest ones joined, and a creature with more halos keeps
  the strongest. The game draws at most the 160 nearest at once.
- Only voxels that can be seen count: one with a voxel on all six sides
  adds nothing.
- The bone carries the halo, a mirrored part has it mirrored, and it grows,
  shrinks and fades with the creature. A wall, or the creature's own head,
  hides it.
- The halos follow the **Effects** setting: at Low and Off there are none,
  and the voxels still glow. See it with `-quality low` in the playground.
- Only creatures have halos. The parts of characters may hold a strength,
  and it does nothing.

The file holds the strength in the colour's `MATL` chunk, beside `_type`
`_emit`: `_emit` is Emission from 0 to 1, and `_flux` is the step of Power.
A value that is not a number, or is below 0, counts as 0, and never stops a
file from being read.

### The gait

A legged creature walks by code, as a person does: each leg swings
through one cycle, and the legs are set apart in time. Design tunes it
with the numbers.

| Field | Meaning |
|---|---|
| `trot` | The speed at which the walk has become a run, in blocks a second |
| `stride` | How far a full stride carries it at a walk, in blocks |
| `legs` | Each leg: its `upper` and `lower` bones, both turning about `pitch`; when in the stride it swings forward at a `walk` and at a `gallop`, from 0 to 1; how it `fold`s (`knee`: the lower bone folds back; `hock`: it folds forward, as a hind leg does); and its `rest`, the pitch of the upper and the lower bone when it stands, in degrees, inside their limits |

The gait also rocks the `body`, turns the `head`, opens the `jaw` and
sways the `tail`, about the axes those bones have. The Sproutling has a
gait with no legs: it bobs along.

### Life

`life` keeps a creature alive between its attacks (`internal/creature/life.go`). It is drawn only: the server knows nothing of
it. It fades out under a clip that turns the same joints, and comes back as the clip ends. The Acorn Slinger has all of it.
Each turn needs its axis in the bone's `turns`, and stays inside that limit.

| Field | Meaning |
|---|---|
| `breathe` | How much the whole body swells with a breath, a share of its height, from 0 to 0.1 |
| `waves` | Bones that turn to and fro with the breath: `bone`, `axis`, `degrees`, and `lag`, how many breaths behind |
| `twitches` | Bones that turn for a moment now and then: `bones`, `axis`, `degrees`, how long in `ms`, and `every` so many seconds. `shape` is `flick` (`times` of them), `hold` or `snap`. `either` picks a side by chance, and `standing` leaves it out on the move |
| `move` | How it steps along with no `gait`: `trot` and `stride` as the gait has them, and a `walk` and a `run`, each with its `hops` in a stride, their `height` in blocks, its `squash` and its `swings` (as `waves`, with `lag` in strides). `keeps` says how much of its step a bone keeps under an attack made on the move, from 0 to 1. `steady` bones face the way it goes while the body twists |
| `acts` | Clips it plays by itself while it stands: one of `clips` in each `every` seconds |
| `also` | Clips that a game plays in place of its ordinary attack's, by chance. Their wind-up, hit and end are at the same times, or they are not used |
| `trails` | Bones on a spring, dragged behind: they lean `run` degrees at a full stride and `turn` degrees for each radian a second of turning. `follow` is how stiff the spring is, from 1 to 40 |

Two creatures of a kind do not move together: `Animator.Seed` sets the moments. Watch it all with the
[reel](playground.md#a-creatures-reel).

### Looks

```json
"looks": {"phase2": {"parts": {"head": "head_angry.vox"}, "hide": ["bark_plate"], "show": ["glow_core"]}}
```

- `parts` draws a bone's part from another file, at the same joint.
- `hide` hides parts that are shown.
- `show` shows parts that are `hidden`, such as a glowing weak point.
- A boss has one skeleton: a look changes only its parts.
- The game knows three names (#639, `creature.Kind.LookOf`). `damaged` is
  worn below half its health, and taken off when it is healed to half or
  more. `staggered` is worn while its poise is broken, in place of
  `damaged`. A creature without it has a mark over its head then (#635).
  `damaged_staggered` is for one that is both, so that a part lost at half
  health stays lost; without it, `staggered` is worn. A creature without a
  look by a name keeps its own parts.
- **The looks there are** (#639). The colours of the light are changed in the
  palette of a copy of the part, and nothing else is: draw a part anew, and
  make its copies again.

  | Creature | `damaged` | `staggered` |
  |---|---|---|
  | `crystal_troll_boss` | has lost the crystals of one shoulder and of the head, and the moss | every crystal shines gold and cream |
  | `ashen_dread_knight` | has lost the cape | the embers in the armour shine gold and cream |
  | `barf_hound`, `swamp_bear` | the slime's light is dim | the slime's light is gold and cream |
  | `mossy_ruin_golem`, `amber_treant` | the runes, the amber: dim | none: their light is gold already, so they keep the mark |

  `elder_owlbear` has none: only its eyes give light, and it has no part to
  lose. It needs new art.
- `grudge` is worn by an Acorn Slinger who got away before and is back: his
  head with a bandage (`grudgeLook` in `cmd/emberkeep/moods.go`).
- Any other name is read and checked, and the game does not wear it.

### What is checked

The files are read when the program starts. Anything wrong stops it with
a message that names the file and the field, for example
`models/creatures/cinderhound/creature.json: bones[4] "jaw": turns:
"twist" is not an axis`:

- a field that is missing, misspelled, unknown, or written twice;
- a version other than 1;
- more than 256 bones, two bones of one name, a parent that is not listed
  before its child, a root that is not first or not called `root`;
- a part file that is not in the folder or is not a `.vox` of one model,
  at most 128 voxels along each side, or a part with no joint;
- an axis that is not `pitch`, `yaw` or `roll`, or one written twice; a
  limit outside −180 to 180, or a least above its most;
- a `mirror_of` that names no bone before it, or a mirror, or that has
  more than a name;
- a leg whose bones do not turn about `pitch`, or whose `rest` is outside
  their limits;
- a layer or a look that names a bone the creature has not got; a look
  that hides a hidden part or shows a shown one;
- a clip folder in `data/animation` with no creature of its name.

A creature is never half read.

See "Creatures" in [playground.md](playground.md) to look at them.
