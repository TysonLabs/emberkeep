# Sounds for later releases

Recipes and events for the twelve new weapons (#469) and for quests (#474, but for the voices). **Nothing plays or checks them yet**: they are data that waits
for the weapons, the quest engine and the director. **No person has heard them yet.** The formats are in [Sound](audio.md).

## The twelve weapons

One family for each weapon, in `data/audio/recipes/<weapon>.json` and `events/<weapon>.json`: `great_axe`, `spear`, `twin_daggers`, `crossbow`,
`throwing_axes`, `sling`, `frost_staff`, `storm_rod`, `stone_wand`, `warding_bell`, `war_drum`, `herb_satchel`. Each has the basic attack and the five skills
of its [storyboard](storyboards/README.md). Twists and masteries have no sounds of their own yet.

**Names:** `<weapon>.<skill>_<moment>`, with the skill's name on the storyboard and `start`, `travel`, `hit`, `loop` or `end`: `sling.sticky_jam_loop`.
The contract names a skill's sounds `skills.<effect>_<moment>`. So either the director looks in the weapon's family too, or whoever builds
the weapon moves its sounds into `skills.json`.

`start` fits the wind-up on the storyboard. These are special:

| Event | When |
|---|---|
| `crossbow.heavy_bolt_reload` | The crank between two shots, 1.1 s |
| `crossbow.big_wind_up_click_1` to `_3`, `big_wind_up_release` | Each click of the held crank; the shot |
| `throwing_axes.toss_end`, `come_back_end` | A cleaver sticks; the cleavers are caught |
| `throwing_axes.bouncer_hit_1` to `_4`, `storm_rod.leapfrog_hit_1` to `_4`, `sling.bouncy_ball_hit_1` to `_3` | Each hop, one note higher |
| `sling.scoop_grass_hit`, `scoop_snow_hit`, `scoop_mud_hit`, `scoop_stone_hit` | Scoop, by the ground that is thrown |
| `twin_daggers.little_boo_hit`, `button_slip_hit` | The friend's late cut; an enemy slips on a button |
| `frost_staff.frost_slip_hit`, `shush_stop_hit` | An enemy slips on the ice; a thrown shot stops and drops |
| `frost_staff.overdue_hit`, `overdue_travel`, `overdue_burst_hit` | The stamp; the count, a loop of one second; the burst |
| `storm_rod.static_socks_star`, `join_the_stars_start_1` to `_3`, `join_the_stars_travel` | A star is gathered; each star goes up; the lines meet, 0.3 s |
| `stone_wand.one_brick_short_pull` | The last brick is pulled. The tower lands 1.15 s later |
| `warding_bell.ding_echo_hit`, `big_bell_echo_hit`, `evening_song_hit_1` to `_3` | The echo lands (0.3 s and 1 s later); each ring. `ding_start` has both rings in it |
| `war_drum.boom_beat_hit`, `march_loop`, `drum_roll_hit` | A Boom on the beat; four beats in exactly 2 s, so start it on a beat; a friend's wait gets shorter |

## Quests

`quests.<thing>`. The tune's first three notes, E D A, are the Bell-Ringer's three notes. Every sound that matters also needs its light, colour or shape.

| Event | When |
|---|---|
| `taken`, `step_count`, `step_done`, `done`, `keepsake` | A quest is taken; one more of a step's number; a step is done; the quest is done; its reward is shown |
| `prop_take` | Something for a quest is picked up |
| `brazier_lit`, `brazier_loop`, `giant_wakes` | A cold brazier catches; it burns; its giant wakes |
| `memory_found` | A Memory is found |
| `note_book`, `note_anvil`, `note_child`, `note_carry` | The three notes, E, D and A; a note that is carried |
| `bell_silent`, `bell_note_1` to `_3`, `note_wrong` | The bell swings with no sound; it is rung in order; a wrong one |
| `bell_song` | The bell plays the whole lullaby once, 46 s, heard everywhere |
| `anvil_strike`, `anvil_cold`, `spoon_done` | The anvil while the iron glows; when it does not; a spoon is finished |
| `lullaby_line_1` to `_4`, `lullaby_answer`, `lullaby_charm` | The song in its four lines, the third is the missing one; something below hums the last line; the charm |
| `egg_tap`, `egg_wobble`, `egg_answer`, `egg_warm` | The egg taps; it wobbles; it answers your tap; the hum beside it |
| `feast_toast`, `feast_seat` | Mugs; you sit down |

**Music** (`data/audio/music/quests.json`):

- The mood `feast` plays `quests.feast`, 16 bars in D at 120: the band and the table. Its stem `all` is horns for when the last chair is taken. No state uses it yet.
- `quests.lullaby` is 16 bars in three, in A, at 100. Its first eight bars are the test tune that the owner approved. The rest is new.
- The mood `lullaby` has no state yet, because `TestTheBuiltInTables` in `internal/audio` checks that nothing plays it. Change that test and add this state to the file together:

```json
"quests.lullaby": {"mood": "lullaby", "priority": 10, "piece": "quests.lullaby", "stems": {"box": 0.29, "warm": 0.14}, "start": "now", "fade_in_ms": 2000, "fade_out_ms": 6000, "hold_ms": 9600}
```

- To change the lullaby, change it in `lullaby_box`, `lullaby_warm`, the four lines, `lullaby_answer` and `bell_song`.
