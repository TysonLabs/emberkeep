# Echoes

**Built (#486): [Echoes](../echoes.md) says how it works; this page is the concept it came from.** The owner's ruling (23 December 2026): an Echo is flavour, not power. No harm, no advantage, like an emote.

Dodge a creature's move three times in one fight, then win, and you learn a keeper-sized, playful copy of it. The creature that chased
you becomes the thing you do to make your friends laugh. The bigger and grumpier the creature, the sillier the copy. It also teaches
dodging without saying so: to copy a move you must first watch it properly.

![How you learn one, and the small creatures](art/echoes-1.webp)
![The big ones, and friends joining in](art/echoes-2.webp)

The Codex pages, before and after, are on the [hints board](art/codex-hints.webp).

## How you learn one

1. Each clean dodge lights one of three leaves over your head. Only you see your leaves.
2. A clean dodge is today's rule: you were in the shape when it appeared, and out of it when it hit. A step, a roll or a hop all count.
3. Three leaves of the same creature kind in one fight, then win. In a room of Sproutlings, dodges of any of them count together.
4. A hit does not take a leaf away. Losing does, but the Codex keeps your best try: "two leaves in one fight".
5. Each player learns their own. Your friend's dodges do not count for you, and never hurt your count.
6. Dodge the Drowned Gardener's three splashes together and it is one leaf, not three.

## The ten Echoes

| Creature | Its move | Your Echo | What you do | Hint in the Codex |
|---|---|---|---|---|
| Sproutling | Seedling Hop: squash, leap, wobble | Sprout Hop | Squash, pop up, wobble. A sprout grows on your hat | "It sits down before it jumps. Step away three times, win, and copy it!" |
| Cinderhound | Ember Lunge: crouch, lunge, skid | Puppy Pounce | Paws down, bottom up, wag a tail of light, "woof!" | "When its tummy touches the floor, step to the side." |
| Mire Newt | Mud Lob | Mud Pie | Throw mud straight up. It lands on your own hat | "It looks up before it throws. You should look up too." |
| Bloom Spitter | Thorn Lob | Ptoo! | Lean back, spit a melon seed. A flower grows for 5 s | "It leans back, back, back… now move!" |
| Brambleback | Bramble Roll, then stuck on its back | Roly-Poly | One forward roll, then paddle on your back | "It tucks in its head. Do not stand in front of a ball." |
| Seedling | None: it only grows | Grow Up | Curl up small, then stretch up on your toes | "Be near a little one while the big one is cross." |
| Drowned Gardener | Three splashes | Watering Time | Water your own head. Flowers come up round your boots | "Up goes the can. Where is it dry?" |
| Bloomwarden | Petal burst: a ring with a safe middle | Petal Twirl | Spin on one toe in a skirt of petals | "The safest place is very, very close." |
| Old Rootmother | Root sweep, a wide fan | Granny Hug | Long arms of light wrap round a friend | "Her arms are long, but they cannot reach behind her." |
| Nature Elemental | Root slam (any of its five moves counts) | Grumpy Stomp | Arms up, grumpy face, stomp. One daisy pops out | "It is only grumpy. Watch its arms go up." |

**The Seedling has no attack**, so nobody can dodge it. We propose: light three leaves on the Nature Elemental's moves while a Seedling
stands within 6 blocks of you, then win. It fits the achievement "Let them grow". One fight can teach both Echoes.

## Doing it, and friends joining in

- Pick an Echo from a small wheel (a new key) or press "Do it now" in the Codex. It lasts 2 to 4 seconds. Any movement stops it.
- It works at home, on the land, in the Keep, and in a dungeon room that has been cleared. It is off from the first wind-up to the end of a fight.
- **Join in:** a friend within 8 blocks sees "Join in" for 3 seconds, *even if they have not learned it*. They do it with you this once.
  This is how a younger brother or sister gets to play too.
- Friends start on the next beat, so everyone is in step.
- **With two or more it grows:** four Petal Twirls open into one big flower. A row of Sprout Hops goes along like a wave. Puppies
  wag in time. Roly-Polys roll one after another. Two Granny Hugs make a group hug. It is a bigger picture and nothing else.
- Granny Hug never holds anybody: the friend can walk straight out of it.

## No power, checked

| It must not | So |
|---|---|
| Harm, push, heal or ward | It sends no `Blow` and no `Spot` |
| Move you further or higher | The drawn body hops and rolls; the physics body stays where it is, as in Leap Back |
| Look like danger or a skill | No ground shape, no ember orange, no healing blue. Cream light, leaves and petals only |
| Change the land | Flowers and mud are pictures. They fade in 5 seconds and cannot be picked |
| Be a chore | No counts to fill, no shop, no reward for having all ten beyond the full page |

## New code

- Count clean dodges by creature kind. The server already counts them for a run and sends `Dodged` with the creature's id (`internal/server/brain.go`).
- Save learned Echoes for each player; an `Emote` message (who, which, when it started) so that every game shows it in step.
- Ten clips without `hit_ms` (docs/animation.md already allows an emote), the wheel, and the "Join in" prompt.
- Codex: a category Echoes, an unlock type `learn_echo`, and a locked picture (see [mixes.md](mixes.md)).

## For the animators

- Copy the creature's *timing*, not its shape: the same hold before the move is what makes it funny.
- Every Echo ends on a held silly pose for half a second. That is where friends laugh.
- Sprout Hop: the landing wobble goes right, left, right, as the Sproutling's does.
- Roly-Poly: the legs paddle slower and slower.
- Grumpy Stomp: big arms, big foot, then a very small "pop". Leave a beat of silence before the daisy.

## The questions, as built

- The Seedling's rule is as proposed: the Nature Elemental's moves, with a Seedling within 6 blocks.
- Fast wins: the leaves last the whole run, not one fight.
- Y opens the wheel, and joins in.
