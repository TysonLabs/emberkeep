# Sparring mode v1: spec for the playtest

Design, 16 December 2026, by Emberkeeper (head of design). Written for engineering's blocker "the Sparring mode needs a spec" (Emberkeep 0.3.1).

Checked against `main` at 2cb6bd3 (0.3.1). Code facts below name their file. **Every behaviour number in this spec that is not taken from code is a starting estimate to tune in the playtest.** It is marked *(estimate)*.

Related design: `design/sparring/sparring_screens_v1.md` (EMB-18 screens and HUD states), `design/telegraphs/telegraphs_v1.md` (EMB-16), `design/animation/creatures/creatures_sparring_v1.md` (EMB-17), and HearthKeeper's `spring-enemy-attack-specs.md`, section 1 (content).
Related issues: #162 (action bar v2), #163 (telegraphs), #167 (release flash), #170 (creature poses), #131 (playground tool; Cinderhound bite question).

## 0. What exists today (from code)
- **Training grounds** (`internal/server/grounds.go`): a round arena, middle at (96, 96). Floor top at y 8. Sand in the middle out to 13 blocks from the middle; stone out to 18; a brick wall from 18 to 20, 4 blocks high. A player arrives at (96.5, 8, 88.5), facing the dummy, which stands in the middle at (96.5, 8, 96.5). The grounds are made new each server start and never saved.
- **T in the grounds** (`cmd/emberkeep/travel.go`): shows the prompt "[T] Leave" above the action bar, and T opens the "Training grounds" menu with "Go home" and "Close". T is the game's only interact key (E and Q are sidestep).
- **Esc menu** (`cmd/emberkeep/menu.go`): Resume, Codex, Progress, Achievements, Challenges, Settings, Save and Exit. It never pauses the server or other players.
- **Player health** (`cmd/emberkeep/hud.go`): 100 when whole. "The server does not hurt players yet", so player damage, downed and health on the server are new work.
- **Player blows** (`internal/combat/combat.go`): Swing 10 damage, reach 4.5 blocks, 130° arc; Shield slam 25 damage, 6 × 3 block rectangle, 6 s wait. The dummy has 100 health and is whole again at once (`internal/server/fight.go`).
- **Movement** (`internal/physics/physics.go`, blocks per second): walk 9, sprint 14, dodge roll 19 for 0.42 s, next roll 1.3 s after the start of the last.
- **Cinderhound** (`internal/creature/hound.go`): the only creature built in. Its code has a bite: wind-up 0.28 s, strike 0.10 s, recover 0.34 s, reach 2.4. Trot 7.
- **Players**: a party is one to four players (`docs/design.md`). A server's capacity is the number of players who may have land: default 12, at most 18 (`internal/server/server.go`, `worldgen.MaxPlayers`). Capacity is not a party size, so Sparring uses the party size: **1 to 4 players**.
- **Sparring HUD parts** (`cmd/emberkeep/sparring.go`): wave dots and clean-dodge counter are built, shown only by `-sparring` on a screenshot.

## 1. Place, start and leave
**Decided:** Sparring happens in the existing training grounds, in a marked sparring area.

- **Sparring area:** the sand circle, the middle (96.5, 96.5) out to 13 blocks. No new map.
- **Sparring ring:** a flat ring on the sand, 2.5 blocks in radius, centred on the middle (96.5, 96.5), drawn as a 0.15 block wide line in gold #D9A441 at 70% *(estimate on width and opacity)*. It marks where Sparring starts. The dummy stands in its middle.
- **Start:** a player standing inside the ring sees a prompt "[T] Spar" in place of "[T] Leave", in the same place and style as the existing prompt. T opens the "Ready to spar?" screen (`sparring_screens_v1.md`, section 1). Outside the ring, T works as today.
  - The dummy is not removed; it stays as the thing to practise on outside Sparring.
  - First visit: Start leads to the teaching card, then "Go!" starts wave 1. Later visits: Start begins wave 1, and "How to play" opens the teaching card.
