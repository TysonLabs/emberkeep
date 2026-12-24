# War Drum

**Built** (#469): the six skills, the eight Twists and the mastery. The numbers below are those of `data/weapons/war_drum.json`. The mix
[The Ghost Parade](mixes.md) waits for the Twin Daggers. [What changed](#what-changed) from the first plan is at the end.

From the Captain, who was told to drum until told to stop. The order to stop came years ago. It is tucked under the cords of the drum,
still sealed. The drum is square, because a round one kept rolling away. So every beat goes out as a square ring. It should feel like
leading a parade: big knees, a proud chest, and friends who cannot help marching along. The skin is red-brown leather and never glows.
All light is gold and cream.

![The weapon, the beat, how it grows, silhouettes](art/war-drum.webp)
![March!, Back Off! and Drum Roll](art/war-drum-skills-1.webp)
![Stomp, Grand Parade and the mastery](art/war-drum-skills-2.webp)
![Twists](art/war-drum-twists.webp)

## The beat, with no sound

One round is four beats in two seconds, and it is the same round for every drum: two drummers are always on one beat. Two things show it,
and neither needs sound or colour alone:

1. A thin square on the ground closes in on the keeper's feet. It meets them on the fourth beat, and a second one jumps out.
2. Four studs on the square's corners light one by one.

Press when the square meets the feet, and the Boom is bigger: three thick squares and lit ground. Off the beat it still works. Nothing is
ever lost by missing it. With reduced motion the square goes in by three steps. The server judges the press, by its own clock: from 0.15 s
before the beat to 0.25 s after it, which has a little room for the message's way.

## Skills

Basic: **Boom**. A fan of 70°, 5 blocks long, harm 9. On the beat: 6.5 blocks, harm 16 (`on_beat`).

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | Its part |
|---|---|---|---|---|---|---|---|
| 1 | **March!** | "Drum a marching beat, and everyone near you goes faster!" | Circle of 5 that goes with you, 8 s | Everyone in it, you too, walks 20% faster and hits 15% harder | none | 18 s | `in_step` |
| 2 | **Back Off!** | "One big bang, and everyone has to back off!" | Circle of 4 round you | Pushes 4 blocks | 12 | 12 s | |
| 4 | **Drum Roll** | "Hold it! While you roll, everyone's skills come back sooner." | Circle of 5 round you, held up to 4 s | The waits of everyone in it run 2.5 times as fast | none | 20 s | `hurry` |
| 6 | **Stomp** | "Stomp! The ground jumps, and so do they." | Circle of 4.5 round you | Enemies hop, lose their wind-up and stand still for 0.7 s | 16 | 10 s | |
| 8 | **Grand Parade** | "Call the parade! Little giants march right over them." | Strip 14 × 4 ahead, crossed in 1.3 s | Pushes enemies out to the sides, 2 blocks | 40 | 24 s | |

- **Drum Roll** beats every half second. A beat is a small square clock over each keeper in the circle, and their own game takes it off
  their waits. It does nothing for another Drum Roll, and two drums do not add up: a keeper has one beat each half second at the most.
- A boss is steady: it is not pushed or tossed, keeps its wind-up, and Stomp only slows it.

## Twists and mastery

| Level | Skill | Pick | What changes | What you see | Its part |
|---|---|---|---|---|---|
| 3 | March! | **Lay a Trail** | Footprints stay 10 s where you walked. Whoever stands on them marches, however far behind | A road of gold footprints | `footprints` |
| 3 | March! | **Big Boots** | On each fourth beat a boot stamps on the nearest enemy within 5 blocks, or beside you: harm 3 round 2.5 blocks, and a hop | A giant boot of light comes down | `boot_stamps` |
| 5 | Back Off! | **I Said Back Off!** | It hits a second time one second later, by itself, where you are then | A second, taller square | |
| 5 | Back Off! | **Make Way!** | A strip 8 × 3 ahead: harm 23, and enemies are pushed left and right | Two rows of squares slide apart | |
| 7 | Drum Roll | **Louder, Louder!** | The circle grows from 3 to 8 blocks while you hold, and waits run 3 times as fast | More and wider squares | |
| 7 | Drum Roll | **Everybody Drum** | You hold for 3 s at the most. Then everyone in the circle has a drum of 2 blocks that beats on for 3 s | A drum of light over each head | `small_drums` |
| 9 | Stomp | **Hopscotch** | You hop along three circles of 2, each a stomp: harm 22 | Three squares in a line | |
| 9 | Stomp | **Bouncy Ground** | The circle stays soft for 4 s: enemies bounce three times (harm 1), and a keeper's jump goes 5 blocks high | Small squares go up and down | `soft_ground` |
| 10 | Grand Parade | **The Whole Parade** | Strip 18 × 6, harm 50. Everyone in its way marches for 5 s | The Captain as a giant 8 blocks tall, a band of five, and paper squares in the air | `in_step` |

The parts are in `internal/combat/weapon_war_drum.go`, and what they do is in `internal/server/weapon_war_drum.go`.

## For the animators

- The arm goes up slowly (300 ms) and comes down fast (80 to 100 ms). The body lands with it. The square leaves on that frame.
- The drum hangs from two straps. It swings one frame behind the hips, and must never pass through a raised knee: it rides up on the chest for March! and Stomp.
- March! is one knee up and the free arm back. Grand Parade is both arms up, on the toes. Keep them apart.
- Drum Roll is upright, feet wide, both beaters up in a V between the blurs.
- Stomp starts tall, one leg kicked high and the arms out, and ends very low, with both feet wide. Hold the low pose for 120 ms.
- The giants step on the beat, all with the same foot. They lean back a little and are very pleased with themselves.
- Enemies in the parade's way tumble out sideways and sit up. Nobody is squashed.

## Balance

`TestWarDrumIsAsGoodAsTheCenser` lets three bots fight eight kinds of fight: a drummer, a sword and a fire staff, with all their skills. What
the drum is worth is what the three do and keep more than with nothing in the drummer's hands. It is within 15% of the Ember Censer at levels
1, 5 and 10. `TestWarDrumTwistsAreBalanced` holds each pair of Twists to 10%. After a change of the numbers, print the tables:

    EMBERKEEP_DRUM_TABLE=1 go test ./internal/server -run 'TestWarDrumIsAsGood|TestWarDrumTwistsAre' -v

## What changed

- **March!** made friends hit 15% faster. Every keeper's clips have one speed, so they hit 15% harder instead: as much harm in the same time.
- The drummer has the good of March!, Drum Roll and Everybody Drum too, or they would do nothing for a keeper who plays alone.
- Drum Roll was twice as fast. While you hold it you do not Boom, and at twice as fast that cost a party more than it gave.
- Boom had harm 8 and 12, Back Off! 6 and Big Boots 5. Make Way! and Hopscotch had the harm of their skill, and Hopscotch circles of 1.5.
- The studs light on the square and not on the drum's rim, and the body does not nod with the beat: neither is built.

## Open question

- The closing square is on only while the drum is out. Should there be a setting to hide it?
