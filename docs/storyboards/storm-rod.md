# Storm Rod

**Built (#469).** Its numbers are in `data/weapons/storm_rod.json`, which wins where it differs from this page. The pictures below are the storyboards it was built from.

The Stargazer looked at a star for so long that it came to look back, and got stuck in the big end of the telescope. The rod is that telescope,
with a brass moon to hold the star. The star wants to see its friends, so its lightning always jumps *to* someone. It feels quick, springy and
a bit cheeky: frogs, woolly socks, a poke with one finger. Lightning never fills a place. It is a bold zigzag from one star point to the next,
lilac white with a dark violet edge, so it reads at noon as well as at night.

![The Storm Rod, how it grows and its six silhouettes](art/storm-rod.webp)

![Leapfrog, Blink and Static Socks](art/storm-rod-skills-1.webp)

![Weather Vane, Join the Stars and the mastery](art/storm-rod-skills-2.webp)

![The Twists](art/storm-rod-twists.webp)

## Skills

The basic attack is **Spark**: "Poke! A little zap." A shot, 14 blocks, 1 wide, harm 9, no wait.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | How it is built |
|---|---|---|---|---|---|---|---|
| 1 | **Leapfrog** (signature) | "Lightning that hops from one to the next!" | A shot, 16 blocks, then hops of 4 blocks (8 over water) | Hits up to 4 enemies, each once | 20 each | 6 s | A shot with `hops`, and the own part `leap_water` |
| 2 | **Blink** (survival) | "Gone! And there!" | Moves you up to 8 blocks the way you look | Goes through enemies, never through walls or over big drops | none | 9 s | A `move` of 0.2 s with `self` |
| 4 | **Static Socks** | "Shuffle, shuffle, shuffle… poke!" | Self, then a circle of 2.5 round the enemy you touch | Walk for up to 2.5 s to gather 5 stars. The next hit lets them go | 7 a star (35) | 10 s | The own part `static_socks` |
| 6 | **Weather Vane** | "Plant the rod. It points, and lightning goes there!" | Circle 5 round the planted rod, 6 s | One strike a second on the nearest enemy | 7 a strike (42) | 13 s | An `at_self` spot with the own part `vane_strikes` |
| 8 | **Join the Stars** | "Put up three stars. Join them. Light it up!" | Three points up to 16 away, at most 8 apart | The lines meet 0.3 s after the third star. All inside are hit | 50 | 17 s | `stars`, and the own part `star_poke` for the two short pokes |

The triangle is the sixth ground shape, added for this skill (Tyson, 23 December 2026).

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Round Trip** | It harms 27. After the last hop it comes back to you. You run half as fast again for 3 s | A long arc home, then zigzags behind your heels |
| 3 | **You're It** | It harms 19. The last enemy wears a star. 2 s later it pops: harm 12 in a circle of 3 | A star and three lights over one enemy's head |
| 5 | **Forgot Something** | You leave a star where you stood. The first enemy to touch it in 8 s takes 15 harm | A star that looks tasty, then a pop |
| 5 | **Take My Hand** | A friend within 2 blocks of where you stood has 3 s to press Tab, and lands beside you | Two keepers land together, arms up |
| 7 | **Hair-Raising** | 7 a star, and everyone in the circle floats for 1.3 s and cannot act | Enemies in the air, paddling |
| 7 | **Pass the Spark** | 8 a star. Touch a friend, and their next hit lets the stars go | Your five stars circle your friend |
| 9 | **Windy Day** | 11 a strike. Each strike also blows its enemy 2 blocks the way the arrow points | The vane turns, and white ribbons follow |
| 9 | **Catch!** | The rod catches enemy shots within 5 blocks. A strike harms 5, half as much again and 1 block wider for each shot it caught, up to 3 | Shots bend to the star. Gulp |
| 10 | **The Frog Star** (mastery of Leapfrog) | A frog made of stars does the hopping: up to 6 enemies, each pushed 1 block | The stars join up over your head, and somebody is there |

## For the animators

- Lightning has no in-between frames. It is not there, it is there for 80 ms, it flickers once, and it is gone.
- The body does the slow part. Leapfrog squats for 250 ms and hops in 100 ms.
- Leave about 100 ms between hops, so a child can count them.
- Blink stretches to a line, then pops back a little too big before it settles.
- Static Socks: heavy knees, feet that never leave the ground. The poke is tiny, one finger, on tiptoe. The bang does the rest.
- Weather Vane frees both hands. While the rod is planted, the arms copy its arrow. The basic attack becomes a snap of the fingers.

## What changed when it was built

- **Blink** takes 0.2 s, the shortest move the game has, not 0.1 s.
- **Static Socks**: the first star comes from the shuffle itself, then one for each 2 blocks walked. The stars wait 6 s for the next hit.
- **Join the Stars**: the first two presses are a quick poke. Only the third plays the big clip and starts the wait.
- **The Twists** have the numbers in the table above, so that the two of a pair are within 10% of each other.
- While the rod is planted it is not in the hand, and Spark still works.

No mix of the Storm Rod is with one of the four starters (`mixes.md`).

## Answers to the open questions

- The stars wait 8 s from the first one, and no fourth press is needed.
- Take My Hand moves a friend only when they press Tab. Their screen says "Take my hand!". Standing near does nothing.
- Lightning dims once and never goes dark before it fades, so nothing flashes. With reduced motion it does not dim at all.

## Still open

- Other keepers' games play the big clip of Join the Stars for each of the three presses. Only its own keeper sees the quick pokes.
