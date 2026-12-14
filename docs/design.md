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

## Goals

- **Each session:** run a dungeon, bring back embers and materials, improve something.
- **Each year:** get the keep ready before winter.
- **The long game:** grow strong enough to cross the ice and face the dragon.
- **After the dragon:** it returns stronger, which gives harder versions to chase.

## Building

- Blocks are 0.5 m, so a player is about 3 blocks tall. Doors are 3 blocks
  high and 2 wide; 4 high for a grand one.
- Tools place or dig a 2×2×2 group at a time by default, so building is not slow.
- The valley is fully editable. Dungeon blocks are protected, so players cannot
  dig around a fight.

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
9. How should the world look? Three mock-ups are in the game (L steps
   through them): plain cubes; cubes with sun, shadow and sculpted voxel
   ground cover; and the same with softened natural ground. The leaning is
   to stay blocky. If the soft look is chosen, the player must also stand on
   the slopes that are drawn.
10. Should damage take part of a block? A mock-up is in the game (C): every
    block is a grid of 8 by 8 by 8 small cubes, and a hit knocks a piece
    out. If it is chosen, decide what chips: tools, skills, monsters, the
    dragon; whether chips drop anything; and whether a damaged block mends.
    Movement and aiming must then know about the missing pieces.
