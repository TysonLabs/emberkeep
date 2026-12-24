# Spear

**Built** (release 2.4, #469): `data/weapons/spear.json`, with its own parts in `weapon_spear.go` of `internal/combat`,
`internal/server` and `cmd/emberkeep`. See "As built" below for what changed from the board.

A gate guardian put its own small stone face on this spear. It has never lost a staring contest. The face looks at you all day. Then,
just before a strike, it blinks, and that blink is the glint that warns of the hit. The spear is about straight lines and patience:
stand still like a gate, then be somewhere else. It is also a long stick, so it makes a good windmill and a good ladder. The stone is
pale, the lines are cream and gold, and nothing on it is orange.

![The weapon, the stare, how it grows, silhouettes](art/spear.webp)
![Straight Through, Vault Back and Hold the Line](art/spear-skills-1.webp)
![Pinwheel, Sky Drop and the mastery](art/spear-skills-2.webp)
![Twists](art/spear-twists.webp)

## Skills

Basic: **Jab**. Three quick jabs. The first two are strips of 4.5 × 1, harm 11 each. The third goes far: 6 × 1, harm 17.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | Its part in the data |
|---|---|---|---|---|---|---|---|
| 1 | **Straight Through** | "Run the spear through the whole line!" | Strip 8 × 1.5, and you go along it | Everyone on the line pops up (looks only) | 26 | 6 s | `move`, `own.spear_waits` |
| 2 | **Vault Back** | "Plant it and hop away!" | You, 6 blocks back | You go over anything knee-high | none | 8 s | `move` back and up, `own.spear_waits` |
| 4 | **Hold the Line** | "Nobody gets past the gate!" | Strip 7 wide and 1.5 deep, across your front | A fence stands 5 s and pushes enemies back 2 blocks | 6 | 14 s | `raise`, `own.spear_fence` |
| 6 | **Pinwheel** | "Twirl it, and nothing gets through!" | Sector 3 × 140°, held up to 2.5 s | Bats enemy shots away | 5 every 0.5 s | 12 s | `fan` with `held` and `shots` |
| 8 | **Sky Drop** | "Up like a bird, down like a post!" | Circle of 3, up to 10 blocks away | You leap there | 36 | 15 s | `move` to `aim`, `around`, `own.spear_waits` |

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

## As built

The numbers were tuned in simulated fights (`internal/server/weapon_spear_balance_test.go`), at equal level and gear. The spear beats
the practice boss within 15% of the Sword & Shield's time, and the two Twists of a pair are worth the same within 10%.

- **Jab** takes 11, 11 and 17, not 9, 9 and 14: the spear was too far behind the sword.
- **Straight Through**, **Vault Back** and **Sky Drop** stand still first (0.28, 0.16 and 0.25 s) and then go. No key moves the keeper
  in that time.
- **Staring Contest**: the enemy that falls over takes 12 more as it does. A boss is only slowed.
- **There and Back**: press again within 3 s. The way home takes 8, and it leads to where you stood at the first press.
- **Perch**: the point goes in with a thump: 11 for everyone within 3 blocks, who are pushed 1 back. On top nothing reaches you from
  the ground; a thrown shot still can. Hop off any way, and the spear is in your hands again. Until then they are empty.
- **Slingshot**: 0.45 s after you left the ground it throws you 9 blocks forward, boots first, through a strip 2 wide, for 12.
- **Hold the Line** stands 2.5 blocks ahead. Whoever walks into it takes 6 and bounces 2 back, once a second.
- **Ring Fence** is 3.5 blocks out. Enemies inside are put out as it goes up. **Walking Fence** goes 10 blocks at 2 a second and takes 10,
  once from each.
- **Pinwheel** stops every shot that reaches you, from behind as well: a child need not turn round for it. A batted shot only flies off.
- **Propeller** goes 2.8 blocks up, circles 3.4 blocks for 4 a turn, and sinks slowly. What an enemy on foot does goes by under you.
- **Big Breeze** sends a wind with every turn. It takes 3 and pushes 1 block.
- **First One to Blink** takes 40. It works with both picks. The line starts where you have walked to by the time it blinks.
- **Hold the Line** and Herb Satchel's Vine Hug make the mix The Garden Fence. It comes when both weapons are in the game.
- Two clips are new: `spear-perch` and `spear-propeller`.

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
- Should a batted shot only fly off, or hurt an enemy it meets? **Built so:** it only flies off, as the boards show.
- Can Propeller cross any gap, or only gaps up to a set width? **Built so:** you are slower in the air (0.45 of your speed), so a
  whole twirl carries you about 10 blocks and no further. `TestThePropellerFloats` holds it to 12.
