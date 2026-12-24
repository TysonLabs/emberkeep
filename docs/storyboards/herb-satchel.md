# Herb Satchel

**Built (#468)**, with these names and numbers, all eight Twists and the mastery: [Weapon skills](../skills.md), "Herb Satchel". Not built: the four seasons
(the bag has its spring herbs and the bow tie all year), and a mark on an enemy that carries the smell or on a friend who carries a cup.

From the Gardener, who could not bear to pull up one very polite weed. It lives in the bag now. It wears a bow tie, waves at enemies and
says sorry for everything. This is the kindest weapon in the game: a teapot, a sip, a hug and a flower with room for everyone. It should
feel unhurried and a little fussy. Vine green is the accent. Steam and petals are cream. Mending is always sky blue with a plus.

![The weapon, the four seasons, how it grows, silhouettes](art/herb-satchel.webp)
![Tea Time, Quick Sip and Stinky Cloud](art/herb-satchel-skills-1.webp)
![Vine Hug, Big Bloom and the mastery](art/herb-satchel-skills-2.webp)
![Twists](art/herb-satchel-twists.webp)

## The four seasons

The herbs in the bag follow the season above ground. This is looks only: the skills and numbers never change.

| Season | Herbs | The weed wears |
|---|---|---|
| Spring | Pale blossom, new leaves | A bow tie |
| Summer | Lavender, deep green | A straw hat |
| Autumn | Brown leaves, seed heads | A scarf |
| Winter | Pine, snowberries | A woolly hat |

## Skills

Basic: **Seed Toss**. Three seeds in a fan off the trowel, 10 blocks, harm 3 each. New code: none (`count`, `spread_deg`).

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Tea Time** | "Put the teapot down. Friends near it get better!" | Circle of 3, up to 10 away, 6 s | Mends 4 every half second (48) | none | 14 s | none (a spot with `heal`) |
| 2 | **Quick Sip** | "A quick sip, and you feel better bit by bit." | Yourself, 5 s | Mends 4 every half second (40), and you can walk | none | 14 s | `mend` on the user (a spot `at_self` stays behind) |
| 4 | **Stinky Cloud** | "Pooh! A smelly cloud that enemies hate." | Circle of 3.5, up to 12 away, 6 s | Poison | 3 every half second (36) | 12 s | none (a spot with `harm`) |
| 6 | **Vine Hug** | "A very polite weed hugs them so they can't move. So sorry!" | Circle of 2.5, up to 12 away | Holds enemies 2.5 s; bosses walk at half speed | 4 | 14 s | `pin_s` on a spot (today only on a shot) |
| 8 | **Big Bloom** | "A giant flower opens, and its petals make everyone better!" | Cast 0.6 s; circle of 5, up to 10 away, 5 s | Mends 6 every half second (60) | none | 30 s | none (a cast spot with `heal`) |

## Twists and mastery

| Level | Skill | Pick | What changes | What you see |
|---|---|---|---|---|
| 3 | Tea Time | **One for the Road** | The pot fills four cups. Each friend may carry one and drink it later (mends 20) | Cups round the pot, then a friend drinking |
| 3 | Tea Time | **Walking Teapot** | The pot follows you. Its circle is 4.5 | A teapot on two short legs |
| 5 | Quick Sip | **Two Straws** | The most hurt friend within 8 blocks mends too: 3 every half second each | A curl of steam between you |
| 5 | Quick Sip | **Hiccups** | Three hiccups, one a second, push enemies within 3 back 2 blocks. The next sip is ready after 9 s | A bubble, a hop, a ring |
| 7 | Stinky Cloud | **It Clings** | Enemies carry the smell out for 1.5 s and pass it on once | A small cloud on each enemy |
| 7 | Stinky Cloud | **Aaa-choo!** | When it ends, enemies inside sneeze themselves back 3 blocks: harm 12 | A breath in, then a tumble |
| 9 | Vine Hug | **Group Hug** | Pulls enemies within 3.5 to the middle, then holds them: harm 5 | One bunch, tied with a bow |
| 9 | Vine Hug | **After You** | A hedge 6 blocks wide for 5 s. Friends pass the gate, enemies do not | The weed holds the gate open |
| 10 | Big Bloom | **The Whole Garden** | Circle of 7. A fallen friend inside is helped up once | A flower as tall as a house. A petal lifts the friend |

`TestHerbSatchelTwistsAreBalanced` holds the two picks of each pair within 10% of each other (#475). Two Straws is the better with a friend, and
Hiccups alone.

## For the animators

- Rummage first: the hand goes into the bag to the elbow for 200 to 300 ms. The eyes follow it.
- The weed is always half a beat late. It looks, then waves, then ducks when the keeper bends.
- The bag hangs straight down from the hip and swings. It never tilts with the back.
- Vine Hug is a real bow, straight legs and a low hat. The vines rise while the head goes down.
- Quick Sip: the head goes right back, and the little finger stays out.
- Stinky Cloud: pinch the nose, lean away and hold the jar out at arm's length. That is the whole joke.
- Big Bloom: the keeper goes up on the toes at the same speed as the stem. The flower opens in 150 ms, with a small bounce.

## Open questions

- Can a friend hold a cup and a potion at once, or does the cup take the potion's place?
- The hedge of "After You" is a wall for enemies only. Does it need the same care for path-finding as the Stone Wand's Little Wall?
- Does the weed keep its season's hat in a dungeon, where the climate is the elemental's?
