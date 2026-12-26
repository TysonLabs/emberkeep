# Bow

**Built:** the skills (`docs/skills.md`), and since #478 each has the pose drawn here and the bow bends (`docs/animation.md`). The effects of its skills, and how they grow at levels 5 and 10, are built after this page (#479, "Effects" in `docs/skills.md`), but for the vine on a Snare Arrow in flight. The Twists and the mastery are built too (#481, "Twists" there has their numbers as built).

Thin lines and falling streaks. The body draws the shape first, and the arrow finishes it. The basic Arrow, Triple Shot, Piercing Arrow
and Snare Arrow shared one clip before #478. Now each has a body of its own: tall and square, sat wide with the bow laid flat, one long lunge, down on one knee.

![The weapon, its levels and its silhouettes](art/bow.webp)
![Rain of Arrows, Leap Back, Triple Shot](art/bow-skills-1.webp)
![Piercing Arrow, Snare Arrow, the mastery](art/bow-skills-2.webp)
![Twists](art/bow-twists.webp)

## Skills

Numbers are as built. "New code" is for what the board adds; every shot needs a clip of its own.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| Basic | Quick Shot | "Tap for a quick arrow. Hold for a mighty one!" | One shot, range 24. Held to the full: through two more enemies (#606) | A thin cream and gold streak | 3 for a tap, 15 at the full draw | none | none |
| Key 1 | Volley (#606) | see `data/weapons/bow.json` | Three shots 15° apart, range 16 | Three streaks and a gold ring at the bow | 7 each | 6 s | `signature` |
| 1 | Rain of Arrows | "Pick a spot. Arrows rain down on it!" | Circle radius 2.5, up to 16 away | Streaks for 2 s, then a small field of arrows | 6 every 0.5 s | 8 s | none |
| 2 | Leap Back | "Jump back out of danger!" | You, 6 blocks back (`move`) | Toes up, bow overhead | none | 8 s | none |
| 4 | Triple Shot | "Shoot three arrows at once!" | Three shots 12° apart, range 20 (`count`, `spread_deg`) | Three lines open like a hand | 8 each | 6 s | none |
| 6 | Piercing Arrow | "A mighty arrow that flies through every enemy in a line!" | One shot through all, range 32 (`pierce`) | One bright line, a ring at each enemy, a thread that fades | 28 each | 10 s | none |
| 8 | Snare Arrow | "An arrow that stops an enemy in its tracks!" | One shot, range 24 (`pin_s`) | Vines round the feet for 2.5 s | 10 | 12 s | none |

## Twists and the mastery

| Level | Pick | What changes | What you see | New code it needs |
|---|---|---|---|---|
| 3 | Following Cloud | The circle drifts after the nearest enemy, slower than a run | A small square cloud trots along | A spot that moves |
| 3 | Downpour | All the harm lands at once, one second later | Every arrow hangs overhead, then thump | A short delay before `first_harm` |
| 5 | Parting Gift | You leave a snare. The first enemy to touch it is held for 1.5 s | A parcel tied with vine | A trap that waits (`pin_s` on touch) |
| 5 | Eagle Hop | You go 3 blocks up as well, and the next arrow is fully drawn | Wings of light for a moment | Height in `move`; a ready draw |
| 7 | Boomerangs | The arrows turn at the end and can hit again on the way home | Three loops back to the hand | A shot that returns |
| 7 | Fan of Five | Five arrows, 14° apart, a little less harm each | Hardly enough fingers | none: `count` 5 |
| 9 | Ricochet | Bounces off a wall once | A clean corner of light | A bounce on solid blocks |
| 9 | Light Path | The line stays on the ground for 4 s. Friends on it run faster | A gold road | A strip that speeds up friends |
| 10 | **Encore!** | Rain of Arrows grows to radius 4. Every arrow stays standing, then all fly home at once and hit again | A field of arrows takes off | A second hit at the end of a spot |

## For the animators

- **Draw with the back, not the hand.** The elbow goes behind the shoulder line. The chest faces the camera side, and the head faces the target.
- **Rain:** the back bends on the draw and stays bent until the arrows are out of sight.
- **Triple:** the hips drop first. At the loose only the arms move. The feet do not.
- **Piercing:** 700 ms of sinking onto the back leg, then everything goes to the front leg in 30 ms. The empty hand flies out behind and stays there.
- **Snare:** the knee touches down before the string moves. Keep the head still.
- **Leap:** squash, then spring. Hold the folded shape at the top for two frames.

## Open questions

