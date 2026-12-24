# Twin Daggers

**Built (#469).** The numbers below are the built ones, from `data/weapons/twin_daggers.json`; the boards keep the first proposals. What
changed is under *What changed when it was built*.

One dagger comes from a burglar who has retired: its blade is cut like a key and its guard is a mask. The other comes from a ghost who is
too shy to say hello: its guard hides its eyes. Together they are small, quick and polite. The feet never stop, every cut comes in twos,
and something soft violet is always half a second behind you. The mark of the weapon is a small gold cross with a violet edge.

![The weapon, how it grows, and six silhouettes](art/twin-daggers.webp)
![Behind You, Slip Away and Little Boo](art/twin-daggers-skills-1.webp)
![Button Toss, Burglar's Dance and the mastery](art/twin-daggers-skills-2.webp)
![The Twists](art/twin-daggers-twists.webp)

## Skills

The basic attack, *Quick Cuts*, is two small crossing cuts: a sector 3 blocks long and 90° wide, harm 6 and 6.

| Level | Skill | Key line | Shape and size | Effect | Harm | Wait | How it is built |
|---|---|---|---|---|---|---|---|
| 1 | **Behind You** | "Run right through and tap it on the back!" | Strip 6 × 2 | You dash along the strip and end behind the enemy | 24 | 6 s | `move`, and the own part `after_images` for the copies |
| 2 | **Slip Away** (survival) | "Slip out of your coat and let them hit that!" | Self, slides 4 blocks back | The blow you slipped, and any blow aimed at that spot, lands on an empty coat for 3 s | 0 | 10 s | `move` back, and the own part `empty_coat`: it takes up to 3 blows |
| 4 | **Little Boo** | "Your shy friend copies every cut you make!" | Self, 6 s | Each cut of *Quick Cuts* and *Behind You* lands again 0.4 s later | Half of each hit | 14 s | Own part `little_boo` |
| 6 | **Button Toss** | "Throw down your buttons and watch them slip!" | Circle, radius 3, up to 8 blocks away, 5 s | Each enemy that steps in slips once and sits for 1 s | 10 | 12 s | A spot with `first_harm` and `stop_s`, and the own part `buttons` for who steps in later |
| 8 | **Burglar's Dance** | "Hop from one to the next, then take a bow!" | Up to 4 enemies within 8 blocks | You hop between them and tap each one | 14 each | 18 s | Own part `burglars_dance`: always four taps, so one enemy alone gets them all |

Slip Away does not make enemies attack its user or the coat. A blow already on its way lands on the coat; after that, enemies choose
their targets as they always do. Only the Sword & Shield calls enemies to it.

## Twists and mastery

| Level | Pick | What changes | What you see |
|---|---|---|---|
| 3 | **Calling Card** | The tap leaves a mark for 4 s. The next friend to hit that enemy sets it off for 16 more harm | A cross floats over its head, then pops very large |
| 3 | **One More Thing** | Press again within 2 s to run back to where you began and tap again (8 harm) | Two crosses, one on each side |
| 5 | **Moth Coat** | The coat bursts when it is hit. Enemies within 2.5 blocks wander for 1.5 s and take 2 harm | A cloud of violet and gold moths |
| 5 | **Forgot My Hat** | Press again within 3 s and you jump back into the coat, which takes the next two blows for you within 3 s | A violet arc, and the coat fills with you |
| 7 | **Boo!** | Before it goes, Little Boo startles enemies within 3 blocks. They take 20 harm and run for 1.2 s | The smallest ghost, for one second, twice as big |
| 7 | **Hold My Hand** | Little Boo goes to the friend you face, up to 16 blocks away, and copies any hit of theirs, at 63% | A big friend with a tiny echo |
| 9 | **Needle and Thread** | A thread pulls the enemies on the buttons together and holds them for 2 s, 0.6 s after they land | A gold zigzag, then a tight bundle |
| 9 | **Lucky Button** | Four buttons are gold. Who picks one up, you or a friend, runs 40% faster for 3 s. The first slip does 12 harm | Four large gold buttons standing on edge |
| 10 | Mastery: **The Whole Gang** (Burglar's Dance) | The four copies stay, and all four taps land once more together | Four violet burglars leap at once, then everybody bows |

## For the animators

- Quick means a short wind-up, not a blurry one. Hold the crouch of *Behind You* for two frames, then go.
- The keeper lands before the tap. Skid, look back, tap: three beats that a child can count.
- *Slip Away* bends from the knees. The hat stays on, the heels leave two pale lines.
- Little Boo is always late, by the same 0.4 s, and always a little too proud. Eyes covered first, then a peep, then the cut.
- After-images are one flat violet shape each and fade from the feet up. Never more than four at once.
- The bow in *Burglar's Dance* can be left at once by moving. It must never cost a player a hit.

## What changed when it was built

- *Button Toss* does 10 harm, not 6, and *Little Boo* stays 6 s, not 5: at the first numbers each was worth less than cutting on.
- *Boo!* hurts a little and the enemies run for a shorter time. With 2 s of running a keeper lost more cuts than friends were spared blows.
- *Forgot My Hat* is worth more than the way back: the coat takes the next two blows.
- *Hold My Hand* needs no aim. It takes the friend nearest to the way you face, within 60° to each side; with nobody there Boo stays with
  you. One key, as every skill.
- *Burglar's Dance* goes to the nearest enemy that has had the fewest taps. A roll ends it, and the taps not yet made do not land.
- Every third button stands on its edge, so that the ground is read in high grass.
- A boss is never pulled, turned or stopped: buttons, needle and *Boo!* only slow it.
- The keeper-hit hook `Hurts` in `internal/server/ownparts.go` is new: a part hears of every hit that took harm. Little Boo copies with it.

`internal/server/weapon_twin_daggers_balance_test.go` holds the daggers within 15% of the Sword & Shield, at the end boss and in the ring,
and the two Twists of each pair within 10% of each other.

## Answers to the open questions

- A dash passes through any creature, a boss too. Only blocks stop it.
- Little Boo copies only *Quick Cuts* and *Behind You* (also its second run). He is too shy to dance.
