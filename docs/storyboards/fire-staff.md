# Fire Staff

**Skills, their poses (#478), their effects (#479), Twists and mastery (#482) built ([the numbers and looks as they are](../skills.md#the-fire-staff-and-the-ember-censer-482)).** Family: Magic. From: Pip.

Fire that does as it is told. The body moves the fire: arms up, flames up; a stamp, a ring; a scratch, a line. Lantern Bolt (Fire Bolt until #606), Fire Ring, Flame Line and Fireball used to share one clip, and Burning Ground and Meteor another. Since #478 each has a body of its own (`staff-bolt`, `staff-cast`, `staff-ring`, `staff-line`, `staff-fireball` and `staff-meteor` in `data/animation/`), and a child can name the skill from the shadow: **push, lift, stamp, draw, throw, pull**. The shape is a rising tongue of flame with a cream heart. It is always gold, never orange or red.

![The weapon](art/fire-staff.webp)
![First skills](art/fire-staff-skills-1.webp)
![Big skills and mastery](art/fire-staff-skills-2.webp)
![Twists](art/fire-staff-twists.webp)

## Skills

Sizes, harm and waits are as built (`data/weapons`). The skills need no new game code, only new clips and stronger effects.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | Lantern Bolt (basic, #606) | "Shoot a bolt of golden light!" | Shot, 22 far, 1.5 wide | A small burn | 5, then 1 twice | none | none |
| Key 1 | Arcane Nova (#606) | "Boom! A ring of light pushes small enemies away!" | Circle round you, radius 4.5 | Pushes 3 blocks | 12 | 8 s | `signature` |
| 1 | Burning Ground | "Pick a spot. It burns enemies standing there!" | Circle, radius 2.5, up to 14 away | Burns for 4 s | 4 each half second | 10 s | none |
| 2 | Fire Ring | "A ring of fire pushes enemies away from you!" | Circle round you, radius 3.5 | Pushes 2 blocks, small burn | 8, then 2 three times | 10 s | none |
| 4 | Flame Line | "Draw a line of fire on the ground!" | Strip, 10 × 2 | Burns for 3 s | 3 each half second | 8 s | none |
| 6 | Fireball | "A big ball of fire that bursts where it lands!" | Shot, 20 far; bursts in radius 3 | Small burn | 20, then 2 three times | 9 s | none |
| 8 | Meteor | "Call down a falling star of fire!" | Circle, radius 4, up to 20 away | Burns for 3 s | 35, then 3 each half second | 18 s | none |

## Twists and mastery

| Level | Pick | What changes | What you see | New code |
|---|---|---|---|---|
| 3 | Creeping Fire | Burning Ground crawls about 1.5 blocks a second, the way you faced | The patch walks off and leaves small flames behind | A spot that moves |
| 3 | Popcorn | The circle goes off once more as it ends | Pale kernels swell, then a burst of popcorn | Harm at a spot's end |
| 5 | Hoop | The ring stays round you for 4 s and pushes whoever it touches | You wear a hoop of flames | An around shape that lasts and follows |
| 5 | Rocket | The ring also throws you about 3 blocks up | One tall flame under your feet | An upward move (`move` is flat today) |
| 7 | Fire Curtain | The line stands 3 blocks tall and burns up enemy shots | A wall of flame; shots go out in a puff | A strip that stops enemy shots |
| 7 | Fuse | No burning line: a spark runs to the end, then bursts in radius 3 | A fizzing spark, then a bang | A burst at a strip's far end |
| 9 | Three Little Fires | The burst sends out three small balls, each to its own enemy | Three small arcs, three pops | Shots that start from a burst |
| 9 | Snowball Effect | The ball lands, rolls 8 blocks and grows from 1 to 3 blocks tall | A ball as tall as you, with enemies on it | A ground shot that grows and carries |
| 10 | **Star Family** (Meteor) | Five small stars follow the big one, 5 blocks out, radius 1.5, harm 8 each | A big star with its little ones in a row | Extra spots with a delay |

## For the animators

- **The hit moments stay** as built: 700 ms for the two cast skills, 446 ms for the rest. Only the bodies change.
- **Burning Ground** is a heavy lift. The staff moves slowly to the knees and fast from the chest up. The flames rise with the hands, not after them.
- **Fire Ring** drops from tiptoe to a deep squat in about 4 frames. Hold the squat for 150 ms while the ring runs out.
- **Flame Line** scrapes the tip past the feet. Sparks come only while the tip touches the ground.
- **Fireball** ends on one leg. The back leg goes up as the ball leaves, and the keeper wobbles before it comes down.
- **Meteor** pulls against real weight. Nothing gives for 200 ms, then it all goes at once and the keeper sits down. The sit is only for show: moving or a new skill cuts it short.

## Open questions

1. The staff's crystal is pale blue in the game (`paleBlue` in `cmd/internal/figure/starter.go`). It reads as ice, and as healing. The boards show it gold. **Decided:** it may stay as it is, because weapons may be any colour (Tyson, 23 December 2026). Its fire and ground shapes stay gold.
2. Rocket lifts you onto high ground. In dungeons it needs the same limits as other moves.
3. Fire Curtain stops enemy shots. Should it stop a boss's shots too?
