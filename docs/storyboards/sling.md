# Sling

**Built for release 2.4 (#469).** The skills, the Twists and the mastery are in `data/weapons/sling.json`; [what changed](#as-built) is at the end.
Its two mixes, with the Storm Rod and the Frost Staff, wait for those weapons. From the Giant Child, who gave you its shoelace.

A giant's shoelace, the toe of a giant's sock, and one coat button. It throws whatever you are standing on: grass, snow, mud or
stone, each with its own splat. Everything goes up in a round arc and comes down with a mess. It is the silliest weapon in the Keep,
and by level 8 you are throwing a marble that is taller than you.

![The weapon](art/sling.webp)
![Levels 1 to 4](art/sling-skills-1.webp)
![Levels 6, 8 and 10](art/sling-skills-2.webp)
![Twists](art/sling-twists.webp)

## The four splats

| Floor | What flies | What it does when it lands (looks only) |
|---|---|---|
| Grass | A clod with tufts on | A brown splash, green cubes and daisies |
| Snow | A snowball | A big soft white puff and glints |
| Mud | A dark lump | A crown of fat drops |
| Stone | A round stone | Cracks, chips and short straight rays |

Harm is the same on every floor. Other floors use the nearest of the four in shape, in their own colours: sand puffs like snow, planks chip like stone.

## Skills

Basic attack, **Scoop**: a shot, 16 long and 1 wide, harm 11.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Splat Pot** | "Throw a pot high up. It goes splat where it lands!" | Circle 2.5, up to 18 away | One burst, in the colour of the floor | 20, when it comes down 0.45 s after the throw | 6 s | `sling_lob`: the pot is in the air first, and its circle shows |
| 2 | **Smoke Pot** | "Poof! Nobody can see you in the smoke." | Circle 3 round you, for 3 s | Enemies forget you while you are inside, and for 1 s after | none | 12 s | None (`hide_s`) |
| 4 | **Bouncy Ball** | "Boing, boing, boing! It skips like a stone on a pond." | 3 bounces, 3 apart, a circle of 1.5 each | Each landing bonks | 8 each | 8 s | None (`skips`) |
| 6 | **Sticky Jam** | "Jam on the floor! Their feet get stuck." | Circle 3, up to 16 away, for 4 s | Enemies walk at a fifth of their speed | 12 once | 14 s | `first_harm` and `slow`, with `sling_lob` (0.4 s) |
| 8 | **Giant Marble** | "A marble bigger than you! Roll it right over them!" | Strip 16 × 4; the marble is 4 high and rolls 12 a second | Bowls enemies 3 blocks aside. It stops at a wall | 40 | 18 s | None (`wave`) |

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Pot in a Pot** | Three small circles of 1.5 near the first spot in place of one big one, harm 12 each | Little pots hop out of the big one |
| 3 | **Whoops-a-Daisy** | The burst comes from below and throws enemies 5 up | The floor bulges, then a daisy on a spring |
| 5 | **Sneaky Cloud** | The cloud walks with you for 4 s, and is smaller (1.5) | A cloud with boots |
| 5 | **Cloud Hop** | You are thrown over their heads, 5 blocks to where you point. The cloud stays for your friends, and you are hidden for 4 s | Out of the top of the cloud |
| 7 | **Hop On** | You ride the ball for its three bounces, harm 13 each | A keeper on a ball, holding their hat |
| 7 | **Puppies** | Each skip drops a small ball that hops to its own enemy, for harm 5 | One big ball and its little ones |
| 9 | **Jam Sandwich** | After 1 s a slice of bread lands on the jam: harm 10, and the jam ends | SLAP |
| 9 | **Ants at the Picnic** | Six ants of light carry one stuck enemy 6 blocks away and put it down with a bump, harm 14 (a boss is only tickled: it stays, walks slower and takes the harm) | Legs in the air, a tidy line of ants |
| 10 | **Help from a Friend** (Giant Marble) | The strip is 20 × 7, harm 48, pushed 4 blocks | The Giant Child's mitten flicks a marble 7 blocks high |

## For the animators

- The sock is heavy when it is full and light when it is empty. Full, it pulls the arm; empty, it flaps over the wrist and settles late.
- Splat Pot: one and a half turns round the head, then lean back and kick. The kick is the joke, so hold it for three frames.
- Give every splat one still frame at its widest, then let it fall. The drips go on for a second after the fight has moved on.
- Bouncy Ball is thrown from the floor up: the knuckles nearly touch it. The ball squashes to two thirds of its height at each skip.
- Giant Marble has three speeds: the marble grows slowly, the keeper is dragged round fast, and the roll is slow and cannot be stopped. A low rumble starts before it moves.
- After letting go the keeper sits down hard, legs up. They are free to move again after 300 ms, as rule 7 of the skills asks.

## As built

The numbers were tuned in fights on the real server (`internal/server/weapon_sling_test.go`): at the same level the Sling is within 15% of
the Bow, on three creatures at every level a skill opens and against the end boss at 8, 9 and 10, and the two Twists of a pair are within
10% of each other. Smoke does no harm, so its two Twists are weighed by how long two friends are not seen.

| | Proposed | Built | Why |
|---|---|---|---|
| Scoop | 10 | 11 | It has no draw to add to it, as the Bow has |
| Splat Pot | 24 | 20 | At level 1 it was too far ahead of the Bow |
| Bouncy Ball | 10 | 8 | The same at level 4 |
| Giant Marble, and from a friend | 30, 36 | 40, 48 | Behind the Bow at 9 and 10 |
| Help from a Friend pushes | 5 | 4 | 4 blocks is the most a skill may push |
| Jam Sandwich | 12 | 10 | To match the ants, who had no harm and now have 14 |

- What is thrown is made of little blocks (`cmd/emberkeep/weapon_sling_things.go`). The clod and the splat are of the ground under
  the throw: grass, snow, mud, stone, and sand and planks in their own colours.
- A ball, a pot and a marble turn as they go. With reduced motion they still move, as they say where the harm is; smoke, jam and the
  daisy hold still.
- Seen from inside, the smoke is low, so nobody is blind in their own cloud.
- The marble grows out of the sock ahead of its keeper, so it is never between a keeper and their own camera.
- Not built: mud that hangs off the enemy, the bulge before the daisy, and an animation of a guest on its back over the ants.
- `EMBERKEEP_SLING_PICKS=0,2,0,0,1` shows `-skill-fx` pictures with those picks; `=scoop` shows the basic attack.

## Open questions

- The Giant Marble, 7 high from a friend, can hide the fight from the other keepers for a second. It could turn see-through when it is
  between a player's camera and the player.
- While you are alone in a run, enemies could walk to the place where they last saw you.
- The jam is blackberry, not strawberry: red belongs to the enemy.
