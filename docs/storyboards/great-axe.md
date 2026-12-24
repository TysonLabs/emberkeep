# Great Axe

**Built** (#469): `data/weapons/great_axe.json` has the numbers, and `weapon_great_axe.go` in `internal/combat`, `internal/server` and
`cmd/emberkeep` has its own parts. See "As built" below for what changed from the board.

The Smith set out to forge a spoon. This is the third try. The bowl is still there, between two sharp crescents, and three brass rings
on the neck count the tries. The axe is slow, heavy and cheerful. It leads and the keeper follows: every swing starts slow, ends fast
and moves the ground. The jokes are about soup. The hits are not a joke. Iron stays iron grey, the light is gold, and the ground flies
up in its own colours. Only the mending is sky blue.

![The weapon, the bowl, how it grows, silhouettes](art/great-axe.webp)
![Big Chop, Second Helping and Hook and Haul](art/great-axe-skills-1.webp)
![Round and Round, Ground Breaker and the mastery](art/great-axe-skills-2.webp)
![Twists](art/great-axe-twists.webp)

## Skills

Basic: **Sweep**. A sector of 140°, 4.5 blocks long, harm 17. First wide to the left, then wide to the right.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | Its part in the data |
|---|---|---|---|---|---|---|---|
| 1 | **Big Chop** | "Lift it high and bring it down!" | Strip 5 × 2.5 ahead | A wave of ground cubes runs down the strip (looks only) | 30 | 7 s | `size`, `own.axe_ground` |
| 2 | **Second Helping** | "Scoop them up! Every bite makes you better." | Sector 4 × 120° | Mends you 8 for each enemy hit | 10 | 10 s | `fan`, `own.axe_bites` |
| 4 | **Hook and Haul** | "Get over here for dinner!" | Strip 7 × 1.5 ahead | Drags enemies to 2 blocks from you | 12 | 10 s | `pull_to_blocks`, `own.axe_hook` |
| 6 | **Round and Round** | "Hold on and spin! Wider and wider!" | Circle of 3 round you, growing to 5 | Hold for up to 3 s; you can walk while you spin | 7 every 0.5 s | 12 s | `held` with `grow_blocks` |
| 8 | **Ground Breaker** | "Run, jump and make the ground jump too!" | Leap of up to 6 to where you aim, then a circle of 4 | Pushes 2 blocks | 34 | 16 s | `move` to `aim`, `around`, `own.axe_ground` |

## Twists and mastery

| Level | Skill | Pick | What changes | What you see |
|---|---|---|---|---|
| 3 | Big Chop | **Fork** | The strip splits into three | Three waves of ground, like the prongs of a fork |
| 3 | Big Chop | **Slosh** | The wave comes back and brings enemies with it | It runs out, turns round and rolls home |
| 5 | Second Helping | **Third Helping** | Hit three enemies and a second swing comes free | The axe swings straight back the other way |
| 5 | Second Helping | **Pass the Bowl** | Half of each bite goes to the nearest friend | A sky-blue spoonful flies over to them |
| 7 | Hook and Haul | **Over the Shoulder** | The enemy goes over you and lands behind | It drops on its friends, and the ground jumps |
| 7 | Hook and Haul | **Reel Me In** | On something big, or a wall, you go to it | The rope pulls you, boots off the ground |
| 9 | Round and Round | **Stir the Pot** | The spin pulls enemies in | They ride a gold spiral into one dizzy heap |
| 9 | Round and Round | **Let Go!** | At the end the axe flies out and comes back | It goes round on its own; you catch it in both hands |
| 10 | Big Chop | **The Biggest Spoon** (mastery) | Strip 10 × 4, and enemies are tossed 3 blocks up | A spoon-axe of light as tall as a house falls with yours |

## As built

The numbers were tuned in a simulated fight (`internal/server/weapon_great_axe_test.go`), at equal level and gear. The axe beats the
practice boss within 15% of the Sword & Shield's time, and the two Twists of a pair are worth the same within 10%.

- **Sweep** takes 17, not 14: its swings are slow, and at 14 the axe was too far behind the sword.
- **Fork**: each prong is 1.75 wide, 28° apart. A creature is hit by one prong only.
- **Slosh**: the wave turns round after 0.6 s, takes 5 more and brings enemies to 2 blocks from where you chopped.
- **Third Helping**: a bite mends 12, not 8, and the second swing comes 0.45 s after the first.
- **Pass the Bowl**: the nearest friend within 12 blocks gets half of each bite as well; you keep the whole of yours.
- **Over the Shoulder**: they land 3 blocks behind you, and everybody within 2 blocks of that takes 4.
- **Reel Me In** takes 14, not 12, and what it hits stands still for 1.5 s.
- **Stir the Pot** pulls to 2 blocks from you and takes 8 a turn. **Let Go!** throws the axe 8 blocks out; it takes 7 each way.
- **The Biggest Spoon** works with both picks. With Fork, each of its three prongs is 2.8 wide.

## For the animators

- The head of the axe is the heaviest thing on screen. It starts last and stops last. The body moves first, then waits for it.
- Big Chop: 300 ms up, 120 ms down. At the top the heels come off the ground. Hold the hit for two or three frames.
- After a chop the axe is stuck. One tug, then it comes free. The player can already walk or roll during the tug.
- In Round and Round the arms are straight and the body leans away from the axe. The steps are small and late.
- Turn the flat of the head to the side in chops and hauls. The bowl and both crescents must show in every silhouette.
- Second Helping ends with a sip from the bowl. It is short, and any key ends it.

## Open questions

- `docs/skills.md` says no skill holds the keeper still for more than 300 ms. The mastery's lift is 500 ms, so the keeper walks
  slowly through it. **Decided:** yes (Tyson, 23 December 2026).
- Ground cubes jump and settle. They are looks only and never change the land. The same goes for the ring of Ground Breaker.
- Should bosses and rooted creatures ignore Hook and Haul? **Built so:** the hook hurts them and does not move them. Only Reel Me In
  takes you to them.
