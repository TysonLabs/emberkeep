# Game design

This is the first draft of the world and the game. Everything here is original
to Emberkeep and everything can change. Open questions are listed at the end.

## The pitch

Emberkeep is a co-op dungeon RPG in a small voxel world, for two to eight
players. It is meant to be a friendly first dungeon RPG: it teaches group
roles, ability use, loot, quests, and boss fights at a gentle pace.

## The world

**One valley, ringed by mountains.** The valley is the whole world: a lake,
forest, hills, and a peak at the far end. Nobody remembers what lies beyond.

**The Heartfire.** A great fire once burned under the mountain. It kept the
valley warm and the seasons gentle and regular.

**The dragon.** A dragon came, burrowed into the mountain, and curled around
the Heartfire to keep its warmth. Since then each winter has been longer and
darker than the last, and things have crept up from the deep places.

**The embers.** When the dragon took the fire, burning fragments scattered into
the caves and ruins below the valley. Each ember still gives light and heat.
The creatures of the deep gather around them.

## Who the players are

The players are the last keepers of an old ruined keep by the lake. Its hearth
is nearly out. Their job is to bring embers home, rebuild the keep, and one day
take the Heartfire back.

## The core loop

1. Run a dungeon with your group.
2. Bring back embers and materials that only dungeons give.
3. Use them to build and upgrade the keep.
4. A better keep opens harder dungeons.

The valley supplies the basics: wood, stone, and food. Dungeons supply
everything rare.

## How the story drives the game

| Story | Mechanic |
|---|---|
| Embers are scattered in the deeps | Dungeon runs are the source of rare materials |
| The hearth needs embers | Feeding the hearth upgrades the keep and unlocks crafting |
| Dark things fear the light | Lanterns make an area safe, so lighting your land is part of play |
| The seasons are broken | Each season changes the valley and opens a different dungeon |
| Winters get worse each year | The game gets harder on a clock, so players prepare all year |
| The dragon sleeps under the peak | The final boss, reachable only at midwinter when the lake freezes |

## Seasons and weather

The world is small on purpose. Variety comes from time, not distance: the same
valley looks and plays differently in each season.

- One server clock drives the season. It changes leaf and grass colour, snow
  cover, frozen water, and day length.
- The server also picks the weather: clear, rain, snow, fog, or storm.
- A year is a full cycle of four seasons. Each winter is harsher than the last.

### A dungeon for each season

| Season | Dungeon |
|---|---|
| Spring | Flooded caves under the thawing hills |
| Summer | Sun-cracked ruins of the people who came before |
| Autumn | A rotting forest that has grown underground |
| Winter | Frozen deeps, and the road across the ice to the dragon |

## Roles

Four roles. Together they teach how a group fights.

| Role | Job |
|---|---|
| Warden | Stands in front and takes the hits |
| Kindler | Tends the fire, heals and protects |
| Delver | Fast and fragile, deals the damage |
| Wright | Builder and crafter, sets traps and repairs |

## Combat

Combat is not built yet. This is the decided direction.

- **Tab targeting.** You fight a selected target. Tab picks the next enemy,
  and a click on an enemy picks that one. Most skills act on the target. You
  do not have to aim them, only be in range and facing the right way.
- **Ground skills.** Some skills are placed on the ground with the cursor:
  an area that burns, a trap, a wall of fire, a healing circle. A marker shows
  where the skill will land before you confirm it.
- **Why both.** Targeted skills are easy to learn, and they match the games
  this one is an introduction to. Ground skills make position matter: where
  the group stands, and where it must not stand.
- **Enemies use ground skills too.** Bosses mark the ground before a heavy
  attack. Moving out of the mark is the first group lesson the game teaches.
- **The controls already fit.** In third person the cursor is free until a
  mouse button is held, so it can pick targets and place ground skills.

Each role gets both kinds:

| Role | A targeted skill | A ground skill |
|---|---|---|
| Warden | A taunt that makes one enemy attack the Warden | A stand that slows enemies inside it |
| Kindler | A heal on one friend | A circle of warmth that heals everyone in it |
| Delver | A strike on the target | A patch of fire under a group of enemies |
| Wright | A repair on a wall or a friend's armour | A trap, or a barricade |

These skills are examples to show the shape. The real lists are not decided.

## The land: one hexagon for each player

Decided. This replaces "the valley is the whole world" above: the story of
the Heartfire and the dragon stays, and where the mountain and the keep
stand in the new land is still to be settled.

- **The world belongs to the server.** It is always there, whoever is
  playing.
- **A new hexagon for each player.** When a player joins the server for the
  first time, a new hexagon of land is placed next to the ones already
  there. It is that player's own, for good.
