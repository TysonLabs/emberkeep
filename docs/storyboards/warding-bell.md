# Warding Bell

Built for release 2.4 (#469). The tables below are the first drawing; its numbers in the game are in `data/weapons/warding_bell.json`, and "As built" lists
what differs. Its own rules are in `internal/combat/weapon_warding_bell.go` and `internal/server/weapon_warding_bell.go`, its look in
`cmd/emberkeep/weapon_warding_bell.go` and `data/effects/weapons/warding_bell.json`.

A small bronze hand bell with a very big voice, from the Bell-Ringer. It knows one lullaby. Its clapper wears a knitted sock, because somebody large is
asleep under the mountain. Every ring rings twice: first a smooth ring, then its echo, made of separate beads. The two shapes tell the story with the sound off.
Gold rings bump enemies. Sky-blue dashed rings and bells of light, each with a plus, guard friends.

![The weapon](art/warding-bell.webp)
![Big Bell, My Own Bell, Ring Back](art/warding-bell-skills-1.webp)
![Lullaby, Evening Song, The Whole Spire Sings](art/warding-bell-skills-2.webp)
![Twists](art/warding-bell-twists.webp)

## Skills

Basic attack, *Ding*: "Ding… ding!" A ring flies 14 blocks, width 1.5, harm 5; its echo follows 0.3 s later, harm 3. New code: a shot that repeats itself (`echo`).

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Big Bell** | "Ring it high! It keeps your friends safe, twice!" | Circle round you, radius 5 | Friends get a ward of 18 for 6 s. The echo 1 s later adds 10 | 0 | 13 s | An echo that adds to a ward (`ward` keeps the larger today) |
| 2 | **My Own Bell** (survival) | "Hide under your very own bell!" | On you, radius 1.8 | A ward of 30 for 5 s | 0 | 12 s | None (`at_self`, `ward`); a friend within 1.8 blocks shares it |
| 4 | **Ring Back** | "No, thank you! Send it back!" | Sector 120°, radius 5, for 1.5 s | Thrown shots turn round and fly back | 12 a shot | 10 s | Turning enemy shots |
| 6 | **Lullaby** | "Shhh. It sings enemies to sleep. Night night!" | Circle, radius 2.5, within 12 blocks | Enemies slow for 1.5 s, sit, then sleep for 5 s. Any hit or touch wakes them | 0 | 16 s | Sleep: a pin that also stops attacks and ends on a touch. A boss is only slowed |
| 8 | **Evening Song** | "One, two, three rings! The last one keeps everybody safe." | Three rings round you, radius 3, 5 and 8, half a second apart | Wards of 10, 15 and 40 for 8 s. The largest counts. Fallen friends are warded too | 0 | 40 s | Three spots in a row; a ward on a fallen friend |

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3, Big Bell | **Sing Along** | The echo starts at each friend instead of at you, so it reaches further | Every friend has a small bell of light |
| | **Doorbell** | The big bell stays for 4 s, radius 4. An enemy that walks into it is bounced off | A ring and an echo at the spot it touched. Ding-dong |
| 5, My Own Bell | **Room for Two** | The nearest friend is pulled in and shares the ward | Two keepers squeezed under one bell |
| | **Hop Along** | Three long hops inside the bell. Enemies you land on are flat for a second | A bouncing bell and bead rings where it landed |
| 7, Ring Back | **Finders Keepers** | Caught shots circle you. Your next Ding sends them all | Gold sparks going round you |
| | **Gift Wrap** | Each caught shot becomes a ward of 8 for the nearest friend | A blue present with a cream ribbon |
| 9, Lullaby | **Off to Bed** | Sleepers get up and shuffle to where you point, still asleep | A line of nightcaps walking |
| | **Pass the Yawn** | A sleeper's yawn sends one more enemy nearby to sleep, up to three | A bead ring drifting from one to the next |
| 10, mastery | **The Whole Spire Sings** (Evening Song) | Rings of 4, 8 and 12, and each friend rings the last one on, once | The Spire's giant bell swings overhead |

At level 5 a small echo bell hangs at the side of the bell. At level 10 there are two, and the lip is crowned. The level pictures draw the light at half size.

## As built

The numbers moved so that the bell is worth as much as the Ember Censer at the same level (`TestWardingBellIsBalancedWithTheCenser`: within 15% at levels 1, 5
and 10, and alone against the end boss) and the two Twists of a pair are within 10% of each other. The bell wards before the harm comes; the censer heals after it.

| What | Drawn | Built |
|---|---|---|
| Ding | 5, echo 3 | 8, echo 6. The echo is 3 wide, flies at half the speed and goes through everyone |
| Big Bell | Ward 6 s, wait 13 s | Ward 10 s, wait 11 s. The echo adds 10, never past the two rings together (28) |
| My Own Bell | 5 s | 8 s |
| Ring Back | 12 a shot, wait 10 s | 18 a shot, wait 8 s |
| Lullaby | Sleep 5 s | Sleep 7 s |
| Evening Song | 8 s | 15 s |
| Room for Two | The friend is pulled in | The nearest friend within 8 blocks gets the same ward and a bell of light where they stand. No message moves another keeper's body yet |
| Hop Along | Three long hops | One move of 9 blocks with three landings: harm 10 and a stop of 1 s, radius 1.8 |
| Finders Keepers | No number | Up to 5 shots, 10 harm each |
| Gift Wrap | 8 | 20 for 12 s |
| Off to Bed | No number | 1.6 blocks a second, to a place 10 blocks ahead. Sleepers stop at a drop and at the edge of their area |
| Nightcaps | On each sleeper | Not built: creatures have no place on the head for one. The z's show |

The answers to the open questions: an echo adds to the ward of its own Big Bell only; Evening Song wards a fallen friend and does not help them up.

## For the animators

- The bell is late. The wrist stops and the bell swings on, then the clapper: ring at the end of the swing, not at the start.
- The echo is softer, a little bigger and slower. Keep the same gap each time, about a third of a second in Ding, so children learn to wait for it.
- *Big Bell* starts between the knees and ends on straight arms, with the whole body behind it.
- *Lullaby* is slow and careful: one long tiptoe, the bell held out as if it were asleep too. No sharp keys at all.
- Sleepers fold down over half a second and then breathe slowly. Nightcap, pillow, z's: cosy, never knocked out. Waking up is a startled hop, not pain.
- *Evening Song* opens the chest a little more on each of the three rings.
