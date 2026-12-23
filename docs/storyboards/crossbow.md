# Crossbow

**Concept, not built.** Names, numbers, poses, Twists and the mastery are proposals.

The Quartermaster lost one boot and would not waste the other, so the stock of this crossbow is a boot and its string is the lace. The rest
was a crate. It is slow, heavy and proud of it: crank, click, THUNK. Every shot shoves the keeper back as hard as it shoves the enemy. The
mark of the weapon is a toothed wheel, and its shots leave a thick bar with ratchet teeth along the top.

![The weapon, how it grows, and six silhouettes](art/crossbow.webp)
![Skewer, Pin Down and The Other Boot](art/crossbow-skills-1.webp)
![Big Wind-Up, Everything at Once and the mastery](art/crossbow-skills-2.webp)
![The Twists](art/crossbow-twists.webp)

## Skills

The basic attack, *Heavy Bolt*, is one shot 1 block wide that flies 24 blocks: harm 14, with 1.1 s of cranking between shots.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Skewer** | "One big bolt goes through the whole line!" | Shot 1.5 wide, flies 32 | Goes through every enemy in the line | 30 each | 8 s | None (`pierce`) |
| 2 | **Pin Down** (survival) | "Pin its shadow to the floor and it can't come after you!" | Shot 1 wide, flies 20 | The enemy cannot walk for 3 s. A boss walks at half speed | 8 | 10 s | None (`pin_s`) |
| 4 | **The Other Boot** | "Fire a giant boot and kick it far away!" | Shot 2.5 wide, flies 14 | Pushes the enemy 4 blocks | 22 | 9 s | `knock_blocks` on a shot |
| 6 | **Big Wind-Up** | "Hold it for three clicks, then let go!" | Shot 2 wide, flies 24 | One click each 0.6 s, up to three. You may walk slowly while you wind | 14, 28 or 48 | 12 s | The Bow's draw, on a skill and in three steps |
| 8 | **Everything at Once** | "Fire the whole cupboard!" | Sector 10 blocks, 60°, for 2 s | Eleven things rain down: spoons, buckets, cushions, one boot | 5 a thing | 18 s | New: a sector that hits over time |

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Washing Line** | A lace follows the bolt, then snaps tight. Enemies on it hang there for 1.5 s | Enemies pegged out to dry |
| 3 | **Back in Stock** | The bolt waits where it lands. Pick it up and *Skewer* is ready at once | A shining bolt standing in the ground |
| 5 | **Tent Pegs** | The bolt splits and pins up to three enemies, for 1.5 s | Three small pegged squares |
| 5 | **Lost Property** | A crate drops on the pinned enemy. It cannot throw while it is inside | A crate with two eyes in it |
| 7 | **Hop, Hop, Hop** | The boot does not push. It hops three times, on whoever is nearest | Three stomps in a row |
| 7 | **Hitch a Ride** | You ride the boot and land 8 blocks further on | A keeper sitting on a flying boot |
| 9 | **Jack-in-the-Box** | It fires a crate that waits up to 10 s. It pops when an enemy comes within 2.5 blocks | A boot on a spring |
| 9 | **All Hands** | Each friend beside you adds a click, up to five | Friends at the crank, then a very wide bolt |
| 10 | Mastery: **The Lost Boot** (Everything at Once) | Ends with two giant boots, a circle of radius 4 | Both boots, together at last, laces tied in a bow |

## For the animators

- The weight is in the wait. The crank is slow and even; the shot is one frame.
- Each click of *Big Wind-Up* sinks the keeper a little lower. Sound, light and knees step together, so it can be read with the sound off.
- The recoil is the joke. After every shot the feet slide, the hat lags, and the keeper looks at the crossbow for a moment.
- *Pin Down* aims at the shadow. The eyes go to the ground, never to the enemy.
- In *The Other Boot* the keeper's own leg kicks at the same time. It is an accident, every time.
- The things of *Everything at Once* fall at different speeds: spoons fast, buckets heavy, cushions late and soft.

## Open questions

- A push of 4 blocks is the most the data allows today. Is that far enough for the boot to be funny?
- The crates are pictures in a fight, never blocks on the shared land. May a friend stand on one?