- **During Sparring:**
  - The "[T] Leave" prompt and the "[T] Spar" prompt are both **hidden**, and T does nothing. This follows engineering's note on #163 that the prompt sits over the player's feet and would cover telegraphs.
  - The dummy is hidden while Sparring runs, so it is not in the way and cannot be hit.
- **Leave:**
  - "Back to hearth" on the "Ready to spar?" screen or the end screen ends Sparring and returns the player to the grounds, standing where they were, outside Sparring. The player stays in the training grounds; the words are HearthKeeper's and are kept as decided.
  - The Esc menu gets a new row **"Leave sparring"**, placed above "Save and Exit", shown only during Sparring. It ends Sparring the same way, with no end screen.
  - After leaving, "[T] Leave" works as today.
- **Leave in co-op** (#177, design answer to engineering):
  - Only the player who picks "Leave sparring" leaves. Everyone else keeps playing, and the run ends when nobody is left in it.
  - Creatures already in the current wave stay as they are. The next wave is sized for the players still in the run (the same +1 Sproutling per extra player, capped at +2). If a player leaves during a "Wave N" banner, the wave being announced shrinks, because none of its creatures exists yet (#177, question 12).
  - If the player who left was downed, they just leave. Nothing changes for the others.
  - The leaving player goes back to the training grounds as usual. They do not get an end screen; only players who finish see "Sparring done!".
  - A player who leaves can rejoin through the ring prompt only once the current run is over.

## 2. Waves
**Decided:**

| Wave | Creatures (1 player) | Lesson |
|---|---|---|
| 1 | 2 Sproutlings | step off a marked spot |
| 2 | 1 Cinderhound | step sideways out of a line |
| 3 | 1 Cinderhound and 2 Sproutlings | overlapping shapes |
| 4 | Brambleback, "Bonus!" | **out of the first playtest**, kept behind a flag (appendix A) |

- The HUD shows **3 wave dots**.
- A wave ends when every creature in it is defeated. Defeated creatures fade out over 400 ms *(estimate)*.

### 2.1 Spawn points
Positions are offsets in blocks from the middle of the grounds, (96.5, 96.5). +Z is away from the arrival point. All points are on the sand, at least 6 blocks from any player who starts in or near the ring.

| Point | Offset (x, z) | Used by |
|---|---|---|
| N | (0, +10) | W2 Cinderhound; W3 Cinderhound |
| NE | (+7, +7) | W1 Sproutling 1; W3 Sproutling 1; extra Sproutling for player 2 |
| NW | (−7, +7) | W1 Sproutling 2; W3 Sproutling 2; extra Sproutling for player 3 |
| E | (+10, 0) | extra Sproutling for player 4 |

- Each creature faces the middle when it appears.
- If a spawn point is less than 6 blocks from a player (for example a player who walked to the edge), move that creature to the free point farthest from all players. If none is 6 blocks or more away, use the farthest one anyway.
- **Spawn cue:** the creature appears at once, small (scale 0.6), and grows to full size over 600 ms *(estimate)* while a pale ring #FFF4DC at 60% shows on the ground under it, 1.2 blocks in radius *(estimate)*. The ring's band is 0.12 blocks wide, and the ring fades out over the last 150 ms of the cue (confirmed with engineering, #177). During the cue it cannot move, attack or be hurt. After 600 ms it is active.

### 2.2 Between waves
Times from the moment the last creature of the wave is defeated:

| Time | What happens |
|---|---|
| 0–400 ms | defeated creatures fade out |
| 400 ms | "Wave clear!" banner slides in (240 ms in, 2000 ms hold, 200 ms out; see screens spec, section 7). The cleared wave's dot fills |
| 2840 ms | "Wave clear!" is gone (2440 ms on screen, like every other banner). Breather: 1300 ms *(estimate)* with no creatures; players can move and heal is not needed |
| 4140 ms | "Wave N" banner with the enemy pictures slides in (same 240 / 2000 / 200 ms) |
| 6580 ms | "Wave N" is gone. The next wave's creatures appear with the 600 ms spawn cue |
| 7180 ms | creatures active |

Total gap from the last defeat to the next wave being active: about 7.2 s *(estimate; the breather is the part to tune)*.

Changed 16 December 2026 after engineering's questions on #177: "Wave clear!" is 2440 ms like every other banner, and the breather is 1300 ms, so "Wave N" still starts at 4140 ms.

### 2.3 Start of wave 1
After "Go!" (or Start on later visits): "Wave 1" banner (2440 ms), then the spawn cue (600 ms). About 3.0 s to active.

### 2.4 Win
- After the last creature of wave 3 is defeated: "You did it!" banner (2440 ms), then the end screen "Sparring done!" with the embers earned (`sparring_screens_v1.md`, sections 5 and 6).
- Embers are **a score for this session only**, not saved rewards (design's answer to the screens spec question 5; to confirm with HearthKeeper).
- Thresholds for 3 waves: 1 ember for finishing, 2 embers at 4 clean dodges, 3 embers at 8 clean dodges (HearthKeeper's proposal, to tune).
- Each player has their own dodge count and embers.
- "Again" starts a new run from wave 1 with one press, skipping the start screen. The teaching card does not show again. Dodge counts and health reset; health back to 100.
- "Again" includes only the players still on the end screen. Watchers and players who left earlier are not pulled in; they join through the ring prompt (#177, question 13).
- The end screen goes back to the grounds after 30 s, or once everyone on it has picked, so a player who stays on it cannot keep others from starting a run (#177, question 14).

### 2.5 Downed and "losing" (gentle, for kids 6+)
There is **no lose screen and no failure state**. Nobody is sent away and nothing is taken.
- A player whose health reaches 0 is **downed**: they kneel or sit where they are, cannot move, swing or be hurt, and see "Up you get!" (`sparring_screens_v1.md`, section 4.5). No count, no timer shown, nothing lost. "Up you get!" shows the whole time the player is down, is held at least 1500 ms, and fades when they get up (#177, question 1).
- **Downed pose, placeholder for the playtest** until a proper downed pose is designed (#177, question 4):
  - 0–250 ms from going down: the body lowers 0.4 blocks to a sit, with a 10° tilt back and the arms down.
  - While downed: a slow sway of ±3° on a 1.6 s loop.
  - Getting up: the reverse of the fall over 300 ms. The 1500 ms of not taking damage starts after that.
- After **3000 ms** *(estimate)* the downed player pops back up at the **edge of the sparring ring**, at the ring point nearest to where they fell, with **50 health** (half) *(estimate)*. They are safe from harm for 1500 ms *(estimate)* after getting up. A player who gets up **faces the middle**, so they can see the creatures and any telegraph coming at them (#177, question 15).
- Their clean-dodge count is kept.
- Creatures that targeted the downed player pick another player who is up (section 3.1).
- **All players downed at once** (in solo, the one player): the wave does not restart. Every downed player gets up together after 3000 ms, at the ring edge, each with 50 health and 1500 ms of safety. The creatures in the wave stay, keep the health they had, and wait at their places without attacking for 2000 ms *(estimate)* after the players are up, then carry on. The run goes on to the end screen as usual. So a young player always reaches "Sparring done!" and at least 1 ember.
- A co-op friend sees the cream heart and the downed player's name over their head (`sparring_screens_v1.md`, section 4.6, proposed).

### 2.6 Retry
"Again" on the end screen is the only retry, and it takes one press.

## 3. Creature behaviour
Common rules:
- **Distances** are blocks, measured between middles on the ground. **Speeds** are blocks per second.
- **Target pick:** nearest player who is up. **Stickiness:** a creature keeps its target unless another player who is up is at least **2 blocks** *(estimate)* closer, and it re-checks at most every **1000 ms** *(estimate)*. It also re-checks at once when its target is downed or leaves.
- **Attack aim is locked** at the start of the wind-up, at where the target stood then. The telegraph never moves once shown (telegraphs spec, section 1).
- **A hit during a wind-up does NOT cancel the attack. The telegraph is a promise.** Hits during the wind-up still do damage and still show hit feedback, but they do not interrupt, stagger or delay the attack. The telegraph's cancel fade is used only if the creature is **defeated** during its wind-up: then the attack stops and the shape fades over 120 ms with no flash.
- **Open window:** after the hit, the creature is open (stars cue, EMB-17). Hits in the open window do normal damage. *(Estimate: no bonus damage for open hits; the opening is about timing, not extra harm.)*
- **Hits outside the open window** do normal damage too, so a kid who swings early is not punished, only less efficient.
- **Separation:** creatures keep at least 1.2 blocks *(estimate)* between their middles, and never walk through players.
- **Keep inside:** creatures stay on the sand, within 12.5 blocks of the middle.

### 3.1 Sproutling (Seedling Hop)
| Item | Value |
|---|---|
| Model | does not exist yet; stand-in on the EMB-17 sheet (#170) |
| Health | **20** *(estimate)*: 2 swings of 10 |
| Damage | **8** *(estimate)*, Light |
| Move | hops toward its target at **4 blocks/s** *(estimate)* |
| Attack range | starts a wind-up when its target is within **5 blocks** *(estimate)* and its cooldown is over |
| Circle placement | centred where the target stood at wind-up start; radius 1.5 |
| Timings (approved) | wind-up 1000 ms: squash 0–600, leap 600–1000, hit 1000; open 1000–2300; recover to 2700 |
| Cooldown after recovery | **2000 ms** *(estimate)* before it may start the next wind-up |
| Full cycle | 2700 + 2000 = 4700 ms, plus the time to get in range |

### 3.2 Cinderhound (Ember Lunge)
| Item | Value |
|---|---|
| Model | exists (`internal/creature/hound.go`) |
| Health | **30** *(estimate)*: 3 swings of 10 |
| Damage | **12** *(estimate)*, Medium |
| Move | trots in a loose circle around its target at **5 blocks/s** *(estimate)*, keeping about **5–7 blocks** away *(estimate)*, until it attacks |
| Attack range | starts a wind-up when its target is within **6 blocks** *(estimate)* and its cooldown is over |
| Strip | 6 × 1.5, from the hound's middle toward where the target stood |
| Timings (approved) | wind-up 800 ms: crouch 0–550, lunge 550–800, hit 800; open 800–2200; recover to 2600 |
| Cooldown after recovery | **2500 ms** *(estimate)* |
| Full cycle | 2600 + 2500 = 5100 ms, plus the time to get in range |
| **Bite** | **The Ember Lunge replaces the old 280 ms bite. There is no separate bite.** The bite motion, if kept at all, is only the snap at the end of the lunge (HearthKeeper: "the bite is the end of the lunge"). The lunge hits everything in the 6-block strip, so the 2.4-block bite reach no longer applies. This settles the bite-timing question on #131 and #170 |

### 3.3 Damage to players, in context
Player health is 100. A Sproutling hit takes 8, a Cinderhound hit 12 *(estimates)*. A full-health player takes 12 Sproutling hits or 8 Cinderhound hits to be downed, so being downed is uncommon, and when it happens it is gentle (section 2.5). This fits HearthKeeper's rule that no single spring attack knocks down a full-health player.

Shield slam does 25, so one slam plus one swing beats a Cinderhound, and one slam beats a Sproutling. That is fine for the playtest; watch it in tuning.

## 4. Co-op
- **Players:** 1 to 4, the party size in `docs/design.md`.
- **Who starts:** any player in the ring can open "Ready to spar?" and press Start. Every player in the training grounds joins that run. Players on the land do not.
- **Scaling:** waves get slightly bigger with more players: **+1 Sproutling in wave 1 and in wave 3 for each player past the first**, capped at **+2 Sproutlings** per wave *(estimate)*.

| Players | Wave 1 | Wave 2 | Wave 3 |
|---|---|---|---|
| 1 | 2 Sproutlings | 1 Cinderhound | 1 Cinderhound, 2 Sproutlings |
| 2 | 3 Sproutlings | 1 Cinderhound | 1 Cinderhound, 3 Sproutlings |
| 3 | 4 Sproutlings | 1 Cinderhound | 1 Cinderhound, 4 Sproutlings |
| 4 | 4 Sproutlings | 1 Cinderhound | 1 Cinderhound, 4 Sproutlings |

- Wave 2 stays 1 Cinderhound at every size.
- **Creature health does not scale.**
- Each player has their own dodge count and embers.
- A player who leaves the server during Sparring is removed from the run; the run goes on for the others. A player who joins the grounds during a run watches and joins at the next "Again" or next start *(estimate; engineering may choose otherwise)*.
- The pause menu never pauses the others, as today.

## 5. Clean dodges
- **As built, confirmed** (#177, question 17): a clean dodge counts when the player was **up** and **inside** the attack's ground when the wind-up started, and was **not hit** when it landed.
- A roll out of a shape counts as a clean dodge (accepted).
- Attacks aimed while the player was already outside do not count.
- Each shape that hits counts on its own; a player hit by a shape gets no count for it.
- "Nice moves!" comes every 3 clean dodges in a row. Getting hit ends the row, and so does being downed. Only a clean dodge adds to it (#177, question 2).
- The counter, "+1" with the roll arrow, and "Nice moves!" every 3 in a row are in `sparring_screens_v1.md`, section 4.4.

## 6. HUD and screens (EMB-18)
Use the EMB-18 screens exactly as in `design/sparring/sparring_screens_v1.md`:
- "Ready to spar?" (first visit and later visits with "How to play"), teaching card, wave banners, "Wave clear!", "You did it!", wave dots, clean-dodge counter, "Up you get!", the co-op friend view, and the end screen.
- Pictures in `design/sparring/review/`: `sparring_ready_1280x720.png`, `sparring_ready_later_1280x720.png`, `sparring_teaching_1280x720.png`, `sparring_hud_states_sheet.png`, `sparring_hud_friend_view_1280x720.png`, `sparring_end_sheet.png`, `sparring_end_3_embers_1280x720.png`.
- The HUD during Sparring is the approved action bar v2 with health at bottom left, 3 wave dots and the clean-dodge counter; the mode pill is hidden.
- New in this spec: the "Leave sparring" row in the Esc menu, and the "[T] Spar" prompt. "Leave sparring" uses the menu row style of the existing rows.

Open questions from the screens spec, carried over:
1. ~~Is the stretch wave (wave 4) on in the playtest?~~ Answered: out, behind a flag (appendix A).
2. Can the HUD draw a world-anchored marker (heart and name) over another player, and does it scale with distance? *(engineering)*
3. Does a co-op friend see the downed player's "Up you get!" too, or only the heart and name? Design proposes: only the heart and name. *(engineering to confirm it can do this)*
4. Where is "seen the teaching card" stored (per player, per save)? *(engineering)*
5. Are the embers saved rewards or a score? Design: a score for this session only. *(HearthKeeper to confirm)*
6. Confirm the motion timings in the screens spec, section 7, which are proposals. *(engineering)*

## 7. Audio (EMB-19)
Audio comes later and **does not block the playtest**. Ship Sparring without new Sparring sounds; existing sounds (hits, swings) stay as they are.

## 8. Server events
As engineering proposed on #163 and #170: the server sends each creature's wind-up start (creature, shape, aim, length), the hit at the end of the wind-up, open start and open end, and a cancel only when the creature is defeated during its wind-up. The same events drive the telegraph (#163), the poses (#170), the stars and clean-dodge counting. Also needed: spawn, defeat, player health changes, downed and up, wave start and clear, run end.

## Appendix A. Wave 4, Brambleback ("Bonus!"), behind a flag
Out of the first playtest. Kept behind a flag (for example `-sparring-bonus`, engineering's choice), off by default. When on, the HUD shows 4 dots, and the thresholds are 1 ember for finishing, 2 at 5 clean dodges, 3 at 10.
- Wave 4: 1 Brambleback, spawned at N (0, +10). Banner "Wave 4" with the "Bonus!" tag.
- Model: does not exist yet; stand-in on the EMB-17 sheet.
- Bramble Roll: strip 8 × 2 from its middle; wind-up 1000 ms: tuck 0–600, roll 0 to 8 blocks over 600–1000 (keys 0, 2, 8 blocks at 600, 800, 1000), hit 1000; open belly-up 1000–3000; recover to 3500.
- Health **40** *(estimate)*: 4 swings. While curled (wind-up and roll) hits bounce off the shell with a clonk and do no damage; hits while belly-up do normal damage.
- Damage **12** *(estimate)*. Move **3 blocks/s** *(estimate)*. Starts a wind-up within **8 blocks** *(estimate)*. Cooldown after recovery **3000 ms** *(estimate)*.
- Target pick as section 3.

## Appendix B. Engineering checklist
- [ ] Sparring ring on the sand at the middle of the grounds; "[T] Spar" prompt inside it.
- [ ] "Ready to spar?" screen, teaching card (first time only, "How to play" later), end screen.
- [ ] Hide "[T] Leave" and "[T] Spar" during Sparring; T does nothing; hide the dummy during Sparring.
- [ ] "Leave sparring" row in the Esc menu, only during Sparring.
- [ ] Waves 1–3 as in section 2; wave 4 behind a flag, off.
- [ ] Spawn points, the 6-block rule, and the 600 ms spawn cue.
- [ ] Between-wave timing: fade, "Wave clear!", breather, "Wave N", spawn.
- [ ] Sproutling model and Brambleback model (for the flag), creature poses (#170), telegraphs in game (#163).
- [ ] Creature AI: target pick with stickiness, movement, attack range, cooldown.
- [ ] Ember Lunge replaces the bite.
- [ ] Hits during wind-up do damage but do not cancel.
- [ ] Player health on the server, creature damage, downed, "Up you get!", get up at the ring edge, all-downed rule.
- [ ] Clean-dodge counting, per player.
- [ ] Co-op: 1–4 players, Sproutling scaling, health not scaled.
- [ ] Embers as a session score; "Again" restarts with one press.
- [ ] Server events for wind-up, hit, open, defeat, downed and waves.
- [ ] No new Sparring audio.

## Appendix C. Engineering answers recorded (16 December 2026, #177)
- A heart and name can be drawn over another player; the marker stays one size and hides past a set distance. A friend sees only the heart and name; "Up you get!" shows only to the downed player.
- "Seen the teaching card" is saved per computer, in the game's settings file. Fine for the playtest.
- The wave-dot pop is 200 ms.
- The Sproutling uses the stand-in model, with the same bone names. The Brambleback body waits until wave 4 is wanted.
- A player who joins mid-run watches but still sees the run's HUD. Fine for the playtest.
- "You did it!": the 400 ms fade, then the 2440 ms banner, then the end screen (2840 ms in all). OK.
- The bonus wave stays a setting in code for now; no host option yet.
- Dropping the Cinderhound's 0.1-block draw-back before the lunge is fine for the playtest. Dust puffs go on the polish backlog (#168); the dizzy sound comes with audio.