- **A hexagon is 5 acres, for now.** That is 153 m from side to side, 306
  blocks, and a run of about 27 seconds. It should feel large and
  fulfilling: land to be proud of, with room for a keep, fields, a mine and
  gardens, and projects that take several sessions. The size can still
  change before worlds are saved; the H key in the game shows it on the
  ground.
- **The owner shapes it.** The owner builds and landscapes as they like, and
  chooses the hexagon's biome and environment. All of the hexagon is the
  owner's to edit, right up to every edge. There is no rim that is held
  back, and no mountain wall round the land.
- **Nobody else can change it.** Another player can walk through and look,
  and cannot build, break or chip there.
- **Dirt roads join everything.** A road runs to the middle of every
  hexagon, and all the roads connect, so players can explore and travel to
  each other's land.

- **A heart.** The first hexagon is the server's own: shared ground with the
  keep, traders and the ways down to dungeons. Players' hexagons are placed
  round it in a spiral, so the land stays compact.
- **The road rule.** From the middle of a hexagon a road runs to the middle
  of each neighbour that exists, and is made when the neighbour is placed.
  The owner cannot block it. Proposed details: a road is about 3 m wide,
  follows the ground, bridges water, and the owner may later choose what it
  is paved with.
- **A ring of fogged land round the edge.** Past every outer edge of the
  players' land lies one more hexagon of generated terrain that nobody
  controls, covered in fog of war. The land is really there, so the world
  fades into mist and does not end at an invisible wall. Players can look
  at it and cannot enter it: the border of the players' land stops them.
  Nobody can build, break or chip in it.
- **A new player's hexagon comes out of the fog.** When a player joins, one
  of the fogged hexagons becomes theirs: its fog lifts, a road goes through,
  and a new fogged hexagon is generated wherever the edge has moved out.

![Seven hexagons placed in order of joining, each with its own biome, and dirt roads between their middles](images/hex-plan.png)

The picture is a plan, not the game, and not to scale: a heart and six
players' hexagons on open land, with the fogged land round them in grey.

Proposed, not yet decided:

- **Biome is climate, not ground.** Choosing a biome changes colours, ground
  cover, trees that grow, weather and creatures. It never reshapes the land,
  so it never damages what is built. Borders between biomes blend over a few
  metres.
- **Claiming.** A hexagon's middle is a hearth, lit with an ember. Its light
  is what keeps the dark off the land.

Open:

- Who plays on one server: family and friends, or strangers too?
- Can a player earn a second hexagon?
- Can an owner let named friends build on their land?
- Can monsters, weather or the dragon damage a player's land?
- Does anything live in the fogged land, or do monsters live only in
  dungeons and the heart?
- What happens to the hexagon of a player who stops playing?

## Goals

- **Each session:** run a dungeon, bring back embers and materials, improve something.
- **Each year:** get the keep ready before winter.
- **The long game:** grow strong enough to cross the ice and face the dragon.
- **After the dragon:** it returns stronger, which gives harder versions to chase.

## Building

- Blocks are 0.5 m, so a player is about 3 blocks tall. Doors are 3 blocks
  high and 2 wide; 4 high for a grand one.
- Tools place or dig a 2×2×2 group at a time by default, so building is not slow.
- A player can edit their own hexagon only (see "The land"). Dungeon blocks
  are protected, so players cannot dig around a fight.

## Open questions

1. Is the dragon simply the villain, or is there a twist, such as it guarding
   the fire from something worse?
2. What is the dragon's name, and what does it look like? Fire is expected. A
   frost dragon that stole the fire because it was cold would be stranger.
3. Who lived in the valley before, and what happened to them?
4. Are there friendly characters in the keep, such as a smith or a trader?
5. Decided: the game is first person, with a key to switch to third person.
   Combat is designed for third person, because tab targeting and ground
   skills need the free cursor. Still open: how combat works in first person,
   and what the character looks like. Decided: the character is short and sturdy and
   sculpted from small voxels, with armour and weapons as the main thing to
   chase. Three gear sets are in the game to show the range (M switches
   between them). Still open: the gear slots, and whether parts are sculpted
   in a voxel editor and loaded from files.
6. How long is a season in real time?
7. Tab will pick targets, but today it frees the mouse in first person and
   while flying. That key must move before combat is built.
8. In third person the screen has both a reticule and a free cursor. Decide
   what the reticule is for once targets and ground skills exist. Blocks are
   expected to be aimed with the cursor in third person.
9. Decided: the world stays blocky. Blocks are 0.5 m cubes. A sun, shadows
   and sculpted voxel ground cover make it richer. A softened, sloped
   ground was tried and dropped.
10. Decided: damage can take part of a block. Every block is a grid of 8 by
    8 by 8 small cubes, and a hit knocks a piece out (C in the game today).
    Still open: what chips blocks (tools, skills, monsters, the dragon),
    whether chips drop anything, and whether a damaged block mends.
    Movement and aiming do not yet know about missing pieces.
