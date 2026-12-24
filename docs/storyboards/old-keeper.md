# The Old Keeper: the party ultimate

Built in 2.3 (#485), but for the sounds and voices. How it works is in
[Weapon skills](../skills.md), "The Old Keeper"; how it looks is in
[User interface standards](../ui.md), "The party's lantern". Where the build
differs from this page, those two are right.

Playing well together fills one lantern. When it is full, everyone holds one key, and the party builds the Old Keeper out of warm light. He is always the same person: the one who helps the keepers restore the ember and order (Tyson, 23 December 2026). He is 24 blocks tall. He is a kind old keeper with a hat, a beard and a lamp on a crook. He does one great thing, kneels, nods and goes home. A small child should gasp, then wave.

![The lantern, the key, the four parts and the giant](art/old-keeper-1.webp)

![What each part does, the great move and the goodbye](art/old-keeper-2.webp)

## How the lantern fills

One lantern for the whole party, always on screen. It has four glass panes, and each pane lights with a chime. It never drains during a run.

| What you do | Fills | Why |
|---|---|---|
| Help a friend up | 12% | Kindness is worth the most |
| Mix two skills (yours and a friend's) | 6% | It asks you to look at each other |
| Dodge just in time | 4% | It rewards watching the enemy |
| Land hits or mend friends | up to 1% a second for the party | A child who only does this still fills it |

- Each keeper fills at most 5% every 10 seconds, except by helping up. So one expert cannot do it all.
- Helping the same friend up counts once a minute. Falling over on purpose is no use.
- A party fills it in about 90 seconds of a fight. The share for hits and mending is larger for one keeper, so a solo player fills it in about the same time.

## Holding the key

1. Any keeper may start. They hold the key for 1 second, and a key of light lifts from their hands.
2. The others have 8 seconds to join. Each empty place glows on the ground and says "Come in!".
3. He comes when everyone holds, or when the 8 seconds end. **He always comes.**
4. A keeper who was late may still hold the key at any time while he is here. Their part flies in then, with the same cheer.
5. Holding costs nothing. You can walk, and a hit does not stop it.

## What each family builds

| Family | Part | Alone: its own move | Shape and size | Effect |
|---|---|---|---|---|
| Melee | The shield arm | *Bang!* The shield comes down like a door | Strip across you, 8 wide × 4 deep | Harm 200, pushes 3 blocks, then a wall for 4 s |
| Ranged | The bow arm | *Twang!* One arrow as long as a boat | Strip 24 × 3 | Harm 200 to every enemy in the line |
| Magic | The burning heart | *Thump-thump!* Two rings of gold fire | Circle round you, radius 6 | Harm 100 twice, pushes 2 blocks each time |
| Support | The lantern | It hangs over you and shines | Circle round you, radius 6, sky and dashed | Mends 15 every 0.5 s for 6 s and stands the fallen up; enemies in it walk at half speed |

Every harmful shape shows in gold for 1.2 seconds before it lands. Bosses are not pushed.

## One to four keepers

| Keepers | What comes |
|---|---|
| 1 | Your one part does its own move |
| 2 or 3 | The whole giant. The parts nobody brought are faint, like glass. The great move harms 200 for each builder |
| 4 | All of him, solid and bright: harm 800, about a tenth of the first end boss's health for four |
| Two of one family | Their part comes bigger and brighter. The missing part is faint. Nobody is asked to change weapon |

**Goodnight, Garden**, the great move: he sets down his shield before the party (nothing gets through for 6 s). The lantern shines on a gold circle, radius 8, for 1.5 s. The heart's fire becomes an arrow, and he lets go. The boss then glows for 5 s and takes double harm, using the weak moment the game already has. Behind the shield the lantern mends everyone. The name changes with the place: Goodnight, Cellar; Goodnight, Glasshouse.

## Fair for small kids

- **No blame.** The game never says who was late, who missed, or who filled least. There is no count per player.
- A keeper who is down is part of it: their place lights by itself, and he stands them up as he arrives.
- A lost connection counts as "yes".
- Nothing is wasted. If the boss is beaten first, he comes to the feast banner and nods.
- Never frightening: he comes up from the ground slowly, feet and hands first. He never roars. His eyes find the smallest keeper.

## New code it needs

A lantern for the party on the server; a "hold together" step with a time limit; a large see-through figure drawn cube by cube; a wall that stops enemies for a few seconds. Strips, circles, mending, slow, push, helping up and the weak moment exist (`docs/skills.md`).

## For the animators

- He is slow. No part of him moves faster than a big ship, except the arrow.
- Order of arrival: shield arm, bow arm, heart and body, lantern and face. 0.6 s each. The face is last: it is the reward.
- Before he stands, look up. The camera tips 15 degrees by itself and pulls back 6 blocks. With Reduced motion it does not move.
- His feet never land where a keeper stands. He looks before he kneels.
- The goodbye lasts 4 s and never stops play. He comes apart from the top down, and one mote lands on each hat.
- Voice: a hum, two octaves down. The lullaby's first three notes.

## Open questions

- How the quests (#460) introduce him, and where he is between fights. He is one person, not one of the household taking turns.
- May he come outside dungeons and the Keep? Proposed: no, so he stays special.
- Harm 200 for each builder is a first guess. The boss balance test must set it.
