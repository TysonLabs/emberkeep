# The effects language

The engine is built (#479): the beats, the ground's answers, growth, friends, the cap on flashes and Reduced motion are data in `data/effects/beats.json`. See "The four beats" in [Clip files](../animation.md). Not built: spikes that stand up on enemy shapes, halves of the halos at night, and the dodge's and the ward's new looks.

Every skill, on every weapon, speaks the same language. First the shape on the ground, then the colour, then what the ground does. A child who knows one weapon can read all sixteen.

![Four beats, the ground's answer, the colour law, growing](art/effects-1.webp)

![Settings, light, shared moves and four friends at once](art/effects-2.webp)

## Four beats

| Beat | How long | What you see | What you never see |
|---|---|---|---|
| Gather | 150 to 500 ms | The body winds up; the gold shape | Big light. It would spoil the hit |
| Release | 60 to 120 ms | One thick trail, pale at the head | More than one trail for one swing |
| Hit | 100 to 200 ms | One flash, one star, the ground jumps | Two stars. The biggest picture is one picture |
| Leave | 1 to 2 s | Cracks, settling cubes, a little dust | Anything that hides the next attack |

## The world answers

| Ground | Cubes | Rise | Extra |
|---|---|---|---|
| Grass | Turf, small and many | Middle | Blades and flower heads |
| Stone | Few, big, square | Low, two hops | Pale sparks |
| Sand | Very many, tiny | Very low and wide | A soft fan of dust |
| Snow | Many, light | High | A white puff, slow flakes |
| Planks | The boards themselves tip up | Low | Splinters |
| Mud | Fat blobs | Middle, slow | A splat that stays |

These are today's debris cubes, 1/16 to 1/4 block. They leave no holes (#459). They never carry gold: ground is ground, light is light.

## The colour law

| Who | Colour | Line | Edge | Mark |
|---|---|---|---|---|
| Friend, harms enemies | Gold and cream | Solid | Smooth | none |
| Friend, mends or wards | Sky | Dashed | Smooth | A plus |
| Enemy | Ember | Double | Spikes | Stripes; the fill grows until it lands |

Line, edge and mark say the same as the colour, so a colour-blind player loses nothing. The game's ground shapes work this way today. New: enemy spikes stand up a little, so they show from a low camera and in tall grass.

## It grows with you

The ground shape never changes with level, because friends have learned it. The look grows: more of the weapon's own shape, then more light.

| Level | Shape | Cubes | Light |
|---|---|---|---|
| 1 | One small wave | about 20 (middle ground) | One star |
| 5 | A longer wave and one shape of light (here a square plate) | about 50 | Star and halo |
| 10 | Three shapes, each bigger | about 100 | Star, halo, a short light on the ground |

The hit lasts the same time at every level.

## Settings and light

- **High**: everything. **Low**: half the motes, no halos (as built), and a third of the cubes. **Reduced motion**: no shake, no hold, flames stand still and fade; 60% of the motes (as built).
- In every setting the ground shape, its colour and its timing are the same. They are the rules of the fight, not decoration.
- Every bright thing has a pale core and every ground line a dark outer edge. The edge works by day, the core by night.
- At night and in caves halos are half as bright. Effects may light the ground, but weakly: strong gold light turns brick and wood orange, and orange means danger.

## Moves everyone has

| Move | One main shape | Time |
|---|---|---|
| Dodge roll | Cream streaks behind, two puffs | 0.4 s |
| Level up | A ring out, a column up | 2 s |
| Helping up | A gold ring that closes; full means done | 3 s, as built |
| A ward breaks | Sky plates fly off | 0.5 s |
| A boss's weak moment | The whole boss glows gold, "×2!" | As built |

## Four friends at once

1. **Yours** is drawn in full.
2. **A friend's** effect is 45% as bright, with half the motes, no halo and no star. Its ground line stays; its fill nearly goes.
3. **A friend's mending or ward** keeps its full line while you stand near it. You need to find it.
4. **Danger is drawn on top** of all friendly effects, always at full strength.
5. The Old Keeper is everyone's. He is never drawn faint.

Built (#479): the game tells who made each effect, and `friend` in `data/effects/beats.json` has the shares.

## For the animators

- One main shape for each beat. If you need a second, take the first away.
- The star sits where the weapon touches, never on the enemy's face.
- Check each effect in three ways: at the size of a stamp, in grey, and as a friend's.

## Decided (Tyson, 23 December 2026)

- Weapons and armour may be any colour, so the Fire Staff keeps its pale blue tip and armour may have orange trim. The colour law covers effects
  and ground shapes, which must always be explicit: shape, edge and colour together.

## Open questions

- Is 45% right for friends? Try 30% and 60% with a real family.
