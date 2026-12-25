# Emberkeep World Hex Map & Zone Placement Authority

**Visual reference:** `design/world_hex_map.jpg`

This document is the single source of truth for where leveling zones, side zones, and endgame landmarks sit on Emberkeep's axial hex grid (`[q, r]`) radiating outward from the **Home Hex** at `[0, 0]`. Every engineering and design worker should reference this file before assigning hexes to a zone.

## Ring-by-Ring Layout

| Zone | Level | Ring(s) | Hex Count | Direction / Coordinates | Notes |
|---|---|---|---|---|---|
| **Home Hex (Central Hearth)** | Safe | Ring 0 | 1 | `[0, 0]` | Ruined Home Keep (rebuilds Stages 0–4), surrounded by clustered family player plots. |
| **Zone 1: Mossy Meadowlands** | Lv 1–3 | Ring 1–2 | 3 | South / Southwest arc off `[0, 0]` | Wild, overgrown adventure meadow + stained-glass conservatory landmark (Epic `#570`). |
| **Zone 2: Goblin Crags** | Lv 4–6 | Ring 2–3 | 3 | West / Northwest arc bordering Meadowlands | Timbercamp → Crystal Quarry → Scrap-Crag Foothills (Goblin & Troll 3-hex zone). |
| **The Bubbling Bog** *(Side Zone)* | Lv 5–7 | Ring 4 | **3** | **`[3, 1]`, `[4, 0]`, `[4, -1]`** (East / Southeast) | Three contiguous non-plot Ring 4 hexes (Epic `#567`). Expanded from 2 to 3 hexes per Tyson (Dec 25, 2026). |
| **Future Mid/High Zones** | Lv 7–10 | Ring 3–4 | TBD | North / Northeast & Outer arcs | Reserved frontier hexes between Home and Dragon's Mountain Keep. |
| **Dragon's Mountain Keep** *(Endgame)* | Endgame | Outer Ring (Ring 5+) | 1–3 | Far North / Northeast peak | Heartfire Dragon home; ambient sky flyovers sweep southward across the valley. |

## Rules for Future Workers
1. **Never collide with family player plots.** Always verify candidate hexes against the non-plot hex list before committing coordinates.
2. **Contiguous multi-hex zones:** Every multi-hex zone must form a touching cluster (adjacent axial neighbors) so players walk seamlessly across its sub-areas without hitting unrelated biomes.
3. **Update this doc first** whenever a new zone locks its exact `[q, r]` coordinates.
