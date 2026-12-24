# Sword & Shield

**Built:** the skills (`docs/skills.md`), and since #478 each has the pose drawn here (`docs/animation.md`). The effects of its skills, and how they grow at levels 5 and 10, are built after this page (#479, "Effects" in `docs/skills.md`). The Twists and the mastery are built too (#481, "Twists" there has their numbers as built).

The shield does the talking, and the sword agrees. This is the weapon for the child who runs in first and the friend who is glad of it.
Every shape is a square plate or a pair of crossing bars, and the shield is in a different place in every skill: over the head and down,
up in front, crossed above the hat, out at arm's length, tucked before a shoulder.

![The weapon, its levels and its silhouettes](art/sword-shield.webp)
![Shield Slam, Raise Shield, Shield Bang](art/sword-shield-skills-1.webp)
![Spin Slash, Shield Charge, the mastery](art/sword-shield-skills-2.webp)
![Twists](art/sword-shield-twists.webp)

## Skills

Numbers are as built. "New code" is for what the board adds.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | Shield Slam | "Slam your shield and bash enemies in front of you!" | Strip 6 × 3 | The ground jumps up in rows of square slabs | 25 | 6 s | none |
| 2 | Raise Shield | "Hold up your shield! Hits from the front hurt much less." | You, the front 120° (`guard`) | A door of light. Hits from the front take 30% of their harm for 2.5 s | none | 10 s | none |
| 4 | Shield Bang | "Bang your shield! Enemies near you come after you." | Circle round you, radius 6 (`around`, `taunt_s`) | Square rings of noise. Enemies pick you for 4 s | 5 | 12 s | none |
| 6 | Spin Slash | "Spin round and hit everyone near you!" | Circle round you, radius 4.5 (`around`) | Four bars of light turn like a mill | 18 | 8 s | none |
| 8 | Shield Charge | "Charge ahead behind your shield!" | Strip 8 × 3 (`move`, `knock_blocks`) | Three plates stack before the shield. Pushes 2 blocks | 22 | 12 s | none |

The basic attack, *Slash*, is one long low step.

## Twists and the mastery

| Level | Pick | What changes | What you see | New code it needs |
|---|---|---|---|---|
| 3 | Aftershock | A second, smaller slam (strip 3 × 3) lands beyond the first, half a second later | A shield of light rolls off the end and falls | A delayed second area |
| 3 | Low Wall | The last row of slabs stays for 3 s. Enemies on foot cannot cross | A knee-high wall, five blocks wide | A short-lived blocker for enemies only |
| 5 | Umbrella | Friends close behind you are guarded too | Plates fold up and over your back | `guard` shared with friends in an area |
| 5 | Boing | Thrown shots go back to whoever threw them | The light bends in like a trampoline | Turning an enemy shot round |
| 7 | Come Here | Enemies are pulled to 2 blocks from you | The squares go in, not out | A pull (`knock_blocks` the other way) |
| 7 | Hurrah | Friends in the circle run faster for 4 s | Hands up, then gold squares under their feet | A speed boost on friends |
| 9 | Spinning Top | You may walk during three smaller turns (radius 3) | A trail of rings behind you | Repeated `around` hits while walking |
| 9 | Giant Swing | One slow turn, radius 6, more harm | A sword of light as long as a cart | none: data and a clip |
| 10 | **The Whole Keep** | Shield Slam grows to 8 × 5, and its edge stands for 3 s as a little castle wall | A gate of light over your head, then battlements | The Low Wall blocker, on three sides |

## For the animators

- **Slam:** slow up, fast down. Hold the top for two frames, with the heels off the ground. Stop dead at the hit, then let the slabs move.
- **Raise Shield:** almost no travel. The knees and the chin do the work. On each hit the back foot slides a hand's width.
- **Bang:** arms wide first, or the clang means nothing. Sword and shield make a plus sign above the hat.
- **Spin:** one toe on the ground, the other knee up. The head turns late and catches up. End with a wobble.
- **Charge:** the shield leaves first and the feet catch up. Body and back leg make one line. The skid should be longer than feels sensible.
- Slabs are today's loose debris, not holes in the land. They settle within a second.

## Open questions

- Should Low Wall stop enemy shots, or only feet? The board shows feet only.
- Is Umbrella for every friend behind you, or for the nearest two? The board shows two.
- Boing sends back shots. Should a boss's shots bounce too, or only be stopped?
