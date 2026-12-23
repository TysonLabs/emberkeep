# Stone Wand

Concept, not built. Names, sizes, harm and waits are starting points to tune.

The Mason is one brick short of finishing the Keep, and the last brick was in the Mason's pocket. The wand is the Mason's own tool: a little brick wall on
a stick, with one corner brick missing. Its magic is bricks you can count. They stack row by row, joined with golden mortar, and they fall with real weight.
The golden mortar is the sign that a brick is magic and will not stay: nothing is ever left on the shared land.

![The weapon](art/stone-wand.webp)
![Up You Go, Little Wall, Stepping Stones](art/stone-wand-skills-1.webp)
![Stone Teeth, One Brick Short, Domino Day](art/stone-wand-skills-2.webp)
![Twists](art/stone-wand-twists.webp)

## Skills

Basic attack, *Brick*: "Bonk!" A shot, range 20, width 1, harm 9. No new code.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Up You Go** | "Lift! Up pops a pillar!" | Circle, radius 1.5, within 14 blocks; pillar 2.5 high | Enemies are tossed up. A friend is lifted and can stand on it for 4 s | 24 | 6 s | A toss upwards; a short-lived solid block (`raise`) |
| 2 | **Little Wall** (survival) | "Quick, a wall! Hide!" | Wall 4 wide, 2 high, 1.5 blocks ahead | Stops enemies and thrown shots for 3 s, then crumbles | 0 | 11 s | `raise`, and shots that stop at it |
| 4 | **Stepping Stones** | "Make stairs in the air!" | Six steps on a strip 8 × 1.5, up to 3 blocks high | Keepers can climb them for 6 s. Enemies cannot | 0 | 14 s | `raise` for keepers only |
| 6 | **Stone Teeth** | "Poke the ground. It pokes back!" | Strip 8 × 2 | Five blunt stones pop up in turn and bump enemies up 1 block | 26 | 9 s | The toss; `strip` and `first_harm` exist |
| 8 | **One Brick Short** | "Pull the last brick… and run!" | Tower 7 high; falls on a strip 8 × 3 | The tower builds for 0.9 s. Press again to pull the brick; it falls where you point. It falls by itself after 4 s | 60 | 20 s | A second press on a skill; a strip that hits from near to far |

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3, Up You Go | **Catapult** | The pillar throws whoever is on it the way you point. Friends get a long jump | It bends back like a spoon, then flicks |
| | **Lookout** | The pillar is wide and stays for 8 s. Shots from the top fly further | Four battlements on top, a friend up there with a bow |
| 5, Little Wall | **Window** | Your side can shoot through the gap. Enemy shots still stop | A taller wall (2.8 high) with a hole in it, and you behind |
| | **Shove** | The wall slides 5 blocks forward and sweeps enemies with it | A wall on the move, then it falls flat |
| 7, Stepping Stones | **Follow Me** | Stones pop up under your feet as you walk, for 6 s: a bridge over water or a gap | A path behind you with friends on it |
| | **Mind Your Head** | A stone you step off drops on whoever is below, harm 10 each | Stones falling one at a time |
| 9, Stone Teeth | **Big Bite** | Two rows close from the sides and hold enemies for 2 s | A big blunt mouth, shut |
| | **Round the Table** | The teeth come up in a ring round you, radius 2 to 3.2, and stay 3 s as a fence | A stone circle with friends inside |
| 10, mastery | **Domino Day** (One Brick Short) | Three castle towers on a strip 14 × 4. Each knocks over the next | Knock, knock, crash |

At level 1 the wand has three rows of bricks, at 5 five, at 10 it is a small castle tower. It is always one brick short.

## For the animators

- The body does the heavy work. *Up You Go* is a squat and a lift with the legs; the arms only finish it.
- Bricks land one row at a time, each with a tiny stop (30 to 40 ms). The eye should be able to count them.
- *One Brick Short* waits. After the brick comes out, hold the tower still for about 200 ms, let it lean slowly, then let it go fast. The wait is the joke.
- The base of the tower turns first and the top trails, so it looks heavy. Bricks shake loose only near the top.
- The keeper leans away from the tower the whole time, as in a tug of war, and then stumbles a step when the brick comes free.
- After a fall the bricks lie for about 2 s and fade from the top of the heap. The keeper looks at the last brick, and pockets it.

## Open questions

- *Up You Go* acts on enemies and on friends, but a spot today does one or the other, never both. Two circles in one, or a choice by who is under the reticule?
- Raised bricks must be solid the same way in every game and on the server. *Little Wall* is the smallest first step to prove this.
- What happens to a keeper standing where a wall or pillar comes up, or under a low roof?
- A lifted friend should have to agree, or be able to jump off at once.
