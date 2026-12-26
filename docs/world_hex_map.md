# Emberkeep World Hex Map & Zone Placement Authority (v1 Lv 1–10)

**Visual reference:** `design/world_hex_map.jpg`

This document is the single source of truth for where all 5 v1 leveling zones and the Home Hex sit on Emberkeep's axial hex grid (`[q, r]`) radiating outward from the **Home Hex** at `[0, 0]`. Every engineering and design worker should reference this file before assigning hexes to a zone.

> **Every world made since #549 Phase 2 has this map** (the Home layout, below). A world from before keeps the land it was made with: its Heart fills Rings 0–3, its player plots start in Ring 4, and only the bog may be there.

## Finalized v1 (Lv 1–10) Ring-by-Ring Layout

| Zone | Level | Ring(s) | Hex Count | Locked Coordinates | Notes |
|---|---|---|---|---|---|
| **Home Hex (Central Hearth)** | Safe | Ring 0 | 1 | **`[0, 0]`** | Ruined Home Keep (rebuilds Stages 0–4), surrounded by clustered family player plots. |
| **Zone 1: Mossy Meadowlands** | Lv 1–3 | Ring 1–2 | **3** | **`[0, 1]`**, **`[-1, 1]`**, **`[-1, 2]`** | South/Southwest triangle off `[0, 0]`. Wild adventure meadow + stained-glass conservatory (Epic `#570`). |
| **Zone 2: Goblin Crags** | Lv 4–6 | Ring 2–3 | **3** | **`[-2, 1]`** (Scrap-Crag Foothills), **`[-2, 0]`** (Goblin Timbercamp), **`[-3, 1]`** (Crystal Quarry) | West/Northwest cluster bordering Meadowlands (Epic `#575`). |
| **Zone 3: The Bubbling Bog** | Lv 5–7 | Ring 4 | **3** | **`[3, 1]`**, **`[4, 0]`**, **`[4, -1]`** | East/Southeast contiguous non-plot Ring 4 arc (Epic `#567`). |
| **Zone 4: Whispering Amberwood** | Lv 7–9 | Ring 3–4 | **3** | **`[1, -3]`**, **`[2, -3]`**, **`[1, -4]`** | North/Northeast autumn lantern forest stepping up toward the volcanic peaks. |
| **Zone 5: Dragon's Mountain Keep** *(Endgame)* | Lv 9–10 | Ring 5 | **1** *(anchor)* | **`[0, -5]`** | Far North volcanic fortress peak; Skeleton Warriors/Mages, Keep Phantoms, Cursed Knights, and the Heartfire Dragon. |

## Rules for Future Workers
1. **Never collide with family player plots.** Always verify candidate hexes against the non-plot hex list before committing coordinates.
2. **Contiguous multi-hex zones:** Every multi-hex zone must form a touching cluster (adjacent axial neighbors) so players walk seamlessly across its sub-areas without hitting unrelated biomes.
3. **Respect the `#549` Phase 2 Heart boundary:** Do not overwrite Rings 0–3 while today's Heart occupies them; wire inner-ring zones behind their zone IDs/previews until `#549` Phase 2 shrinks the Heart to `[0, 0]`.
4. **Update this doc first** whenever a new zone locks its exact `[q, r]` coordinates.

## The Home layout in the code

There are two layouts of the hexagons (`hexgrid.Layout`). A world keeps the one it was made with.

| Layout | The middle | Players' plots | Who has it |
|---|---|---|---|
| `hexgrid.Old` | The Heart, 37 hexagons, with the Keep ([The Keep](keep.md)) | From ring 4 outwards | A world made before `#549` Phase 2; pictures and tests (`worldgen.FreshOld`, `-old-land`) |
| `hexgrid.Home` | The Home Hex, `[0, 0]` alone | The list below | Every new world (`worldgen.Fresh`) |

