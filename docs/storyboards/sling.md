# Sling

**Concept, not built.** Names and numbers are proposals. From the Giant Child, who gave you its shoelace.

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
| Mud | A dark lump | A crown of fingers, and it hangs off the enemy |
| Stone | A round stone | Cracks, chips and short straight rays |

Harm is the same on every floor. Other floors use the nearest of the four in shape, in their own colours: sand puffs like snow, planks chip like stone.

## Skills

Basic attack, **Scoop**: a shot, 16 long and 1 wide, harm 10.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Splat Pot** | "Throw a pot high up. It goes splat where it lands!" | Circle 2.5, up to 18 away | One burst, in the colour of the floor | 24 | 6 s | None for the rule (a spot with `first_harm`); the lobbed picture and the floor's colour are new |
| 2 | **Smoke Pot** | "Poof! Nobody can see you in the smoke." | Circle 3 round you, for 3 s | Enemies forget you while you are inside, and for 1 s after | none | 12 s | A "hidden" state that the creature's choice of target obeys |
| 4 | **Bouncy Ball** | "Boing, boing, boing! It skips like a stone on a pond." | 3 bounces, 3 apart, a circle of 1.5 each | Each landing bonks | 10 each | 8 s | A chain of circles, one after another, along a line |
| 6 | **Sticky Jam** | "Jam on the floor! Their feet get stuck." | Circle 3, up to 16 away, for 4 s | Enemies walk at a fifth of their speed | 6 once | 14 s | None (`first_harm` and `slow`) |
| 8 | **Giant Marble** | "A marble bigger than you! Roll it right over them!" | Strip 16 × 4; the marble is 4 high and rolls 12 a second | Bowls enemies 3 blocks aside. It stops at a wall | 30 | 18 s | A wide moving shot with `pierce` and `knock_blocks`, that rolls on the ground |

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Pot in a Pot** | Three small circles of 1.5 near the first spot in place of one big one | Little pots hop out of the big one |
| 3 | **Whoops-a-Daisy** | The burst comes from below and throws enemies 5 up | The floor bulges, then a daisy on a spring |
| 5 | **Sneaky Cloud** | The cloud walks with you for 4 s, and is smaller (1.5) | A cloud with boots |
| 5 | **Cloud Hop** | You are thrown over their heads, 5 blocks to where you point | Out of the top of the cloud |
| 7 | **Hop On** | You ride the ball for its three bounces | A keeper on a ball, holding their hat |
| 7 | **Puppies** | Each skip drops a small ball that hops to its own enemy, for half harm | One big ball and its little ones |
| 9 | **Jam Sandwich** | After 1 s a slice of bread lands on the jam: harm 12, and the jam ends | SLAP |
| 9 | **Ants at the Picnic** | Six ants of light carry one stuck enemy 6 blocks away (a boss is only tickled) | Legs in the air, a tidy line of ants |
| 10 | **Help from a Friend** (Giant Marble) | The strip is 20 × 7, harm 36, pushed 5 blocks | The Giant Child's mitten flicks a marble 7 blocks high |

## For the animators

- The sock is heavy when it is full and light when it is empty. Full, it pulls the arm; empty, it flaps over the wrist and settles late.
- Splat Pot: one and a half turns round the head, then lean back and kick. The kick is the joke, so hold it for three frames.
- Give every splat one still frame at its widest, then let it fall. The drips go on for a second after the fight has moved on.
- Bouncy Ball is thrown from the floor up: the knuckles nearly touch it. The ball squashes to two thirds of its height at each skip.
- Giant Marble has three speeds: the marble grows slowly, the keeper is dragged round fast, and the roll is slow and cannot be stopped. A low rumble starts before it moves.
- After letting go the keeper sits down hard, legs up. They are free to move again after 300 ms, as rule 7 of the skills asks.

## Open questions

- A marble 4 blocks high can hide the fight from friends. Suggest it turns see-through when it is between a player's camera and the player.
- Hidden is new to the game. While you are alone in a run, enemies could walk to the place where they last saw you.
- The jam is blackberry, not strawberry: red belongs to the enemy.
