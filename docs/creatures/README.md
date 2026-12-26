# The creature blueprint

This is the page to read before you design a creature, or give an old one new life.
Design (Grok) writes a **spec**: what the creature is, does and feels like.
Engineering (Claude) builds it: the voxels, bones, clips, sounds, rules and tests.
Tyson watches it live and decides.

- Copy [TEMPLATE.md](TEMPLATE.md) to `docs/creatures/<creature>.md` and fill it in.
- [acorn_slinger.md](acorn_slinger.md) is a finished example. Every line of it is in the game.

## Who decides what

| Design writes | Engineering chooses |
|---|---|
| Who it is, and the one joke or fear it is built on | Bones, joints and angles |
| The silhouette, the colours, the face, what it holds | Voxel by voxel how that is made |
| Each move in beats: what a keeper sees, in order | Keys, curves and milliseconds |
| How long a move should *feel*: quick, a breath, long | The exact hit time |
| How a clever keeper beats it | Windows, speeds and messages that make it fair |
| How dangerous it is beside others: weaker, equal, stronger | Harm and health, tuned by play |

Write what is seen and felt. Do not write joint angles, code or file formats.
A number is welcome where it matters to the idea ("he carries three acorns"). Mark one you would defend with **must**.

## What makes a creature feel alive

The slinger went from "just another ranged creature" to a person with these. A spec should answer each one.
A small creature may answer some with "nothing".

1. **A want.** One sentence. He wants to show off, and to keep his acorns.
2. **A weakness that follows from the want.** He gloats, runs out, and tires. That is when he can be hit.
3. **A life before you arrive.** Two to four small habits it does with nobody near.
4. **The moment it sees you.** This is how a keeper learns that they were noticed.
5. **Moods.** What it does between attacks, and what sets each off.
6. **A trick a keeper can turn against it.** His acorns can be batted back.
7. **A voice.** What it sounds like when it is pleased, scared, hurt and beaten.
8. **An end.** How it falls. It may be funny or sad. It is never gory.
9. **A tale to tell afterwards.** The one that got away, and came back with a bandage.

## What the game can do

Ask for anything in this list freely. All of it is built.

**The body**
- About 20 to 25 parts that turn at joints: trunk, head, ears, eyelids, nose, arms in three parts, legs, a tail in three parts, and what it holds.
- Another look of the same body: a bandage, a cracked shell, an angry face, a part that shows or goes. It can come below half health, or with a story.
- Things it takes out and puts away, bigger than itself if you like. What it holds can be hidden meanwhile.

**Movement**
- Breathing, blinking, sniffing, ear twitches, looking about, a tail that trails behind.
- Walking, running, and attacking while it does either.
- Hops, spins, squash and stretch, lying down.
- Two or three versions of the ordinary attack, picked by chance.

**Attacks**

| Shape | What it is good for |
|---|---|
| Circle where the keeper stood | something thrown |
| Circle round itself | "too close!" |
| Strip | a charge, or a shot along a line |
| Cone | a sweep, a breath |
| Ring | safe beside it and safe far off |

- Something lobbed, something shot, a leap, a charge.
- Something that lies there with a fuse and bursts later.
- Attacks of three kinds: **ordinary**, **special** (on a wait), and **tricks** (big, rare, with a prop).

**Behaviour**
- Keep away, come near, hide behind a friend, hit and run, stand rooted.
- Run out of something and fetch more. Gloat. Bolt. Tire. Panic. Sit dazed.
- Drop what it is getting ready when it is hit, so that it goes off on itself.
- Have its shot sent back by a swing or a shield.
- Freeze and call its pack. The pack waits for the call.
- Run for it as the last one left, get away, and come back changed.

**Sound**
- Made by recipe: a creature voice that says nonsense words, tones, knocks, leaves, thumps. No speech.
- Up to about 20 sounds. Name the feeling and a real-world likeness ("a scolding squirrel").

## What costs more

Ask, and say why it is worth it. Engineering answers with the cost first.

- A body with a new way of moving: many legs, wings that fold, a snake's length.
- Climbing, digging tunnels, flying over walls, swimming.
- Changing the land or a keeper's build.
- Taking a keeper's things, or trading with one.
- A memory that lasts after the world is closed. The grudge lasts until the server stops.
- Two creatures that act one scene together.

## The rules

These are Tyson's decisions. A spec that breaks one says so, and asks.

1. **32 voxels to a block.** It is the standard for creatures. 16, 64 and 128 were tried.
2. **Voxels show shape and colour, not painted-on texture.** Painted detail was tried and turned down.
3. **An animal has an animal's face.** Give it a snout, not a human face.
4. **Weight looks like weight.** A club hangs head down. A huge mace is dragged.
5. **Ordinary attacks show nothing on the ground.** The body is the warning. *This is a trial on the slinger, and may change.*
6. **Special, trick and boss attacks always show their ground**, as [the storyboards](../storyboards/README.md) have it.
7. **What you see is what hits.** The ground that hurts matches the weapon and the prop.
8. **Every attack has an answer** that a new keeper can find: step aside, run in, block, hit it back.
9. **A chance to hit back** follows each big move.
10. **Fast and full of action.** The next thing happens within a few seconds.
11. **Numbers are tuned by how it plays.** Do not work out XP or loot per hour.
12. **Fit for a six-year-old**, with jokes for the grown-ups. No blood, no cruelty.
13. **Nothing flashes hard.** The game has a Reduced motion setting: the idea must still read with less movement.

## Useful measures

| Thing | Measure |
|---|---|
| A keeper | walks 9 blocks a second, sprints 14 |
| The slinger | 1.55 blocks tall, runs at 6.5, bolts at 12 |
| A sword's reach | about 3 blocks |
| Long range for a small creature | 14 blocks. The rocket goes 22 |
| Noticed at | 12 to 14 blocks. A pack gives up 18 blocks from its site, after 3 seconds |
| A quick attack | about 0.8 seconds of warning |
| A special | about 1 second of warning |
| A trick | 1.5 to 4 seconds, with several beats to watch |
| A mood | 1 to 2.5 seconds. Longer than that is a rest for the keeper |

## How a spec becomes a creature

1. Design writes the spec, with a picture or two if there are some, in a pull request on a `design/` branch.
2. Engineering replies on it: what is ready, what costs more, and any question. Nothing is guessed in silence.
3. Engineering builds the body and its moves. Tyson watches them in the playground and says what to change.
4. Engineering builds the behaviour. Tyson plays it in a playtest scene.
5. Engineering brings the spec up to date with what was built, so that the page is always true.
6. Design looks at the whole creature once, and writes what should come next.

Open questions go at the end of the spec, each with the answer you would choose.
