# War Drum

**Concept, not built.** Names, numbers, Twists and the mastery are proposals.

From the Captain, who was told to drum until told to stop. The order to stop came years ago. It is tucked under the cords of the drum,
still sealed. The drum is square, because a round one kept rolling away. So every beat goes out as a square ring. It should feel like
leading a parade: big knees, a proud chest, and friends who cannot help marching along. The skin is red-brown leather and never glows.
All light is gold and cream.

![The weapon, the beat, how it grows, silhouettes](art/war-drum.webp)
![March!, Back Off! and Drum Roll](art/war-drum-skills-1.webp)
![Stomp, Grand Parade and the mastery](art/war-drum-skills-2.webp)
![Twists](art/war-drum-twists.webp)

## The beat, with no sound

One round is four beats in two seconds. Three things show it at once, and none needs sound or colour alone:

1. Four studs on the drum's front rim light one by one.
2. A thin square on the ground closes in on the keeper's feet. It meets them on the fourth beat.
3. The body moves: the head nods on each beat and the beater goes up by itself on the third.

Press when the square meets the feet, and the next Boom is bigger. Off the beat it still works. Nothing is ever lost by missing it.

## Skills

Basic: **Boom**. A sector of 70°, 5 blocks long, harm 8. On the beat: 6.5 blocks, harm 12. New code: `on_beat` (a window of about 150 ms
each side, judged by the player's own game and checked by the server).

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **March!** | "Drum a marching beat, and everyone near you goes faster!" | Circle of 5 that goes with you, 8 s | Friends walk 20% and hit 15% faster | none | 18 s | `follow` (a spot that moves with its user), `haste` |
| 2 | **Back Off!** | "One big bang, and everyone has to back off!" | Circle of 4 round you | Pushes 4 blocks | 6 | 12 s | none (`self`, `around`, `knock_blocks`) |
| 4 | **Drum Roll** | "Hold it! While you roll, your friends' skills come back sooner." | Circle of 5 round you, held up to 4 s | Friends' waits run twice as fast | none | 20 s | `hold`, `hurry` (not for other Drum Rolls) |
| 6 | **Stomp** | "Stomp! The ground jumps, and so do they." | Circle of 4.5 round you | Enemies hop and lose their wind-up | 16 | 10 s | `interrupt` (a boss only slows its wind-up) |
| 8 | **Grand Parade** | "Call the parade! Little giants march right over them." | Strip 14 × 4 ahead, crossed in 1.3 s | Pushes enemies out to the sides | 40 | 24 s | a strip whose front moves, `knock` sideways |

## Twists and mastery

| Level | Skill | Pick | What changes | What you see |
|---|---|---|---|---|
| 3 | March! | **Lay a Trail** | The footprints stay 10 s. Friends on them run fast, however far behind | A road of gold footprints |
| 3 | March! | **Big Boots** | On each fourth beat a print stamps beside you: harm 5 and a hop | A giant boot of light comes down |
| 5 | Back Off! | **I Said Back Off!** | A second push one second later, by itself | A second, taller square |
| 5 | Back Off! | **Make Way!** | A strip 8 × 3 ahead: enemies are pushed left and right | Two walls of squares slide apart |
| 7 | Drum Roll | **Louder, Louder!** | The circle grows from 3 to 8 blocks while you hold | More and wider squares |
| 7 | Drum Roll | **Everybody Drum** | When you let go, each friend has a small circle of 2 for 3 s | A drum of light over each friend |
| 9 | Stomp | **Hopscotch** | You hop along three circles of 1.5, each a small stomp | Three squares in a line |
| 9 | Stomp | **Bouncy Ground** | The circle stays soft for 4 s: enemies bounce, friends jump high | Small squares under every bounce |
| 10 | Grand Parade | **The Whole Parade** | Strip 18 × 6. Friends in it get March! for 5 s | The Captain as a giant 8 blocks tall, a full band, and paper squares in the air |

## For the animators

- The arm goes up slowly (300 ms) and comes down fast (80 to 100 ms). The body lands with it. The square leaves on that frame.
- The drum hangs from two straps. It swings one frame behind the hips, and must never pass through a raised knee: it rides up on the chest for March! and Stomp.
- March! is one knee up and the free arm back. Grand Parade is both arms up, on the toes. Keep them apart.
- Drum Roll is upright, feet wide, both beaters up in a V between the blurs.
- Stomp starts tall, one leg kicked high and the arms out, and ends very low, with both feet wide. Hold the low pose for 120 ms.
- The giants step on the beat, all with the same foot. They lean back a little and are very pleased with themselves.
- Enemies in the parade's way tumble out sideways and sit up. Nobody is squashed.

## Open questions

- Is one shared beat for the whole group better than one for each drummer? Two drummers on one beat would look grand.
- Does "waits run twice as fast" need a cap in a group of four with two drums?
- The closing square is on only while the drum is out. Should there be a setting to hide it?
