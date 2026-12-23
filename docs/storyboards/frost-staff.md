# Frost Staff

**Concept, not built.** Names, numbers, poses, Twists and the mastery are proposals until the combat epic approves them.

The Librarian keeps the library freezing, so nobody dozes off on the books. The staff is a reading stand: an open book, a flake that never
melts, and a date stamp on its foot. It feels quiet and exact. Other keepers shout; this one puts a finger to their lips. Ice is a real thing
here: six-sided plates you can skate on, slip on and get stuck in, in white and pale mint. It is never sky blue, because sky blue means healing.
Lost pages float down when the ice lets go.

![The Frost Staff, how it grows and its six silhouettes](art/frost-staff.webp)

![Frost Path, Cold Snap and Shush!](art/frost-staff-skills-1.webp)

![Snow Globe, Overdue and the mastery](art/frost-staff-skills-2.webp)

![The Twists](art/frost-staff-twists.webp)

## Skills

The basic attack is **Ice Shard**: "Poke! A spike of ice." A shot, 14 blocks, 1 wide, harm 11, no wait. New code: none.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Frost Path** (signature) | "Paint an icy road! Friends slide, enemies slip." | Strip 10 × 3 from the body, 4 s | Friends on it move 40% faster. Each enemy slips once and sits for 1 s | 28 once, as it lands | 7 s | `strip` and `first_harm` exist. New: a spot that speeds friends *and* trips enemies |
| 2 | **Cold Snap** (survival) | "Stamp once, and everyone near you freezes!" | Circle 3.5 round the body | Enemies cannot walk or attack for 2 s. Bosses walk at half speed | 8 | 12 s | `self` and `around` exist. New: a freeze on an around hit |
| 4 | **Shush!** | "Shh! Even flying things stop." | Cone 7 long, 70° wide | Thrown shots inside stop and drop. Enemies walk at half speed for 1.5 s | 18 | 9 s | The cone exists for blows. New: remove enemy shots in a shape; slow on a hit |
| 6 | **Snow Globe** | "Shake up a snowstorm in a bubble!" | Circle 3.5, up to 16 away, 5 s | Enemies inside walk at half speed | 3 each ½ s (30) | 11 s | None: a `slow` spot |
| 8 | **Overdue** | "Stamp! Three… two… one… time's up!" | One enemy up to 16 away, then a circle of 4 round it | A mark counts down 3 s, then shatters. If the enemy is beaten first, it shatters at once | 55 | 16 s | New: a delayed burst that follows an enemy |

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Ski Jump** | The path is 7 long and ends in a ramp. Friends are thrown over the enemies | A white curl at the end of the road, and a friend in the air |
| 3 | **Thin Ice** | Enemies do not slip: the ice breaks, and they are stuck for 2 s | Cracks, tipped plates, an enemy knee-deep. "Plop!" |
| 5 | **Snowman** | You turn into a snowman. Enemies forget you for 2 s, or until you move | A snowman in your hat, your staff beside it |
| 5 | **Catching Cold** | An enemy that bumps a frozen one freezes too, up to three times | One ice block becomes two, then three |
| 7 | **Bookshelf** | Stopped shots become a shelf of ice, 4 wide, that stops shots for 3 s | A white shelf full of books |
| 7 | **Indoor Voices** | Enemies in the cone cannot *start* an attack for 3 s. They are not slowed | They creep about on tiptoe with a small flake over their heads |
| 9 | **Shake It** | Press again, once: everyone inside is tossed and loses their wind-up | You shake the air, and the globe shakes too |
| 9 | **Roll Away** | The globe is a ball, 2.3 in radius, that rolls 10 blocks and carries enemies along | Enemies going round and round inside |
| 10 | **Final Notice** (mastery of Overdue) | The stamp marks everyone in a circle of 5, and all the marks go at once. A burst harms each enemy once | A stamp as big as a house, then every lost page in the library |

## For the animators

- The cold is slow to start and sudden to arrive. Hold each gather a little too long, then let the ice appear in two or three frames.
- Ice grows plate by plate from the staff outwards. It never fades in.
- Cold Snap goes from the tallest pose (tiptoe) to the smallest (a squat). That drop is the hit.
- Shush! has no big arm swing. Only the finger moves, the head leans in, and everything else in the picture stops with it.
- Overdue stamps with the foot of the staff, never the flake. The back leg kicks up with the thump. Stand still and calm for the burst.
- Ice melts from the edges in. Pages fall last, slowly, rocking from side to side.

## Open questions

- **Decided:** Frost Path helps friends slide and trips enemies on the same ice (Tyson, 23 December 2026). It does not heal, so rule 9 of `docs/skills.md` needs only a note when it is built.
- Is losing a turn for 2 s (Cold Snap) fair on other keepers in Sparring? We suggest half the time there.
- Snowman makes enemies *forget* its user. It never makes them attack anyone, so the Sword & Shield keeps its own trick.
- Slush and the ramp are effects on top of the ground. Nothing on the shared land changes.
