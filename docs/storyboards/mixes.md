# Mixes

**Partly built.** The ten mixes of the four starter weapons and the straw keepers are built (#484, "Mixes" in [Weapon skills](../skills.md#mixes-484)). Those with a weapon of 2.4 are proposed, and their numbers are starting points.

Put your skill through a friend's skill and something new happens. An arrow through fire comes out gold. A shield banged in smoke
blows a smoke ring. There is no element chart to learn: each mix is made by hand, has a name, and is a small joke you can say in one
breath. The feeling is two children finding out what happens if you do *this* to *that*.

![Three mixes](art/mixes-1.webp)
![Three more](art/mixes-2.webp)
![Mixes for the new weapons](art/mixes-3.webp)
![How the Codex hints](art/codex-hints.webp)

## Rules we recommend

1. **A mix changes the shape, not the power.** It moves, rolls or throws what is left of the first skill, plus at most a quarter more
   harm. A group that never mixes is never behind.
2. **One mix for each cast.** A spot can mix once, and most mixes use it up. So waits are the only limit on spam. Golden Arrow is the
   exception: every arrow may catch fire, but its small burn does not stack.
3. **Using up a friend's skill never robs them.** What was left in it is always given at once, and both keepers get the credit.
4. **One spot never both harms and heals** (rule 9 of [skills.md](../skills.md)). In Special Delivery and Room Service the thing that carries
   the mend turns sky blue and harms no one. An arrow turns only if a hurt friend is ahead of it; the others stay gold.
5. **Clear at a glance.** First skill, then *one* big new shape. While the mix plays, the first skill's own picture goes away.
   At most two mixes play at full size at once; more play small.
6. **Nobody needs a mix.** No door, boss or quest asks for one. The name banner shows only the first time you find it.
7. **No timing test.** The first skill lies there for its whole time. If the shapes touch, it works.

## A party of one

You hold one weapon in a fight, so mixes 15 to 18 use two skills of the *same* weapon: one for each starter weapon. For the rest,
we recommend a straw keeper in the training grounds who casts any first skill you ask for. Then one child can fill the whole page alone.

## The mixes

"Alone" says how a solo player finds it: **yes** in any fight, **straw** with the straw keeper. New code is named below the table.

| # | Mix | First skill + second skill | What happens | Hint in the Codex | Alone | New code |
|---|---|---|---|---|---|---|
| 1 | Golden Arrow | Burning Ground + any arrow | The arrow leaves a gold trail and a small burn (2 harm, 3 times) | "I am an arrow. I flew through something hot. What colour am I now?" | straw | touch |
| 2 | Smoke Ring | Drowsy Smoke + Shield Bang | The smoke rolls out as a ring to 7 blocks; each enemy it passes is drowsy for 3 s | "Shh. The cloud is having a nap. What loud thing would make it jump?" | straw | touch, moving ring |
| 3 | Fire Whirl | Burning Ground + Spin Slash | A tall whirl, radius 4.5; enemies get the fire that was left and are tossed 2 blocks | "Stir the fire. Stir it with yourself!" | straw | touch, use up |
| 4 | Rolling Fire | Flame Line + Shield Slam | The line curls up and rolls 6 blocks past its end | "A line of fire is sleeping. Give it a good shove." | straw | touch, moving strip |
| 5 | Pop Goes the Cloud | Drowsy Smoke + Fireball | Every puff pops in a circle of 3.5; the smoke is used up | "What do you get if you cook a cloud?" | straw | touch, use up |
| 6 | Special Delivery | Ring of Embers + Triple Shot | An arrow with a hurt friend ahead turns blue and mends them for 12 | "My arrow is a postman. It carries something warm." | straw | touch, mending shot |
| 7 | The Long Slide | Frost Path + Shield Charge | The charge goes 16 blocks, not 8 | "Run on the ice behind your shield. Can you stop?" | straw | touch |
| 8 | Bowling | Up You Go + Big Chop | The pillar falls and rolls 8 blocks | "Chop down a tower. Which way does it roll?" | straw | touch, moving strip |
| 9 | The Giant Snowball | Frost Path + Giant Marble | The marble doubles in size and carries small enemies along | "Roll something round where it is cold." | straw | touch, moving strip |
| 10 | The Ghost Parade | March! + Little Boo | Four ghosts march behind the drum and copy your next cuts between them | "One shy ghost. One loud drum. Who else comes?" | straw | touch |
| 11 | Ding-a-Zap | Big Bell + Spark | The spark runs once round the bell's ring | "Lightning loves metal. What if the metal is singing?" | straw | touch, moving ring |
| 12 | The Garden Fence | Hold the Line + Vine Hug | The spears flower; whoever bumps them is held for 2 s | "Plant some spears. Now, who does the garden?" | straw | touch |
| 13 | Room Service | Tea Time + Kitchen Storm | Each lid carries one cup to one friend; those lids harm no one | "Somebody left the lids by the teapot." | straw | touch, mending shot |
| 14 | Rocket Boot | Burning Ground + The Other Boot | The boot flies twice as far and kicks up, not back | "A boot, a fire, and three, two, one…" | straw | touch |
| 15 | Flock of Arrows | Rain of Arrows + Piercing Arrow | The falling arrows turn and follow the big one down its line | "The rain saw a big arrow go by. It wanted to come too." | yes | touch, use up |
| 16 | Puddle Jump | Burning Ground + Fire Ring | Jump in: the fire splashes out to 5 blocks | "What do you do with a puddle? Even a hot one?" | yes | touch, use up |
| 17 | Warm Blanket | Warm Glow + Ember Shield | Wards given in the glow do not run out until you leave it | "Wrap up warm, then stay by the fire." | yes | touch |
| 18 | One-Keeper Band | Shield Bang + Shield Charge in 2 s | The bang rides ahead of the shield; the charge is half as wide again | "Bang it, then run with it. Louder!" | yes | touch |
| 19 | Little Thundercloud | Smoke Pot + Weather Vane | The smoke turns to a small cloud that follows one enemy about | "Smoke goes up. What comes down?" | straw | touch |
| 20 | Tucked In | Lullaby + Vine Hug | The vine tucks a leaf blanket round the sleeper; the first touch does not wake it | "It is asleep. Would the polite weed fetch a blanket?" | straw | touch |

**The code parts**, checked against "New primitives" in skills.md; none is there today:

- **touch**: a file of mixes (first skill, second skill, result) and a check on the server when a shot flies, or when a circle, strip or
  spot lands: does it touch a live spot of the first skill? A `Spot` must say which skill made it, as `Shot.Skill` does. Mixes with no live spot
  (10, 18, 20) need a state on the keeper or enemy instead.
- **use up**: end a spot early and give what was left through the circle code (`around`, `burst`).
- **moving ring / moving strip**: a shape that travels and hits each enemy once. War Drum and Sling skills want this too.
- **mending shot**: a shot that hits friends. Today a shot only looks for enemies.

## The Codex

- An unfound mix shows two black shapes, a plus, ??? and a riddle. When you have seen one of the two skills, that half turns to colour.
- A found one shows the picture, name, how to do it, and who in this world found it first.
- The page shows every tile from the start: "Found 3 of 20". A mix with a weapon not in the game yet has no tile.
- "Read it to me" speaks the riddle, for players who cannot read yet. If you are stuck, Pip acts out half of it at the hearth.
- **Decided:** a locked mix or Echo shows shapes and a riddle (Tyson, 23 December 2026). Today a locked entry never shows its picture. It needs a `locked_art` field, an unlock type
  `find_mix`, and finds saved on the server (today they last one game).

## For the animators

- Beat of the mix: first skill dims for 80 ms, one bright frame where they meet, then the new shape at full size within 200 ms.
- The new shape starts at the *touch*, not at the keeper, so the eye never has to jump.
- Popcorn goes in three bursts, not one: pop, pop-pop, pop-pop-pop.
- Rolling things start slow. The pillar and the snowball hang for 150 ms before they go.
- Fire Whirl climbs from the boots up; the enemies leave at the top.

## Our advice

Ship 1, 5 and 16 first: they need only *touch* and *use up*. Then 3 and 15. Then 2, 4 and 6, with the moving shapes and the mending shot.

## Open questions

- Should the bar glint when your skill would mix right now? We say yes, but only for mixes you have already found.
- Straw keeper or not? **Built (#484).** Without it, a solo player can find 4 of the 10 starter mixes.
- What Pip looks like: the hearth picture uses a stand-in.
