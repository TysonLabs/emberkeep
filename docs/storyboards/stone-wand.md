# Stone Wand

**Built** (#469). `data/weapons/stone_wand.json` has the numbers, and wins where it differs from the drawing below; "As built" lists what changed. Its own
parts are in `weapon_stone_wand.go` in `internal/combat`, `internal/server` and `cmd/emberkeep`.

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

The drawings show the wand with three rows of bricks at level 1, five at 5 and a small castle tower at 10. It has one look for now: five rows, one brick short.

## As built

The harm moved so that the wand is worth as much as the Fire Staff at the same level: within 15% against the end boss, alone and beside a Sword & Shield, and
within 15% with friends against one, throwers and a crowd. The two Twists of a pair are within 10% of each other (`TestStoneWandBalance…` in
`internal/server`). In the crowd it is near the bottom of that band, and against the boss near the top.

| What | Drawn | Built |
|---|---|---|
| Brick | 9 | 10 |
| Up You Go | Radius 1.5, harm 24 | Radius 1.8, harm 34. Enemies are tossed 2 blocks, off its side |
| Catapult | No numbers | 7 blocks far, 2.5 up. Enemies go at once, keepers on it 0.35 s later. A boss stays |
| Lookout | "Further" | Radius 2.4. Shots of every keeper on top, whatever their weapon, fly half as far again |
| Little Wall | Stops shots | Stops everybody's shots, yours too: that is what Window is for |
| Shove | No harm given | 3 to whoever it meets, and 4 more as it falls flat. It is not solid for keepers while it walks |
| Follow Me | A bridge | Each stone stays 3 s. One that comes up under an enemy bumps it for 10. It starts at once, with no aim |
| Stone Teeth | 8 × 2, harm 26 | 8 × 3, harm 40 |
| Big Bite | Only tickles | Harm 30, so that it is worth as much as the ring. A boss is only slowed |
| Round the Table | No harm given | 36, to whoever is in the ring or inside it, and out they go |
| One Brick Short | 8 × 3 from 1 block, harm 60 | 8 × 4 from 3 blocks ahead, so that you see past the tower; harm 88. Its clip is cut in two: `stone-wand-build` and `stone-wand-pull` |
| Domino Day | 14 × 4 | 14 × 5, 88 at each fall. An enemy between two towers feels both. The row falls the way it was put up: only a single tower turns to where you point |

The answers to the open questions:

- A pillar does two things and neither is a mend, so one circle is enough: enemies take harm, and any keeper is lifted.
- What is raised is told once as a `Laid`. Each game stops and carries its own keeper with it, and the server stops creatures and shots. Stepping stones are told
  the same way, high up; the server's creatures walk under them.
- A keeper where a wall or a pillar comes up is carried up by it, and may step off at once. On a Catapult they are thrown if they are still on it.
- The bricks stand for a moment only and are never blocks of the land: nothing is saved, and nothing is left.

## For the animators

- The body does the heavy work. *Up You Go* is a squat and a lift with the legs; the arms only finish it.
- Bricks land one row at a time, each with a tiny stop (30 to 40 ms). The eye should be able to count them.
- *One Brick Short* waits. After the brick comes out, hold the tower still for about 200 ms, let it lean slowly, then let it go fast. The wait is the joke.
- The base of the tower turns first and the top trails, so it looks heavy. Bricks shake loose only near the top.
- The keeper leans away from the tower the whole time, as in a tug of war, and then stumbles a step when the brick comes free.
- After a fall the bricks lie for about 2 s and fade from the top of the heap. The keeper looks at the last brick, and pockets it.
