# Storm Rod

**Concept, not built.** Names, numbers, poses, Twists and the mastery are proposals until the combat epic approves them.

The Stargazer looked at a star for so long that it came to look back, and got stuck in the big end of the telescope. The rod is that telescope,
with a brass moon to hold the star. The star wants to see its friends, so its lightning always jumps *to* someone. It feels quick, springy and
a bit cheeky: frogs, woolly socks, a poke with one finger. Lightning never fills a place. It is a bold zigzag from one star point to the next,
lilac white with a dark violet edge, so it reads at noon as well as at night.

![The Storm Rod, how it grows and its six silhouettes](art/storm-rod.webp)

![Leapfrog, Blink and Static Socks](art/storm-rod-skills-1.webp)

![Weather Vane, Join the Stars and the mastery](art/storm-rod-skills-2.webp)

![The Twists](art/storm-rod-twists.webp)

## Skills

The basic attack is **Spark**: "Poke! A little zap." A shot, 14 blocks, 1 wide, harm 10, no wait. New code: none.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Leapfrog** (signature) | "Lightning that hops from one to the next!" | A shot, 16 blocks, then hops of 5 blocks (8 over water) | Hits up to 4 enemies, each once | 24 each | 6 s | New: a shot that hops to the next enemy; a check for water |
| 2 | **Blink** (survival) | "Gone! And there!" | Moves you up to 8 blocks the way you look | Goes through enemies, never through walls or over big drops | none | 9 s | `move` exists. New: moving forward with no harm, through enemies, in 0.1 s |
| 4 | **Static Socks** | "Shuffle, shuffle, shuffle… poke!" | Self, then a circle of 3 round the enemy you touch | Walk for up to 2.5 s to gather 5 stars. The next hit lets them go | 8 a star (40) | 10 s | New: a charge gathered by walking, spent by the next hit |
| 6 | **Weather Vane** | "Plant the rod. It points, and lightning goes there!" | Circle 5 round the planted rod, 6 s | One strike a second on the nearest enemy | 7 a strike (42) | 13 s | `at_self` exists. New: a spot that strikes one enemy a tick |
| 8 | **Join the Stars** | "Put up three stars. Join them. Light it up!" | Three points up to 16 away, at most 8 apart | The lines meet 0.3 s after the third star. All inside are hit | 50 | 17 s | New: three presses to aim, and a triangle |

**A triangle would be a sixth ground shape.** The game has five: circle, sector, strip, ring and a moving shot. Design has to decide.
If the answer is no, Join the Stars becomes three strips, each 1.5 wide, along the lines between the stars. An enemy is still hit only once.
It looks almost the same, but standing in the middle is then safe.

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Round Trip** | After the last hop it comes back to you. You run half as fast again for 3 s | A long arc home, then zigzags behind your heels |
| 3 | **You're It** | The last enemy wears a star. 2 s later it pops: harm 12 in a circle of 3 | A star and three lights over one enemy's head |
| 5 | **Forgot Something** | You leave a star where you stood. The first enemy to touch it takes 12 harm | A star that looks tasty, then a pop |
| 5 | **Take My Hand** | A friend within 2 blocks who presses Use goes with you | Two keepers land together, arms up |
| 7 | **Hair-Raising** | Half the harm, but everyone in the circle floats for 1.5 s and cannot act | Enemies in the air, paddling |
| 7 | **Pass the Spark** | Touch a friend, and their next hit lets the stars go | Your five stars circle your friend |
| 9 | **Windy Day** | Each strike also blows its enemy 2 blocks the way the arrow points | The vane turns, and white ribbons follow |
| 9 | **Catch!** | The rod catches enemy shots within 5 blocks. Each makes the next strike bigger, up to 3 | Shots bend to the star. Gulp |
| 10 | **The Frog Star** (mastery of Leapfrog) | A frog made of stars does the hopping: up to 6 enemies, each pushed 1 block | The stars join up over your head, and somebody is there |

## For the animators

- Lightning has no in-between frames. It is not there, it is there for 80 ms, it flickers once, and it is gone.
- The body does the slow part. Leapfrog squats for 250 ms and hops in 100 ms.
- Leave about 100 ms between hops, so a child can count them.
- Blink stretches to a line, then pops back a little too big before it settles.
- Static Socks: heavy knees, feet that never leave the ground. The poke is tiny, one finger, on tiptoe. The bang does the rest.
- Weather Vane frees both hands. While the rod is planted, the arms copy its arrow. The basic attack becomes a snap of the fingers.

## Open questions

- The triangle: a sixth shape, or three strips? (Above.)
- Join the Stars needs three presses. We suggest that stars wait 4 s for the next one, and that a fourth press is not needed.
- Take My Hand moves a friend. They have to say yes with a key, never by standing near.
- Lightning flickers. It needs a cap on flashes a second and a setting to calm it, for players who are sensitive to flashing light.
