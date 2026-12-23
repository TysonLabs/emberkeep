# Throwing Axes

**Concept, not built.** Names and numbers are proposals. From the Cook: "Cleavers, technically."

A pair of square kitchen cleavers with tea towel grips and a slice of leek nobody wiped off. They spin out as gold discs, stick
where they land, and fly home when you whistle. The fun is in where you leave them: throw past an enemy, step aside, then call them back
through it. Later the pans, lids and ladles join in, and at the end so does the sink.

![The weapon](art/throwing-axes.webp)
![Levels 1 to 4](art/throwing-axes-skills-1.webp)
![Levels 6, 8 and 10](art/throwing-axes-skills-2.webp)
![Twists](art/throwing-axes-twists.webp)

## Skills

Basic attack, **Toss**: a shot, 14 long and 1 wide, harm 10. The cleaver sticks where it lands for 8 s; the newest four stay. You never run out:
a stuck cleaver is a mark of light, and your hands fill again at once.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Come Back!** | "Whistle, and your cleavers fly home through the enemies!" | One line for each stuck cleaver (up to 4), 1.5 wide, to you | They pass through everything on the way | 9 each, one enemy at most 3 times | 6 s | Stuck marks that the server keeps; a shot from a mark to the user (`pierce` exists) |
| 2 | **Sidestep Toss** | "Slide out of the way, and throw as you go!" | You slide 5 to the side you walk; a shot 14 × 1 | Gets you out of the way; the cleaver sticks | 10 | 8 s | `move` to the side, and `move` with a shot (today it refuses one) |
| 4 | **Chop Chop** | "One, two, three! Quick as chopping carrots." | 3 shots, 15° apart, 14 × 1 | All three stick | 8 each | 7 s | None for the throw (`count`, `spread_deg`); the stuck marks |
| 6 | **Bouncer** | "Bong! The pan bounces from head to head!" | A shot 14 × 1, then up to 3 hops of 6 | Up to four enemies, each once. The pan does not stick | 12 each | 10 s | A shot that hops to the next enemy (share it with the Storm Rod's Leapfrog) |
| 8 | **Kitchen Storm** | "Everything in the kitchen flies round you, and then out!" | A circle of 4 round you for 3 s, then a ring from 4 to 7 | It walks with you | 5 each half second, then 12 | 18 s | A spot that follows its user; a ring at the end |

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Long Way Home** | Each cleaver swings out to the side and closes in; it carries enemies up to 2 blocks to the middle | Two wide loops, like a hug |
| 3 | **Out Again** | They go round your back and out a second time, and stick; the second trip does half harm | A hairpin of light behind you |
| 5 | **Tea Tray** | You slide 10, not 5, on a tray, then hold it up for 1 s: thrown shots bounce off | A keeper surfing a tray |
| 5 | **Butterfingers** | You drop three cleavers along the slide instead of one throw | A row of marks, ready for Come Back! |
| 7 | **Toss the Salad** | The third cleaver comes in low and throws the enemy 2 blocks up | Leaves everywhere |
| 7 | **Coat Hooks** | All three go to one enemy and pin it for 2 s (`pin_s`) | A little fence of cleavers |
| 9 | **Sunny Side Up** | Each enemy hit wears an egg and wanders for 2 s | Eggs for hats |
| 9 | **Dinner Gong** | The last bounce swells to a gong: a circle of 4 that pushes 2 blocks and stops wind-ups | A pan as tall as you, and rings |
| 10 | **And the Kitchen Sink** (Kitchen Storm) | The circle grows to 6, and the storm ends with the sink landing ahead: a circle of 4, harm 24 | Two rings of kitchen, then BONK |

## For the animators

- The body throws, not the wrist. On Toss the back heel leaves the ground and the arm ends long and low, past the knee.
- A cleaver turns about three times a second at any distance. Slow enough to read the square blade in the disc, never a blur.
- Hold the whistle for four frames. The rattle of the stuck cleavers is the wind-up, so the eye goes to them first.
- Coming home is faster than going out, and the catch pushes the keeper half a step back. The third lands on the hat.
- Sidestep Toss throws with the outside hand. The slide must still be moving when the arm whips over.
- Bouncer: a hair of a stop on each head, and each bong one note higher. The body stays in its discus twist until the last one.

## Open questions

- Up to four stuck cleavers for each keeper means up to sixteen lights in a fight. Do friends see them faint?
- Sunny Side Up needs a "wander" state. The Censer's Giggle Smoke needs the same one: build it once.
- Copper is close to the enemy's orange. It stays on things you can hold, never on an effect.
