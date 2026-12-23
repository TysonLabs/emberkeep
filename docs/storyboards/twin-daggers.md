# Twin Daggers

**Concept, not built.** Names, numbers, poses, Twists and the mastery are proposals.

One dagger comes from a burglar who has retired: its blade is cut like a key and its guard is a mask. The other comes from a ghost who is
too shy to say hello: its guard hides its eyes. Together they are small, quick and polite. The feet never stop, every cut comes in twos,
and something soft violet is always half a second behind you. The mark of the weapon is a small gold cross with a violet edge.

![The weapon, how it grows, and six silhouettes](art/twin-daggers.webp)
![Behind You, Slip Away and Little Boo](art/twin-daggers-skills-1.webp)
![Button Toss, Burglar's Dance and the mastery](art/twin-daggers-skills-2.webp)
![The Twists](art/twin-daggers-twists.webp)

## Skills

The basic attack, *Quick Cuts*, is two small crossing cuts: a sector 3 blocks long and 90° wide, harm 6 and 6.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | New code |
|---|---|---|---|---|---|---|---|
| 1 | **Behind You** | "Run right through and tap it on the back!" | Strip 6 × 2 | You dash along the strip and end behind the enemy | 24 | 6 s | None if the dash (`move`) may pass through a creature: check. Turning round at the end is the clip |
| 2 | **Slip Away** (survival) | "Slip out of your coat and let them hit that!" | Self, slides 4 blocks back | The blow you slipped, and any blow aimed at that spot, lands on an empty coat for 3 s | 0 | 10 s | `move` back exists. New: a stand-in that takes blows |
| 4 | **Little Boo** | "Your shy friend copies every cut you make!" | Self, 5 s | Each hit of yours lands again 0.4 s later | Half of each hit | 14 s | New: a delayed copy of a hit |
| 6 | **Button Toss** | "Throw down your buttons and watch them slip!" | Circle, radius 3, up to 8 blocks away, 5 s | Each enemy that steps in slips once and sits for 1 s | 6 | 12 s | Spot with `slow` exists. New: a slip, once for each enemy |
| 8 | **Burglar's Dance** | "Hop from one to the next, then take a bow!" | Up to 4 enemies within 8 blocks | You hop between them and tap each one | 14 each | 18 s | New: a move from target to target |

Slip Away does not make enemies attack its user or the coat. A blow already on its way lands on the coat; after that, enemies choose
their targets as they always do. Only the Sword & Shield calls enemies to it.

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Calling Card** | The tap leaves a mark for 4 s. The next friend to hit that enemy sets it off for extra harm | A cross floats over its head, then pops very large |
| 3 | **One More Thing** | Press again within 2 s to run back through and tap again | Two crosses, one on each side |
| 5 | **Moth Coat** | The coat bursts when it is hit. Enemies within 2.5 blocks cannot aim for 2 s | A cloud of violet and gold moths |
| 5 | **Forgot My Hat** | Press again within 3 s and you are back where the coat stands | A violet arc, and the coat fills with you |
| 7 | **Boo!** | Before it goes, Little Boo startles enemies within 3 blocks. They run for 2 s | The smallest ghost, for one second, twice as big |
| 7 | **Hold My Hand** | Little Boo goes to the friend you point at and copies their hits | A big friend with a tiny echo |
| 9 | **Needle and Thread** | A thread pulls the enemies on the buttons together and holds them for 2 s | A gold zigzag, then a tight bundle |
| 9 | **Lucky Button** | Four buttons are gold. A friend who picks one up runs faster for 3 s | Four large gold buttons standing on edge |
| 10 | Mastery: **The Whole Gang** (Burglar's Dance) | The four copies stay, and all four taps land once more together | Four violet burglars leap at once, then everybody bows |

## For the animators

- Quick means a short wind-up, not a blurry one. Hold the crouch of *Behind You* for two frames, then go.
- The keeper lands before the tap. Skid, look back, tap: three beats that a child can count.
- *Slip Away* bends from the knees. The hat stays on, the heels leave two pale lines.
- Little Boo is always late, by the same 0.4 s, and always a little too proud. Eyes covered first, then a peep, then the cut.
- After-images are one flat violet shape each and fade from the feet up. Never more than four at once.
- The bow in *Burglar's Dance* can be left at once by moving. It must never cost a player a hit.

## Open questions

- May a dash pass through a creature, and what of a boss? The suggestion: through any creature, round a boss.
- Does Little Boo copy skills too, or only the basic attack? The suggestion: only *Quick Cuts* and *Behind You*.
