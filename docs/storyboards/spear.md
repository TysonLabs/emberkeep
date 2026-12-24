# Spear

**Concept, not built.** Names, numbers, Twists and the mastery are proposals.

A gate guardian put its own small stone face on this spear. It has never lost a staring contest. The face looks at you all day. Then,
just before a strike, it blinks, and that blink is the glint that warns of the hit. The spear is about straight lines and patience:
stand still like a gate, then be somewhere else. It is also a long stick, so it makes a good windmill and a good ladder. The stone is
pale, the lines are cream and gold, and nothing on it is orange.

![The weapon, the stare, how it grows, silhouettes](art/spear.webp)
![Straight Through, Vault Back and Hold the Line](art/spear-skills-1.webp)
![Pinwheel, Sky Drop and the mastery](art/spear-skills-2.webp)
![Twists](art/spear-twists.webp)

## Skills

Basic: **Jab**. Three quick jabs. The first two are strips of 4.5 × 1, harm 9 each. The third goes far: 6 × 1, harm 14. New code:
none, three new clips.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Straight Through** | "Run the spear through the whole line!" | Strip 8 × 1.5, and you go along it | Everyone on the line pops up (looks only) | 26 | 6 s | none (`move` forward, one new clip) |
| 2 | **Vault Back** | "Plant it and hop away!" | You, 6 blocks back | You go over anything knee-high | none | 8 s | `move` back exists; going over low things is new |
| 4 | **Hold the Line** | "Nobody gets past the gate!" | Strip 7 wide and 1.5 deep, across your front | A fence stands 5 s and pushes enemies back 2 blocks | 6 | 14 s | a strip laid sideways that stays and pushes |
| 6 | **Pinwheel** | "Twirl it, and nothing gets through!" | Sector 3 × 140°, held up to 2.5 s | Bats enemy shots away | 5 every 0.5 s | 12 s | a held skill; a sector that ticks; turning shots away |
| 8 | **Sky Drop** | "Up like a bird, down like a post!" | Circle of 3, up to 10 blocks away | You leap there | 36 | 15 s | a leap to an aimed spot that hits as you land |

## Twists and mastery

| Level | Skill | Pick | What changes | What you see |
|---|---|---|---|---|
| 3 | Straight Through | **Staring Contest** | The first enemy hit stands still for 2 s | Two beams from eye to eye; then it falls flat on its back |
| 3 | Straight Through | **There and Back** | Press again to lunge home | A second line, back through all of them |
| 5 | Vault Back | **Perch** | Stand on top of the spear for 2 s, then hop off any way | One foot on the end, one hand up to look round |
| 5 | Vault Back | **Slingshot** | The bent shaft throws you back at them | The spear bends like a bow, then boots first |
| 7 | Hold the Line | **Ring Fence** | The fence is a ring, with room for friends | Light spears all the way round you |
| 7 | Hold the Line | **Walking Fence** | The fence walks forward and pushes | It pulls up its feet and tidies everyone away |
| 9 | Pinwheel | **Propeller** | Twirl it overhead and float for 2 s | You drift over heads and gaps |
| 9 | Pinwheel | **Big Breeze** | A wind down a strip of 8 × 3 pushes light enemies | Cream streams of air; heavy ones only lean |
| 10 | Straight Through | **First One to Blink** (mastery) | Strip 14 × 3. Enemies on it stand still for 1 s first | A giant guardian face stares, then blinks, then the line |

New code for these: a hold for creatures hit by a melee blow (`pin_s` is for shots only today), a second press, standing on the spear,
a fence that is a ring or that moves, floating, and a `move` longer than 10 blocks (the limit today).

## For the animators

- The blink is the signal. The eyes shut on the last 60 ms of the wind-up, with one cream star beside them. Never blink for nothing.
- Straight Through: 280 ms of stillness, then 80 ms to the hit. The stillness makes it fast. Nothing but the eyes may move.
- Keep the shaft on one line from the back hand to the point. In a jab the back hand pushes and the front hand only guides.
- Vault Back must feel instant: 160 ms to plant, and the feet are off the ground at 260 ms.
- Pinwheel's wheel is made of light. The hands stay in the middle of the shaft and the body stays calm behind it.
- Land heavy, leave light. After Sky Drop the spear is stuck: two tugs and a pop. The player can walk away before it ends.

## Open questions

- `docs/skills.md` says no skill holds the keeper still for more than 300 ms. The mastery's stare lasts 1 s.
  **Decided:** it may, and the keeper can walk while the light winds up (Tyson, 23 December 2026).
- Should a batted shot only fly off, or hurt an enemy it meets? The boards show it flying off.
- Can Propeller cross any gap, or only gaps up to a set width? The Delves need an answer before it is built.
