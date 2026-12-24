# Ember Censer

**Skills, Twists and mastery built ([the numbers and looks as they are](../skills.md#the-fire-staff-and-the-ember-censer-482)); the poses here are proposed.** Family: Support. From: Pip.

A warm lantern that looks after people. It swings, whirls, is hugged, is blown on and is set down. Its smoke draws curling ribbons, and the ribbon always goes to whoever is being helped. Today four of its skills share one clip (`blessing`), and Drowsy Smoke shares `censer-swing` with the basic attack. Here each has a body of its own: **swing, whirl, hug, open arms, blow, set down**.

![The weapon](art/ember-censer.webp)
![First skills](art/ember-censer-skills-1.webp)
![Big skills and mastery](art/ember-censer-skills-2.webp)
![Twists](art/ember-censer-twists.webp)

## Skills

Sizes, heals and waits are as built (`data/weapons/weapons.json`). The skills need no new game code, only new clips and stronger effects.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | Ember Wave (basic) | "Send a wave of warm embers ahead!" | Shot, 12 far, 3 wide, goes through | none | 9 | none | none |
| 1 | Ring of Embers | "Pick a spot. Friends inside the ring heal!" | Circle, radius 3, up to 12 away | Heals 4 each half second, 5 s | none | 12 s | none |
| 2 | Warm Glow | "Stand in the warm glow to heal!" | Circle at your feet, radius 2 | Heals 5 each half second, 3 s | none | 14 s | none |
| 4 | Ember Shield | "Wrap your friends in a shield of embers!" | Circle, radius 3, up to 12 away | A ward takes the next 25 harm, 6 s | none | 16 s | none |
| 6 | Drowsy Smoke | "A sleepy cloud that slows enemies down!" | Circle, radius 3.5, up to 14 away | Half speed, 5 s | 2 each half second | 12 s | none |
| 8 | Rekindle | "Heal everyone in the circle, and help fallen friends up!" | Circle, radius 4, up to 12 away | Heals 35; downed friends get up | none | 40 s | none |

## Twists and mastery

| Level | Pick | What changes | What you see | New code |
|---|---|---|---|---|
| 3 | Walking Ring | The ring lands round you and comes with you | A ring that trots along, with fading rings behind it | A spot that follows its user |
| 3 | Late Bloom | Small heals first, one big heal at the end | Nine flower buds, then one huge flower | A heal at a spot's end |
| 5 | Pass It On | When your glow ends, it hops to the most hurt friend within 8 blocks | A thick ribbon jumps over and lands on them | A spot that moves to a friend |
| 5 | Pocket Ember | Leaves one ember for 20 s; whoever picks it up heals 15 | A fat glowing ember on the ground | A thing to pick up |
| 7 | Pop | A ward that is used up pushes enemies 2 blocks, radius 2.5 | The scarf puffs up and bursts | A push when a ward breaks |
| 7 | Keep Warm | What is left of the ward at the end heals its wearer | The scarf soaks into the chest | A heal when a ward ends |
| 9 | Giggle Smoke | Enemies wander instead of attacking, for 2 s | Loops of smoke, squiggly tracks | A wander state for creatures |
| 9 | Pea Soup | Enemies inside cannot throw | Thick green fog; shots drop with a plop | A no-shots state in a spot |
| 10 | **Good Morning** (Rekindle) | The radius grows from 4 to 7, and a small sun follows friends for 5 s and heals 4 a second | A small sun climbs out of the lantern, and it is day inside the circle | A heal that follows friends |

## For the animators

- **The hit moments stay** as built: 330 ms for Ember Wave and Drowsy Smoke, 446 ms for the rest.
- **The lantern is late.** The hand leads, the chain follows, and the lantern arrives 2 to 3 frames after. When the hand stops, the lantern swings on once.
- **Ring of Embers** makes one full turn overhead. The other hand points at the spot from the first frame, so friends know where to go.
- **Warm Glow** is slow in and slow out: a real hug. The light on the face grows as the arms close.
- **Ember Shield** is one spin on one toe. The arms open at the hit and stay open for 200 ms.
- **Rekindle** is the only skill where the hands let go. Put the lantern down softly: no bounce, no clank.

## Open questions

1. The lantern in the game is a closed brass box, so its embers cannot be seen (`censerGrid` in `cmd/internal/figure/starter.go`). The boards add glowing windows. May we cut them into the model?
2. Its chain is stiff. A chain of two or three joints would sell every swing, and would let it lie down when the lantern is set on the ground.
3. Pea Soup is a pale green. Is that allowed here, or does green belong to the Herb Satchel?
4. Does Giggle Smoke work on bosses? We suggest half the time, or none.
