# Warding Bell

Concept, not built. Names, sizes, harm, wards and waits are starting points to tune.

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
| 1 | **Big Bell** | "Ring it high! Then hear it again!" | Circle round you, radius 5 | Friends get a ward of 18 for 6 s. The echo 1 s later adds 10 | 0 | 13 s | An echo that adds to a ward (`ward` keeps the larger today) |
| 2 | **My Own Bell** (survival) | "Hide under your very own bell!" | On you, radius 1.8 | A ward of 30 for 5 s | 0 | 12 s | None (`at_self`, `ward`); a friend within 1.8 blocks shares it |
| 4 | **Ring Back** | "No, thank you! Send it back!" | Sector 120°, radius 5, for 1.5 s | Thrown shots turn round and fly back | 12 a shot | 10 s | Turning enemy shots |
| 6 | **Lullaby** | "Shhh. Tiptoe. Night night." | Circle, radius 2.5, within 12 blocks | Enemies slow for 1.5 s, sit, then sleep for 5 s. Any hit or touch wakes them | 0 | 16 s | Sleep: a pin that also stops attacks and ends on a touch. A boss is only slowed |
| 8 | **Evening Song** | "One, two, three. Chins up!" | Three rings round you, radius 3, 5 and 8, half a second apart | Wards of 10, 15 and 40 for 8 s. The largest counts. Fallen friends are warded too | 0 | 40 s | Three spots in a row; a ward on a fallen friend |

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

## For the animators

- The bell is late. The wrist stops and the bell swings on, then the clapper: ring at the end of the swing, not at the start.
- The echo is softer, a little bigger and slower. Keep the same gap each time, about a third of a second in Ding, so children learn to wait for it.
- *Big Bell* starts between the knees and ends on straight arms, with the whole body behind it.
- *Lullaby* is slow and careful: one long tiptoe, the bell held out as if it were asleep too. No sharp keys at all.
- Sleepers fold down over half a second and then breathe slowly. Nightcap, pillow, z's: cosy, never knocked out. Waking up is a startled hop, not pain.
- *Evening Song* opens the chest a little more on each of the three rings.

## Open questions

- A ward keeps the larger of two amounts today. Should an echo add to it, or should the second ring only make it last longer?
- Should *Evening Song* help a fallen friend up? As drawn it only wards them (Rekindle does the helping up), so somebody can reach them safely.
- *Off to Bed* moves enemies. They must not walk off a drop or out of their area.
- Nightcaps on large or odd-shaped creatures need a place to sit on each head. Bosses wear none.
