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
| `thigh.vox`, `shin.vox`, `upper_arm.vox`, `forearm.vox` | The right-hand limbs. The game mirrors them for the left |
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

### Size

The body's joints are a fixed distance apart, so that every character runs,
jumps and swims the same way. Keep each part about the length of the part
you started from. A finer character has more voxels in the same length: at
64 voxels to the block, a part is twice as many voxels long as at 32.

## Colours and glow

- A part can have up to 255 colours.
- To make voxels glow, give their colour the **Emit** material in the
  editor. The game draws them at full brightness, in shade too.
- The sun, the shade of the land and the dark creases between voxels are
  added by the game. Paint the colours as they look in plain light.

## Limits and errors

- A part is at most 128 voxels along each side.
- A folder holds at most 32 characters.
- A part's file must be in the character's own folder.
- If a character cannot be read, the game prints the reason, leaves that
  character out and starts with the rest.
- `-models FOLDER` reads characters from another folder.

## Creatures are not made here

A creature (a body that is not a person) is built into the game. It
cannot be made in a voxel editor yet, and `-export-models` does not write
one.

- The skeleton and sizes are in `internal/creature`: `hound.go` for the
  Cinderhound and `sproutling.go` for the Sproutling.
- The voxel parts are in `cmd/internal/figure/creatures.go`.
- Its attack's poses are the design's key lists, in code:
  `internal/creature/keys.go`. Each key is a whole pose at a time from
  the start of the wind-up. A bone or an axis a key does not name is at
  rest, as the design's sheets were drawn.
- The Sproutling is the design's **stand-in model**, from
  `design/animation/creatures/src/emb17_renderer.patch` on the branch
  `design/ui-pass-1`. Its bones (`root`, `body`, `sprout`, `foot_r`,
  `foot_l`) and parts change when the real model is made.
- The Brambleback has no model yet.

See "Creatures" in [playground.md](playground.md) to look at them.
