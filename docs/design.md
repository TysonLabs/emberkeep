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

Combat is not built yet. This is the decided direction. It replaces an
earlier plan of tab targeting with some ground skills.

- **Every skill is an aimed shape.** A skill covers a shape on the ground: a
  cone, a line or a circle. The shape is shown before the skill lands, and
  whoever stands in it is hit. There is no selected target.
- **Enemies fight the same way.** A monster's attack shows its shape on the
  ground first. Reading the shape and stepping out of it is the first
  lesson the game teaches. The dragon's breath is a cone that sweeps.
- **Soft aim assist.** A basic attack leans towards the enemy nearest the
  aim, so a new or young player lands hits without exact aim.
- **Few skills, big shapes.** Each role has four to six skills. Enemy shapes
  are slow and easy to read. This keeps the ground clear and long sessions
  comfortable.
- **Healing is a place, not an aim.** A heal is a circle on the ground or
  an object that heals those near it. Nobody chases a friend with a cursor.
- **Shapes can mark the world.** A heavy strike chips the blocks it lands
  on. Players' hexagons and dungeon blocks are protected from this.
- **A dodge.** Players have a quick move out of a shape. The roll that is
  already in the game is the start of it.

Why: aimed combat is active and its skill is easy to see, it suits a world
of blocks, and co-op fights against monsters forgive network delay. It
costs more to build than targeted skills: shapes to draw and test, a dodge,
and more care for each monster.

Each role gets shapes of its own:

| Role | A close shape | A placed shape |
|---|---|---|
| Warden | A shield sweep in a cone that makes enemies it hits attack the Warden | A stand that slows enemies inside it |
| Kindler | A line of flame that also warms friends it passes | A circle of warmth that heals everyone in it |
| Delver | A fast strike in a narrow cone | A patch of fire under a group of enemies |
| Wright | A hammer blow in a small circle that also repairs a wall | A trap, or a barricade |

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
  change before worlds are saved; the H key in the game shows the border
  on the ground.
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
   Combat is designed for third person, where the shapes on the ground are
   easy to see. Still open: how skills are aimed in first person,
   and what the character looks like. Decided: the character is short and sturdy and
   sculpted from small voxels, with armour and weapons as the main thing to
   chase. Three gear sets are in the game to show the range (M switches
   between them). Still open: the gear slots, and whether parts are sculpted
   in a voxel editor and loaded from files.
6. How long is a season in real time?
7. Closed: Tab is not needed to pick targets, because skills are aimed
   shapes. It keeps its use of freeing the mouse.
8. In third person the screen has both a reticule and a free cursor. Decide
   whether skills are aimed with the reticule or with the cursor. Blocks are
   expected to be aimed with the cursor in third person.
9. Decided: the world stays blocky. Blocks are 0.5 m cubes. A sun, shadows
   and sculpted voxel ground cover make it richer. A softened, sloped
   ground was tried and dropped.
10. Decided: damage can take part of a block. Every block is a grid of 8 by
    8 by 8 small cubes, and a hit knocks a piece out (C in the game today).
    Still open: what chips blocks (tools, skills, monsters, the dragon),
    whether chips drop anything, and whether a damaged block mends.
    Movement and aiming do not yet know about missing pieces.