- **Ask the land.** `Land.Layout` says which one, and its methods answer: `Place`, `Index`, `InHeart`, `Heart`. `Land.HasKeep` is false in the Home layout: it has no Keep, wards, caverns of the Keep, Rim Road or Chasm.
- **The save (form 23) and `Welcome` (protocol 34)** hold the layout and the stage of the Home Keep, 0 to 4 (`Land.KeepStage`). An older world is `Old`, stage 0. A number this version does not know is refused. The keepers' deeds change the stage, also while they play ([The Home Keep](home-keep.md#in-the-game)).
- **The Home Hex** has the ruined Home Keep round the Central Hearth, with the dungeon arches and the quest board. Nobody changes a block there ([The Home Keep](home-keep.md#the-home-hex)).
- **The zones** are where the table above has them, in `homeZones` (`internal/worldgen/home.go`). `data/world/zones.json` gives the Old layout's hexagons, for pictures and tests. `worldgen.FreshHome` makes a new Home land, with all five zones.
- **The Bubbling Bog** lies as in an Old world of the same seed: the same height, sites, arena, ruins and boardwalks, with the same five ways in (`TestTheBogOfAHomeWorldIsLaidOutAsBefore`). Design has locked that layout (`#567`). It has two more ways in, from `[2, 2]` and `[4, -2]`, which are always fog in an Old world. They come after the others, and only the land within 11 blocks of them differs, and a tree that would stand in the way is left out. Every way in goes in an even slope ([The Bubbling Bog](bog.md)).
- **Plots 1 to 18**, in the order players arrive (`homePlots` in `internal/hexgrid`): `[0,-1]` `[1,-1]` `[1,0]` `[2,-1]` `[2,0]` `[1,1]` `[0,2]` `[1,2]` `[0,3]` `[-1,3]` `[-2,3]` `[-3,3]` `[3,-2]` `[-1,-2]` `[-1,0]` `[-1,-1]` `[-2,2]` `[-2,-1]`. A saved world depends on the order, so it never changes. The first five lie side by side. The first 14 touch no zone but the Meadowlands. The last four touch the Goblin Crags as well.
- **The wild** (`worldgen.Wild`) is every other hexagon of rings 1 to 4. Players may walk there, and nobody builds. It has no road or hearth of its own.
- **A world made larger** turns the next wild hexagon into a plot, with its hearth and road. That happens only as a world is loaded, before anybody is in it, so no creature, wildlife or dropped thing is there: none of them is saved. The new road can cross an earlier player's plot: it leaves every block they changed as it is. A keeper who was saved where the ground changed comes back beside their own hearth.
- **Ring 5 is fog**, but for the mountain at `[0, -5]`.
- **A trail leads to every zone** from the Home Hex's six ways out (`homeTrails` in `internal/worldgen/trails.go`): two to the Meadowlands, right beside it, then one each to the Crags, the Amberwood, the Bog and the mountain, each no shorter than the one before. A trail begins in the middle of a side of the Home Hex, where the way out ends, at the same height, and goes straight on to the middle of the next hexagon. The Meadowlands' own paths begin right there. A lantern stands every 24 blocks on the edge of the road, on one side and then the other, and two at each of the Meadowlands' ways in. The trails are there from the first day, whoever plays, over wild land and plots alike: the road, its lanterns too, is no part of a plot.
- **Roads** from the plots join the trails.
- **A road climbs evenly**, no step higher than a block, with planks over water, and ends as high as the zone's own path begins. Where that path starts under water or with a higher step, its beginning is laid anew as a ramp 5 blocks wide on the zone's hexagon. The Meadow's paths have one always, as wide as the way out it goes on from; and where the first site lies much lower or higher, the way out itself comes down or up to meet it. The Bog has no ramp: its layout is settled (`#567`), so all blending is outside it.
- **A zone's plan never depends on who plays.** Its ways in open to wild land and plots alike, so nothing moves when a wild hexagon becomes a plot.
- **A home is safe.** No pack's creature is put on, or walks to, a plot or the Home Hex. In this layout a pack also leaves a keeper there alone, and they cannot hurt it from there.
- **Daily bounties** are of the zones' creatures (`home_bounties` in `data/keep/bounties.json`), and the Codex leaves out "Secrets of the Keep". See [Daily bounties](keep.md#daily-bounties).
- **What tells the player where to go:** the Map names the Home Keep with its stage, the zones, the plots and the wild ([User interface](ui.md#map)). The far view, the Heartfire, the Keep's sound places and its secrets are off without `Land.HasKeep`. `cmd/emberkeep/home_guides_test.go` holds that no mark, word or sound place of a Home world is the old Keep's, and that an Old world's stay. The launcher's picture shows all of the land ([The launcher](launcher.md)).
- **See it:** `go run ./cmd/emberkeep -players 4 -screenshot home.png -x 896 -z 930 -face 896,800`. With `-old-land`, the land is that of a world from before.

### Waystones

`Land.Waystones` (`internal/worldgen/waystones.go`, #633) gives one by the Central Hearth and one in each zone the land has, in both layouts. An Old land has the first, and the bog's where it has the bog. The Summit's waits for #579.

- **They are props, not blocks.** No saved land is made again for them, and the save holds only which are lit.
- **The one at home** is `homehex.Waystone`, 5 west and 12 south of the hearth, at every stage. An Old land has it as far from the hearth of its Keep.
- **A zone's** stands at the edge of one of the zone's own paths, at least 6 blocks inside its border and about 14 from the edge of every encounter's site, and no pack fights within 6 blocks of where one arrives ([Fast travel](server.md#fast-travel)). Of the places like that it is the one nearest to the Home Hex. It is worked out from the zone's plan, so it does not depend on who plays.
- **Nobody builds over one**: no player may change a block in the Home Hex or in a zone.

`waystones_test.go` there holds this for both layouts, every stage and several seeds.

### Heroic Challenge banners

`Land.Banners` (`internal/worldgen/banners.go`, #635) gives one for each boss of `data/world/heroic.json` whose zone the land has. They are props, as the waystones are: no saved land is made again, and nobody can build over one, since nobody builds in a zone.

- **Where:** beside a path of the zone, 1.5 blocks from its middle, at least 29 from the edge of its boss's sites, 14 from every other site, 12 from a waystone, and off every shrine, ruin, landmark and bridge. 29 is past every `clear_reach`, so a boss can come back while a keeper waits at its banner. Of the places like that it is the one nearest to a site of the boss. It comes from the zone's plan alone.
- **For which site:** that nearest one. The Swamp Bear and the Amber Treant have three sites each, and their banner is for one.
- `banners_test.go` there holds this for several seeds.

**The quests in a Home land:** a quest's place in the Keep keeps its numbers, and `Land.KeepPlace` (`internal/worldgen/keepplace.go`) says where that is: in an Old land the Keep's middle and the numbers, in a Home land a spot on the open ground of the Home Hex. `planSites` there is the only table; the server, the game, the robots and the checks all ask it. Set pieces that copy a part of the Keep are the same blocks: a server with a Home land makes the Keep of its seed off to one side, for about 5 s at the first join. If someone reaches a copied scene during that time, entry waits while play continues. The ring of light of the Spire's bell goes out from the air over the hearth.

**Not there yet:** the quests' own words (they still speak of the great stair, the wards and the walls), and the fine dressing of the roads ([Roads](roads.md)).
