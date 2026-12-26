# User interface standards

How every screen of Emberkeep looks and behaves: the game's HUD and menus,
and the launcher. A session that builds or changes any screen reads this
first.

**Status.** These are standards and plans. The UI kit is built, and little
uses it yet. The launcher has its new shell (sidebar, version status,
backdrop) on the kit, and its screens of today still draw flat buttons in
a pixel font inside it. "What is built today" lists what there is.

**The direction is decided.** Tyson saw a mock-up drawn from this document
on 15 December 2026 and chose to keep its style: dark warm panels, gold
and copper accents, a serif for titles and a condensed sans-serif for
text. That mock-up is the reference for the look. See "The approved
mock-up".

**Where this came from.** Tyson's design feedback of 15 December 2026: a
written standard, two pictures of game menus, and two pictures of a new
launcher. The pictures are in "Reference pictures". The standard is
recorded as given. Where a picture shows something that the
[game design](design.md) has decided differently, the game design wins:
see "Where the pictures and the game design differ".

## How to use this document

- **Building a screen:** take a work package from "Work packages". Each
  says what it needs first and whether it can start now.
- **A number or colour you need is missing:** add it to "Tokens" in the
  same pull request. Do not put a one-off value in a screen.
- **A choice is listed under "Open decisions":** it is Tyson's. Build what
  does not depend on it, and ask.
- **Changing a standard:** change this document in the same pull request.

## The idea

A refined fantasy HUD that could sit in a voxel world.

- Clean, slightly stylised panels with soft edges and a little depth.
- **Not voxel UI.** Blocky panels and pixel letters hurt reading.
- **Not realistic either.** No leather, metal or parchment photographs.
- The UI belongs to the world and does not compete with it. The land stays
  the brightest and most detailed thing on the screen.

## Tokens

One set of values for the game, the launcher and the website: the slate look,
approved on #540 and brought into the game by #542. In the code they are
`ui.Slate` (`cmd/internal/ui/slate.go`), and the names below read from it
(`tokens.go`). They change there and here, in one place. **No** corner marks,
scrollwork, carved frames, wood or parchment.

### Colour

| Token | Value | Use |
|---|---|---|
| `panel` | `#161820` at 92% opacity | The body of every panel. Clear dark slate |
| `panelRaised` | `#20232C` | A slot, a field, a row inside a panel |
| `panelActive` | `#2E2A26` | A raised part that is selected |
| `slotHover` | `#242731` | A fighting bar slot under the pointer |
| `slotPressed` | `#1A1C24` | A fighting bar slot held down |
| `capFill` | `#14161C` at 94% | Under a fighting bar slot's key cap |
| `border` | `#7A633E` | The 1 px line of muted gold round a panel or a slot |
| `gold` | `#D9A962` | A menu's title, small headings, the selected outline |
| `copper` | `#B87235` to `#965522` from top to foot, edge `gold`, words `#FFFAF2` | The primary button, and `Positive`: a good next step such as Equip Weapon, Pick or Again |
| `warmGold` | `#E6B84C` | Gold over the world: stars, the trail, a dot that something waits |
| `ember` | `#FF8A24` | Danger and warnings only (#540, #542), as reds are. Never decoration |
| `sky` | `#5CC8FF` | The player's own waypoint, on the Map and over the world, and the trail to it (#633). A friend who is down, and Need heal! ([Pings](#pings), #609) |
| `text` | `#F5F2EC` | Primary text |
| `textDim` | `#A9ABB3` | Secondary text and labels |
| `textOnLight` | `#1A120A` | Text on gold, copper or ember |
| `danger` | `#EB7365` | Damage, low health, an error. Light enough to read on a panel over bright land |
| `dangerPanel` | `#3A1B17` | The body of a destructive button |
| `dangerText` | `#F2B8AE` | The words on a destructive button |
| `good` | `#6CC46C` | Up to date, learned, online |
| `better` | `#3CD070` | A number of a piece of loot that goes up against what is worn (#604), always with an arrow up and a plus sign |
| `worse` | `#F0717A` | One that goes down: a soft rose, always with an arrow down and a minus sign. Never orange or red |
| `ground` | `#14161C` | Behind everything, where there is no world |
| `well` | `#0F1116` | The empty part of a bar |
| `trail` | `#F5E8C1` | The part of a health bar just lost, before it eases out |
| `white` | `#FFFFFF` | The harm of a blow, over the world |
| `cream` | `#FFF4DC` | Result words in Sparring ("Wave clear!", "Up you get!"), and the heart and name over a friend who is down, always with a `ground` outline over the world |
| `scrim` | black at 45% | Drawn over the world behind a full-screen menu |

- Accents are warm gold or copper. Reds and earth tones are for damage,
  health and important states.
- Orange and red are never gear colours; they still mark danger and
  destructive actions, including Salvage.
- A piece of loot's rarity (#604) has its own five locked colours, always
  beside its badge: see [Loot on the ground](#loot-on-the-ground).
- Colour is never the only signal. A state also has a shape, an icon or a
  word, so the colour-blind modes in Settings need no redesign.

### Type

- A clear, slightly condensed sans-serif, or a clean fantasy-leaning face,
  that reads well at small sizes. **No decorative face for working text.**
- **The pixel font goes.** The launcher and the game use the graphics
  library's built-in pixel font today. Both move to the chosen faces.
- A serif display face, in gold, for the title of a menu only (EMBERKEEP,
  CHARACTER). A heading inside a menu is the sans-serif (#542).
- The faces are not chosen: see "Open decisions". A face must have a
  licence that lets it ship inside the game (such as the SIL Open Font
  License), and its licence file goes in the repository beside it.

| Token | Size at 100% scale | Use |
|---|---|---|
| `title` | 32 px | The title of a full-screen menu. The game menu's title MENU is set with 4 px between its letters (`ui.TitleSpacing`) |
| `heading` | 20 px | A panel's heading, a button's label |
| `body` | 16 px | Text, tooltips |
| `small` | 13 px | Labels, key hints, stack counts. Nothing is smaller |
| `pillText` | 15 px | The "2" on a slot that may be used again |
| `waitTime` | 33 px | The seconds of a wait, over a fighting bar slot |
| `tallyCount` | 28 px | The clean-dodge count; 33 px (`tallyPop`) while it pops |
| `harm` | 36 px | The harm of the player's own blow, over a target |
| `harmBig` | 44 px | Kept for a critical blow. Not used yet |

### Shape, depth and space

| Token | Value | Rule |
|---|---|---|
| `radius` | 12 px | **Every** panel, slot, button and field. A key cap, a chip and a box inside another (`ui.Inner`, so the corners nest) have 6 px (`ui.SmallRadius`) |
| `borderWidth` | 1 px, 2 px when selected | One weight for all panels |
| `shadow` | soft, 8 px, black at 40% | Under every panel. Or a very slight inner bevel. One style |
| `grid` | 4 px | Every padding and margin is a multiple of 4. Prefer 8, 16, 24 |
| `texture` | optional | A very light noise or paper grain on panels, so they are not dead flat |

**A panel** is its body and one 1 px line (`Panel`, and `SolidFrame` for a menu).
The nine-slice frame with gold corner brackets of #88 and #168 is gone (#542).

### Icons

- 32 to 48 px, one size within one screen.
- A clear silhouette that reads at a glance.
- Slightly stylised, and related to the voxel art of the characters and
  items **without being plain cubes**.
- The same icon for the same thing everywhere: the action bar, the skills
  menu, the map, tooltips.
- Icons are original work made for Emberkeep. The pictures here show a
  style; no icon is copied from them or from another game.
- A slot's icon on the fighting bar is 48 px. The Swing's and the
  Shield Slam's are pixel-art PNGs from design
  (`cmd/emberkeep/art/swing_48.png`, `cmd/emberkeep/art/shield_slam_48.png`),
  drawn with point filtering and scaled in whole steps only (48 px up to
  UI scale 1.75, 96 px from 2), so their pixels stay square. The Swing's
  is a steel sword angled up to the right, with a gold crossguard and a
  cream-and-gold swing arc (approved 16 December 2026, #162). The Dodge
  icon is the roll mark, drawn with shapes.

### Motion and time

| Token | Value |
|---|---|
| `tooltipDelay` | 150–200 ms |
| `hoverScale` | up to 1.04 |
| `fade` | 120 ms for a panel opening or closing |

"Reduced motion" in Settings turns off the camera shake, the hit-stop,
the game menu's 120 ms fade and the dodge's sweep (issues #88 and #124).
"Screen shake" in Settings turns off the camera shake alone, and keeps
the hit-stop (#205).
Design rule (16 December 2026): every UI motion follows it, including any
new scaling, sliding or sweeping.

- **Hover** never changes size. A hovered part brightens its fill or its
  edge only, with or without reduced motion. `hoverScale` above is not
  used.
- **The dodge** has no sweep with reduced motion: its ring is dim
  (#8A8178) while it recharges, and turns gold at once when it is ready.
- **A skill's wait** has no sweep with reduced motion: the icon is dimmed
  and the seconds show.
- **A refused press** does not shake the slot with reduced motion: its
  edge turns `danger` for 150 ms.
- **The wave dots and the clean-dodge counter** do not pop with reduced
  motion: they change colour only.
- **Sparring** with reduced motion: the wave banners fade but do not
  slide, the "+1" stands still and fades, and the end screen's embers fade
  in without growing. Its screens still fade in over 120 ms: fades stay,
  as simple opacity changes (screens spec, section 7).

## Interaction

| State | How it looks |
|---|---|
| Hover | Brighter, with a slight scale or a gold border |
| Selected or active | A gold or copper outline and a soft glow |
| Disabled | 40–50% opacity |
| Pressed | The hover look, moved down 1 px |

- **A slider** (`Kit.Slider`) is a line filled with gold up to a knob, in a
  box at least 44 tall that all takes the pointer. A press moves the knob
  there and a drag keeps hold of it until the button comes up, wherever the
  pointer goes; letting go uses nothing else. Hovered or held, the knob is
  white with a gold edge. The screen moves it by the keys, with `ui.Slide`,
  and marks it with the focus ring. There are no gamepad keys yet, as for
  every part of the kit.
- **Tooltips** come quickly (`tooltipDelay`): a dark panel with a clear
  title and a short description.
- **Keyboard and gamepad.** Every major panel is fully usable without a
  mouse: a visible focus, movement between controls, confirm and back.
- **Scaling.** The UI scales cleanly with the screen, and has a UI scale
  setting. Sizes in this document are at 100%. See "Window and scale".

### Window and scale

Decided by the design lead (issues #85 and #92). The full rules, with
mock-ups, are in the comment on #92.

**Built in the game (#85):**
- The window can be resized and maximised, down to 1024 by 600. F11, or
  Alt+Enter, makes it full screen without a border, and back.
- Its size, place and whether it was maximised are kept in `window.json`
  in the game's folder (beside `logs`; code in `cmd/internal/winkeep`,
  which the launcher shares), and the game opens that way next
  time. A window kept on a screen that is gone opens where the system
  puts it.
- **The game starts in full screen without a border**, on the monitor its
  window was last on. F11 and the launcher's Display choice change that,
  and it is kept as `windowed` in `settings.json`: `true` for a window,
  and left out by the game for full screen. Leaving full screen gives the
  window as it was kept, maximised if it was. The launcher starts in a
  window.
- **UI scale** = the window over 1280 by 720, snapped down to quarters,
  plus the **UI size** offset, never below 1 and never above 3, and never
  so large that a 1024 by 600 layout would not fit (`ui.AutoScale`). It
  is worked out each frame.
- **UI size** (#168, item 3) is a setting in Settings (GRAPHICS): Auto
  (the default) adds nothing, Small −0.5, Large +0.5 and Extra large +1
  to the scale above. The cap still holds, so a small window may have no
  room to grow: at 1280 by 720 or 1024 by 600 every size draws at 1, and
  at 1920 by 1080 Large and Extra large both draw at 1.75. A change shows
  on the next frame.

| Window | Scale | Design area |
|---|---|---|
| 1024x600 | 1.0 | 1024x600 |
| 1280x720 | 1.0 | 1280x720 |
| 1366x768 | 1.0 | 1366x768 |
| 1600x900 | 1.25 | 1280x720 |
| 1920x1080 | 1.5 | 1280x720 |
| 2560x1440 | 2.0 | 1280x720 |
| 3440x1440 | 2.0 | 1720x720 |
| 3840x2160 | 3.0 | 1280x720 |

- The faces are loaded at 64 px (text) and 128 px (titles), so text stays
  sharp up to scale 3.
- The HUD is pinned to the edges and corners, so it follows the window.
- A wider window shows more to the sides: the view is not capped at 21:9
  (an owner decision, open).
- Screenshots and `-bench` use a fixed 1280 by 720 window unless told
  otherwise, so that they are the same every time. `-screenshot … -window 1920x1080` (or `-size
  1920x1080`, the same, but to 3840x2160) takes a picture in another window
  (1024x600 to 5120x2880; `-bench … -window` measures in one), and `-ui-size extra_large` (or `small`, `auto`, `large`) at
  another UI size, to check a screen at another scale.

**Not built yet:**
- High-DPI: the window is opened without raylib's high-DPI flag, so on a
  Retina Mac it is drawn at the window's size in points and the system
  scales it up. Turning it on needs a check that the pointer and the
  drawing use the same units.
- **Escape** closes the top panel. Each full-screen menu shows its key
  hints (`ESC Close`), as the skills picture does.

### Layers

From the top down:

1. The action bar and critical combat elements. Always on top.
2. Tooltips and anything being dragged.
3. Full-screen menus: inventory, character, skills, map, settings. They
   draw `scrim` over the world, which stays faintly visible.
4. The world.

### Sound

Subtle and consistent: one sound each for open, close, hover and confirm.
Nothing loud or cartoonish, unless that becomes a deliberate tone. No
menu calls for its own sound: the sound's director sees what is open and
what changed ([Sound](audio.md), "The director"), and the kit counts what
the pointer does (`ui.Kit.Heard`). The sounds are the family `menus`.

## The game's screens

Build order, as given:

1. Action bar and basic inventory (the core loop)
2. Character pane (equipment and stats)
3. Skills menu
4. Map
5. Settings (may start small and grow)

### Action bar

**Decided: the action bar has two modes, and they are kept apart.**

| Mode | What its bar holds | Where it is used |
|---|---|---|
| **Fighting mode** | The skills of the weapon in the player's hands | In dungeons. Fighting is not expected anywhere else today |
| **Build mode** | Blocks | On the player's own land only |

- The two are distinct kinds of bar, so that they are easy to manage and
  never confused. **A slot belongs to one mode.** A block never sits on
  the fighting bar, and a skill never sits on the build bar.
- **One bar is on screen at a time.** The mode is always named beside the
  bar, in words, and the key that changes it is shown. In Sparring the
  mode pill is hidden (decided 16 December 2026).
- **The key is shown with the mode it leads to.** Decided, 15 December
  2026: `[B] Fighting mode` at the right end of the build bar's first
  line, and `[B] Build mode` in the small mode pill over the fighting bar. Where build
  mode is refused the key is drawn dim. While a skill is aimed the pill
  shows how to use it and put it away, and the key is left out.
- **B changes the mode.** Decided.
- **Build mode is refused away from the player's own land.** Decided.
  Pressing B there does not change the mode, and the game says why in one
  short line.
- **Fighting outside dungeons is not planned.** Decided for now: no need is
  seen for fighting mode outside a dungeon. **If monsters or combat are
  ever added to the open world, a fight ends build mode:** a player who
  is attacked while building is put in fighting mode.
- The block hotbar of today is the build bar. The fighting bar is built
  with the weapon's skills: see "What is built today".
- Each mode has its own code and its own settings: a change to one does
  not touch the other.
- **The build bar takes the pointer** (issue #81). While the pointer is
  free (any view, no menu, while Left Alt is held (#318), see
  "Build mode aim and preview" and "Fighting mode aim"), a slot under it
  looks hovered: its body 10% lighter and a 1 px gold edge. A left click on
  a slot picks it, as its number key does. A click that begins on a slot
  never breaks or places a block, and the world is not aimed at while the
  pointer is on a slot. The kit reads no key for this (`Kit.Hovers`), so
  Alt and typing stay the game's. Hover shows at once; the design's 80 ms
  ease is not built.
- **A place and a break show** (#280, the feedback part). On each place
  and each break of the player's own:
  - The right arm swings, short and on the upper body only,
    over the relaxed rest with empty hands (`build-swing.json`).
    Walking and running go on under it. Other players' bodies do not
    swing: their edits come with no player named.
  - A break throws up 8 small bits of the broken block's colour from the
    bottom of what broke (`build_break` in `emitters.json`). Effects Off
    shows none; Low keeps the cap of each hit.
  - Placed blocks pop in from 85% of their size to their whole size over
    60 ms (`build_pop` in `vfx.json`). The block is never missing and
    never drawn twice: the chunks round it keep their mesh until the pop
    ends. With Reduced motion there is no pop.
- **The fighting bar takes the pointer too** (design answer on #81),
  while Left Alt frees the mouse (#284): a slot looks hovered (`slotHover` body,
  1 px gold edge), and a left click on a skill's slot aims that skill, as
  its number key does (not during its wait). A click on any slot of the
  bar never swings, and a right click there puts nothing away. A click on
  the Swing or Dodge slot does nothing. With the mouse free, a click on
  the world does nothing either; letting go of Alt captures the mouse
  again.
- **A press of a waiting skill is refused, and shows it** (design answer
  on #83). Its key, or a click on its slot, while the skill waits does
  not aim it: the slot shakes 3 px left and right twice over 200 ms, and
  its countdown flashes white for 150 ms. With reduced motion it does not
  shake: its edge turns `danger` for the 150 ms. No text is shown.
  Pressing the skill that is aimed still puts it away. The press
  sounds `menus.refuse`, a soft double knock.
- **A name never runs into its neighbour's.** The slots are 72 units apart. A
  skill's name wider than that ("Straight Through") takes two lines of
  `small`, whole (`ui.NameLines`).
- **A second press that is open shows.** While a skill may be pressed again
  (One Brick Short's last brick) its slot has a gold edge and glow, a gold
  name and a small gold 2 in its corner. Nothing moves, so it is the same with
  reduced motion.
- **A slot's tooltip is its Twist's line** when the skill has a Twist or its
  mastery, for the skill's own line may not hold for it.

**Build mode aim and preview** (#280, design decisions approved by Tyson
on 18 December 2026). Code: `cmd/emberkeep/main.go` (`work`, `plan`,
`edit`), `buildinput.go`, `preview.go`, `internal/build/brush.go`.

- **Build mode aims from the middle of the screen.** The
  mouse is captured: it turns the
  character and the camera together, and A and D run to the side.
  Fighting mode does the same since #284 ("Fighting mode aim"). B into
  build mode captures the mouse; holding Left Alt frees it, and letting
  go captures it again; a menu frees it.
- **The reticule** is at the middle of the screen: a
  light cross with a dark edge and a gap in the middle.
- **A press acts at once**, and a held button acts again every 0.2 s (5 a
  second), for breaking and placing alike. The rate is the same at any
  frame rate. A click that is pressed and let go within one frame still
  acts once. A press held across a mode change or a menu does nothing.
- **Chipping lasts while C is held.** The build bar's first line shows
  `[C] hold to chip`, and while C is held, `[C] chipping: left mouse knocks
  pieces off` (or `[C] chipping` where the bar is narrow) in place of the
  brush.
- **The preview** shows what the next break and the next place change,
  exactly: the edit and the preview are worked out by the same function.
  - A break: a frame round the outside of the blocks it takes, a light line
    with a dark line just inside.
  - A place: a faint ghost of the cells it fills, cream with a gold edge
    (#637). While N is held to paint, in the chosen block's colour.
  - Refused, in danger orange `#FF5A1F`: a place into anyone's body (the
    whole ghost), cells that are not the player's own land or are on a road,
    and an aimed block up to 2 m past reach (the whole preview).
  - With a blueprint's slot of the bar chosen (#311), or a box copy being
    pasted, the preview is the ghost of the whole
    copy in its own blocks' colours, see-through (alpha 150 of 255, drawn
    with the thumbnails' plain shader, `cmd/emberkeep/ghost.go`), with the
    outline of its cells in gold and
    each cell that would not be filled in orange. Out of reach the whole
    copy is orange. Nothing shows for an empty slot. The arrow keys move
    it one block (away, back, left, right along the ground axis nearest
    the camera's way; at most 32 from the aim), Page Up and Page Down up
    and down; the move ends when the copy is placed or another slot is
    chosen. The bar's notes: G turn, Arrows move, Ctrl+Z
    undo, J flip.
  - With a small thing in hand (#459), its see-through ghost where a right
    click puts it, tinted cream with a thin gold frame; in danger orange when it cannot go
    there, with one short line over the bar that says why ("Try a wall",
    "Something is there"). Nothing is placed twice by a held button. R
    turns it, and so does G (#637), J flips it, and the arrow keys, Page Up and Page Down move it
    3 cm, as long as it is in hand.
  - A small thing pointed at has a frame of its own, and no block behind it
    has: the left button takes the small thing. A brush's break frames the
    small things that go with its blocks. A frame closes round a small
    thing as it is placed, for 0.18 s.
  - While N is held (paint), the box of what a right click changes, in the
    colour of the block in hand, and no break. The left button does
    nothing.
  - With a brush under a block (1/8, 1/4 or 1/2), the preview is one cube
    of that size for each: a frame round the cube a break takes, and a
    ghost of the one a place adds (43% fill). Either is orange when it
    would be refused, also when no small cube of it could go in. The build
    bar shows `[R] brush 1/8` (or 1/4, 1/2).
  - Nothing of a break shows while C is held, and nothing in fighting mode, or with nothing aimed at.
  - The preview stays on while a button is held.

**Fighting mode aim** (#284, owner decision, 18 December 2026). Code:
`cmd/emberkeep/fight.go` (`fightWork`, `fightButtons`, `skillKeys`),
`aim.go`, `main.go` (`wantsMouse`, `update`).

- **Fighting mode aims from the middle of the screen.** On the land and in the training grounds, the mouse is
  captured as in build mode: it turns the character and the camera
  together, and A and D run to the side. Every skill is aimed the way the
  camera looks. There is no left-drag camera, right-drag turn or tap rule
  any more.
- **The reticule** is the same mark as in build mode.
  Whether fighting mode should have a mark of its own is open for design
  (#284).
- **The attack button acts toward the reticule.** Most basic attacks start
  on the press. The Bow instead begins drawing on the press and shoots
  when it is let go; a press let go within 0.2 s is a quick shot. The
  combo, its windows and buffers, the forward step and the cancels are as
  before (#235, #243).
- **A shot goes to what the reticule is on** (#505): up at something on a
  tower, down from a wall, or level. What stands between the camera and the keeper does not count. A
  small lean helps toward the enemy nearest the reticule's line.
- **Skills.** A skill's key, or a click on its slot with the mouse free,
  aims it. The attack button fires it; so does letting go of its key after
  holding it 0.25 s or more (a shorter tap only aims, and a second tap
  puts it away). A right click or Esc cancels the aim, with no cooldown
  spent; with no skill aimed, the right button
  holds the Sword & Shield's block ([Movement](movement.md#the-held-block-and-the-perfect-parry)). Esc with no skill aimed
  opens the game menu.
- **Holding Left Alt frees the mouse**: the cursor comes back at the
  middle of the screen, the fighting bar takes the pointer, and a click on
  the world does nothing. Letting go of Alt captures it again. (Tab freed
  the mouse before the Game Guide; since 18 December 2026 Tab opens the
  Guide.) Menus, Sparring screens and travel
  free the mouse as before. B into fighting mode captures
  it. Keys 1 to 8 work either way.
- **A placed shape** (none yet) lands on the ground under the reticule,
  held to the skill's maximum range from the middle of the body. Aimed
  above the horizon, or past the range, it lands at the maximum range the
  way the camera looks (`placedAt` in `aim.go`).

**The fighting bar (action bar v2, #162).** Approved by Tyson on 16
December 2026; the full spec is `design/ui/action_bar_v2.md` on the
`design/ui-pass-1` branch. Sizes are at 1280 by 720 and multiply by the
UI scale. Code: `cmd/emberkeep/fightbar.go`, kit part `Kit.ActionSlot`,
layout `ui.FightRow`. The type on the bar and round it was raised on 16
December 2026 (design answer on #162): each mock-up size is divided by
0.85, so the game matches the mock-ups' look. Since the slate look (#542)
the tiles have icons only: the key is in the tile's foot, the name in its
tooltip, and Dodge is a small pill after them.

- **Slots:** the tiles are one row centred on the screen, with no panel
  behind them, their feet 16 from the bottom: Swing (`LMB`), then the four
  skill slots of the keeper's loadout (keys `1` to `4`, #371, see [Weapon
  skills](skills.md)). After them comes the Dodge pill (`Shift`), 68 by 28,
  level with their feet. Empty slots are not drawn: a skill not unlocked is
  not on the bar. A tile is 64 by 64, 8 from the next. A key is its slot's,
  whichever skill the keeper put there.
- **Each weapon's slots** (#321): the basic attack and the signature
  skill are the weapon's own: Swing and Shield Slam, Arrow and Rain of
  Arrows, Lantern Bolt and Burning Ground, Ember Wave and Ring of Embers.
  Each of the eight has its own 48×48 icon (`cmd/emberkeep/art`,
  `iconArt` in `icons.go`, #341). The Herb Satchel's six (#468: seeds off
  a trowel, a teapot and a cup, each with a sky plus, a green cloud, the
  weed in vines, a flower) are drawn by `cmd/skillicons` too. The sixteen skills of levels 2 to 8
  (#371 S5) have their own too, drawn by `cmd/skillicons` in the same
  palette and dark outline: each shows what happens (a shield under a
  gold arc, rings of sound round a shield, a sword in a full circle, a
  shield rushing behind chevrons; a jump back, three arrows in a fan, an
  arrow through two rings, an arrow in vines; a ring of flames, flames in
  a line, a ball of fire, a falling star; a warm glow with a sky plus, a
  sky shell with a plus, a sleepy cloud, a flame rising from a sky
  circle). Heals and wards keep the sky blue and the plus. Engineering
  drew them while design was out, for design to review. Each slot has a tooltip with
  its name and one line from the copy (the skill's note in its data; "Roll out of
  the way!" on Dodge), seen while Left Alt frees the pointer.
- **A slot:** `panelRaised`, radius 6, a 1 px `border` edge and a 1 px
  `ground` keyline outside it, and a soft shadow (8 px, black about 45%,
  3 px down). The middle of the icon is 23 px below the tile's top.
- **Key:** inside the tile, centred, its top 43 px below the tile's top: a cap
  18 high, `capFill`, 1 px `border`, the key in `small` strong `text`.
- **Dodge pill:** the roll glyph, 22 wide, and "Shift". Its edge is gold when a
  roll is ready; its wait is a shade that draws back to the left.
- **Potion slot** (#670): its own tile, in a place that does not move. See
  "Health Potions".
- **Mode pill:** 30 above the tiles, 22 high, fully round, `panel`:
  a copper dot, "Fighting mode", `[B]` and "Build mode". While a
  skill is aimed: a gold dot, "Aiming", `[LMB]` Use and `[RMB]` Cancel.
  The words and the keys are `small` strong (`Kit.KeyCapIn`).
  It is hidden during a Sparring run and in a dungeon, where there is no
  building (#324).

| State | Look |
|---|---|
| Ready | `panelRaised`, 1 px `border` edge, the icon in full colour |
| Hover | `slotHover` body, 1 px gold edge. No change of size |
| Pressed (its key held, or the pointer's button on it) | `slotPressed` body, 1 px gold edge, the icon 1 px down |
| Aimed (the Shield Slam after `1`, before `LMB`) | 2 px gold edge, a gold triangle 12 by 7 pointing at the slot 2 px above it |
| Cooldown | the kit's `Sweep` (black at 67%, clearing clockwise from the top) over the wait left, the icon at 80%, the seconds left rounded up in 33 px strong `text` with a 3 px outline, 2 px above the middle. It replaces the old drain from the top |
| Refused press | as above: a shake and a white flash; with reduced motion a `danger` edge |
| Dodge ready | the pill with a gold edge |
| Dodge waiting | the shade that draws back, no number. With reduced motion: no shade, the glyph dim until ready |
| Newly unlocked | 2 px gold edge and a gold glow (`Action.New`). Built in the kit; nothing unlocks a skill yet, so the game never shows it |

Not built, as the spec says they are not needed for Sparring: the
unavailable and out-of-range marks (no skill has a cost or a range check)
and the locked slot (locked slots are not drawn).

For both bars:

- **Where:** bottom centre, always visible.
- **Slots:** 8 to 12; 10 is recommended. The build bar has 8 today. How
  many the fighting bar has, beyond the four skills a weapon has in use,
  is open.
- **Size:** large enough that an icon reads at a glance. The key for a
  slot is clearly shown on it or under it.
- **Feedback:** a cooldown sweep, what a skill costs, and a clear "ready"
  state.
- **A second bar,** smaller or hidden by default, for consumables and
  utility. Optional.

### HUD

Decided with the design lead and the owner, 15 December 2026 (issue
#79). Sizes are at 1280 by 720.

- **In build mode only what is about building shows:** the build bar,
  and the lines that answer the player. The player's health, the dodge
  and the health over things are left out. The Game Guide's key hint
  (Tab) stays in both modes: it is how a player travels. So do the bar
  of buttons at the bottom right, and the Keeper Level, the XP line and the
  weapon in hand at the bottom left (#337, see "Character, Weapons, Inventory and
  Talents & Abilities").
- **The corners** (the slate look, #542): the quest line at the top right,
  the player at the bottom left, the action bar at the bottom centre and the
  menus at the bottom right. Nothing is ever over another part
  (`TestNothingOfTheHUDIsOverAnother`, in every window and UI size). **There is
  no small map:** the Map (M) shows the land, and a pin and the gold trail show
  the way to a quest.
- **The player's health,** in fighting mode: at the bottom left (`planVitals`
  in `hud.go`), 16 from the edge and 70 from the bottom. A slim bar 22 high and
  at most 280 wide, less where the action bar comes near, with "n / most" in it. After
  it stands the "Lv 6" pill, and under it a gold line 2 high, the Keeper XP.
  The Potion slot stands right of them. Green (`good`); below 25% it turns `danger` and pulses from full to 70%
  opacity and back each second. It keeps a `trail` of what was lost, as
  the health over a target does. Only Sparring and dungeons hurt the player: there
  the server's `PlayerHurt`, `Up` and `Vitals` set it. Elsewhere the bar
  is always whole. A ward (#371 S3: Ember Shield) shows as "+n", what it
  still takes, in sky `#58C4FF`, until it is used up or over.
  Over it, quiet, one above the other: the weapon in hand, a charm that is
  used, and in gold what a friend's skill gave the player (#480): "Fast 3" and
  "Hidden 2" with the seconds left, "Caught 2" with the shots kept. "Slow 2" is
  a creature's chill (#578).
- **Health Potions** (#670, `cmd/emberkeep/potions.go`): <a id="health-potions"></a>a
  tile of the action bar's own look, 16 left of where the longest bar begins.
  Its key is R, and it shows a round flask of sky `#5CC8FF` with a gold cork. Over it stands a
  pip for each charge: sky with a cream `#FFF4DC` edge, or hollow. Nothing of healing is ever red or
  orange. Engineering drew the look, for design to review.
  - *Waiting:* the dark sweep of a skill, for the second between drinks.
  - *Healing:* a sky edge for the 3 s, and on the health bar the health still to come in
    pale sky, with a soft sky light that goes along the bar. The rest has that
    light alone. With reduced motion the light stands still.
  - *Empty:* a grey, empty flask.
  - *Refused:* it shakes, with a cream edge for 0.25 s and the sound of a refusal. With no charges
    or full health a line says why. Reduced motion has only the edge.
  - *Charges come:* the full pips are cream for 0.6 s.
  - *A drink on the body:* a soft sky flash of 0.45 s and small cream motes that
    rise for the 3 s. Everybody sees it. Reduced motion has no motes.
- **Health orbs** (#670, `cmd/internal/impact/orbs_draw.go`): a sky droplet with a cream core and a gold
  rim, 0.6 blocks high, that bobs a little over a small pool of light. In its last 5 s it dims to 40%
  and back once a second. One taken flies to its keeper in 0.25 s. They are drawn see-through
  and under every danger mark, so none is hidden.
- **Notches of a boss's bar** (#670): at 75, 50 and 25% a sky line with a
  droplet's dot under it, dim once the health is past. The Obsidian Gargoyle has none.
- `-potion-demo orbs`, `drink`, `empty`, `refused` or `rest` with `-screenshot`
  shows each of these.
- **The dodge,** in fighting mode: the small pill after the fighting bar's tiles.
  Its look is in "Action bar".
- **The reticule,** in both modes: the light cross with a dark edge at
  the middle of the screen, where the camera looks. It is what the player
  aims with (#280, #284; see "Fighting mode
  aim").
- **Sparring** (HearthKeeper's playtest slice, #162) adds two parts to
  the bottom right, over the bar of buttons, and end where it ends
  (`sparringAt` in `cmd/emberkeep/sparring.go`). They show during a Sparring run, and the
  server's events drive them (see "Sparring" below). `-sparring` (with
  `-screenshot -fight`) shows them with sample values, and without the
  mode pill.
  - **Wave dots:** one dot a wave, 16 px across, 8 apart: three,
    or four when the bonus wave is on (the run's `Waves`). Cleared:
    `gold`, 2 px `ground` edge. The wave being fought: #14110F at 69%, 2 px
    `text` edge. Waves to come: the same fill, 2 px `textDim` edge. A dot
    that is cleared pops (1 to 1.25 to 1 over 200 ms), when "Wave clear!"
    comes in. No text.
  - **Clean-dodge counter:** a pill 72 by 32 under the dots (`panel`, 1 px
    `border`), a 22 px gold roll mark and the count in 28 px `text`. On a
    clean dodge it grows to 78 by 36 with a 2 px gold edge and a gold
    count in 33 px, and back, over 180 ms with an ease-out; the count
    grows and shrinks with the pill. With reduced motion it does not
    grow; the count is gold for 400 ms. The count is the server's
    (`Dodged.Count`).
  - **"+1":** on a clean dodge, a 28 px gold roll mark and "+1" (28 px
    gold, 3 px outline) rise 32 px from 70 px above the counter over
    900 ms, fading in over the first 80 ms and out over the last 200 ms.
  - **"Nice moves!":** every 3 clean dodges in a row (being hit or
    downed ends the row; only a clean dodge adds to it), a panel 40 high with a 1 px gold edge and 24 px gold words,
    112 px above the counter, inside the screen: 120 ms in, 1200 ms, 200 ms out.
- **Debug text** (the keys, the frame rate, the gear set, whose land
  this is, and where you stand as a quest file says it) is hidden at the start. F3 shows and hides it. While it is
  hidden, "F3 debug" shows at the bottom left in `textDim` at 70%, with a
  thin dark outline. The design asked for 40%, which could not be read
  over sand.
- **Land border label** (issue #82): while the border of the player's
  land shows, "Your land border", an `H` key cap and "hide" show at the
  top centre, 150 px from the top. A panel (`panel`, 86%) with a 2 px gold
  edge, 32 px high. It fades in over 150 ms and out over 200 ms. It shows
  in both modes. H only ever shows the player's own border, so the label
  always says "Your". The design asked for an 8 px corner; it uses the
  kit's one radius, 6 px. Kit part: `Notice`.
- Text on the HUD that lies over the world, such as the quest line, has a
  dark outline so it reads over bright ground.

### Loading screen

(#545.) The window opens on it before anything else is done, and it stays
until the player comes into the world. Code: `cmd/emberkeep/loadscreen.go`
(the screen) and `arrival.go` (when the player comes in).

- **Look:** a picture that fills the window (`art/loading/keep.jpg`, a
  stand-in made with the game), and a plain panel 640 by 132, centred, 48 px
  over the bottom: what is being done (20 px strong), a bar in `ember` 16 px
  high, and a tip (16 px, `textDim`), one a start.
- **Steps:** "Making the land" or "Joining the world" (to 40% of the bar),
  "Building the land" (to 90%, by the chunks drawn) and "Adding the last
  details" (to 100%). The bar never goes back. Where nobody can say how far
  a step is, a light goes along its part of the bar; not with Reduced motion.
- **Coming in:** by itself, with a fade of 300 ms, when all the land is drawn
  and the plants and the fine detail near the player are there. The wait for
  what is near ends after 8 s at the start and 3 s after a travel. The land
  is always waited for.
- **Travel:** the screen is dark at first, and the loading screen shows when
  it takes more than 0.6 s.
- **Input:** nothing is pressed in the world before the player is in.
- **Loading that stops:** the panel says so, with a "Close the game" button.
- **Safety:** the server keeps a player who has joined from harm on the land
  until their game first says where they stand, for 60 s at most.
- **Pictures:** `-screenshot` with `-menu loading`, `loading-join` or
  `loading-stopped`.

### Sparring

The screens of Sparring (EMB-18), from
`design/sparring/sparring_screens_v1.md` and the pictures in
`design/sparring/review/` on the `design/ui-pass-1` branch. Code:
`cmd/emberkeep/sparscreens.go`; the pictures (teaching card, portraits,
embers, stars, crossed swords) are design's, in `cmd/emberkeep/art/`.
The server runs the run and tells every player in the grounds where it
is (`SparState`, protocol 4, see "Sparring (protocol 4)" in
`docs/architecture.md`); the game only shows it. Times on events are the
server's: the game turns them into its own with the smallest offset seen
since it came into the grounds, the same offset the creatures' cues use
(#185). Sizes are at 1280 by 720, in a frame
centred on the screen.

- **The ring:** a flat gold line (70%), 0.15 blocks wide, 2.5 blocks round
  the middle of the training grounds (96.5, 96.5), just above the sand.
  It is drawn whenever the player is in the grounds, under telegraphs.
- **The arena** has a dressed wall (banners, a tally slate, practice
  swords) and a plain floor, which hits carve (#459). See
  [Fine detail: dungeons and grounds](detail-halls.md).
- **"F Spar":** inside the ring the prompt says "Spar" with the F key instead
  of "Guide" with Tab, in the same place and style. F opens the Game Guide at
  Sparring, and its "Ready to spar?" button closes the Guide and opens
  "Ready to spar?". Outside the ring, in the grounds, the Guide's Sparring
  page says "Stand in the gold ring to start." The ring is half a block
  inside what the server accepts (`proto.SparReach`).
- **During a run** the "Tab Guide" and "F Spar" prompts are hidden and
  Tab does not open the Guide. The mode pill is hidden.
- **"Ready to spar?":** scrim, panel 520 by 304 at (380, 200), the title
  in 40 px `gold` title face, three 48 px portraits (Sproutling,
  Cinderhound, Brambleback), Start (280 by 64, primary, 24 px, the crossed
  swords 48 px before the word) and Back to hearth (220 by 48, quiet).
  Once the teaching card is seen: panel 520 by 392 at (380, 160) and a
  "How to play" text button (20 px gold, underlined, its box 160 by 48)
  that opens the card.
- **Teaching card,** the first time only: panel 1088 by 520, three
  pictures 320 by 220 with number badges (32 px, `capFill`, 2 px gold
  ring, a 20 px gold digit) and 28 px captions, "Step out of orange!",
  "Hit after it attacks!", "Roll to safety!", and Go! (240 by 64,
  primary, 28 px). The first Start leads to it; Go! starts wave 1 and
  keeps that the card is seen (`seen_sparring_card` in `settings.json`,
  per computer, for every world and server). Later, Start begins wave 1 at
  once.
- **Keys on these screens:** Enter is the main button (Start, Go!,
  Again), unless Tab has put the ring on another button. Esc is Back to
  hearth; on the teaching card it goes back to "Ready to spar?". The
  player's body stays and the mouse is free, as in the game menu. They
  fade in over 120 ms.
- **Start** tells the server where the player stands, then asks it to
  start (`Spar{SparStart}`). Every player in the grounds joins the run.
- **Wave banners:** a panel 64 high, centred, its top at y 72, 24 padding:
  the wave's creatures as 40 px portraits, 8 apart, then 16 before
  "Wave N" in 40 px `gold` Strong. Wave 4 has an ember "Bonus!" tag,
  75 by 28. "Wave clear!" (three pale stars) and "You did it!" (a lit
  ember) are `cream`. A banner slides in from 40 px above while it fades
  in (240 ms, ease-out), holds 2000 ms, and fades out (200 ms, ease-in).
  "Wave N" starts with the `SparBanner` phase, "Wave clear!" 400 ms into
  `SparClear` (when the cleared wave's dot fills), and "You did it!" with
  `SparWon`.
- **"Up you get!",** for the downed player only: a panel 96 high, its top
  at y 236, 2 px gold edge, the words in 56 px `cream` Strong. It
  fades in over 120 ms when the player is down, stays while they are
  down, and fades out over 200 ms once they are up, but not before it has
  held 1.5 s. No scrim, no count, no timer. While down the body does not
  move or strike. On `Up` the game moves the player's own body to where
  the server put it, facing the way it says, and the health is the
  server's.
- **Downed pose** (a placeholder until a drawn one comes,
  `cmd/emberkeep/sparpose.go`): over 250 ms the body lowers 0.4 blocks to
  a sit, tipped 10° back with the arms down; while down it sways ±3° on a
  1.6 s loop; getting up is the reverse over 300 ms (then the server's
  1.5 s of safety). It is laid over the animator's pose, for the player's
  own body and for other players the server says are down. Reduced motion keeps
  the sit and drops the sway.
- **A friend who is down:** over their head, a 32 px `cream` heart with a
  `ground` edge and their name below it (18 px `cream`, 2 px `ground`
  outline), 8 apart. It keeps one size at every distance and is hidden
  past 40 blocks or behind the camera. The friend's own HUD is unchanged,
  and only the downed player sees "Up you get!".
- **Health** in a run is the server's: `PlayerHurt` (with the bar's
  trail), `Up` and `Vitals`.
- **End screen, "Sparring done!",** on the `SparDone` phase: scrim, panel
  560 by 500 at (360, 112), three 96 px embers (lit for each earned, dark
  for the rest), the clean dodges (a 40 px roll mark and the number in
  36 px), a goal row while the next ember is not earned (a 24 px roll
  mark for each dodge it needs, gold for those done, then "have / need"),
  a 28 px `cream` line ("Well done, keeper!", "Great dodging!" or
  "Amazing! All three embers!"), Again (primary) and Back to hearth. Each
  lit ember pops from 0.6 to 1.15 to 1 over 320 ms while it fades in,
  180 ms after the one before; the goal row and the line fade in after
  the last lands. The embers are the server's (`Embers`), a score for
  this session; thresholds 4 and 8 clean dodges for three waves, 5 and 10
  with the bonus wave. Again asks for a new run, which closes the screen;
  Back to hearth and Esc leave the run. The server ends the end screen
  (`SparOff`) after 30 s, or once everyone has picked: the screen then
  closes and the player is out of the run, as after Back to hearth.
- **Leaving:** Back to hearth on the end screen, or the game menu's
  "Leave sparring" row, tells the server (`Spar{SparLeave}`). The player
  stays where they are in the grounds, the run they left is shown no
  more, and Tab opens the Game Guide again.
- `-screenshot … -grounds -spar-screen NAME` takes a picture of a screen,
  driven by the same events the server sends: `ready`, `ready-later`,
  `teach`, `wave1` to `wave4`, `clear`, `won`, `dodge`, `hurt`, `up`, `friend`,
  `end1`, `end2`, `end3`, or `duel-page`, `duel-asked`, `duel-count`,
  `duel-fight`, `duel-out` or `duel-over`. `-spar-at SECONDS` takes it that long after
  the event, to check a motion. It sets `-fight`.
- **Not built:** a drawn downed pose, and hover growing to 1.04 (hover
  never changes size, see "Motion and time").

### Friendly duels

A duel between keepers in the sparring ring (#635). Code:
`cmd/emberkeep/duel.go`; the rules are in [Friendly duels](server.md#friendly-duels).

- **Asking:** the Guide's Sparring page lists the others on the sand, each with
  **1 v 1** and **2 v 2** (which needs four on the sand), and an
  **Equal gear** button.
- **The card** at the top of the screen says who asks, who fights, the time left
  and the score. **F** accepts, and after a round asks for a rematch. **N** says
  no. N does nothing during a round: the game menu's **Leave duel** leaves.
- **The countdown:** a large 3, 2, 1 with a horn for each, then a longer horn.
  The player cannot move or strike until then.
- **In the round:** a name and a health bar stand over each of the others, a
  rival's in coral (`ui.Danger`). Harm to a rival shows over them. Without
  health a player reads "You are out!" and may walk.
- **The board** beside the ring shows this session's wins and streaks: slate
  `#14161C`, a hairline of muted gold. It hides from those in a round, for it
  would lie over their rivals.
- **Effects:** a friend's effects are drawn faint. A rival's are drawn whole
  during the round (`game.faint`), in the keeper's own colours. Orange stays for
  creatures. Design has not decided this yet.

### Ground shapes

Decided by the design lead, 15 December 2026 (issues #69 and #80).

- **Every shape has a double edge:** a dark line (`#14110F`) just outside
  its border and a pale line (`#FFF4DC`) just inside, each 0.03 block
  wide (about 2 px at the usual distance). The fill alone
  could not be seen on sand.
- **Friendly** (the player's aim and the player's own blows): gold
  `#D9A441`, solid edge, plain fill. The fill is 35% while a skill is
  aimed, 50% while a blow is under way, 80% for 100 ms when the hit
  lands, then back to 50% over 150 ms. The swing is the player's own
  blow, so it is gold, not red.
- **The flash on release** (issue #167): when the player releases a
  skill, the pale inner line of the friendly shape doubles in width, from
  0.03 to 0.06 block, at full `#FFF4DC`. It holds 80 ms, then goes back
  to 0.03 over 120 ms. One flash for each release, no blinking. The
  release is the moment the blow starts, the same moment the server is
  told: the left click that fires an aimed skill, or the click of a basic
  attack other than the Bow. Letting go of the Bow tells the server too,
  but its arrow has no ground shape to flash. A swing has no aim, so its
  shape shows first at its click, with the line already wide. An aimed
  skill shows the normal line; a cancel (right click or Esc) starts no
  blow, so it gives no flash. The line grows inward, and the dark line
  does not change. The fill's
  brightening at the hit is separate and comes later. The flash shows
  with Reduced motion too: it is a change of width, not a movement. The
  width, the hold and the fade are in `data/effects/impact.json`.
- **Enemy** (ember, spiked edge, a fill that grows): the drawing is
  built, see "Telegraphs".
- **Placed circles** (#321, #168 item 1, built): the Bow's Rain of
  Arrows and the Fire Staff's Burning Ground are friendly gold circles
  with a solid edge; the Ember Censer's Ring of Embers is a **healing**
  circle: sky `#58C4FF`, a dashed edge, a plus mark in the middle and a
  fill that pulses softly once a second. While the skill is aimed, its
  circle shows where it will land (`placedAt`, at most the skill's range)
  with a fainter fill; once placed it stays as long as the server says
  (Spot's From to Until). Code: `cmd/emberkeep/spots.go`. Meteor and
  Warm Glow (#371) are circles too (Warm Glow a small healing one at the
  user's feet). Flame Line is a **strip**: a gold rectangle from the
  user's feet the way they look, the same fill and edge, aimed from the
  feet and placed where the server says (Spot's Length, Width and Yaw),
  with Flame Line's own gold flames along it (#371 S5). A
  skill with no aim that hits round the body (Spin Slash, Fire Ring)
  shows its circle in gold on the ground for 0.35 s from its hit, in
  every game, round the keeper where they stand at the hit; a blow given
  up before its hit shows none. Meteor's gold target circle shows
  through its cast, in every game, until it lands or is given up.
  Shield Bang (#371 S3) flashes its circle the same way. Drowsy Smoke is
  a gold circle; Ember Shield is a healing (sky, dashed, plus) circle,
  since it acts on friends. A **raised shield** (Raise Shield) is a gold
  half-circle, 2 blocks out and as wide as its guard (120°), on the
  ground in front of the keeper in every game while it is up; a **ward**
  is a small sky circle (0.9 blocks, dashed, no plus) at the warded
  keeper's feet while it holds. Code: `cmd/emberkeep/states.go`.
  Part S4 (#371): Shield Charge's aimed shape is the gold strip of its
  dash, 8 blocks long and as wide as the slam, from the feet the way the
  camera looks. A Fireball's burst shows as a gold circle on the ground
  for 0.35 s where it burst, in every game. Rekindle is a healing circle.
  Leap Back plays its own hop back (`bow-leap`, S5) as it moves back.
  **Each skill's own effect** (#371 S5) plays on top of these shapes, in
  every game: the shapes stay, so the reach still shows. Spin Slash,
  Shield Bang and Fire Ring flash their circle (steel and gold, gold
  rings of sound, gold flames), and Spin Slash's blade leaves its trail
  all round. A raised shield glints and gold motes run along its arc; a
  ward is a shell of sky motes round the keeper. Shield Charge throws
  up pale dust with a glow at the shield, and Leap Back puffs dust where
  the feet leave the ground and land. Triple Shot's arrows have gold
  tips, Piercing Arrow a long bright trail, and a Fireball is a big gold
  ball that bursts in flames. Snare Arrow's held enemy has green vines
  round its feet while it is held. Meteor's falling star comes down
  from the sky through the cast, then the ground cracks and burns.
  Warm Glow, Ember Shield and Rekindle send hoops and curls of cream
  smoke and sky pluses up from their circles, and Drowsy Smoke rolls out
  violet. All in the player's colours;
  fire is gold. The list: docs/skills.md, "Effects". Code:
  `cmd/emberkeep/skilllook.go`, `data/effects/abilities.json`.
- **Arrows and fire bolts** (#321) fly from where and when the server
  says (Shot) and stop where it says (ShotEnded): an arrow is a thin wood
  shaft with a cool white tip and two small cream feathers; a fire bolt
  and an Ember Wave are all light. None uses the enemies' orange or red.
- **The ability effects** (#355): every effect of light on the starter
  weapons' shots and circles, and the boss's weak glow and ×2 spark, come
  from `data/effects/abilities.json` ("Ability effects" in
  [Clip files](animation.md)), not from code. An ability the file leaves
  out shows no effect. They keep to the player's colours: cream
  (`#FFF4DC`), golds (`#E6B84C`, `#D9A441`, `#F6D98A`), cool white and
  pale blue, and sky blue (`#58C4FF`) for healing only. The motes are
  drawn see-through, so they stay cream and gold over grass; on High
  effects a soft halo under them adds light (none on Low). Effects Off
  shows none. Each, in the playground: `-vfx NAME` ("Reviewing effects"
  in [playground.md](playground.md)).
- **The Bow's effects** (#341, #355):
  - `arrow`: a thin ribbon of cream and gold light (`#FFF4DC` to
    `#F6D98A`, gone in 150 ms) trails each arrow, with a few cream and pale gold motes drifting off
    its feathers. Where it hits, cream sparks and a small gold star.
  - `bow_draw`: at the full draw, a little star of cream light twinkles
    at the nock, with a few tiny sparks. The charge ring's own pulse shows
    too (below).
  - `power_shot`: an arrow drawn past the tap has a slightly thicker trail.
  - `volley`: three such trails in a fan, and a small gold ring that puffs
    at the bow as they leave (#606).
  - `rain_of_arrows`: streaks of cool white light fall at a slant into
    the gold circle, about 20 a second, each from 7 blocks up. Where each
    lands, a soft cream puff, three gold stars that hop out and a thin
    ring. Where they fall is the same in every game (from the Spot's ID).
    It reads apart from Burning Ground: light from above, not fire from
    the ground. A bare circle (Spot.Patch) has none.
  - While the player draws, the bow bends and its string goes to
    the drawing hand, with the arrow on it, in both views and on every
    archer (#478; `docs/animation.md`, "The bow's string"). They are the
    bow's own, not an effect.
- **The Fire Staff's effects** (#342, #353, #354):
  - `fire_bolt`, the Lantern Bolt: a soft ribbon of lantern gold (`#F5C451`)
    that narrows and fades to its tail, small
    pixel-art embers that twinkle and cool from cream to amber gold
    (`#D9A441`) as they rise, and a glowing cream head. Where it hits, a
    soft pop: cream puffs that swell and fade, 14 cream sparks that cool
    to gold as they fly out and fall, pale gold stars and a thin ring.
  - `arcane_nova` (#606): the lantern flares cool white for 120 ms, a gold
    ring and a cream one run out from the body to the edge, and cream sparks
    rise along it. No flames: it is light.
  - `burning_ground`: a circle of gold runes on the ground (below), with
    golden tongues of flame that flicker and lean (cream at the root,
    pale gold, gold, then amber at the tip) and embers that drift up.
    No orange or red: those are the enemies'.
- **Rune circles under the areas** (#354): a circle of gold runes lies
  on the ground under Burning Ground, and a circle of sky runes
  (`#58C4FF` to `#BFE6FF`) under Ring of Embers. Each grows in, turns
  slowly, breathes (its opacity dips and comes back) and fades out as the
  area ends; Reduced motion calms the turn and the breath. They lie on
  carved ground too. Effects Off shows none (`decals` in
  `abilities.json`).
- **The Ember Censer's effects** (#343, #355):
  - `ember_wave`: a crescent of gold light as wide as the wave
    (3 blocks), its horns swept back, cream at its heart and gold to its
    edges, with embers and a few stars drifting up off its back. Stars
    rise where it ends. No blade trail and no ground shape: it is a
    shot.
  - `ring_of_embers`: the sky ring (`#58C4FF`, dashed, with the plus)
    with its circle of sky runes, and soft sky motes and cream stars that
    rise slowly inside it.
- **The boss's glow and spark** (#340, #355): `weak_glow` and
  `double_spark` in `abilities.json`, in gold. See "The Elemental's
  Garden".
- **The cast bar** (#342, `cmd/emberkeep/chargebar.go`): while Burning
  Ground or another cast skill winds up, a bar 120 wide and 10 high shows 44
  below the middle of the screen, on a dark rounded track. It fills gold
  (`#E6B84C`) from the click to the moment the skill acts (Burning Ground
  0.7 s, the `staff-cast` clip's hit). It hides then, or when a dodge
  cancels the cast.
- **The charge ring** (#606, `cmd/emberkeep/chargering.go`): while a power
  shot is drawn, a thin soft gold ring (`#F5C451`) closes round the
  hand on the string. A
  tap (under 0.2 s) shows none. As the ring closes, at 0.8 s, one small
  cream pulse (`#FFF4DC`) and a soft chime say that the shot is ready, and
  the ring holds, with no flashing. With reduced motion the pulse stays in
  its place. The ring goes when the arrow is shot, and when a dodge, a right
  click or Esc gives the shot up. Esc then does nothing else, and a right
  click does not put the bow away.
- The shape is made of squares half a block wide. A square shows when
  the blow reaches its middle. The sector's curved border is stepped, not
  the smooth curve of the design sheet. The squares lie on the ground:
  see "Shapes lie on the ground".
- **The two shapes so far** (issue #120):
  - The swing is a sector: 4.5 blocks from the body's middle, 65° to
    each side.
  - The shield slam is a straight strip from the body's middle, centred
    on the aim: 6 blocks long and 3 wide. That is 12 × 6 squares, with
    straight edges. It reads clearly apart from the swing.
  - Both shapes face the aim (#235, #284): the way the camera looks, at
    the reticule in the middle of the screen.
    The aimed slam's strip turns as the mouse turns the camera. A blow
    under way keeps the way it faced as it began.
- Shapes are read from the third-person camera, the game's only view
  ([design.md](design.md), open question 5, 25 December 2026).
- `cmd/playground` still shows the reach of an action in red: it is a
  tool for checking animations, not part of the game.

### Telegraphs

Ember ground telegraphs, for the Sparring playtest. Approved by Tyson,
16 December 2026 (issue #163). The full design is
`design/telegraphs/telegraphs_v1.md` on the branch `design/ui-pass-1`.
An enemy's shape on the ground fills in over the creature's wind-up, so a
player can see where the attack lands and step out of it.

**Built:** the drawing, in `cmd/internal/telegraph`, its preview in the
playground ("Previewing a telegraph" in [playground.md](playground.md)),
and the game's hook: the creatures of a sparring run fill the telegraphs
from the server's events (see "Creature cues" below).

- **Shapes.** A circle round a point, a rectangle from the creature's
  middle along its attack, a fan (a sector of a circle, its point at the
  creature) and a ring (a circle with a safe middle), in blocks. A shape
  is fixed once shown. An attack may lay several shapes at once (the
  Drowned Gardener's three splashes, the Nature Elemental's thorn walls
  and falling petals): each fills on the same clock. The design's sizes
  (content proposals): the Sproutling's hop, a circle of radius 1.5
  (1,000 ms); the Cinderhound's lunge, 6 x 1.5 (800 ms); the
  Brambleback's roll, 8 x 2 (1,000 ms). The Spring enemies' and the
  boss's are in `data/dungeons/spring.json` (#325); no spring wind-up is
  under 650 ms (#339: the Mire Newt's and the Bloom Spitter's lobs wind
  up 700 ms).
- **Edge,** from the true edge outward: the ember line `#FF8A24`
  (0.03 inside, 0.05 outside), the pale line `#FFF4DC` (0.05; 0.10 in the
  flash), the dark line `#14110F` (0.06). Smooth along the true shape: a
  circle is a polygon with sides of 0.1 block at most. It is not stepped
  in half-block squares as the gold shapes are.
- **Spikes:** ember triangles pointing in, 0.30 long, 0.26 at the base,
  one every 0.75 blocks: round a circle, on both long sides and the far
  end of a rectangle, along a fan's arc and both its straight sides, and
  on both edges of a ring. They are plain triangles: no shader. As on the
  design's review sheets, they have no dark line of their own.
- **Wash:** `#FF8A24` at 18% over the whole shape from the start, with
  stripes across it (#325): bands 0.2 blocks wide every 0.6 blocks, at
  30% (42% in the flash), so a shape reads as danger without its colour.
- **Fill:** `#FF8A24` at 47%, growing in a straight line with time, full
  exactly when the hit lands. A circle, a fan and a ring fill from
  the middle out (a fan from its point, a ring from its inner edge), with
  a pale leading edge (`#FFF4DC` at 86%, 0.07 wide). A rectangle fills
  from the creature's end, at full width, with no leading edge; a thorn
  wall, which starts away from the creature, fills from its middle.
- **Flash,** the last 150 ms: the fill `#FF5A1F` at 75%, the wash 32%,
  the ember line and spikes `#FF5A1F`, the pale line 0.10. It changes over
  40 ms and then holds. It does not blink.
- **Hit:** the flash look holds 80 ms, then fades over 120 ms. **Cancel:**
  the shape fades over 120 ms from what it showed, with no flash.
- **Reduced motion** changes nothing: the fill carries the timing, and
  nothing moves or blinks.
- **Overlaps:** the washes and fills take the highest opacity, not the
  sum. Where any overlapping shape is in its flash, the overlap shows the
  flash colour. Every edge and spike is drawn after every fill, so each
  shape keeps its edge where they cross.

**Driven by time only.** A telegraph is worked out from when the wind-up
began, how long it is, the time now, and when it was cancelled, if it was
(`telegraph.Telegraph`). So an event from the server can drive it, and
every player sees the same fill. The hit lands at the end of the wind-up.

**Highest opacity, with no shader.** The frame keeps an opacity beside
each pixel's colour. `telegraph.Draw` uses it in passes: it clears that
opacity under the shapes, keeps the highest opacity drawn (OpenGL's MAX
blending), lays each colour once at that opacity, draws the edges, and
then makes the frame's opacity whole again. This is exact, not an
approximation. It needs a frame with an opacity channel: the window's
frame and a render texture both have one.

**Draw order in the game.** `scene.draw` (`cmd/emberkeep/scene.go`)
draws the telegraphs nearly last in the world, after the ground, the
marks on it, the flash, what a hit throws up and the swings' trails
(`impact.Effects.DrawDecals`, `DrawFlashes`, `DrawThrown` and
`impact.Trail.Draw`), from the fields `telegraphs` and `telegraphNow`.
They test against the depth there but write none. So:

1. The ground, the regrowing ground and its mend shimmer, and the decals
   (the crack ring, the ripple, the scorch): drawn before, under the
   shapes.
2. Washes and fills, then edges and spikes.
3. Bodies: drawn earlier, and in front of the shapes through the depth
   test. A body stands over the shape, and the edge round it shows.
4. Pieces, dust, sparks and the swings' trails: drawn earlier, and they
   write no depth, so the telegraph draws over them. Inside a telegraph
   a hit throws less (see "Combat impact").
5. A creature's embers (`impact.Effects.DrawCreatureEffects`): drawn
   after the telegraphs, so they show over its own warning.
6. The HUD: drawn after.

Shadows differ from the design. A body's shadow is part of the ground's
shader (`figure.UseShadow`), so it is under the shape, not over it.

**The game's hook** (`cmd/emberkeep/creatures.go`): a `WindUp` adds a
telegraph with the event's shape and length, and `Start = WindUp.Start +`
the clock offset (see "Creature cues"). A `Cancelled` sets `Cancelled`
and `CancelAt`. `Landed` changes nothing: the hit is already at the end
of the wind-up. Each frame the game gives `scene.telegraphs` and sets
`telegraphNow` to its own clock, and drops a telegraph when `Done`
reports true. A creature that goes at once (`Vanished` with no fade)
takes its telegraphs with it.

### Creature cues

What the game shows on and over the creatures of a sparring run. The
design is `design/animation/creatures/creatures_sparring_v1.md` (poses,
stars) and `design/sparring/sparring_mode_v1.md` (spawn, defeat) on the
branch `design/ui-pass-1`. The server's events drive every cue (protocol
4, "Sparring" in [architecture.md](architecture.md)).

- **Clock.** The server stamps its events with server seconds. The game
  keeps one offset, for the creatures and the Sparring screens alike
  (#185): the smallest of its own time less the stamp, over every
  stamped event since it last heard `Entered`. Times still to come
  (`SparState.Until`, `Opened.Until`) are not stamps.
- **Spawn cue.** From `Thing.Since` the creature grows from 0.6 of its
  size to full size over 600 ms, about the ground under it. A pale ring
  `#FFF4DC` at 60%, 1.2 blocks in radius, shows under it; it fades over
  the last 150 ms of the cue.
- **Moving.** A creature is drawn moving smoothly to where `ThingMoved`
  says, as another player is.
- **Attack.** From `WindUp.Start` the body plays the attack's clip
  (`data/animation/<creature>/`), and its middle travels along the
  attack's path (`creature.Attack.Forward`): the hit lands exactly when
  the telegraph is full. It faces the attack's way. A `Cancelled` stops
  the attack.
- **Open cue: stars.** Three five-point stars, fill `#FFF4DC`, outline
  `#14110F` at about 90%, 0.28 blocks in radius, go round a circle of
  0.7 blocks over the creature once each 700 ms. They face the camera.
  They fade in over 150 ms from `Opened.At`, and out over 200 ms from the
  end of the open time (`Closed.At`, or `Opened.Until` before it comes).
  With Reduced motion they stay in place and only fade.
- **Staggered** (#635). While its poise is broken (`Status`,
  `StatusStaggered`) a creature wears its `staggered` look, if it has one.
  One with none has a gold shield (`#F5C451`) with a cream crack over its
  head, that rocks from side to side. It stands in place of the marks of a
  creature that is held. All of them also have (`cmd/emberkeep/stagger.go`):
  - **the break:** a burst of cream and gold (`poise_break`) at the weak
    spot, and one sound (`hits.weak_spot`). A keeper who arrives later has
    neither;
  - **the window:** the body hangs in its `hurt` pose, or with its head and
    body forward if it has no `hurt` clip. A gold light with a cream core
    beats on the weak spot: the first of `crystal_chest`, `chest` and `head`
    it has. With the effects quality at Low or off there is no light;
  - **the end:** a star (`glint`) 0.4 s before it, the light blinks twice,
    and the body rises.
  With Reduced motion the body does not hang and the light is steady.
  `-skill-fx parts-stagger` takes the picture of a break, and `parts-states`
  that of the mark.
- **A boss's combo** (#635, `cmd/emberkeep/combos.go`):
  - **Raised:** in a delayed blow the body stops with its blow raised, while
    the ground goes on filling, and comes down in its usual time.
  - **Between blows** the body goes over into the next one in 0.12 s.
  - **Spent:** after its last hit it hangs as in a stagger, under the stars,
    without the light of a break.
  - **Up again:** a cream glint (`glint`) shows at its head 0.4 s before the rest
    is over.
  - **The roar** at half health (`StatusRoar`): it rears up, with a burst in its own
    colours and its own wind-up sound. A keeper who arrives later has neither
    burst nor sound.
- **Defeat** (#204, #639). `Vanished` with `Fade` ends the creature. One
  with a `death` clip falls first, from the moment of the defeat, at the
  clip's own speed (1 to 2.1 s), and lies still at its end. It can be
  walked through and is no target; its health bar goes after the last
  blow's number. With Reduced motion, in a quest's cast and with no such
  clip there is no fall. Then it shrinks to
  nothing over 200 ms (ease-in quad), about the ground under it, then it
  is gone. As it starts, 8 soft `#FFF4DC` puffs at 80% and 6 pale
  `#A9D8FF` sparkles rise where it stood; the sparkles rise 0.6 blocks
  over 500 ms. Nothing gory, and no orange or red: those are the
  creatures' attacks' alone. The numbers are in `marks.json`'s `defeat`
  block (see "Marks" under "Combat impact").
- **Health.** A creature's health shows over its head, where it is drawn.
- **Lobbed seeds** (#325): the Mire Newt, the Bloom Spitter and the
  Drowned Gardener throw. A brown seed with an ember edge flies in an arc
  from the creature to the middle of its telegraph and lands as it fills.
- **Sounds:** each creature has its own ([Sound](audio.md)).

**Not done yet:** the numbers are in the code, not in an effect settings
file.

### Shapes lie on the ground

The player's aimed shapes, the spots a skill leaves, the pictures and
marks of effects that lie flat, and the enemies' telegraphs lie on the
ground under them (#506): on slopes, steps, stairs, craters, small cubes
and round pillars, indoors and out. `internal/footing` says which ground
is a shape's. The server judges harm and healing with the same package,
so what is drawn is what is hit.

**Which ground.** The ground is followed from the shape's middle
outwards (a strip's or a fan's near end), column by column of blocks, in
a straight line:

- A step up or down of at most **3 blocks** (`Step`, the same as
  `combat.Tall`) is followed. A higher one is a wall or a cliff: its top
  or its foot is not part of the shape. So a shape goes up a stair, but
  not up a wall, onto a roof, or to the floor below.
- Over all, the ground may be at most 3 blocks higher or lower than the
  middle, and **1 block more for each block away** from it (`Steepest`).
- A wall is no cover: the walk goes on behind it, at the height it had.
- The highest part of a column within reach is its ground. The top of
  water is ground. What nobody can stand on (grass, small fittings) is
  not.
- With the middle in a wall or just over an edge, the ground within
  **4 blocks** up or down is taken. With none, the shape is flat at its
  own height, as it was before.
- A skill put down past a cliff's edge, or by one who is falling, falls on
  the ground up to **24 blocks** below (`footing.Put`). The server looks
  from the player's place, as the aimed circle does: under a bridge both
  are on the lower floor.
- A shot's burst lies on the ground under the place where it stopped, at
  most 3 blocks down, and under the feet of what it touched. What it
  touched is always hurt.

**A body is hit** when the shape, seen from above, reaches it, and its
feet are at most 3 blocks above or below the shape's ground under it.

**The drawing.** The shape's own pieces are cut along the ground's edges
(`footing.Patch.Cut`) and each is laid on its part, so the fill, stripes,
edge and signs are the same as on flat ground, seen from above. The side
of a step is painted when it is at most 1.25 blocks high; the side of a
higher one stays bare, so a shape does not hang on a wall. An outline
goes down a side that it crosses, and stays off one that it runs along,
where it would paint the whole side as an edge. Fine detail
(3 cm) stands out of a block by at most an eighth, and is drawn over the
shape where it does. On ground at one height nothing is cut. The game
keeps each shape's ground until the land or the shape changes
(`cmd/emberkeep/onground.go`). A block that is growing back counts as
whole for the drawing, so its rising sand does not cover a shape. What stands up from a spot, such as a
post or a stone at its edge, stands on its own ground; a tall thing in
the middle stays whole.

### Combat impact

Decided by the design lead (issues #73, #87, #204 and #205). Built so
far: step 1, the hit-stop and the camera shake, step 2, debris, dust and
the ground flash, the flash of light (#205), the swing's trail, the
slam's crack ring and ripple, the Cinderhound's scorch and embers and a
creature's defeat (#204; see "Marks"), and real carving of the ground
with its regrow (#203). The crack decals that stood in for chips (step
3) are gone: the ground really carves.

| | Light on a target | Heavy on a target | Heavy on the ground | A creature hits the player |
|---|---|---|---|---|
| Hit-stop | 50 ms | 80 ms | 80 ms | none |
| Camera shake | 2 px, 90 ms | 5 px, 160 ms | 6 px, 200 ms | 3 px, 120 ms |

- The player's own hits are felt, and a creature's hit on the player
  shakes the view (it never holds the body). The swing is light and the
  shield slam is heavy. The Bow, the Fire Staff and the Ember Censer
  feel their own hits (#356, `data/effects/feel.json`): an arrow is crisp
  (30 ms, 1 px), a Lantern Bolt (50 ms) and an Ember Wave a little harder, a tick of
  a placed circle or a burn soft or still, and a heal not at all.
- A hit on a target is felt when the server says it landed (`Hurt` with
  the player's number). A slam is felt in the ground at the moment it
  lands in the game, whether or not it meets anything. A swing at the air
  is not felt.
- Hit-stop holds the player's own body only. The world, other players,
  the health bars and the damage numbers carry on.
- The shake turns the view a little, by the table's pixels of a 720 high
  screen whatever the window's size, and fades to nothing over its time
  as amplitude × (1 − t)²: fast at first, then gently.
  A harder hit takes over from a softer one; a softer one never cuts a
  harder one short.
- **Screen shake** in Settings, turned off, takes away every shake: a
  shake under way stops at once. The hit-stop stays.
- **Reduced motion** in Settings turns off the hit-stop and the shake.
  The body never holds and the view never shakes. Turning it on stops a
  shake under way. Debris, dust, sparks, the flash, the flash of light
  and the marks still show.
- **The flash of light** (`cmd/internal/impact/lights.go`, drawn by
  `cmd/internal/glow`): a big hit lights the blocks and the figures near
  it for a moment. It adds to the light baked into them: lit = baked +
  colour × peak × curve(t) × (1 − d/r)², and never more than 1.4 times
  the baked light, so a lit point gets brighter and keeps its own colour.
  There is no bloom.

  | Hit | Colour | Reach | Peak | Curve |
  |---|---|---|---|---|
  | A swing on a creature or the dummy | `#FFF4DC` | 3 blocks | 0.6 | up in 16 ms, then ease-out quad to 0 at 100 ms |
  | A slam that lands (in the ground) | `#FFF4DC`, to `#EAF6FF` at its reach | 5 blocks | 1.0 | up in 16 ms, holds 24 ms, then ease-out cubic to 0 at 120 ms |
  | A creature's attack lands | `#FF8A24` | 2.5 blocks | 0.5 | ease-out quad to 0 at 100 ms |

  A swing lights from 1 block above the target's feet, a slam from 0.5
  above the middle of its shape, and a creature's attack from 0.5 above
  the creature, whoever it hurts. The slam on a target has no light of
  its own: the slam's light in the ground already shows. At most 4
  lights shine at once, 2 with Low effects, none with effects off; the
  oldest goes first. Reduced motion keeps the lights.
- **Effects** in Settings (GRAPHICS) sets the effects quality: High
  (the default), Low or Off. The game gives it to `impact.SetQuality` when
  it reads the settings and when the player changes it. It sets the caps
  in the table under "Debris and dust" and the lights above.
- The slam's debris, flash and carving all follow its shape: the
  6 × 3 strip in front of the player.
- The hit-stop, the shake, the effects, the ground shapes and the
  training dummy are drawn by `cmd/internal/impact`. The game and the
  playground share it, so the playground previews what the game plays
  (issue #131).
- Every number and colour in this section is kept in
  `data/effects/impact.json`, `data/effects/feel.json` (each starter
  weapon's own hit-stop and shake), `data/effects/vfx.json` (the shake's
  speed, how white a struck thing flashes and how fast it rocks, how high
  the flash and the marks lie), `data/effects/carve.json` (carving and
  regrow), `data/effects/emitters.json` (debris, dust and the ground's
  extras) and `data/effects/marks.json` (the trail, the crack ring, the
  ripple, the scorch, the embers and the defeat), not in the code (see "Effect settings" in
  [Clip files](animation.md)). The values below are the ones in those
  files.
- **Ground flash:** a slam that lands covers its shape in pale `#FFF4DC`
  at 35%, fading to nothing over 150 ms. Squares inside an enemy's active
  telegraph get no flash.
- **Carving** (#203, `internal/carve`, `data/effects/carve.json`): in the
  training grounds the server really takes the top layers off the floor.
  One layer is 1/8 block. The swing takes 1 layer in a 0.25 block disc
  under the blade's tip (1.6 blocks ahead, 0.4 to the left). The slam
  takes 2 layers in an ellipse 1.0 × 0.75 block round the middle of its
  strip and 1 layer out to 1.75 × 1.25 block (radii, along × across),
  inside the strip. The Sproutling's landing takes 1 layer in a 0.5
  block disc. The Cinderhound's skid takes 1 layer in a furrow 0.5 block
  wide over the last 1.5 blocks of its slide. The furrow grows over the
  skid: it starts at the hit (800 ms) and reaches its full length at
  1100 ms, in 4 steps a quarter of its length each (`grow_steps`,
  `grow_ms` in `carve.json`). Every game sees the same steps: the server
  sends each. A column is never more than
  2 layers deep. Sand, dirt and grass carve on every hit; stone only on
  the slam. The arrival pad (3 blocks round it), the target's place
  (1 block) and the wall never carve. Each game puts the carves in its
  copy of the grounds and draws the chunks again. The ground grows back
  20 s after the last carve on a block, never under an enemy telegraph,
  and all at once when a run starts (from the start screen or with
  Again), when a run ends, or when the grounds empty. A run so always
  starts on clean ground: practice carves made outside a run grow back
  too, with the normal 800 ms regrow. Telegraphs stay
  flat at the block-top plane over carved ground. The look of carved
  ground:
  - **Material tint** (spec §3.3): the cut faces and floor show what the
    block is made of, with no decal. Sand shows the sand picture 12%
    darker, dirt the dirt picture 10% darker, stone the stone picture 8%
    lighter, and grass the dirt picture as it is. The walls where a cut
    meets the next block show it too. The percentages are
    `exposed_percent` in `carve.json`; with `-data` a change shows on the
    next frame.
  - **Regrow** (`cmd/internal/carving/regrow.go`): when the server says a
    block healed, the carved parts rise back over 800 ms (`grow_ms`). The
    second layer rises in the first half, the top layer in the second
    half. A light-blue mend shimmer (`#58C4FF` at 40%) lies over the
    columns that grow back. It fades in over the first 120 ms and out
    over the last 120 ms. A column that rises shows the tinted inside
    until it reaches the old top, so it matches the carved floor round
    it. The block is whole in the game's world only
    when it has grown, so walking and aiming never meet a half-grown
    block (they ignore the carving anyway). A new carve on a growing
    block stops its growth at once. The rising parts are drawn on their
    own until the chunk is drawn again.
  - **Drawing the chunks again** (`cmd/emberkeep/remesh.go`): a chunk
    that a carve or a regrow changed is built again on the background
    mesh workers, never on the main thread. At most 2 chunks start each
    frame (1 with Low or Off effects). Changes to the same chunk join
    while they wait. The world is not written while a build runs: new
    carves wait for the next frame. The small faces of a carved block
    with the same picture and colour are joined into rectangles, so a
    carved chunk has about a third of the vertices it would have.
  - **The crack ring lies in the crater.** Each crack of a slam's ring
    lies on the carved floor under it, not on the old top. The ring does
    not start its fade while the ground at its middle is still carved.
    When that ground starts to grow back, the ring fades over its 800 ms.
- `-slam` (with `-screenshot -fight`) takes a picture just after a slam.
  The fighting bar then shows the slam's wait.
- **Not built:** the massive hit (nothing makes one yet), the Brambleback
  roll's pieces (its emitter is in the data with 30 pieces, but the game
  does not emit them yet).
- **In the data, not yet in the game** (#206): the swing's tip on stone
  (1 px, 60 ms shake; a `#F2C14E` light, reach 2, peak 0.35, ease-out
  quad to 0 at 80 ms) and a crystal breaking (a `#A9D8FF` light, reach
  4, peak 0.8, ease-out quad to 0 at 150 ms). Their kinds, `stone` and
  `crystal`, are in `data/effects/impact.json`; nothing makes them yet.

#### Debris and dust

Decided by the design lead (issue #204, `design/vfx/vfx_destruction_v1.md`
sections 5, 6, 9 and 10). Made by `cmd/internal/impact/particles.go`
from the emitters in `data/effects/emitters.json` (`emitters.go`).

**What each hit throws up.** Every move has its emitters; the block under
the hit adds its extras. A swing's tip meets the ground where the tip of
the blade in the hand is at the hit, read from the body's bones
(`figure.Figure.BladeLine`), whether or not it hits anything. With no
body or no blade, 1.6 blocks in front of the striker and 0.4 to the side
(`at_blocks`) stands in.

| Move | Pieces | Where from | Thrown | Bounces | Life (shrink) |
|---|---|---|---|---|---|
| Swing chip | 8 | the tip, a 0.25 block disc | away from the striker, ±35° | 1, at 30% | 900 ms (300) |
| Shield Slam | 30: 18 centre, 12 ring | centre disc r 1, ring r 1 to 1.75 | out 2–4 b/s, up 3–5 (centre); out 1–2.5, up 1.5–2.5 (ring); 70% within ±70° of the facing | 2, at 35% then 20% | 1500 ms (500) |
| Sproutling land | 10, and 8 puffs | the middle of its circle; the puffs round its edge (r 1.5) | all round | 1 | 1000 ms (300); puffs 600 ms |
| Cinderhound skid | 12 | where its travel ends | back along its path, ±25° | 1 | 1000 ms (300) |
| Brambleback roll | 30 (in the data; not emitted yet) | its sides | ±40° | 1 | 1200 ms (400) |
| A hit on a target | 2 white puffs | the target | | | |
| Dodge | 3 puffs at the start, 0.4 behind the feet; 2 at the end, at the feet. Each grows from 0.8 to 1.3 blocks at 85% and rises 0.2 blocks, in the colour of the ground's tile, so it reads as dust kicked up (#204) | | | | 450 ms |

- **A piece** is a cube 0.125 block across, in the colour of the top of
  the block it came from (`atlas.Average`), ±8% brightness each, with
  its edges at 0.55 of that so it shows on its own ground. It falls at
  20 b/s², spins, and after its last bounce lies still. It shrinks from
  whole to nothing (ease-in quad) over its last shrink time. It never
  fades.
- **The ground's extras** (`materials` in the file):

  | Ground | Blocks | Swing | Slam |
  |---|---|---|---|
  | Sand | Sand | 2 dust | 10 dust in a wave, 0.7, 600 ms |
  | Dirt | Dirt | 2 dust | 8 dust in a wave, 0.75, 550 ms |
  | Grass | Grass | 5 blades, 1 dust | 14 blades, 6 dust |
  | Stone, brick | Stone, Brick | 6 sparks | 14 sparks |
  | Wood | Planks, Log | 4 splinters | 10 splinters |
  | Snow, metal | none yet | (in the data) | (in the data) |

  A block in no list throws up only the move's pieces.

  Dust takes the ground's colour, rises and grows, and is drawn facing
  the camera. A slam's dust starts as a wave out from the middle of its
  shape (`delay_ms`, `wave_blocks_s`). Sparks are `#FFF4DC` streaks
  that cool to `#F2C14E`, thrown fast (5 to 8 b/s), and last 180 to
  260 ms; they add light to what is behind them. Grass blades and wood
  splinters flutter and spin as they fall.
- **Caps**, by the effects quality (`quality` in the file):

  | | High | Low | Off |
  |---|---|---|---|
  | Pieces a hit | 30 | 12 | 0 |
  | Pieces on screen | 300 | 96 | 0 |
  | Dust puffs | 64 | 24 | 8 |
  | Sparks, blades, splinters, sparkles | 120 | 40 | 0 |
  | Embers (`marks.json`) | 64 | 32 | 0 |

  A hit past its cap keeps a share of each emitter's pieces. Past the
  cap on screen the oldest piece shrinks away over 300 ms
  (`cap_shrink_ms`), and never more than twice the cap are kept. Four
  players slamming four times as fast as they can stay inside the caps;
  a test checks it.
- **Inside an enemy's active telegraph** (`in_telegraph`), so the warning
  always shows: dust at most 30% opacity, only 60% of the pieces, no
  sparks, no ground flash. A creature's own attack is not under this
  rule. Nothing a player's hit throws up writes depth, and the telegraph
  is drawn after it.
- **The same pieces in every game.** Each hit has a seed, and every draw
  of chance comes from it in the same order, whatever is kept, so two
  games that see the same hit show the same pieces where they keep them.
  A player's blow carries its seed: the striker picks it from the realm,
  its own number, the skill and its count of strikes, and sends it in
  `Strike.Seed`; the server passes it on in `Blow.Seed` (protocol 5). A
  `Blow` said only who struck with which skill, and no other number is
  the same in every game at that moment, so the seed had to be sent.
  Another player's swing or slam now throws its pieces in each game, from
  where that game shows the player. A creature's attack needs nothing
  new: its seed comes from the realm, the creature, the attack and when
  it landed (`Landed.At`). A dodge's puffs show only in the player's own
  game. The server hears when a roll starts (`Roll`), but tells the
  others only when it cancels a blow (`BlowCancelled`).
- **A roll before the hit cancels it (#202).** A dodge roll that starts
  before the player's own swing or slam lands cancels it. The striker's
  game shows nothing of its hit: no pieces, dust or sparks, no ground
  flash, crack ring or ripple, no hit-stop or shake, no flash of light.
  The swing's trail and the blow's gold shape on the ground go when the
  roll takes the blow over. The server harms and
  carves nothing, so no harm numbers show. Another player's game ends
  that body's blow when the server tells it (`BlowCancelled`), and
  shows no hit either. A cancelled shield slam's wait is given back:
  its skill button is ready again at once. A roll after the hit changes
  nothing. The same goes for a skill that throws a shot or places a
  spot, before it does (#342): a dodge while Burning Ground's cast bar
  fills cancels it, no flames start, and its wait is given back.
- **Putting the weapon away or going down before the hit (#246).** The
  same happens when the player leaves fighting mode, or goes down in
  Sparring, before a blow's hit: the player's own game stops the blow
  over `cancel.blend_ms` and shows no hit, a shield slam's wait is
  given back, and the server tells the others (`BlowCancelled`), whose
  games end that body's blow too. After the hit, the blow plays on.

#### Marks

Decided by the design lead (issue #204, `design/vfx/vfx_destruction_v1.md`
section 9). Made by `cmd/internal/impact/trail.go` and `marks_draw.go`
from `data/effects/marks.json` (`marks.go`).

- **The swing's trail.** From 250 to 400 ms of the swing, a ribbon
  follows the tip of the blade, read from the blade's bones each frame.
  Each piece lasts 120 ms and fades to nothing. Its outer edge, at the
  tip, is `#D9A441` at 50%; its inner edge, 0.18 blocks along the blade
  towards the hand, is `#FFF4DC` at 85%. Low draws half the pieces, Off
  none. It writes no depth and shows from both sides. The player's own
  trail is drawn with the body, as other players' trails are. Whether a body
  lays one goes by the weapon in that body's hand: another keeper's
  sword swing lays its trail while the player holds a Bow (#356). The
  slam, and the shots of the Bow, the Fire Staff and the Ember Censer,
  lay no trail.
- **The slam's crack ring.** A ring of crack pictures grows from the
  middle of the slam to 1.75 blocks over the 60 ms from its hit. Cracks
  within 1 block show the stage 2 picture, the others stage 1. It lies
  on the ground's top, down in the crater where the slam carved it
  (#203). It stays 20 s and fades over its last 800 ms, but while the
  ground at its middle is still carved it does not start to fade: it
  stays with the crater until the ground grows back. Its cracks are laid
  from the hit's seed, so every game shows the same ring.
- **The slam's ripple.** From the hit, the ground of the slam jumps up in
  square slabs, row after row (#479): the tops of its squares lift 0.35
  blocks as a wave goes out from the middle at 12 b/s, up in 70 ms
  (ease-out), down in 170 ms (ease-in), then a 0.03 bounce over 90 ms,
  each after the wave reaches it. The last square finishes by 520 ms
  after the hit, so by about 880 ms after the slam starts (its hit is at
  362 ms): a wave that would reach the farthest square too late goes out
  faster: the slam's 6 by 3 strip reaches its far corners, about 3 blocks
  out, by 190 ms (#204). It is only drawn: nothing in the world moves, and the
  cracks and the flash lift with it. Off and Reduced motion draw no
  ripple.
- **The Cinderhound's scorch.** From the start of its travel (550 ms) to
  its hit (800 ms) a `#3A2A22` streak at 45%, 0.9 blocks wide, grows
  along its strip behind it. 24 `#FF8A24` speckles in it cool to the
  streak's colour over 1 s from when each is laid. Each part of the
  streak, and each speckle, stays 6 s at full strength from when it is
  laid, then fades over 1 s more (#204). So the first part starts to
  fade at 6550 ms of the attack and is gone at 7550 ms, and the last
  part, laid at 800 ms, is gone at 7800 ms. A lunge cut short in its
  wind-up stops its scorch where it is.
- **The Cinderhound's embers.** From its hit for 1.4 s (800 to 2200 ms
  of the attack), 2 embers every 100 ms rise from where the hound is, at
  1 b/s, drifting up to 0.3 b/s to the side. Each lives 600 ms and cools
  from `#FF8A24` to `#FF5A1F`; they add their light. They are drawn after
  the telegraphs. They stop when the hound is defeated. At most 64 on
  screen at High, 32 at Low, none at Off.
- **The defeat.** See "Creature cues".
- **The same in every game.** The ring, the scorch's speckles and the
  embers come from the hit's seed, as the pieces do.

### Hit feedback

Decided with the design lead (issue #78). The owner had not chosen
between white and gold for the player's own blows; white is built, with
gold kept for critical blows.

- **The harm of a blow** shows over the target as `-n`, above its health
  in words so it never covers it. The player's own blow is white, 36 px,
  with a 3 px outline in `ground` and a 2 px shadow below. Another
  player's blow is the same, at 28 px.
- **Its motion, 900 ms in all:** it starts at 140% and shrinks to its size
  in 120 ms; it rises 48 px, easing out, until the end; it fades out from
  650 ms.
- **Blows close together** stand apart: each new one 24 px to the side of
  the middle, on the other side from the last.
- **The target flashes** near white for 80 ms when a blow lands, then is
  drawn as before at once: the training dummy, which also rocks back, and
  every creature (#639), whoever struck it. It starts on the frame the
  hit-stop starts. Reduced motion keeps it: it is light, not movement.
- **A creature flinches** (#639) for 250 ms when a blow does harm, if it
  has a `hurt` clip, over whatever it does; its legs walk on. Never in an
  attack's wind-up, so a telegraph is not disturbed (only a break of its
  poise ends one: see "Staggered" above); a flinch under way
  stops as one begins. Blows less than 100 ms after a flinch began are
  part of it. Not with Reduced motion.
- **A creature badly hurt** (#639), below half its health, wears its
  `damaged` look, if it has one: see "Looks" in [models.md](models.md).
- **A creature's level** (#367) shows before its health in words over
  its bar, "Lv 3  36 / 36", Small strong: in `danger` when it is above
  the keeper's level (their blows do less to it), else in `text`. The
  dummy has no level and shows none. The boss bar has it after the name,
  "Nature Elemental  Lv 10", in `danger` or cream.
- **The health bar over a target** leaves a pale `trail` where the fill
  was. The trail holds 600 ms, then eases out over 250 ms. A blow while
  it holds keeps it at the health before the first blow. A blow while it
  eases out keeps it where it is drawn, so the trail never grows back.
- **Harm the player takes** (#168 item 2) shows as `-n` in `danger`
  (#EB7365), 28 px with the same outline and shadow, over the middle of
  the player's own health bar at the bottom left. It moves as a
  blow's harm does (pops in, rises 48 px, fades, 900 ms), and hits close
  together stand 24 px apart. Its place and colour tell it from the harm
  of the player's own blows, which shows over the target. A hit heard
  late starts as far on as it would be. `-spar-screen hurt` takes its
  picture.
- **Healing the player takes** (#168 item 2, #321) shows as `+n` in
  `good`, in the same place and the same way as harm taken: the Ring of
  Embers heals every friend inside it, the user too (Mended).
- **A blow in the end boss's glow** (#340) did double harm: its harm
  shows as `-n ×2!` in `gold` (#D9A441), at 135% of the player's own
  (about 49 px), with the same outline, shadow and motion, for every
  keeper's blow and every weapon. A gold spark bursts on the boss's body
  for 350 ms. The server says which blows these are (`Hurt.Weak`).
- **A critical blow** (#635) shows its harm as `-n!` in a bright gold
  (`#F5C451`), 44 px, and 34 px for another player's, with the same
  outline, shadow and motion. A melee hit in the fall of a jump is one, and
  so is the counter after a parry
  (`Hurt.Crit`). In the end boss's glow the `×2!` is shown instead.

- **A held block** (`cmd/emberkeep/block.go`, #635) is the raised-shield pose
  (`block.json`) for as long as it is held; on foot only the upper body keeps
  it. It has no shape on the ground: the gold half-circle is Raise Shield's.
- **A Perfect Parry** bursts in gold at the shield (`perfect_parry`), with
  `weapons.shield_block` and a ring (`quests.anvil_strike`), for every keeper
  near. The one who parried also has the hit-stop and the shake of a heavy
  blow (80 ms; none with Reduced motion). "Counter" and the seconds left
  stand by their health until the counter is used.
  `-skill-fx parts-block` and `parts-parry` take the pictures.

### Character pane

- **Layout:** equipment slots at the left, round a figure of the character
  (a "paper doll"). Stats and attributes at the right or below.
- **Slots:** a clear silhouette for each, in the style of the voxel gear.
  **An empty slot still shows what goes in it.**
- **Stats:** primary stats in one group, derived stats (damage, armour,
  resistances) in another. The most important numbers are large.
- **Comparison:** hovering an item in the inventory shows a clean
  comparison with the piece now worn.
- The figure is the player's real character with its real gear, drawn by
  the game.

### Inventory

- **Grid:** 6 by 8 or 8 by 8 slots. Pages or bags may come later.
- **Filters:** at least weapons, armour, consumables and materials.
- **Stacks:** the count is clearly shown on the slot.
- **Drag and drop,** with a ghost of the item under the cursor.
- **Quick actions:** right-click equips or uses. Shift-click moves an item
  between the inventory and the character pane.

### Skills menu

- **Layout:** one of two, not both: a tree or constellation, or a list in
  categories with large icons. The reference picture is a list in rows,
  with lines that join each skill to the next. See "Open decisions".
- **Icons:** the same as on the action bar.
- **States:** locked, available, learned and maxed. Each is told apart at
  once, and not by colour alone: the picture uses a padlock with the level
  needed, a tick, and an "active" tag.
- **Tooltip or side panel:** the current rank, a preview of the next
  rank, and what is required.

### Map

**Built** (#542, and the full screen of #546). Code in `cmd/emberkeep`:
`worldmap.go` (the marks, the layout and the drawing), `map_view.go` (what it looks
at: no window needed), `map_quests.go` (the quests' marks), `waypoint.go` (the player's own pin), `waystones.go` (the waystones and fast travel) and `map_zones.go` (the
hexagons, the zones and the words on the land). The picture of the land is worked
out in `cmd/internal/smallmap` (`whole.go`).

- **M** opens the Map and closes it; so does Esc, or the cross. It fades for 120 ms,
  as the game menu does, and not at all with reduced motion. It is one of the
  keeper menus: P, U, I, K and M change from one to another, by the same rules.
  Only the land has one: elsewhere M says "There is no map of this place". In a
  talk M is still "Tell me more".
- **The look:** one slate frame 16 from the screen's edges, with the world dim
  behind it. Only the word MAP is in the display face. Center on Me is the one
  copper button.
- **The picture** is the land from above, north up, one pixel for 2 blocks
  each way, from the real blocks: trees and all that is built are on it. The land
  nobody has is in mist, and so is where there is no land. It is made only while
  the Map is open, for about 4 ms a frame, the land nearest the keeper first
  (about a second for all of it), and a chunk that changes is made again.
- **Moving it.** It opens centred on the keeper. The wheel zooms about the pointer,
  and + and − (buttons and keys) about the middle, from the whole land to one
  hexagon. A drag moves it, and it slides on a little when let go; WASD and the
  arrows move it too. It never leaves the land. **Center on Me** brings it back.
  With reduced motion nothing slides or glides.
- **Three levels.** The whole land has the zones, the Keep and whose land is
  whose. Nearer, the hexagons' borders are stronger; nearest, the Keep's name gives
  way to what is in it. Words are drawn only where they are whole and cover no
  mark and no other word: a zone's or a plot's name goes to another place of its
  land when the first is taken.
- **A world with the Home layout** ([the world's hexagons](world_hex_map.md)) has the
  Home Keep in place of the Keep: its name with the name of its stage under it where
  that fits in its hexagon, and its hearth, whose card says the stage too.
  The land nobody has yet says "The wild", once, where there is room. The plots lie
  one under the other there, so a friend's name goes outside its hexagon only over
  the wild. Where the whole world shows, the names of your land and of the Home Keep
  may go beside their hexagons, never over a friend's land, and the Home Keep's gives way
  to a zone's that has no other place. Nothing of the old Keep is marked or named: no wards, secrets or key doors.
- **Marks.** Rest the pointer on one for its name and a line (the nearest wins); click it, and a card
  keeps them until you click it again or elsewhere. A click on open land shows a card for that spot. The list beside
  the picture says what the marks shown mean. The keeper, their hearth, their waypoint, friends and the next step of
  the quest are pinned to the rim when they are beyond it.
- **Waypoint** (`waypoint.go`, #633). A right-click on open land or on a mark drops the one sky-blue pin there, in place
  of the one before; a right-click on the pin takes it away. The other way is a click and the card's button, **Set
  Waypoint** or **Clear Waypoint**. The keeper's own arrow has no button. In the mist, and where the keeper stands
  already, it is refused.
  - While there is one, [the trail](#quests) and the pin over the world lead to it, in sky blue, and not to
    the quest: with no quest tracked too. The Map's gold star stays at the quest.
  - Within 5 blocks, and no more than 6 up or down, it is reached: it goes, with the soft chime of the Codex
    (`codex.found`), and the trail leads to the quest again.
  - It is at the height of what is there: a floor, a roof over solid blocks, the top of water, or beside a trunk. On
    a friend it stays where they were.
  - It is a place of the land: in a dungeon or a workshop the quest leads, and back on the land the waypoint does.
  - It is this player's alone, for as long as the game is open. It is not saved, and no one else sees it.
- **Waystones** (`waystones.go`, #633). A stone pillar with an ember stands by the Central Hearth and in each zone the
  world has ([where](world_hex_map.md#waystones)). The one at home is always lit. A keeper who comes within 6 blocks of
  another lights it for the whole world, and it stays lit: its ember turns gold (`#F5C451`), a chime
  (`keep.secret_found`) and a line tell everyone. Nobody has to press a key.
  - The Map shows only the lit ones. A click on one, then **Fast Travel** on its card, takes the keeper there at once,
    for nothing. The Map closes. **F** within 4 blocks of a lit one (the prompt says **Waystone**) opens the Map on
    the whole land.
  - A swirl of warm gold shows where a keeper leaves and arrives, with a soft chime (`codex.found`). With Reduced
    motion it fades and does not turn.
  - The server decides ([Fast travel](server.md#fast-travel)). In a fight, by a danger mark or down it says
    "Finish the fight first!". From a dungeon, a workshop, the training grounds or a quest's scene there is no Map, and
    a request is refused.
  - A friend's card has **Warp** in the same place ([Warp to a friend](#warp-to-a-friend)).
  - The pillar is a placeholder until Design's `waystone.vox`. One can walk through it.

| Mark | What it is | Filter |
|---|---|---|
| Gold arrow | The keeper, and the way they face | |
| Sky-blue pin | Their waypoint | |
| Copper diamond | Their hearth; with a light in it, the Keep's or the Home Keep's | |
| Pillar with a gold star | A lit waystone | |
| Gold arch | A dungeon's door | |
| Gold star | The next step of the quest they follow; a small one, who needs them | Quests |
| Gold ! in a ring | A quest to take now, over who gives it | Quests |
| Dark ? on a gold disc | A quest to tell done, over who hears it | Quests |
| Grey ? in a square | Where a quest will be told done, with something still to do | Quests |
| Cream dot and a name | A friend | Family |
| Gold sparkle | A secret room of the Keep they found | Secrets |
| Gold keyhole | A door they know the key of (`map_` rewards) | Secrets |
| Ember triangle | A ward of the Keep, where monsters live, and its levels | Danger |

- **Quests' marks** stand over their place like a pin. Those that would cover each
  other are one, with a count, and it lists them. A **?** is drawn only where the
  game knows the place: the quest's last step is a talk in the land, with someone
  at a fixed place, or with someone who is there now for the quest followed. Someone
  who waits beside something built has one only then. A quest that ends in a set
  piece or without a talk has none.
- **Filters** are at the top, all on when the Map opens. One with no mark to hide
  is not there.
- **Zones** come from `data/world/zones.json`
  ([Tooling](tooling.md#worldzonesjson)): a tint, a border, the name and the level
  band. A zone with no hexagons is not drawn. The Bubbling Bog is drawn where this
  world has it, and not at all in a world from before there was one
  ([The Bubbling Bog](bog.md#which-worlds-have-it)).
- **It is no pause.** The world goes on behind it, and it stays open through news,
  hits and a fall. A talk waits until it closes. Another menu ends its
  fade at once. The way to another world closes it. A drag ends when the window
  loses the pointer, and one let go over a button does not press it.
- **Pictures:** `-screenshot … -menu map`, `map-world`, `map-local`, `map-tip`,
  `map-card`, `map-waypoint` (its pin and card), `map-waystone` (lit waystones, and the card of one), `map-spot` (the card of open land), `map-friends`, `map-friend` (the card of one in the party, with Warp), and `map-no-quests`, `-family`, `-secrets` or `-danger`
  with that filter off. `-menu waypoint` is no menu: the trail to a waypoint ahead. Nor is `-menu waystone`: the swirl of fast travel by the Hearth Waystone (`-x 899.5 -z 916.5 -face 891,907`). `-menu map-zones -map-zones <folder>` draws the zones of
  `world/zones.json` in that folder in place of the game's:
  `cmd/emberkeep/testdata/mapzones` has some made up ones. It works only with
  `-screenshot`.

### Heroic challenges

`cmd/emberkeep/heroic.go` (#635) has the banners, their prompt and the best times.

- **The banner** is gold and slate, never orange: that is for a boss's warnings. Off, it is slate with a dull gold sign.
  On, it is gold with a slate sign, and a light glows on its pole. With Reduced motion the cloth is still.
- **F** within 4 blocks turns it: **Turn Heroic on**, **Turn Heroic off**. While that boss is being fought the game says "Not now! Someone is fighting the …".
- **Who is told:** those within 48 blocks and those in the party of the one who turned it, at once, with a toast.
  Everyone else is told as they come within 48 blocks while it is on, once each time.
- **The plate of best times** shows over the prompt at the banner: normal and Heroic, alone and party, each with the names or "No time yet".
  The same plate shows within 1.8 blocks of the boss's pedestal in the Trophy & Keepsake Hall, from stage 3 on. A small gold and slate
  plaque marks each of the five pedestals, in the order of `world/heroic.json`.
- **A new best time** is a toast for everyone in the world.
- **Pictures:** `-seed 7 -x 494 -z 834 -face 495.5,830.5 -fight -menu heroic -screenshot …` has every banner on and made-up times. The banner and the plaque are placeholders until Design's models.

### Game menu

Built from issue #88 (design spec there; pictures in `design/menu/` on
the `design/ui-pass-1` branch). Code: `cmd/emberkeep/menu.go`, kit parts
in `cmd/internal/ui/menu.go`.

- **Esc never quits.** In play it opens the menu with Resume selected. If
  the Game Guide is open, Esc closes that first. In the menu Esc goes
  back to play; in the question it means Stay.
- **An overlay, not a pause.** The server and other players go on. The
  player's own body stops, as with the Game Guide, and is not
  shielded: it can still be hit. The HUD is hidden and a 45% black covers
  the world. The mouse is freed, and given back as it was on closing. The
  click that closes the menu is not also a blow or a block.
- **Fade:** when Esc opens the menu, the black cover and the menu fade in
  together over 120 ms. When it closes (Esc, Resume or Leave sparring) they
  fade out together over 120 ms. Going between the hub and a pane does
  not fade. With reduced motion on, the menu opens and closes at once.
  While it fades, the menu is drawn into a picture the size of the window
  and laid over the world at the fade's opacity (`menuLayer` in
  `cmd/emberkeep/settings.go`).
- **Closing gives play back at once.** As the menu starts to fade out, the
  keys, the mouse and the HUD are the game's again; the menu fading out
  takes no key and no click, and a row under the pointer does not light.
  Esc during the fade opens the menu again from where the fade is. If the
  Game Guide or a Sparring screen opens during the fade, the fade ends
  at once.
- **Hub:** 640 wide, centred, a panel. The title MENU, Cinzel Bold 32, gold, 4 px between its
  letters, with a rule, a strip with the player's name
  and where they play, and three rows: Resume, Settings and Save and
  Exit, 16 more below. The last row is as calm as the others, with a door
  icon (#542): a question always comes first, and warns where the world is not saved. **Esc is for system options
  only** (owner decision, 20 December 2026, #337): Statistics (the old
  Progress pane), the Codex, Achievements and Challenges are in the Game
  Guide (Tab), and the keeper's level, gear and Twists are in Character
  (P), Inventory (I) and Talents & Abilities (K). During a Sparring
  run a fourth row, **Leave sparring**, shows above Save and Exit: it
  takes the player out of the run, with no end screen (see "Sparring").
  In a playtest world only, a row **Playtest** under Settings opens the
  [playtest panel](#playtest-panel).
  In a dungeon the fourth row is **Leave the dungeon** (home icon): it
  asks "Leave the dungeon?" ("You go home to where you left your land.")
  with Stay (Primary, the keys start on it) and Leave (Quiet: nothing is
  lost, so no danger colour). Esc is Stay. See "Dungeons". A row that is not
  built yet shows dimmed and tagged "Coming soon"; the keys skip it and
  clicks do nothing. Every row works today.
  Rows are 56 tall and shrink to fit a short window, never below 44.
- **Keys:** Up and Down, or Tab and Shift+Tab, move over the rows that
  work. Enter or Space chooses. A click on a row chooses it. Key hints
  are at the bottom.
- **Save and Exit** asks "Save and Exit?" (Dialog Strong, gold) in a 480 by 248
  box, with Stay (Primary) on the keys, so Enter keeps the player in. The
  other button is Quiet. It is Destructive red only where the world is not
  saved, as leaving then loses it (`exitKind`). Left, Right or Tab
  move between the two. Leaving ends the game the same way the window's
  close button does, so the launcher's server saves as it always has.
- **Where the player plays** (from `-join`): a server on this computer is
  "Playing alone · Your land" (or Training grounds, or Your workshop) and saved; another
  computer's server is "On a friend's server" and says progress is kept
  there; a world inside the game (no `-join`) is not saved, so the row
  reads "Exit" and the question says "This world won't be saved."
- `-screenshot … -menu hub` or `-menu ask` takes a picture of either.
  `-menu settings` shows the Settings pane (see "Settings").
- **Not built:** gamepad keys.

### Playtest panel

Built from issue #624, for the grown-ups who test the game. Code:
`cmd/emberkeep/playpanel.go` (what it does to the scene) and
`playpaneldraw.go` (how it looks). A scene is described in
[Playtest scenes](playtest-scenes.md).

- **Only in a playtest world:** a world the game was started in with
  `-scene`, which runs inside this program and is never kept. Anywhere else,
  and always with `-join`, F4, F7 and F8 do nothing and the game menu has no
  Playtest row. They do nothing at an armour stand's screen either.
- **F4** opens and closes it, and so does the game menu's row **Playtest**,
  under Settings. Esc and the cross close it. It is an overlay like
  Character: the body stays, and the server goes on.
  Close the Echo wheel or a Sparring or dungeon prompt before using F4.
- **It changes a copy.** Nothing in the world changes until **Apply** (Primary),
  which hands the scene to the server in this program and closes the panel. A
  scene the server refuses says why at the foot, and changes nothing. While
  the copy is not the scene being played, the words by the title say so.
- **Start again** (also F5) plays the scene applied last from its start. **Undo
  all** puts the panel back to the scene the game was started with. **F7** and
  **F8** start the scene again with the keeper and every weapon a level down
  or up.
- **Save as** writes the panel's scene to `data/playtest/<name>.json` when the
  game runs from its source, and else to a `playtest` folder where it was
  started. The name is made into the id: small letters, digits and "_". A file
  that is there is written over at a second press only.
- **Pages,** at the left: Level & weapons (with no harm and no wait between
  skills), Skills & Twists (of the weapon in hand, and its bar), Gear (below),
  Essence & more, Place & time (with the party's size), Creatures, and Quest &
  Keep.
- **Gear** has the ten slots at the left. At the right is the piece in one: Starting (Nothing where there is none), Spring or one of
  the six tiers; its rarity, where Legendary is the unique of the slot and the tier; the weapon type, or a Spring piece's line; its perk, or
  how far a Spring piece is gilded; and the slot's keepsakes. What a piece cannot have is dimmed. Cloth is for common armour only, so a cloth piece
  made better takes the line of the weapon in hand. A choice that is gold already changes nothing. A piece's name has its rarity's colour.
  A weapon type comes into the hand with its piece. An off-hand piece brings a weapon for one hand with it, and the line at the
  foot says so. A weapon for both hands puts it in the pack until a hand is free again.
- **Every list is the game's data:** a new weapon, Twist, piece, creature,
  place or quest is in the panel with no change to it. A pick that the
  weapon's level does not open is dimmed, and a level set lower takes it out.
- **Creatures** go to an encounter site, so they need a zone as the place: with
  another place the page says so. Scroll either list with the wheel.
  A creature with no level set shows its lowest level in the land.
  "Clear them" leaves nobody at the sites.
- **Choices** are 32 tall, less than the 44 of the game's own screens: it is a
  tool, used with a mouse. In a small window those of Gear and Essence & more are less, so that a page fits at 1024 x 600. The one chosen has a gold edge.
- **Pictures:** `-scene crystal_troll -screenshot … -menu panel-keeper`,
  `panel-skills`, `panel-gear`, `panel-weapon`, `panel-bag`, `panel-place`,
  `panel-creatures`, `panel-nowhere` (no site chosen) or `panel-quest`.

### Statistics

Built from issue #90 as the game menu's Progress pane; a page of the Game
Guide since #337. Code: `cmd/emberkeep/progress.go` (the page) and
`stats.go` (the counting).

- The Guide's **Statistics** row (chart icon) shows the page at the
  right, as tiles two by two (34 high, 4 apart), the name at the left in
  Small `textDim` and the value at the right in Body Strong:
- **This game:** where you are, the weapon in hand, the mode, the
  gear set shown, how many other players are in your world ("None"), and
  the world: "Kept on the server" when joined to one (its save interval is
  not known to the game), or "This world won't be saved."
- **Your stats**, marked "This session": time played (with the
  land loaded), blocks placed, blocks broken and pieces chipped (each edit
  the game makes and sends counts once), dummy hits (the player's own
  blows the server says landed), rolls, visits to the training grounds,
  and distance walked (on the ground, not swimming or flying; a jump of
  place such as arriving does not count). Every one is counted, so no
  tile shows the design's "—".
- Values are drawn in Barlow, not Cinzel: Cinzel turns the units ("s",
  "blocks") into small capitals. Both groups fit a 1024 by 600 window.
- The Keeper Level and the Weapon Level are on the Character menu and
  the HUD (see "Character, Weapons, Inventory and Talents & Abilities").
- `-screenshot … -menu stats` takes a picture.
- **Not built:** saving the stats per player (they last one game), and the
  later rows: tier, ember essence, dungeons finished.

### Levels

Built from issue #322 (layer 2), with HearthKeeper's copy. Code:
`cmd/emberkeep/levels.go`, and `grind.go` for #367 part 4.

- **+XP from what gave it** (#367 part 4): each XP the server gives
  rises in gold, outlined, with a small sparkle, from where it came from
  (Progress.For and At): over a beaten enemy or an opened chest, "+10 XP"
  in `body` (16) so a fight with many foes stays clear; a dungeon's
  clear in the middle of the screen at 40% of its height, "+100 XP" in
  `heading` (20), since the keeper's own head is out of sight in first
  person; the day's first clear the same, with "First clear today!" in
  cream under it. Each rises 1.2 blocks (48 units in the middle) over
  1.4 s, fast then slowing, and fades in its last third. Two that start
  at one place together stack, the newer above. One behind the camera or
  more than 40 blocks away is not drawn. A gain that does not say where
  rises under the top middle as before, "+30 XP", over 1.2 s. The first
  Progress after joining shows nothing. With Reduced motion they do not
  rise.
- **The HUD's XP line fills** (#367 part 4, `stripFill`): it moves
  toward the keeper's XP at 1.5 bars a second instead of jumping. A
  level gained fills it to the end, then it shines (a cream box round it
  that fades over 0.6 s) and fills again from 0. The line is 2 high.
  With Reduced motion it is there at once.
- **The level-up moment** (#367 part 4): with each Progress that gains a
  keeper or weapon level, gold light bursts round the keeper for 1.4 s
  (`level_up` in `data/effects/abilities.json`: a flash at the chest, a
  gold ring at the feet, gold motes rising round them and a few
  sparkles).
  It sounds as `progress.level_up`, from the server's event. `-screenshot … -fight -menu
  levelup` takes a picture of the moment.
- **Level-up banners:** a panel at the top middle, gold edge and words,
  for 4 s each, one at a time: [star] "Keeper Level 4!" for the keeper;
  [weapon icon] "Bow Level 3!" for a weapon, with what the level gives on
  a second line in cream (#338): "Pick a Twist! Press K" when the level
  opens a Twist (#477), "Pick your mastery! Press K" at the mastery level
  (neither while all its choices are still to be built), and
  "New skill: Piercing Arrow!" at a skill level (2, 4, 6, 8) whose skill
  went on the fighting bar, "New skill: Meteor! Press K to put it on
  your bar" when the bar was full, and "New skill: Coming soon!" for a
  skill not built yet (#371). Since #367
  every level's second line starts with what it gives: "+8 Health · +1%
  Damage" for the keeper, "+6% Damage · Pick a Twist! Press K" for a
  weapon (the numbers are progress.json's `level_power`). The weapon icons are the menu's: sword, target (Bow), flame
  (Fire Staff), friends (Ember Censer), a bag with a leaf (Herb Satchel, #468). With Reduced motion they do not
  fade or rise.
- **Talents & Abilities** (K, #337; formerly Skills & Perks, a pane of
  Progress): "Change Twists for free at a hearth" at the
  right of the header, or why nothing changes now, as Weapons says it
  ("Not inside a dungeon!", "Not while fighting!"), with "Put on bar"
  dimmed. At the left, YOUR WEAPONS ("Pick one to see"): a card for each
  weapon, its picture, name, "Weapon Level n", a gold bar and its XP, and
  a gold "Pick one!" pill by its level while a Twist or the mastery waits (the
  level then says "Level n" where the card is narrow); a click
  shows that weapon at the right (the one in hand at first). With a fifth weapon
  (#469) the cards are rows: picture, name, "Lv n" and a gold dot for a pick that
  waits. ABILITIES
  ("Bow · Weapon Level 6"; "New skills at Levels 2, 4, 6 and 8" at the
  right, #338): five tiles, 120 tall, across the section (#371): the
  signature skill and the skills of levels 2, 4, 6 and 8 (six for the Bow,
  with Volley first, and for the Fire Staff, with Arcane Nova first, #606). An unlocked
  tile has its picture (none yet for the new skills), "Lv n", its name,
  its line (whole in the tooltip) and at its foot "On bar: 3" in gold,
  or a "Put on bar" button (a skill with a Twist on has a gold star and
  the Twist's name in place of its line); a click on it shows four small slot buttons
  1 to 4 in its place, and a click on one puts the skill in that slot,
  in place of what was there (PickLoadout). A locked skill is a dashed
  tile with a padlock, its name and line dim, and "Reach Level 6". A
  skill level whose skill is not built yet stays a dashed tile with a
  padlock, "Lv 2 Skill" and "Coming soon!". Under them, TWISTS.
  `-screenshot … -menu talents` takes a picture with a sample keeper.
- **TWISTS** (#477, `twistpane.go`; "Each one changes what a skill does";
  "1 Twist ready to pick!" in gold while one waits): a row for each of
  levels 3, 5, 7 and 9 and the mastery at 10, with a hairline between two
  (`twistPlace`, #542). A row has its "Level n" (in a gold pill while a pick waits), the skill's picture (left out where the
  row is lower than its 48 pixels) and name, then what is picked, and a
  button that opens the choice screen:
  - picked: a star, the Twist's name and line, an "On" pill,
    and Change. The star and the word say it without the colour;
  - waiting: "Parting Gift or Eagle Hop?" and Choose! (Primary);
  - above the weapon's level: dim, a padlock, both names, "Reach Level 7"
    and Look;
  - open with nothing built yet: dim, "Coming soon!" and Look.
- **The choice screen** (#477): "LEVEL 3 TWIST" (or "LEVEL 10 MASTERY"),
  "Bow · Rain of Arrows", and at the right "Choose one! You can't pick
  wrong.", or where a change is made ("Change it for free at any hearth").
  Under it Back, and "Now:" with what the skill does without. Two cards
  side by side (`twistCards`; a mastery has one to six), each a picture with
  the small corners of a part inside another (`ui.InnerPicture`), the Twist's name, one short sentence (at most 60 letters, checked in the
  data) and "Pick Downpour" (Primary: the choices are equal, so each has one). The one that is on has a gold edge,
  a star by its name and "On" in place of the button. A dimmed button says
  why: "Change it at a hearth", "Reach Level 7", "Coming soon!", or the
  fight. Esc goes back to Talents & Abilities; K closes. A pick goes to the
  server (PickTwist), and its Progress turns the card on. The pictures are
  panels of the combat storyboards, cut by `tools/twist_pictures.py` and
  loaded as they first show. `-menu twist`, `twistchange` and `mastery`
  take its pictures.
- **What levels give** (#338), said plainly: the Abilities header says
  when new skills come, the foot when Twists come, Character's header
  says what the Keeper Level gives in all (#367): "Gives +24 Health · +3%
  Damage" at level 4, "Level up for more Health and Damage!" at level 1.
  Equipped Weapon says what the weapon's level gives in all, "+30%
  Damage · Twists and skills: Press K" at level 6, or "Brings damage,
  Twists and skills. Press K" at level 1.
- **Not built:** the skills of levels 2, 4, 6 and 8 themselves ("Coming
  soon!").

### Character, Weapons, Inventory and Talents & Abilities

Built from issue #337 (owner decision, 20 December 2026), from the My
Gear pane of #323 and Skills & Perks of #322, after design's approved
mock-ups (`design/ui/review/rpg_menu_{character,weapons,inventory,talents}.png`
on `design/ui-pass-1` at 8bd1ef4). The mock-ups' Boots, Trinket and Rare
were placeholders. The game shows the ten slots and five rarities of
[Loot and gear](loot_and_gear.md) (#604). Code: `cmd/emberkeep/rpg.go`
(the keys, the bar of buttons, and the level at the bottom left),
`lootpane.go` and `keeperloot.go` (Character and Inventory), `keeperpages.go`
(their pages Stats and Pack), `rpgdraw.go` (what the menus share), `levels.go`
(Talents & Abilities), `mygear.go` and `gear.go` (what is shared with the Hearth).

- **Four menus, each with its key:** **Character** (P), **Weapons** (U),
  **Inventory** (I) and **Talents & Abilities** (K). A key opens its
  menu, closes it when pressed again, and changes straight to another
  when that one's key is pressed. Esc closes any of them. They work the
  same in build mode and fighting mode. The keys do nothing while a name
  is typed (the workshop's blueprint name, the block painter), while the
  game menu (Esc) is open, on a Sparring screen (its end screens too), on
  a dungeon's screens (Dungeon Clear too), or between two worlds; a
  menu opened from Dungeon Clear's buttons (#338) still closes with its
  key. C still
  chips in build mode: P, U, I and K were read by nothing before
  (`rpgKeys`, `rpg_test.go`). Opening one closes the Game Guide and the
  Build Library. In Character and Inventory, Tab moves focus and Enter chooses.
  In Weapons and Talents & Abilities, Tab opens the Guide. A Sparring run
  starting, a Sparring screen, Dungeon Clear, the fallen-party screen and
  "Keep going?" close it.
- **The frame** (`rpgFrame`): the Codex's panel (up to 1100 by 640,
  centred, over the scrim). The title at the top left in the gold title
  face, which nothing else in a menu uses (#542) (CHARACTER, WEAPONS, INVENTORY, TALENTS & ABILITIES), what belongs
  at the right of the header, and a square close button with a cross.
  Under a rule, the menu's sections, 16 apart: boxes with a gold title (Body,
  strong). Inside a section a hairline divides rows and columns (`ui.Hair`,
  `ui.HairDown`); only what can be clicked, or a piece of gear, has a box of its own. At the foot, under a rule, the keys and a hint in Small
  `textDim` ("TAB Next · ENTER Choose · ESC Close"). Each menu fits a 1024 by 600 window.
- **Character** (P) and **Inventory** (I) are one pane with five pages, chosen at
  the top right: Gear, Stats, Pack, Make and Salvage. P opens Gear and I opens
  Pack; the key of the page's menu closes it (P for all but Pack). Gear, Make and
  Salvage are in [the ten slots](#the-keepers-ten-slots-making-and-salvage).
- **Stats** (`drawKeeperStats`). At the left, KEEPER LEVEL with a gold bar,
  "120 / 400 XP" and what the level gives, "Gives +24 Health · +3% Damage" (#338,
  #367). Under it KEEPER STATS:
  five columns with hairlines between them, from the levels and the gear worn with the weapon in hand,
  all from the server's own sum (`gear.Tuning.Might`): **Power** first, with a gold number (#367 part 4: harm times the harm the
  keeper can take, 100 for a new keeper; its tooltip says so), Health
  (100, the keeper level's and the gear's, in green), Damage "+n%" (the
  levels' and the gear's together, as the server multiplies them,
  #367), Defense (the word of the pieces' cards) and Essence find "+n%". Then
  a card 36 high (#367 part 4): a gold flame and "Epic piece:
  sure within 3 Nature Elemental wins" in `textDim`, or, gold-edged in
  gold, "Your next Nature Elemental win gives an Epic piece!"
  (`gear.Tuning.PityLeft`). At the right, EQUIPPED
  WEAPON (what its level gives at the right, see "What levels give"): its name, "Level 6", a bar and "210 /
  520 XP", and **Switch Weapon** (Primary, with an arrow) that opens
  Weapons. Under them the pictures of its basic attack and of what is on keys
  1 to 4, as in Weapons (`skillRows`): each tells its name, key and Twist in its
  tooltip, and one still to come is dim with a padlock. "Switch any time outside
  a fight. Quests give you new weapons!" stands beside them where there is
  room, and is Switch Weapon's tooltip. With bare hands the box says "No weapon yet" with **Get a
  weapon**, which opens Weapons, and no Twists show. ACTIVE TWISTS (the weapon's name at the right): a row
  with a star for each Twist and the mastery picked, its name and its line; where
  they do not all fit, two across with their names only
  (`activeRows`), and the line in the tooltip. Or "No Twists yet. Reach
  Weapon Level 3 to pick one!".
- **Weapons** (U, owns changing weapons): "Switch any time outside a
  fight" beside the title, or why not: "Not inside a dungeon!" or "Not
  while fighting!" (a Sparring run). Drawn after `weapons_menu_modern_v1` (#542);
  the places come from `planWeapons` and `planWeaponCard`, which a test holds to
  every window and UI size. At the left ("4 of 16 found"), a row for each
  family (MELEE, RANGED, MAGIC, SUPPORT) and a cell for each of its four types,
  built or planned (#466). A type the keeper has shows the picture of the
  weapon as it is built (`art/weapon_<id>_48.png`, and the quests' pictures of
  the first four), with "Lv 6" under it, or "In Hand" in a gold outline; one they
  have not is **the same picture, dark**, with a padlock. A child who cannot read
  chooses by it. The small icons beside a name elsewhere are `weaponShapes`: the
  same weapons in thick strokes of one colour. A click chooses a cell (gold edge).
  At the right, the type chosen: its picture, its name, its tag ("Guard &
  Smash", "Hold to Draw · Long Range", "Cast & Burn · Mid Range", "Ranged
  Wave & Heal"), "Weapon Level n" with a gold bar and its XP, and then:
  - **Five rows** with hairlines between them (`skillRows`): the basic attack
    [LMB] and what is on keys [1] to [4], from that weapon's own level and
    loadout, in hand or not. Each has its picture (left out where the offer to
    bare hands leaves less than its 48 pixels) and name; its line is in the
    tooltip. A key still empty has the skill that comes to it, dim, with a
    padlock and "Level 4". A weapon has a fifth skill beside its basic attack:
    Talents & Abilities shows all of them.
  - **The Twist on** for a skill is a gold badge on that skill's row, and so is
    the mastery picked ("Fork + The Biggest Spoon"). A badge too long to stand
    beside the name goes under it, with a star.
  - **Mastery** (`masteryOf`): a bar to the level that opens it and "Level 6 of
    10", since a mastery has no XP of its own; from there the bar is full, with
    "Pick one! Press K" or a star and the name of the one picked.
  - **Equip Weapon** (Primary), or "In Hand" (gold outline) for the one in hand.

  A locked one has "Not yours
  yet" and "Quest: " with the name of the quest that gives it, or "Its quest
  is still to come!". Its name is not told: finding it is the quest's. In the
  training grounds a locked one that is built has **Try it here!** (Primary), or
  "Trying it out!" (gold outline) while it is lent (#469). Equip Weapon
  asks the server (SetWeapon); its Progress puts it in hand, and the best
  weapon of that type in the pack is held. Foot: "U / ESC Close · Quests give
  you new weapons · Level each one up on its own!".
  **With bare hands** a gold box over both says "You need a weapon first. Pip
  has one for you!" with **Show me!** (Primary; takes the first quest that
  gives a weapon) and **I know all this!** (the four basic weapons at once).
  While no quest gives a weapon only the second is there. A dungeon or
  Sparring start with bare hands opens this menu; a friend's bare hands say
  "Bo needs a weapon first! Pip has one.". On **Your Party** such a keeper sees
  "One short lesson with Pip, and you are ready." and **Learn it!** where
  Start is: the lesson of the first basic weapon nobody in the party holds. `-menu weapons-bare` and `-menu
  weapons-locked` take pictures. A skill's
  picture is the action bar's (`iconArt`): every skill of the four
  starter weapons has one since #371 S5. A skill of a data folder's
  weapon with no picture shows an empty square (#341).
- **In a fight** (for weapons, Twists and gear): a Sparring run or a
  dungeon run, being down, or a blow under way (`Server.mayPick`).
  Holding the weapon out in fighting mode is not a fight, so weapons
  change anywhere else: on Your Land, in the training grounds and in the
  workshop. Weapons stay fixed inside a dungeon, so a party's rule of no
  two weapons of one family holds (see "Parties").
- **Pack** (I, `drawKeeperPack`). At the left, every piece in the pack ("9 of 40"), two
  across, the newest first, a page at a time with ‹ and ›: its picture, its name,
  "Better" with the arrow, and **Wear**. A click on a piece shows its card on
  the Gear page, at its slot. The server's refusal or
  answer shows at the foot of the list ("Not while fighting!", "Not
  inside a dungeon!"). At the right, CRAFTING MATERIALS: a row for Ember
  Essence, each material (a zone's once some is found), the fragments ("6 / 10") and, once found, the
  Spring Ember; each its picture (a zone's material the one Make shows), name and "×n", dim at none. Under
  them "Gild and upgrade at the Hearth. Use a zone's stuff in Make."
  and **Visit Hearth** (Primary, full width), which closes the menu and
  opens the Hearth station in the Guide at Your land; in a dungeon it
  cannot be used ("Not inside a dungeon!").
- **Talents & Abilities** (K): see "Levels".
- **Pictures of keepsakes**: each has its own, 48 × 48, on its card, in the slot it is worn in
  and at the end of its quest (`-menu inventory-keepsakes` shows them).
- **Blanket cape** (`quest_cape.go`, #473; reward of quest 21): red wool with a large
  button, over whatever a keeper wears. It hangs from the shoulders and lifts off the back with
  the speed; with Reduced motion it does not flutter. Eight buttons, by the keeper's
  number.
- **High lantern** (`quest_high_lantern.go`, #473; reward of quest 22): within 3 blocks of
  one of the two the use key's word is "Up to the wall" or "Down to the stair".
- **Keepsakes** (`charms.go`, #466; the data is in
  [Quests](quests.md#keepsakes)): a keepsake's card says what it does,
  and Salvage does not list them. A charm that
  is used has a quiet pill over the weapon at the bottom left, "Hum  [O]", gold, and dim
  while it waits; O or a click uses it. All keepers near see the same:
  - *Flowers* grow every 0.7 blocks, left and right of the way, in four
    colours, and shrink away after 6 s. Not in water or in the air.
  - *Ghost*: a sheet over the body with two eyes that are not quite level;
    the feet and the hands show. It wobbles; still with Reduced motion.
  - *Night-Light*: a warm light 16 blocks far, from dusk to dawn and in a
    dungeon. It is a `glow.Light` with `Lamp` set, so it lights the dark,
    which a hit's flash does not. A hit's flash comes first: four lights fit.
  - *Hum*: the keeper sways, and animals within 16 blocks turn to them and
    sit until it ends, and are not frightened (`internal/wildlife/listen.go`).
    Butterflies, fish and birds in the air go on.
  - *Warmth*: six small embers circle its wearer.
  - *Mark*: a gold arrow of blocks, a ring and a column of light at the
    place, for the party.
  `-menu charm-lullaby` (any id) takes a picture of a friend with one.
- **The Echoes' wheel** (Y, `echoesdraw.go`, #486; the rules are in
  [Echoes](echoes.md)): the view darkens by 45% and ten 140 by 106 tiles stand
  in a ring, the first at the top and the rest clockwise, each with its
  number key. A learned one shows its picture and name; the others are
  black shapes with "?" and three small leaves for the best try. The tile
  the pointer or the arrow keys chose has a 3 px gold edge, and the 400 by 156
  panel in the middle says what it does, or the riddle that leads to it. It is
  a menu: the player stands still, and Esc closes it alone.
- **An Echo learned** is told once: the banner "New Echo! Mud Pie" and a toast
  with "Press Y to do it."
- **The leaves** (`drawEchoLeaves`), which stay lit for the whole run: for 3.5 s after a leaf lights, a small
  dark panel with three leaves, the lit ones gold with a cream vein, and "One
  more dodge!" or "Now win!". Over the keeper's head. The new leaf pops; not with Reduced motion.
  While a quest step is followed the leaves have no words, outside Sparring and dungeons: the objective says what to do.
- **Join in**: while a friend near has just started an Echo, a notice under
  the middle of the view: "Bo does Mud Pie! [Y] Join in". An Echo's word
  ("Splat!") shows over each head for a second from its funny moment.
- **The bar of buttons** (`microPanel`, `microBoxes`): at the bottom right,
  16 from both edges, five 44 square buttons on one dark panel: Character [P]
  (a keeper), Weapons [U] (a sword), Inventory [I] (a pouch), Talents [K] (a
  star) and Guide [Tab] (a book), each its picture in cream over its key. Its
  name is in its tooltip. The open one has a gold edge; the pointer lights the
  edge gold too. Never orange or red. Where a row does not fit beside the build
  bar (a 1024 by 600 window) the buttons go three and two.
  It is clickable whenever the pointer is free: with the
  free cursor, or while Left Alt is held in captured-mouse views
  (`pointerFree`). A click on it opens its menu and is used up: it never
  places, breaks, swings or aims, and its release does not use what the
  menu has under the pointer (`hudPress`).
- **Gold dots** (`drawDueDot`): a gold dot with a soft glow at a
  button's top left that pulses slowly (never flashes; still with
  Reduced motion) on Talents while a Twist or a mastery of any weapon
  waits to be picked, and on Inventory after gear is found (a Found with
  a piece) until Inventory is opened.
- **The level and the weapon** (`drawStrip`), at the bottom left in both modes:
  a "Lv 4" pill, the gold XP line, and over them a quiet pill of the weapon in
  hand, "Bow · Lv 6". In build mode, with no health, they stand alone. With the
  pointer free, a click on the level opens Character and a click on the weapon
  opens Talents & Abilities; each has a tooltip, and the level's says the XP.
- **First play:** once on a computer, the line "Your weapon is ready! Press U to
  see all of your weapons." shows above the bar for 8 s, as soon as the
  keeper has a weapon
  (`seen_weapons_cue` in settings.json, as the Sparring card is kept).
- `-screenshot … -menu character`, `keeper-stats`, `weapons`, `inventory`,
  `salvage` or `talents` takes a picture with a sample keeper and kit.
- `-menu perk-warm_spark` shows a Warm Spark between two creatures.
- **Perks in the picture** (#604): a Warm Spark is four small cubes, cream and
  then gold, that fly in a low arc from one creature to the next. Never orange:
  that is danger's. Harm of a spark or a thorn shows its number, and neither
  shakes the picture nor sounds like the weapon. Lantern Light is a warm lamp at
  the keeper, as a keepsake's is, and it also shines by day in a cave.
- **Not built:** giving gear to a friend.

### Hearth

Built from issue #323, with HearthKeeper's copy. Code:
`cmd/emberkeep/hearth.go`.

- The Hearth station fills the Game Guide's panel, as the painter does.
  It opens from "Hearth" (Primary) on the Guide's "Your land" page, with
  "Make and change your gear." under it, so it works from anywhere, as
  the Guide's ways do; from Visit Hearth on the Inventory menu (#337); and from
  the hearth on Your Land: beside it the prompt is "F Hearth", and F
  there opens the Guide's frame with the station open. "‹ Back" or Esc goes back
  to the Guide's page. The server refuses its requests during a fight.
- **The hearth on Your Land** (#337, `hearthsign.go`): the ring of stones
  and logs at the land's middle has a wooden signpost on its brick floor
  (a post and a board with a gold flame) and a small anvil, and "Hearth"
  in cream on a dark plate over the signpost when it is near and in
  view. The game draws them: they are not blocks.
- The header has HEARTH; under the rule, four tabs, each a picture and a
  name: [anvil] Craft, [fragments] Forge, [gold star] Gild, [ember] Upgrade
  Hearth. Craft, Forge and Gild are for Spring gear. The tiers' gear is made, and
  every piece salvaged, in Character ([the ten slots](#the-keepers-ten-slots-making-and-salvage)). The open one has a gold edge. The
  last answer shows at the bottom left in `cream` for 2.5 s: "Made!
  Common Bramble Hood", "Forged! …", "Gilded! +2", "Fully gilded! +5",
  "+3 Fragments", "+8 Ember Essence", "Need 4 more fragments", "Not
  while fighting!", "Your backpack is full!" or "Not enough yet.".
- **Craft:** at the left, "Make a piece": the slot (those Spring gear has: Helm, Chest,
  Legs, Boots, Gloves, Amulet and Main Hand) and the family (Melee, Ranged, Magic,
  Support), each chosen one gold; the piece's name with its quality; the
  cost ("4 Root Fibre · 5 Ember Essence") and "You have …"; "Make it!"
  (Primary). At the right, "Upgrade to Uncommon": "Pick a common piece to
  upgrade.", the common Spring pieces (not the cloth, and none of a tier), the cost, and "Upgrade to
  Uncommon". A button that cannot be paid for is dim.
- **Forge:** [fragments] "Collect fragments to forge Epic gear!",
  the row of 10 fragment icons (filled gold, or an outline for one still
  to collect) and "Fragments 6 / 10"; with enough, [glow] "Ready to
  forge!". The slot and family, the piece's name, "Forge it!", and "Need
  4 more fragments" while short.
- **Gild:** [gold star] "Add gold to your Epic gear to make it
  stronger and shinier!", the Epic Spring pieces, and for the one
  chosen five stars, +1 to +5, filled and a little lighter gold each
  step, the cost and "Gild it!". At +5 it says "Fully gilded! +5". With
  none: "Only Epic gear from Spring can be gilded."
- **Upgrade Hearth** (#325): the Spring Ember (a green flame in a gold
  ember, with a leaf). Without it, "Bring the Spring Ember home!" and a
  dim "Upgrade Hearth". With it, "You brought the Spring Ember home!" and
  "Upgrade Hearth" (Primary), which asks "Place the Spring Ember in your
  hearth?" with "Yes!" (Primary) and "Not yet" (Quiet). Yes asks the
  server (`UpgradeHearth`); it spends the ember once and saves it. The
  answer: "Your hearth burns brighter!"; a second time, "Your hearth
  already burns bright!". Then the **Season 1 complete** screen fills the
  Hearth's frame: "Season 1 complete!" (title), "You brought the Spring
  Ember home, keeper!", the Spring Ember (96), and [home] "Back to
  hearth" (Primary), which goes back to the tab. After, the tab says
  "Your hearth burns brighter!" and "Hearth upgraded" cannot be used.
- **The hearth on the land** burns with the Spring Ember once upgraded:
  a green glow in the logs, a gold flame over it and a soft warm light.
- `-screenshot … -menu hearth` (or `forge`, `gild`,
  `upgradehearth`, `emberhearth`, `hearthask`, `season`, `hearthdone`)
  takes a picture of a tab with the sample kit; `-menu hearthlit` shows
  the upgraded hearth on the land.

### Loot on the ground

Built from issue #604, from Design's picture
(`design/loot/loot_ui_and_beams_mockup.png` on `design/ui-pass-1`). The rules
are in [Loot and gear](loot_and_gear.md), and what the server does in
[Architecture](architecture.md#loot-on-the-ground-604). `-loot-demo` shows it
with no server. Code: `internal/lootdrop` (the flight, which chime, which
card), `cmd/internal/impact/loot.go` and `loot_draw.go` (the light),
`cmd/emberkeep/loot_drops.go`, `loot_take.go`, `loot_piece.go` and
`loot_card.go`.

- **The flight.** A drop is a piece, where it starts, where it lands, when,
  and a seed. Where it is at a moment follows from those alone, so whoever
  makes the drop chooses where it lands. It goes up, comes down at 80% of the
  way, and takes two small bounces: about 1.5 s. The rarer, the higher (1.4 to
  3.8 blocks).
- **The fountain.** Pieces pop up 0.06 s after each other, the best one last,
  each with a few sparks, and land at least 1.5 blocks apart.
- **The beam** rises in 0.35 s once a piece lies: in its rarity's colour with
  a paler middle, and a pool of light on the ground. The numbers are in
  `data/effects/loot.json`, which is refused unless each rarity is taller and
  at least as wide and strong as the one before.

| Rarity | Colour | Beam | Badge |
|---|---|---|---|
| Common | `#E6EAF2` | 2 blocks | Dot |
| Uncommon | `#3CD070` | 2.8 | Shield |
| Rare | `#4BA3FF` | 3.6 | Diamond |
| Epic | `#A56BFF` | 4.6 | Hexagon |
| Legendary | `#F5C451` | 6 | Star |

- **The badge** hangs in the beam, with a dark edge, and stands on the card
  beside the rarity's word: colour is never the only signal.
- The beams are drawn before the enemies' telegraphs, so no light covers a
  danger mark. With no danger mark they are drawn after the water, so that a
  beam in front of water shows too. At most the 48 nearest are drawn.
- **Effects quality.** Every quality draws the beam and the badge, as they
  say something. The added glow is for High; the sparkles and sparks are half
  at Low and none at Off.
- **Reduced motion.** A piece lies where it lands from the start, its beam
  stands at once, its sparkles stand still, and no sparks fly.
- **The chimes** are a ladder, each richer and louder than the last (see
  [Sound](audio.md)): 0.55, 0.85, 1.85, 2.6 and 4.2 s long, all in D major. Of a
  fountain the best rarity's is heard in full 0.2 s after its piece lands, and
  before it at most two others at a quarter of the loudness. A keeper hears only
  their own drops, as the server tells nobody else of them.
- **The other sounds** (#607), in `data/audio/events/loot.json`: a pop with a
  whoosh as a fountain goes up, a soft tick for each piece that lands (at most
  3 at once), and a short pluck for a piece picked up, higher for a rarer one.
  The pluck takes the place of the sound of a piece found. The card has a very
  quiet tick, once for a piece. With Reduced motion there are no landing ticks,
  and the chime is 0.2 s after its piece shows. A piece put on the Armor Stand has a
  knock on wood; taking on, taking off and salvage sound as in the menus.
- **The card** shows for a piece within 6 blocks: the one aimed at, else the
  nearest, and never two. It is 264 wide, at the left, half way up: clear of
  the middle, the health and the toasts. Its edge is the rarity's colour. It has
  the badge and the rarity's word, the piece's name, what comes off for it,
  then Attack, Defense and Health: the piece's own number, and what it
  changes, `better` with an arrow up or `worse` with an arrow down and a minus
  sign. It compares with the set the Character menu shows as worn. No change
  has no arrow. A perk's name and words are under a line. A
  two-handed weapon is compared with both hands, and an off-hand piece with a
  two-handed weapon.
- **In a fight** there is no card while any danger mark shows. A menu hides it
  too.
- **Picking up is F**, as all that is taken: the prompt says "Pick up" and the
  piece's name, for a piece that lies within 3.5 blocks. It is the one aimed at,
  else the nearest, and the card is then of the same piece. Walking over a piece
  does nothing. F shows only what a quest needs before it.
- **With a full backpack** the piece stays, and the line says "Your backpack is
  full! Make room first." What was left lying says "Your loot is in your
  backpack!" What was found comes as the usual toasts.
- Names, perks and their words come from `data/gear/catalogue.json`.
- **The pieces** are Design's models of `models/gear` (`figure.Lying`): a helm
  and boots stand, and all else lies on its flat side. A piece with no file of its
  own is a simple shape for its slot (`drawLootPiece`): a tier's legs, boots,
  gloves, amulet and ring, and a tier's weapon that is not a sword.

`-loot-demo fountain`, `beams` or `card` shows each, in play too, where the
fountain comes again every 6 s with its sounds. `-loot-demo fountain,SECONDS`
with `-screenshot` is that long after the pop. With `-bench`, `fountain` and
`beams` show 20 pieces: `-bench 20 -bench-still -loot-demo beams -bench-parts`, and again with
`-bench-skip loot`.

### The keeper's ten slots, making and salvage

Built from issue #604, from the same picture of Design's. It is the
Character (P) and Inventory (I) menu. Code: `cmd/emberkeep/lootpane.go` (what it
may do), `lootpane_layout.go`, `lootpane_draw.go`, `lootpane_demo.go` (made-up
loot for pictures) and `keeperloot.go` (the keeper's own kit).

The pane holds no gear. Whoever opens it (`openLoot`) gives a function that
fills a `keeperLoot` each frame: the worn set, the pack, the materials, the
weapon types that can be made, why nothing can be changed now, the last answer,
and what to call for Wear, Take off, the armour stand, salvage and making. In play
that is `kitLoot`: the kit as the server last told it, and requests to the
server. Nothing changes on the pane before the server's answer, and a refusal
stands under the list in plain words ("Your backpack is full!").

It uses the menus' frame, with the pages at the top right. **Stats** and
**Pack** are described above; here are **Gear**, **Make** and **Salvage**. Every part takes the pointer, and Tab and Enter; the corner's
cross is for the pointer, and Esc closes the pane. Everything that is pressed is
44 high or more except that cross and the weapon buttons on Stats.

- **Gear.** At the left the keeper stands in what is worn, with five slots on
  each side: Helm, Chest, Legs, Boots and Main Hand; Amulet, Cape, Gloves, Ring
  and Off-Hand. A tile has its piece's picture, its rarity's edge and, in the
  corner, the rarity's shape. An empty tile is dashed with a faint picture.
  A `better` arrow on a tile says the pack has a better piece. Under the keeper
  stand Attack, Defense and Health of the whole set, 24 high.
- **The pack** shows the pieces of the slot chosen, the better ones first. Better
  means that a number goes up and none goes down: then the row says "Better"
  with the arrow, and its Wear button is the copper one. A piece that is not better says nothing in its row; its card has what goes up
  and what goes down. With nothing worn in the slot, the card says "You wear nothing here yet" and counts all the piece gives; the worn
  piece says "You wear this" and has no comparison. One press on Wear asks the server to equip the piece.
  Gear keeps its card selected until the server equips it. A refusal leaves it selected.
- **The card** is the ground's (`lootCard.draw`): one look for both. It shows the
  piece under keyboard focus while using Tab, or under the pointer while using
  the mouse, else the one chosen, else the one
  worn, which says "You wear this". A keepsake says "Keepsake" for its rarity.
- **Take off**, under a worn piece's card, puts it into the pack, and is refused
  when that is full. A weapon taken off leaves the hands bare, as with no weapon
  of the type in hand left.
- **An empty slot** says what goes there. With a weapon for both hands the
  off-hand's tile says "Both hands", with no picture behind the words, and its card names the weapon and says that
  a shield puts it back in the pack.
- **Make.** First the tier, each with its material, where that is found and how
  much the keeper has; then the slot, and for the main hand the weapon type. The
  card shows the piece against what is worn. Under it stand what it takes, what
  the keeper has and, when that is too little, how much more to find and where.
- **Salvage** lists the pack's pieces, the weakest first in each slot. It says
  what a piece gives before it is pressed. A Rare piece or above asks once more,
  and says it can not come back. Paging through the list clears the choice
  and cancels the question. What is worn and keepsakes are not listed. A
  piece from before the tiers gives Ember Essence, or Fragments for a second Epic
  of its slot and family.
- Nothing speaks of a level: a keeper may wear and make anything.
- The Salvage button and the question's Yes have the danger look, as every
  button that ends something. A number that goes down is `worse`.
- A signature weapon's or shield's picture is drawn once from its own model
  (`uniquePicture`). A piece from before the tiers has its slot's or its
  weapon's picture in its rarity's colour, and a keepsake its own.
- Only a sword has a model for each tier: another weapon type is drawn as the
  keeper holds it in play, and a signature piece without a model as its tier's.
- Nothing moves, so reduced motion changes nothing.

See them with `-menu paperdoll` (and `paperdoll-pack`, `paperdoll-hands`,
`paperdoll-empty`, `paperdoll-busy`) and `-menu lootcraft` (and
`lootcraft-weapon`, `lootcraft-salvage`, `lootcraft-sure`).

### Armour stands

Built for #604. Code: `cmd/emberkeep/standpane.go` (the screen) and `stands.go`
(the gear in the world).

- Beside the keeper's own stand the prompt says [F] "Armour stand". F opens its
  screen, in the frame and with the parts of [the ten slots](#the-keepers-ten-slots-making-and-salvage):
  the stand as it is, its ten slots, what the pack has for the slot chosen (the
  best first, each with "Show"), and the card of a piece with "Show it" or "Take
  it off" and "Take all off".
- Nothing here has an arrow or "Better": gear on a stand gives nothing, and the
  screen says so.
- A piece that can not be seen on a stand (an amulet, a ring, gear from before
  the tiers but for its weapons) may be put there, and its card says that it is safe.
- What is worn is not in the list. In a dungeon or a fight the screen says why nothing
  can change. It closes when the stand is taken away.
- "Show it" under a piece's card in the ten slots puts it on the nearest stand on the
  keeper's land that has room for it (`game.toStand`), or says what to do first: take
  it off, go home, or place a stand.
- A weapon leans on the stand as in the loot pictures. Nothing moves, so reduced motion changes
  nothing.

See it with `-stand-demo screen`; `-stand-demo row` and `hall` show dressed
stands in the world.

### Loot toasts

Built from issue #323. Code: `cmd/emberkeep/gear.go`.

- What a win gives a keeper (the server's Found) shows as toasts at the
  right, under the [quest line](#the-quest-tracker) and the bounties, 40
  high, up to five at once and as many as there is room for above the bars
  (the rest wait), each for 4 s and
  fading out at the end: [sparkle] "Found! Uncommon Bramble Hood" (the
  quality word in its colour, the edge too), [ember essence] "+5 Ember
  Essence", [fibre] "+2 Root Fibre", [fragment] "+1 Fragment", [ember]
  "+1 Spring Ember".
- **Where it went** (#338): a gear toast has a second line in cream,
  "Press I for Inventory to wear it"; essence, material and fragment
  toasts have "Press I for Inventory · Craft at the Hearth", and a zone's
  material "Press P for Character · Make gear with it". A toast with
  a line is 58 high. Gear found also lights the Inventory button's gold
  dot until Inventory is opened (see "Gold dots").
- An Epic or a Legendary piece is the big moment: a gold banner with a
  gold glow under the level banners' place, "Epic! Bow", for 3.5 s.
- With Reduced motion they do not fade. `-screenshot … -menu loot
  -demo` takes a picture.
- Spring dungeon enemies drop materials and Ember Essence, and their
  chests can drop gear (#324). The Nature Elemental gives each keeper
  their own end-boss loot and one Spring Ember (#325).

### The Keep's secrets

Built from issue #444 (K8 of [The Keep](keep.md)). Code:
`cmd/emberkeep/secrets.go`.

- **Prompt.** Within 4 blocks of a secret the prompt names it, and
  F uses it: "Pull the lever" or "Push the
  lever back", "Push the cracked stone", "Unlock" at a locked door with
  its key ("Locked" without it), "Take the Gardener's Key" at a key's
  stone. The nearest one wins. An open door and a key the keeper has
  show no prompt.
- **Toasts**, as the loot toasts: [sparkle] "A
  hidden door opens!", "Ann opened a hidden door", "Ann closed a hidden
  door", "Ann found the Herbalist's Nook" (a friend within 48 blocks);
  [gold key] "Key found! The Gardener's Key" with "It opens a locked door
  in the Keep" in cream under it.
- **A room found.** Walking into a hidden room for the first time shows a toast:
  [sparkle] "Secret found · 3 / 12" with the room's name under it. The count is
  only there, and nothing of the secrets stays on the HUD. The keys a keeper holds
  are in the Codex. `-screenshot … -demo -fight -menu secretfound` takes a
  picture.
- **Line said** (above the bar): "Locked. The Smith's Key opens it.",
  "You have the Smith's Key already.", "Someone is inside. The door stays
  open.", "The hidden door closes."
- **Mist.** A closed door with `mist` breathes small pale puffs out of
  its face within 64 blocks; they stop when it opens.
- `-screenshot … -secrets open` opens every door and pulls every lever
  for a picture.

### The Keep's chests and bounties

Built from issue #451 (part K10 of the Keep). Code:
`cmd/emberkeep/bounties.go`. The server owns every chest and bounty; the
game only shows what it says.

![The quest board: a bounty done, one on its way and one to take](images/keep-k10-board.jpg)

- **A chest of the Keep** is a wooden chest with an iron band, drawn by
  the game (not blocks). Each keeper sees their own: while it is theirs
  to open, it is shut, with a gold clasp, a soft gold glow that breathes
  and three small sparkles rising; once opened, its lid is up and it is
  dark inside. A friend beside it may see it shut.
- Beside a chest the prompt on the HUD is "F Open chest"; F asks the
  server to open it. Opened, the prompt says "Opened today" (a ward's
  chest) or "Opened" (a hidden room's chest, which opens once).
- Opening one shows the toast [chest] "Chest opened!", the XP rising,
  and the loot toasts ("Loot toasts"). Again the same day: [chest] "You
  opened this chest already!" with "It fills again at 4:00" (the hour
  from `data/keep/bounties.json`).

![A ward's chest, still to open, and opened with its loot](images/keep-k10-chest.jpg)

- **Drops:** what a ward's creature drops shows as the loot toasts; every
  keeper in the ward gets their own.

![A ward creature's drop and a bounty done](images/keep-k10-drop.jpg)

- **The quest board** in the Hearthyard: beside it the prompt is "F
  Bounties", and F opens BOUNTIES in the Guide's frame (Close, F, Tab or
  Esc shut it). Under the title: "Take a bounty, do it, then come back
  and claim your reward!", then the day's three bounties as cards, one
  for each group ("Near the Hearthyard", "The middle wards", "High in the
  Keep"; in a world with no giant Keep "The meadow", "The crags and the
  bog", "The amberwood and the mountain", and the board is by the Central
  Hearth; Small Strong, `textDim`). A card has its words (Body Strong),
  once taken a bar with "n / N" (gold, green when done), the reward in a
  line ("+250 XP · 20 Ember Essence · 2 Bright Sap · a piece"; `gold`,
  or Uncommon's own colour when it is an Uncommon weapon), and one big button:
  "Take it!" (Quiet: three equals), "Claim!" (Primary, and the card's edge gold)
  when done, "Keep going!" while counting, or "Claimed!" (`good`). Away
  from the board the buttons are dim. At the bottom: "New bounties every
  day at 4:00. Friends in your party near you count with you."
- **The bounties taken** stand at the right under the [quest line](#the-quest-tracker),
  with no panel, until they are claimed. A small line for each, with a gold flag: the goal in a few words ("Sproutlings", "Garden",
  "Chests", "Reach Middle Ward", or the zone or creature of a bounty in a zone) and "n / N", or "Claim!" in gold when it
  is done. A line that just counted shows in `cream` for 0.4 s. On a low
  screen it shows as many as there is room for, and it waits while a talk is open.
- Its toasts, [scroll]: "Bounty taken!" with its words; done, the gold
  banner "Bounty done!" and the toast with "Claim it at the quest board";
  claimed, the banner "Bounty claimed!" and the reward's loot toasts; "Not
  done yet: keep going!"; "Come a little closer!"; "The board has new
  bounties today".
- Pictures: `-screenshot … -menu board`; beside a chest, `-demo -fight
  -menu chestopen` (seed 1: `-x 735.5 -z 861.5 -face 737.5,863.5`); in a
  ward, `-demo -fight -ward-wait 4 -menu keepdrop` (seed 1: `-x 736 -z
  861`).

### Achievements

Built from issue #90. Code: `cmd/emberkeep/goals.go`.

- Friendly milestones that give no power and nothing to build with. The
  first six come from the design, each from a stat the game counts, in
  the content lead's words for players 6 and up: First steps ("Walk 100
  steps.", a step being a block walked), Builder ("Place 100 blocks."),
  Chip off the old block ("Chip 50 bits off blocks."), Practice makes
  perfect ("Hit the training dummy 50 times."), Roll with it ("Roll 25
  times."), Home sweet home ("Visit the training grounds and come back
  home.", earned on the first trip home from the grounds).
- "Earned N of 6" at the right of the header. Filters All, Earned and Not
  yet: the one shown is filled gold. Left and Right change it.
- Cards in as many columns of 352 as fit (three at 1280 wide). Earned: a
  gold trophy and an "Earned" chip. Not yet: a dim trophy with a padlock,
  and a bar with "12 / 50" (or "Not yet" for a goal of one). The state
  shows by shape and words, not colour alone.
- Earned lasts one game, like the stats it comes from. No achievement is
  hidden yet, so the design's "???" card is not used.
- `-screenshot … -menu achievements` takes a picture (with made-up stats,
  to show both kinds of card).

### Challenges

Built from issue #90. Code: `cmd/emberkeep/goals.go`, and the reader
`internal/challenges`; the challenges are data, one JSON file per tier in
`data/challenges/`.

- The tier at the top ("‹ Spring tier ›"; the arrows are dim where there
  is no other tier) and "Done N of 9" at the right.
- The list at the left, 520 wide: an empty gold ring and "Not done yet"
  (a challenge of a built dungeon) or "Coming soon" (one that needs what
  is still to come), or a filled green square and "Done", the name, and
  "Unlocks: …". It scrolls to keep the chosen row in view.
- The details at the right: the name, what to do, what it unlocks with a
  96 by 96 preview (a ? until there is art), "Not done yet.", "Coming
  soon." or "Done.", and "Earned by everyone in the party who was in
  the run."
- The spring list is the content lead's (#90): nine challenges, among
  them "Two is plenty" for two players and "Alone in the garden" for one.
  Untouched garden, Against the flood and Lights out are done in the
  Spring dungeons (#324); the server keeps what each keeper has done
  (`Deeds`) and the pane shows it. Let them grow, Root and branch, Wrong
  tools, Alone in the garden and Brave and bold are done in the
  Elemental's Garden or in any run alone (#325), and Two is plenty by two
  keepers left of a party of four (#326): every Spring challenge can be
  done. "Coming soon" stays for a later tier's, a friendly preview, never
  a failure (no cross, not dimmed). What a challenge unlocks is not given
  yet.
- Up and Down move; Left and Right change the tier; the pointer clicks a
  row. `-screenshot … -menu challenges` takes a picture;
  `-menu challenges-done` shows Untouched garden done.
- The file: `{"$schema_version": 1, "tier": {"id", "name", "order"},
  "challenges": [{"id", "name", "body", "unlocks"}]}`. A wrong file or
  challenge is left out, and a test fails on any in the shipped data.

### Game Guide

Tab in play opens the Game Guide; Tab or Esc closes it (owner decision,
18 December 2026). Tab does nothing else in play, and works beside a person, a chest
or the hearth too: what is near is used with F (owner decision, 24 December
2026, #507; `usekey.go`). It replaces the hearth's T menu: T makes the brush smaller now.
Code: `cmd/emberkeep/guide.go`, the blueprint panel in `blueprints.go`
and `travel.go`.

- **Layout:** the Codex's frame: a solid panel up to 1100 by 640
  (`codexWide`, `codexTall`), centred, over the scrim. The header has the
  title GAME GUIDE (gold title face) and a Close button. The list at the
  left uses the Codex's rows (`codexRow`): What should I do? (flag), Quests
  (map, #464), Your
  land, Training grounds, Sparring, Your workshop, Blueprints (book), My
  Blocks (hexagon), Creature Workshop (friends), Dungeons (door), and,
  since #337, Statistics (chart), Codex (book), Achievements (trophy) and
  Challenges (flag), each with an icon. The rows are 40 high, 3 apart,
  and shorter where the window is short, so the fourteen rows fit a 1024
  by 600 window (`guideRowH`). The row for where
  the player is has the note "Here" (Dungeons in a dungeon); Creature
  Workshop has "Soon" (#296: its row comes before it is made). The
  chosen entry shows at the right: its name (Strong, gold), a short text, and its
  actions. Only the title is in the title face (#542). "Tab or Esc closes the Guide" is at the bottom left, or "F, Tab or Esc" on
  a page that F opened (the Hearth, the board, an arch's party page, Sparring).
- **Opens at** the entry for where the player is: Sparring in the ring,
  Training grounds in the grounds, Your workshop in the workshop,
  Dungeons in a dungeon, Your land otherwise. It does not open during a Sparring run, and a run that starts closes it. The player's
  body stays while it is open, and the mouse is free.
- **Go:** "Go to the training grounds" (on Training grounds and
  Sparring) and "Go to your workshop". They work from anywhere (protocol
  9): anywhere on the land, and straight from the grounds to the workshop
  or back. The page of the world the player is in has "Go home"; Your
  land has it from anywhere but the land. Home is where the player left
  the land. In a dungeon every Go is shown but cannot be used, with "Not
  inside a dungeon!" under it: a dungeon is left from the game menu.
- **Sparring:** in the gold ring the page has "Ready to spar?": it closes
  the Guide and opens the Sparring screen of that name. In the grounds
  outside the ring it says "Stand in the gold ring to start."
- **Weapons** (#337): the Guide no longer picks weapons. The Training
  grounds and Sparring pages say "[U] Weapons: change your weapon";
  the Weapons menu changes weapons anywhere outside a fight (see
  "Character, Weapons, Inventory and Talents & Abilities").
- **Statistics** (#337): see "Statistics".
- **Codex, Achievements and Challenges** (#337): each page has a line of
  words and a Primary button ("Open the Codex", "See Achievements", "See
  Challenges") that opens that pane over the world in place of the
  Guide. Back or Esc in the pane goes back to the Guide at its page
  (`openFromGuide`, `paneBack`); its key hint says "Back to Guide".
- **Your land,** at home, ends with "Make it your own" (#459): the keys of
  fine building (X, T, N, G, Arrows, Ctrl+Z), one line each
  (`cmd/emberkeep/finehelp.go`).
- **Your land** has "Hearth" (#323): it opens the Hearth station in the
  Guide's panel (see "Hearth"). In a dungeon it cannot be used, with "Not
  inside a dungeon!" under it.
- **Dungeons** (#324): see "Dungeons".
- **Your workshop,** in the workshop: the blueprint panel (see "Game
  Guide" in "What is built today"), which was in the workshop's T menu.
  The panel comes first, so Save is the primary button; Go home is a
  Quiet button below it (#296). In the workshop the page leaves out the
  entry's words, so the panel and Go home fit in a 1024 by 600 window.
- **Blueprints:** the library panel without Save and Load, from anywhere,
  under the entry's words; in the workshop the whole panel with Save and
  Load and no words, as on Your workshop's page.
- **What should I do?** (#296): no words; four cards (PlainPanel, 84
  high, 8 apart, full width) of ideas, each with a 64 by 64 picture in a
  slot at the left (a small build drawn like a blueprint's thumbnail, or
  an icon in gold), a Heading Strong gold title and a Small line of what
  to try. Light up your house (a lantern, from Furniture), Make tiny
  furniture (a chair of small cubes of two materials), Build a house (with Mirror X), Try Sparring (target
  icon). Nothing is locked or required. The words are drafts for the
  Player Experience lead (`cmd/emberkeep/ideas.go`).
- **My Blocks (#297):** the entry's words, then the player's 100 slots
  in a 10 by 10 grid (26 a slot, 3 apart): a painted slot is its block's
  side tile, with its name as a tooltip; an empty one is a raised box with
  the small radius (`SmallBox`).
  The chosen slot has a gold ring; a second click on it opens the
  painter. At the right: "Block N", its name, then Paint it (Primary;
  "Paint a block" for an empty slot, "Keep painting" while an unsaved
  painting waits there), Make a copy and Forget (Quiet;
  Destructive "Forget it" to confirm, with "Forget [Name]? Blocks already
  placed in the world will turn blank." under it), each 180 wide.
  `-workshop -demo -menu myblockspage` takes its picture.
- **The painter** (`cmd/emberkeep/painter.go`, #537) fills the Guide's
  panel: "PAINT A BLOCK" with Cancel (Quiet; Destructive "Leave without
  saving?" when there are changes) and Save (Primary) in the header, and
  under it three columns (`studioLayout`, painterdraw.go). A larger panel
  gives what it has more to the stage.
  - **The stage** (painterstage.go), in the middle: the block on a lit
    round pedestal, drawn to a texture before the frame at twice the
    screen's pixels. The left button uses the tool on the pixel under the
    pointer, which has a gold outline (Mirror adds a gold line down the
    middle of that side); it never turns the view. A drag of the right
    button turns the block, and the wheel or a trackpad's scroll zooms,
    with the pointer on the stage. The view stops level with the block and
    straight above it, and has a nearest and a farthest place. Clicking a
    side chooses its picture. A line of words at the top says how the
    mouse works, or asks "Click 16 × 16 again. Some detail will go away."
  - **A stroke** goes over every side it crosses, with no gap, stops where
    the pointer is off the block and goes on when it comes back: one step
    of undo through the release pixel. Brush and Eraser stop at the stage
    edge even when zoom hides part of the block. A press that begins off
    the block does nothing. A line and a
    rectangle stay on the side they began on and show before they are let
    go. The view stands still during a stroke. Esc and Cancel are disabled
    until release. Another action clears a pending confirmation.
  - **Under the stage**, 50 tall, a picture over a Small word: Spin left
    and Spin right (an eighth of a turn), Flip (the block turned over, to
    paint its bottom), Front, Side, Top, and Reset (three quarters from
    above, as the painter opens). The view glides there; with reduced
    motion it jumps. The block never turns by itself.
  - **The left rail** (144 wide), 2 a row, 68 by 54, a picture over a
    word: Brush, Fill, Eyedropper (takes the colour of a pixel, then the
    Brush is back), Eraser, Line, Rectangle, Undo, Redo, Mirror and Flat.
    Flat shows the chosen picture flat and large in place of the block;
    any button under the stage brings the block back. Under them the six
    Stamps, 40 a side, each showing its pattern, for the chosen picture.
  - **The right panel** (216 wide): Colours (the 32 of `myblock.Palette` in
    full rows, 8 by 4 (#310, `paletteGrid`), 24 a swatch, the chosen one
    ringed gold); Paint on: Paint all 6 sides (one picture), or Top, Sides
    (one picture for the four) and Bottom, each of which turns the block to
    show it; Start from (the 8 building blocks' tiles, not the lights, for
    the chosen picture); Look (Plain, Speckled, Outlined); Size (16 × 16,
    32 × 32); and the Name field.
  - **Cut short:** when the window loses the mouse, a stroke ends as it is
    and a line that was not let go is not drawn. When something else closes
    the Guide (a Sparring run or a dungeon that starts, another world), an
    unsaved painting is kept until the game closes: a line says so, and
    painting that slot goes on with it. It is not on the server until Save.

  `-workshop -demo -menu painter` takes its picture. The turntable's maths
  (`internal/turntable`) and `stageView` are for the other parts of the
  studio to use too.
- **Creature Workshop:** the entry's words and "Coming later."
- **Prompt:** an "F" key cap with what can be used here: "Hearth" beside the
  player's hearth (the Hearth station, #337), "Armour stand" beside their own stand (#604), "Spar" in the Sparring ring,
  "Talk to Pip", "Open chest", "Pick up" loot (#604) and the others. The "Tab" key cap goes only with
  "Guide", in the training grounds and in the workshop, where nothing is near
  (`promptWord`, `promptKey`). A new thing to use goes in `promptWord` and
  `pressUse`, in the same order.
- **F, the action key** (#507): it does what the prompt says, and nothing where
  there is no prompt for it. It does nothing while a name is typed, or a menu, a
  talk or a fight's screen is open, but closes the page it opened. A talk goes on
  with Space, never with F.
- **Flying is a debug tool** (#507), not in the players' hints, the Guide or the
  README's keys. Z starts it only while the F3 text shows, and lands at any time;
  the F3 text names it. Ctrl+Z is undo. The workshop still starts in the air.
- `-screenshot … -menu guide` (with `-demo` to show the HUD) takes a
  picture. `-workshop -demo` shows the Guide at Your workshop with its
  blueprint panel.

### Quests

The screens of the quests (#464). What a quest is, and what the server says
of it, is in [Quests](quests.md). Code: `cmd/emberkeep/quest_*.go`.

- **Pip wakes** (`quest_first.go`, #467) for a keeper with no weapon and no
  quest who stands by their hearth, once: a hello with two answers, two more
  bubbles, then "First, something to hold!" and the way to [the Starter Weapon
  Rack](#the-starter-weapon-rack). F by Pip brings **the four lessons** (in a
  world of the Old layout they come by themselves after the hello): Pip's face and "You need something to
  hold. Which lesson first?" over four large pictures (a click, or 1 to 4),
  each with the weapon's name and the quest's, and **I know all this!**
  (Quiet, or 5) under them. After 25 s Pip says "Pick any picture.", and after
  50 s the first one glows. Skip goes past the words to what they lead to, and Esc
  leaves those; F by Pip brings them again. A keeper from before the
  lessons, who has weapons and no quest, gets another hello once on this
  computer (`seen_pip` in the settings) and the same pictures. Esc there means
  not now: only the star is left until the next game.
- <a id="the-starter-weapon-rack"></a>**The Starter Weapon Rack** (`rack.go`, #609) stands by the Hearth in the
  courtyard, with a weapon in each of its four places. While a keeper has no weapon and no quest, the trail and
  the pin lead there, and the quest line is "Take your first weapon from the rack." (not in a world of the Old layout).
  - **The prompt** by it is F, "Choose a weapon". It is there for a keeper with no weapon only.
  - **The picker** is one of Pip's talks: his face and "Pick the one you like! I can teach you the others.", over a card for
    each weapon: it turns, with its name and one line of plain words. A click or 1 to 4 takes it, Tab and Enter too, and
    **Not yet** (Quiet) or Esc leaves. Space takes nothing. Pip reads the name of the card the mouse is on.
  - One press is enough: the weapon is in the hand, and a toast says "You took the Bow!".
  - The panel is slate with the gold hairline. Text scale is followed, and with Reduced motion the weapons stand still.
  - The words are data: `data/rack/rack.json` ([Data tools](tooling.md#rackrackjson)).
  - **Placeholder:** the rack itself is drawn from plain boxes until Design's model is there.
  - To look at it: `-screenshot pick.png -menu rack`, and the scene `starter_rack`.
- **A quest that waits** (`quest_ready.go`): while a keeper is on no quest and
  one is ready, its giver has the gold star, with the
  trail to them, and the quest line is softer, in `textDim`, its dot too:
  "Pip has a lesson for you.", or "Pip needs your help." after the lessons.
  While the one who needs help still sleeps Pip has the star, and the line is
  "Pip knows who needs your help."
  It is not there for a quest put aside, nor for lessons a keeper knows.
- <a id="the-quest-tracker"></a>**The quest line** (`quest_tracker.go`, #503, #542) is what the quest a keeper
  tracks asks now. It floats at the top right with no panel: a gold dot, the words, and the count where there is
  one: "Pull up a loud weed · 2 / 5". It is two lines at most, and under a boss's bar in a fight with one.
  The quest's name, its story and the other steps are in the quest book.
- **Under the line,** each only while it matters (`trackerPlan`): a picture that shows for a moment, what a build
  still lacks, what is in the keeper's hands, a picture to look at, and Pip's hint (nudge, show) with his face, for as
  long as it takes to read or until another step or quest is tracked.
- **News of quests** is a toast under them for 5 seconds: "New quest!", or a friend who is on it too. The seconds
  count only while it is seen: behind a book or a menu, or with no room for it, it waits.
- On a low screen the news goes first, then the picture to look at, the hint and the hands, so that nothing is over
  the bars. When something new comes a gold ring goes out from the dot for 1.8 seconds; with reduced motion it stands
  still. When a step is done the words turn green and a small tick takes the dot's place, before the next objective.
  Under a talk only the line shows.
- **Where the rest is:** the party's bars in the top left corner, the bounties and the loot toasts under the
  quest line (`columnUnder`), and the answers of friends at the top, left of it. A pin that would be on the line waits
  at its left, and one that would be over the bar, the health or the buttons stands on top of them (`pinOver`).

  ![The quest line with all that can come up under it](images/quest-tracker.png)
- **The mark** is a gold pin over the place, with the step's picture and how
  far it is. With the place out of the view the pin waits at the edge of the
  screen and points to it. The Map (M) has a gold star. A mark is never
  shown on a wall the place is behind: then the pin is on the way to it, at
  the next stair or door, with the picture of feet. The pin is over the head of the one
  the step is about.
- **The trail** (`quest_trail.go`, #502) is gold embers on the ground from the keeper to the goal, one a block for 30
  blocks and every other block up to 130. It is there for as long as the quest is tracked: in sight of the goal too,
  under talks and menus, and while another way is looked for, as the old one stays until the new one is found. A
  goal that moves a little is walked on to from the old way, and who leaves the way is led back to it, or on from where they
  are. Each ember belongs to a place on the ground and comes and goes in a third of a second, so none jumps.
  The way is found over the
  blocks a keeper can walk, a few of them a frame (`quest_path.go`). Into the
  Keep it goes by the foot of the road and the front door (`quest_way.go`), to
  a corner tower too, and to the Causeway it goes round the crag, so
  it leads there from every keeper's land. Where no way is found there are no
  lights: only the pin over the place. It is looked for again 2 to 30 seconds later, by how long the search took,
  so the trail comes once a wall is opened.

  ![The trail over the ground](images/quest-trail.png)
- **To a waypoint** the player put on [the Map](#map) the trail and the pin lead in sky blue (`#5CC8FF`), and not to the
  quest, until it is reached or cleared.
- **The dot key** (`.`) turns the trail off and on in play. It is kept on this computer (`quest_trail_off` in the
  settings), and the pin stays: for a waypoint too. The quest book names the key beside the quest that is followed.
- **A quest that is not tracked** has no pin and no trail: only a gold star over the one who gave it, and a small one on
  the Map (M). `F` beside them ("Help The Cook") tracks it again.
- **Things** of a step are made of pieces and stand in the world, with a light
  over the ones wanted now ([How a thing looks](quests.md#how-a-thing-looks)).
  One with no model floats and turns slowly over a light, a picture with depth. What a keeper carries is held up over
  their head, and it is "In your hands" under the quest line, with its picture and
  name (`quest_hand.go`).
- **What a build still lacks** (`quest_film.go`, #472): under the quest line, for a step that looks at the whole land,
  stands a picture for each thing it asks for, or for each that is counted (six flowers, each another colour). What is
  there is bright, with a gold edge and a tick. What is not is a grey shape. The Show hint draws a plain one beside the
  hearth, in lines of pale blue light. A scene that plays in the world has a slim bar over the foot of the screen, with an eye.
- **F** beside a thing or a person of the quest does what the prompt says:
  "Pick up", "Use" or "Catch" and the thing's name, "Talk to The Cook", or
  "Help The Cook" beside one who has a quest that is ready: the Cook, or Pip while
  the Cook sleeps. It goes before the hearth there. What is carried needs
  no key: beside its place it is there.
- **A talk** is a slate panel with a hairline at the foot of the screen: the face of the one who
  talks, drawn from their figure, their name (Dialog Strong, gold), and one line of words at a
  time. Next (Space; Enter does it too, and the button says Space), "Tell me more" (M) when there is more to
  tell, Skip (Esc), and up to six answers, each a big button with its number
  key. Next is Primary, and Tell me more Quiet. Answers are Quiet, so that no colour says
  which is right; one answer alone is Primary (`answerKind`, #542). The mouse is free while it is open, and the next click after it is not
  a blow. Everyone reads at their own speed: nobody else waits. A talk that
  opens in a fight waits until the keeper was not hurt for 4 seconds. While one is open
  the creatures leave them alone ([Quests](quests.md#how-the-server-plays-a-quest)).
- **Space in a talk** goes on and does nothing else. It never gives an answer: those have
  their number keys. It does not count for 0.3 seconds after a line, a pause or a page
  begins, so that a double press skips nothing, nor for 0.7 seconds after a talk or a reward opens, for one who was
  jumping. The Space that ends a talk is not a jump, a way up in flight or a stroke in water until
  it was let go (`keepSpace`). The foot of the quest book names the key.
- **In a talk** (`quest_people.go`): a pause shows gold dots in place of the words
  and no buttons, and Space goes on. "from far off" stands beside the name of one who
  calls from the other end of the Keep. A small picture may show under
  the quest line for 4 seconds with a sound from far away. After hint 2 the first answer
  is Primary and has a bright frame. In a party what each friend answered is a row of chips at
  the top of the screen, left of the quest line, with your own, until 8 seconds after the last. A step
  may turn the camera up to a face and back. With "Read answers to me" on, an answer that is pointed at is read aloud.
- **Small talk** and words are a small caption with a face over
  the action bar, a slate panel with the same hairline as a talk. It takes no key and goes by itself. Hints (nudge, show) are under the quest line.
  [Pip's jokes](pip.md) show as small talk does, and go at once when something else
  has a word to say.
- **The quest book** is the row Quests of the Game Guide, with three pages.
  Left and Right turn them, Up and Down choose, Enter does the button, Esc
  goes back to the Guide.
  - *Quests:* the quests by chapter. Each is Done (tick), Tracked or Started
    (arrow, with a switch at its right), Ready (star) or Not yet (lock): a shape and a word, not only a
    colour. The chosen one says who it is for, what to do now, how many steps
    are done and what it gives ("A surprise" where the name would tell the end); one that is not yet open says plainly what is
    missing, for example: First do "The Sleepy Garden". Start, Track this quest and Stop tracking are its
    button. **The switch** of a quest tracks it or not, and one quest is tracked at a time: to track another
    lets the first one go, and to switch it off tracks none. "Trail: on" at the top is the switch of the trail.
  - *The story so far:* the Memories in the order of the story, two beside
    each other, each with the face of who told it. One that is not found is a
    question mark.
  - *The Great Hall:* a seat and a brazier for each giant. The seat has their
    face when they are home, and the flame grows with their Memories.
- **"Quest done!"** comes when the talk is over and nobody fights: the
  weapon (the Twin Daggers as a pair), or a picture of what was given, turns slowly in a light, with its name and
  what it does, the XP and Ember Essence, the new Memories, and who came to
  the Great Hall. **Each thing given has a page of its own**: the weapon, then the
  keepsake, by its own picture, with "Press I after this, and wear it!", then what is there for good.
  "And there is more!" goes on, and "Hooray!" closes the last, both with Space (or Enter). On a weapon's
  page "Hold it now" (`U`, Quiet) takes it in hand. Level banners wait until it is closed. The first talk of the quest
  it leads on to waits for that.
- **The party banner** (`quest_banner.go`), from lesson 5, stands by the
  keeper's own hearth from then on. A small one hangs over the party's bars,
  with a sign for each job: shield, arrow, flame and plus. Those whose weapon
  somebody in the party holds are bright.
- **Steps in any order** (`quest_group.go`) are in the quest book under "Also open now", a line each with
  its picture, and the wheel goes through them where there is no room for all; the quest line has the one that is followed. `F` serves the things and the talks of all of them, and each has its tick as it is done.
- **What everybody is told** (`quest_told.go`): as a party gives the Spire's bell its song back, every keeper reads
  one line and hears the bell, and a ring of gold light goes out over the Keep for those on the land. Until then the bell
  only thuds at dawn and dusk, once the game offers that quest.
- **The other lasting things** (`quest_lasting.go`): the bells and the star map by the hearth, the shadows at the lamplighter's window, the family
  in the yard, the wind on the Causeway, and gold keyholes on the Map (M) ([Quests](quests.md#what-a-quest-gives-for-good)).
- **The Old Keeper comes** at the end of lesson 5 as he does to a party
  ([The party's lantern](#the-partys-lantern)): the lantern shows on the
  screen and each job lights a pane, `G` is held beside the old lantern, and he
  kneels behind the wall, 30 blocks away, so that all of his face shows. What he says is in the talk, not in captions, and the pin of
  the gold mark is over him.
- **The Gardener comes to the table** (`quest_arrive.go`) at the end of The
  Very Polite Weeds: the
  gold mark is on the empty place, the Gardener rises there in the same light
  and then sits down.
  The three candles of the script are not built. At `hall_supper` it is so for every giant.
- **The Great Hall in the world** fills up: each giant a keeper helped sits
  there from then on, with a brazier whose flame grows with their Memories.
  It is each keeper's own hall: a friend sees theirs. The seats are found in
  the hall's floor, so no giant is in a wall or in another
  (`quest_hall.go`).
- **Reduced motion:** nothing turns, bobs or talks with its mouth, and the
  burst is a glow.
- Pictures: `-screenshot … -menu quests`, `story` or `greathall`, and
  `-quest-screen` with `objective`, `count`, `tick`, `talk`, `more`,
  `answers`, `bubble`, `hint`, `mark`, `edge`, `trail`, `prop`, `done`,
  `weapon`, `hall`, `wakes`, `lessons`, `ready`, `welcome_back`, `banner`,
  `carried`, `pin`, `pause`, `far`, `side`, `glow`, `any_order`, `lasting`,
  `told`, `cape` or `tracker` (the quest line with all that can be under it). With `-x`, `-z`,
  `-y` and `-face`, `trail` shows any place on the way to the Great Hall. `weapon` and `keepsake` are the first and the second page of the end of
  the quest of `-quest-looks`. `ring`, `hold`, `mirrors`, `turn`, `sneeze`, `corner`, `arms`, `worn`
  and `rope` show steps of quests 7 to 17, and `looks` or `looks_done` with
  `-quest-looks QUEST` every thing of a quest (`quest_demo_steps.go`). `pause`
  to `glow` use the game's own quests, the others quests made for the pictures
  (`quest_demo.go`).
- **Things that want more than one press** (`quest_keys.go`,
  `quest_marks_ring.go`; [Quests](quests.md#the-key)): a cream ring closes on
  the thing and is gold and thicker while a press counts; a dark ring fills
  with gold while the key is held, and the prompt says "(hold)"; the mirrors'
  ray is cream. A picture to look at (`picture`) is under the quest line.
  With reduced motion the rings stay, as they are the rule of the step, and
  wrong things do not shake.

### Dungeons

Built from #324 with HearthKeeper's copy. Code:
`cmd/emberkeep/dungeons.go`; the server's side is "Dungeon runs" in
[architecture.md](architecture.md). The server runs each run and says
where it is (`DungeonState`, `DungeonNote`, `DungeonHaul`, `Prop`); the
game only shows it. Copy rules: labels of 1 to 3 words, players are
keepers, "stronger" and never "scaling", "wait" and never "cooldown".

- **The Guide's Dungeons page:** no words; "Spring Dungeons" (Heading,
  gold), then a card for each dungeon (`panelRaised`, full width): its
  name (Body Strong, gold, with a small gold star once the keeper has
  cleared it), its line (Small) and "Best for levels 1–3" (Small Strong,
  `textDim`), with a Go button (Quiet, as the cards are equals; play icon,
  104 wide) at the right. Go opens "Your Party" for that dungeon (#326; see "Parties"),
  whose Start! starts a run from anywhere ("Going to the dungeon" shows
  while it comes). The last card is the Elemental's Garden: locked, a
  lock icon, its name dim and "Clear each Spring dungeon once to open!";
  once each dungeon is cleared, a card with a gold edge: its name in
  gold (and its star once cleared), its line, "Best for levels 9–10" and
  Go (#325). Inside
  a dungeon, or in a Sparring run, the Go buttons cannot be used and "Not
  inside a dungeon!" or "Not while fighting!" shows under the title. The
  four cards fit a 1024 by 600 window.
- **Inside.** The keeper arrives in fighting mode, and stays in it: no
  Build Bar, no mode pill, no flying. Wear and Take off, the
  Hearth and the Weapons menu say "Not inside a dungeon!"; the server
  refuses them too. The
  "Tab Guide" prompt does not show, but Tab opens the Guide at Dungeons.
- **Banners** at the top, in Strong as Sparring's (slide in, hold 2 s, fade; one
  after another, never over each other): the start banner with the
  dungeon's name (gold) and its line under it; [lock] "Beat the enemies
  to open the door!" the first time a keeper walks up to a shut door in
  a run, and after that the lock alone; [door] "Door open!"; [chest] "A
  chest!"; [flag] "Challenge done! Untouched garden" (gold); [star]
  "Dungeon clear!" (gold) as the last enemy falls. While a boss bar shows
  they sit 64 lower, under it.
- **Going down** brings downed and revive (#326; see "Parties"), not
  Sparring's getting up by itself.
- **The clear screen, "Dungeon clear!":** scrim, a panel 600 wide, the
  title (40, gold) and the dungeon's name under it, then a row for each
  reward, icon first: [star] "+N XP", [essence] "+N Ember Essence", each
  material, then each piece of gear in its quality's colour, then
  [Spring Ember] "+1 Spring Ember" after the end boss. Rows that do
  not fit end with "+N more". Under the rewards, where they went, in
  cream, a line each (#338): "Gear and materials go to your Inventory
  [I].", "Character [P] shows the gear you wear.",
  "Craft at the Hearth, or in Character." Then [loop] "Again" (Primary; Enter) and [home] "Leave" (Quiet). Again starts a new run of the same
  dungeon; Leave goes home. Under them, Quiet buttons: "Open Inventory"
  (when gear or materials came), "Open Character" (when gear came) and
  "Visit Hearth". Open Inventory opens the pack over the clear screen,
  the newest pieces first, with the materials beside. Open Character opens
  Character at the slot of the first piece found. Esc or the menu's key
  goes back to the clear screen, and its buttons and Enter wait while a
  menu is open. Gear cannot be worn inside the dungeon: the menu
  says "Wear it when you are home!", and Weapons says "Change it when you
  are home!". Visit Hearth leaves the dungeon, and the
  Hearth station opens once the keeper is home and the land is drawn.
  The server closes the screen after 120 s and takes the keeper home.
- **Props** are drawn in the world: glass panes (pale and see-through,
  with a wood frame; broken, the frame and shards), lanterns (dark until
  lit, then warm and glowing), glowing mushrooms (unlit teal caps with a
  soft glow, so the Hollow is dim and cosy, never dark), chests (the lid
  up when open), flowers, and in the Elemental's Garden blossom trees.
  The garden is open to the sky: a sand path through grass, hedge walls
  on a brick base with log posts.
- **Danger colours** are only on the enemies and their telegraphs, as
  everywhere.
- **Fine detail** (#459) dresses the rooms: each dungeon has its own walls,
  signs and stories, and the floor stays flat and quiet under a warning.
  See [Fine detail: dungeons and grounds](detail-halls.md).
- **Pictures:** `-dungeon root_cellar` (or `glasshouse`,
  `old_tree_hollow`, `elementals_garden`) starts a run as soon as the land
  is drawn, and `-arena` starts it in the last room;
  `-dungeon-screen start|locked|lock|open|chest|challenge|clear|down|fight`
  with it shows a screen as the server's events would, and with `-arena`
  `boss|sweep|slam|thorns|weak|mend|petals|calmed|ember|lob|ring|rootsweep`
  (see "The Elemental's Garden"); `-menu dungeons`
  (or `dungeons-open`, with each dungeon cleared) shows the Guide's page,
  and `-dungeon … -menu leave-dungeon` the question.

### The party's lantern

The Old Keeper's lantern and visit (#485). Code: `cmd/emberkeep/giant.go` and
`giantdraw.go`; the rules are in [Weapon skills](skills.md).

- **Lantern**, 50 × 78, left of the health strip, in dungeons, the Keep's
  wards and lesson 5. Four panes light from the bottom up, and a pane that has just lit
  shines for 0.6 s. Full, it glows; with reduced motion the glow is still.
- **Words** over it: "Play well together and the lantern fills!" the first
  time, then `G` and "Everyone, hold the key!" ("Hold the key!" alone), and
  "He is coming!". Never a count, and never who is late.
- **Keys**: a key of light over each keeper who holds, and a gold ring under
  them. A friend's ring that is not lit glows softly and says "Come in!".
- **He is gold and cream**, never the orange of danger. His lines are captions
  near the top; the great move is named after the place ("Goodnight,
  Garden!").
- **Danger stays on top of him.** Telegraphs are drawn after him. When he is
  between the eye and ground where an enemy will hit, or the keeper, 16% of
  him is left; before an enemy that does nothing yet, 45% of him or 30% of
  his shield. Else he is whole.
- **Camera**: with a party it tips up 15° and draws back 6 blocks as he comes.
  With reduced motion it stays.
- Pictures: `-dungeon elementals_garden -arena -dungeon-screen fight -fight
  -skill-fx keeper-aims` (or `keeper-lantern`, `-key`, `-comes`,
  `-faint`, `-hits`, `-bye`, `-bang`, `-shield`, `-twang`, `-thump`, `-light`,
  `-low`, `-danger`).

### Parties

Built from #326 with HearthKeeper's copy. Code:
`cmd/emberkeep/party.go`; the server's side is "Parties" in
[architecture.md](architecture.md). The server decides who is in a party,
whether a run may start, who is down and who is helped up (`Party`,
`Revive`, `Downed`, `Up`, `DungeonNote`, `DungeonState`); the game shows
it. Copy rules as the dungeons': "friends", never "allies"; "stronger"
or "more", never "scaling" or "difficulty"; "fell" in words of our own,
never "wipe".

- **"Your Party"** on the Guide's Dungeons page, opened by a card's Go:
  "Your Party" (Heading, gold) with the dungeon's name at the right
  (Body Strong, `textDim`); [one keeper icon for each in the party]
  "More friends, more enemies!" (Small Strong); four places, two by two,
  each 56 tall: a member card (`panelRaised`) with a keeper picture in a
  well, the name (Body Strong, cream; "(you)" after the keeper's own),
  and [weapon icon, gold] "Bow · Ranged" (Small Strong, `textDim`); a
  free place is an empty well, the first one "Waiting for friends..."
  while an invitation is out. A friend's party that invited the keeper
  shows its first keeper's card with Join (Primary). Under them the
  server's word, if any: [the two weapon icons] "Two of you picked melee
  weapons! Pick different kinds." (the two cards get a gold edge), or
  "This adventure already started!"; then "Weapons stay the same inside
  a dungeon." (Small, `textDim`), or for a keeper alone at the Elemental's
  Garden "Brave solo keepers can try this too!". "Leave party" (text
  button) at its right while in a party. At the foot: Back (Quiet),
  [friends] "Invite friends" (Quiet; it invites every keeper on the
  server not in the party or invited yet, and cannot be used when there
  is none or the party is full) and [play] "Start!" (Primary; Quiet while Join
  shows, which is then the main button). Start!
  asks the server; the party goes in together. It fits a 1024 by 600
  window.
- **The HUD** in the top left corner, which no quest moves (`partyhud.go`, #609): a slim bar for each friend in
  the party, 208 by 32 and 36 from one to the next (`panel`, a 1 px `border` line): their name (Small Strong, cream),
  under it a green health bar, and at the right their state. Down: "Down" and a sky-blue `#5CC8FF` bubble with
  the cream heart, whose ring fills as they are helped up. In another world: "Away" and a house, and the health still
  counts. The name is `textDim` for both. A sign they gave ([Pings](#pings)) takes the picture's place while it
  shows. The server tells the health of the whole party wherever each is, in the open world too. Alone there are no bars. Outside a run a friend's party that invited the keeper shows
  "Name · Join" with a gold edge. A keeper alone in a dungeon has [hearth ember] "×2" over
  their health: the second winds left, icon and count, no words.
- **The way to a friend out of view** (#609): an arrow at the edge of the screen, a disc 30 wide with two
  keepers in it (the heart while they are down) and the name under it. There is one in the open world and in a dungeon,
  and none for a friend in another world. It moves aside for the bars, the quest line with what is under it, the
  gold pin, the boss's bar, the lantern and all at the foot of the screen (`hudTaken`, `placeArrows`).
- **Down** in a dungeon: no scrim. "Hang on! A friend can help you up!"
  (Title, Strong, cream, in the "Up you get!" box) with a kneeling
  keeper and, while a friend helps, the sky-blue `#58C4FF` revive ring
  filling round it. Alone, with a second wind coming: [hearth ember]
  "Hang on!", then the banner [hearth ember] "Second wind!" (gold) as
  they get up and the count drops. Helped up by a friend: "Up you get!",
  as in Sparring.
- **In a ward of the Keep** (#443): coming in, the banner with the
  ward's name (Title, Strong, gold) and "Enemy levels 1 to 3" (Body
  Strong) under it, as a dungeon's start banner; walking out, nothing.
  Up in the Hearthyard after a fall: the banner [hearth ember] "You woke
  by the hearth" (cream). Picture: `-screenshot -ward-wait 4` with
  `-x` and `-z` in a ward.
- **The Hearth-Bubble** (#609; `hearthbubble.go`): on the open land (the
  Keep's wards and the encounter sites) each keeper who is down is in a
  see-through sky-blue `#5CC8FF` bubble, 3.8 blocks across, with a small
  shine. A thin ring low round it runs out until it opens by itself; a
  thick ring round its middle fills while a friend helps (2 s), and the
  revive chime plays as they get up. It grows in over 0.35 s; with reduced
  motion it is there at once. It lies under every danger mark. The keeper's
  own box says "Hang on! A friend can help you up!" with a friend who is up
  within 40 blocks, or else "Hang on! You will be up again soon!"; the ring
  round the kneeling keeper runs out with the bubble's time, and fills
  while a friend helps. No second winds. Pictures: `-screenshot -menu
  bubble` (a friend's, being helped up) and `-menu bubble-own`.
- **The Home Keep's new stage** (#549): the same banner with the stage's name, and
  "The Home Keep" under it, once, when the player is on the land with no menu open. Picture:
  `-home-stage 2 -demo -menu keeprise`.
- **Over a friend who is down:** the cream heart and their name, as in
  Sparring, inside the sky-blue revive ring, which fills as someone stands
  by (about 3 s; 2 s on the open land, in the bubble's `#5CC8FF`), and "Help up!" (Small Strong, sky blue) under it.
  Sky blue is the keepers' healing colour; orange and red stay the
  enemies'.
- **"Keep going?"** when a friend goes home during a run: scrim, a panel
  480 wide, "Bo went home." (Heading Strong), "Keep going?" (title,
  gold), [play] "Keep going" (Primary; Enter) and [home] "Leave"
  (Quiet).
- **"Try again?"** when everyone is down with no second wind left: scrim,
  a panel 560 wide, "So close! Try again?" (in the Elemental's Garden "The
  garden was too strong this time. Try again?"; Title, Display, gold,
  wrapped), [backpack, gold] "Your loot is safe!" (Heading Strong), then
  [loop] "Try again" (Primary; Enter) and [home] "Leave" (Quiet). Try
  again brings the party back at the way into that room, whole, with the
  banner [loop] "Back to the last room you cleared!" (not in the boss's
  arena, where the boss starts again). The server takes the keepers home
  after 120 s.
- **Pictures:** `-menu party` (three keepers and a friend invited),
  `party-family` (two melee weapons refused), `party-invited` (a
  friend's party asking to join) and `party-lesson` (no weapon yet); `-dungeon glasshouse -dungeon-screen
  party|hangon|windwait|wind|revive|up|fell|home|back`, and `-dungeon
  elementals_garden -dungeon-screen fell` for the garden's words. `-menu party-hud` has the bars of three friends,
  one hurt, one down and one away.
- **Not built:** a list of the keepers on the server to invite one by
  one ("Invite friends" asks them all).

### Pings

Built from #609. Code: `cmd/emberkeep/pings.go`; the server's side is "Pings" in
[architecture.md](architecture.md). Three things to say to the party without typing:

| Sign | Shape | Colour | Where | Sound |
|---|---|---|---|---|
| 1 Follow me! | A flag | `#F5C451` | Over the keeper, and goes with them | `progress.ping_follow` |
| 2 Look here! | An eye | `#FFF4DC` | The place in the middle of the view as the wheel opened | `progress.ping_look` |
| 3 Need heal! | A cross | `#5CC8FF` | Over the keeper, and goes with them | `progress.ping_heal` |

- **The wheel:** the comma key opens and closes it, Esc closes it. Three tiles of 120 by 64 stand left of, over and
  right of the middle, so what is fought there stays in sight; nothing is darkened. 1, 2 or 3 or a click gives a sign
  at once; the arrow keys and Enter do too. The keeper stands still while it is open, as with the Echo wheel. A keeper
  who is down may use it. Alone the key says "Join a party to call your friends!".
- **In the world:** a dark disc 38 wide with the shape, a point down and "Name: words" over it, for 6 seconds. It is
  seen through walls. A keeper sees their own sign over themselves too, and hears its sound. Out of view it is an arrow at the edge with the sign in it, and it is on the friend's bar as well.
- **The wait** is 3 seconds, and the server keeps it. Before that the key says "Wait a moment!".
- **Colour** is never the only signal: the shapes and the words differ too. Ember and orange stay the enemies'.
- **Placeholders** until Design decides: the comma key, the 3 and 6 seconds and the 160 blocks a Look here! may be away.
- **Pictures:** `-menu pings` and `-menu ping-wheel`.

### Warp to a friend

Built from #609. Code: `cmd/emberkeep/partywarp.go`; the server's side is [Fast travel](server.md#fast-travel).

- **On the Map** the card of a friend in the keeper's party has **Warp** (Primary) over Set Waypoint. The Map closes and
  the keeper is beside them at once, facing them. A keeper who is not in the party has no Warp.
- **Warp to Party.** With every friend of the party on the land 120 blocks away or more, as for one who joins late, a gold
  edged box under the party's bars says **Backspace** Warp to Party for 20 seconds. The key works after that too, while all
  are far. It goes to the first friend of the party who is up, or to the first when all are down. Alone, with a friend near,
  down, in a menu or away from the land there is none.
- **What shows:** fast travel's swirl at both ends and its chime, for friends who see it as well.
- **Refused:** "Finish the fight first!", "They are not in your party now", or "You cannot warp to Bo right now" when Bo is in a
  dungeon, a workshop or a place with no room beside them.
- **Placeholders** until Design decides: the Backspace key, the 120 blocks and the 20 seconds.
- **Pictures:** `-menu map-friend` and `-menu party-warp`.

### Sealed arenas

The edge that shuts round a boss's fight (#670). Code: `cmd/emberkeep/arenas.go`;
the server's side is [Sealed arenas](architecture.md#sealed-arenas-670).

- **A low wall of mist**, 1.6 blocks, thickest at the ground and gone at its top:
  half cool white and half the boss's own muted colour (`looks` in
  `data/world/arenas.json`), never orange or red. The fight shows through and over it.
  On the land it stands round the site, on the ground there. In a dungeon it is across the doorway.
- It comes and goes in 0.5 s, and at once with reduced motion.
- **It holds the keeper in the fight**, in each tick of the body (`Enclose`): they slide
  along it, with no jump back. Friends outside walk in. Flying (build mode) does not start inside,
  and a keeper who flew as it shut lands inside.
- No words tell of it, but the boss's bar comes with it.

### The Elemental's Garden

Built from #325. Code: `cmd/emberkeep/garden.go`; the server's side is
"The Elemental's Garden" in [architecture.md](architecture.md). The Nature
Elemental is a grumpy, jealous guardian of its ember: never scary or
evil, and it is "calmed", never killed.

- **The boss bar** at the top while a boss or mini-boss is out: its name
  (Heading, Display, cream, outlined) and its level, "Lv 10", in
  `danger` when above the keeper's level (#367) and a bar 560 wide (narrower on a
  small window) in the danger colour with the loss trail. The Nature
  Elemental's bar has three marks, 26 square with a gold edge: a blossom
  at a third of its health, a thorn at two thirds and roots at the full
  end, where each phase starts; a phase gone is dimmed. Every bar has a droplet at 75, 50 and 25 % (#670).
  On the land the bar shows to the keepers in the fight, and goes when they are in it no more. The boss's health does not also show over its
  head; the harm of each blow on it does, just over its head (#340).
- **Banners** (as the run's): [roots] "Nature Elemental" (gold) as it
  comes out; [thorn] "Thorns!"; [blossom] "Blossom!"; [gold sun] "Hit
  the Nature Elemental while it glows for ×2 damage!" (gold; "Hit it
  while it glows!" on a window too narrow for the whole); [blossom] "It's
  healing!"; [star] "Nature Elemental calmed!" (gold); [Spring Ember]
  "You got the Spring Ember!" (gold).
- **The glow** (#340): while the Bloom Blast charges, the whole boss
  glows gold, so that a melee keeper sees a blow anywhere on it counts.
  A circle of gold runes lies on the ground under it, gold and cream
  light rises round its whole body, and its core shines cream on its
  chest with gold stars (`weak_glow` in `data/effects/abilities.json`,
  #355). The runes breathe and turn unless motion is reduced. Any blow
  then does double harm, shown as a gold `-n ×2!` and a gold spark: a
  cream flash with gold sparks and stars that burst from its body, once
  for each such blow (`double_spark`; see "Hit feedback"). It is gold,
  never ember: the orange ring on the ground is the danger. In the
  playground: `-vfx weak-glow` and `-vfx double-spark`.
- **Blossom Mending:** a blossom-pink `#F2A7C3` patch on the ground round
  it, with a dashed `#FFF4DC` edge, and a pink blossom before its chest.
  It is never ember or sky blue: those are the enemies' danger and the
  keepers' healing.
- **Pictures:** `-dungeon elementals_garden -arena -dungeon-screen
  boss|sweep|slam|thorns|weak|mend|petals|calmed|ember` (`weak` also
  shows a keeper's `-20 ×2!` and its spark), and for the
  mini-bosses `-dungeon root_cellar -arena -dungeon-screen lob`,
  `glasshouse … ring`, `old_tree_hollow … rootsweep`.
- **Not built:** the boss's own death clip (it fades as other
  creatures do). A party's stronger boss is the server's (#326): its bar
  shows the same.

### Codex

Built from issue #89. The entries and their format are in docs/codex.md.
Code: `cmd/emberkeep/codexpane.go` and `codexdraw.go`.

- **Layout:** a solid panel up to 1100 by 640, centred. The header has
  Back, the title (CODEX, or CODEX › WEAPONS on a page) and the search box.
  Only the title is in the title face; headings and names are Strong (#542).
  The categories are at the left with "found / total"; a category's
  entries are tiles at the right, as many columns as fit, with "Found 4 of
  16". Rows that do not fit scroll with the keys, with "More below".
- **A locked tile** shows a large ? and a padlock and reads ???. Its page
  shows ???, its `locked_chips`, "Not found yet", what finds it in plain
  words, and its hint. Nothing shows its name, picture or words, and
  search never finds it. A link to a locked entry reads ??? and cannot be
  followed.
- **A found page** shows the icon and the facts on the card, the name,
  chips and "Found", the words, the skills and See also. Previous and Next
  step through the category, locked entries too.
- **Mixes and Echoes** (#483, `codexhintsdraw.go`, after
  `docs/storyboards/art/codex-hints.webp`): tiles 104 high, so that all ten show
  at once, each with its shapes in place of the ? and the padlock: black on
  parchment, in colour with a violet edge when half known, with a gold edge
  when found. A page not found has the shapes large at the left with a plus
  (or three grey leaves under an Echo's creature), and at the right ???, "Not
  found yet", the riddle in Dialog size, and one line of what to try, or the
  best try so far. A found one has its picture, name, weapons, how to do it and
  "Found first by"; an Echo also has "Do it now". Never an error, a score or
  the word "failed". The rules are in docs/codex.md.
- **Search** looks in the names, chips, summaries and words of found
  entries, whatever the capitals, and lists them under their category.
  Nothing found: "Nothing found. Try another word."
- **Keys:** Up and Down move in the list; Right or Enter go into the tiles;
  the arrows move between tiles; Enter or Space opens one; Left from the
  first column goes back to the list. Tab goes to the search box, where
  typing (Space too) goes; Down or Enter go into the results. On a page,
  Left and Right turn pages, Tab moves over the links, Enter follows one.
  Esc and Back go back one level: a page to where it was opened from,
  then search text is cleared, then the Game Guide's Codex page (#337).
  The pointer clicks anything.
- A weapon's page has TWISTS (#482): a row for each skill they change, with
  each one's name in gold and its sentence.
- `-screenshot … -menu codex`, `entry`, `entry-fire_staff`,
  `entry-ember_censer`, `locked` or `search` takes a picture; so do `mixes`,
  `echoes`, `mixlocked`, `mixhalf`, `mixfound`, `mixplain`, `echolocked`,
  `echotry` and `echofound`, and `newmix` with `-fight` the banner of a mix
  just found.
- **Not built:** entry art (the icon stands in), skills not unlocked yet
  (no weapon has levels), "Read it to me" on a riddle, and gamepad keys.

### The box for a note

**Built (#622):** `cmd/emberkeep/marks.go`. With Playtest marks on, and always in a playtest scene, F9 marks the
moment ([The playtest journal](playtest-journal.md)). The picture is of the frame
in which the key is pressed, with the HUD, before anything opens.

- The sign: a small panel over the menu buttons at the bottom right, with "Mark kept!" in gold
  `small` for 2 s. While a mark waits for its note it stays: "Mark kept. The note comes later."
- The box: 560 wide, in the middle, on the panel of a menu, with no shade: the world goes
  on round it. The title MOMENT MARKED, the picture at 200 by 113, "Your picture is saved.
  Type a note about it, if you like.", and a field with the label "What happened?" for 200
  letters. Enter saves the note, Esc keeps the mark with no note.
- It opens when the fight is over (5 s after the last blow near you) and no menu, talk or
  journey has the screen. Several marks are asked about one after the other, the oldest
  first. A talk waits for the box. The box stays when a fight starts.
- It takes no letter until the keys that were down when it opened are let go: a held W is
  not a word.
- With Playtest marks off, and in no playtest scene, F9 says "F9 marks a moment. Turn on Playtest marks in Settings."
  When the disk refuses: "This could not be saved. Is the disk full?"
- **Pictures:** `-menu mark`, `mark-many`, `marksign`, `marksign-later`, `playtest`.

### Settings

**Built (issues #88, #124, #205, #204, #188 and #168):** the Settings pane
of the game menu, with five pages: **Game**, with five settings (Detail is
#459), **Sound** (below, "The Sound page"), **Reading** (below, "The Reading page"), **Pip** and **Playtest**. Code:
`cmd/emberkeep/settings.go` and `settings_sound.go`.

- Five buttons at the right of the pane's head, 112 by 44, pick the page.
  The open one is gold. Settings opens on Game.

- The groups go down two columns of up to 640 (about 510 at 1280 wide):
  a group that would not fit above the pane's foot starts the next
  column. MOTION is in the first, GRAPHICS in the second.
- A row's buttons are 96 wide beside its name,
  at the right. When they do not fit there, they shrink to their words
  (with 12 at each side, at least 72 wide); when even that does not fit,
  they go on a line of their own under the name, in a row 112 tall (96
  in the compact look). UI size is such a row in a small window, and
  Detail too.
- When the design's spacing does not fit in the pane, as in a design
  area of 1024 by 600 (a 1024 by 600 window, or a large UI size in a
  small window), the pane is drawn compact: the dim lines are `small`
  (13 px), and the gaps are 6 under a row, 10 after its line and 32 under
  a heading. At 1280 by 720 with Auto it keeps the design's spacing.

- The same frame as the other panes, titled SETTINGS. Under the heading
  MOTION are two rows. The first is **Reduced motion**, with two buttons,
  Off and On. The chosen one is gold. It is off by default.
- A dim line under the row says what it does: "Turns off screen shake, hit pauses, menu fades and dodge sweeps."
- The second is **Screen shake**, Off and On, on by default. Its dim
  line: "Shakes the view a little when big hits land." Off takes away
  every shake at once and keeps the hit-stop. While Reduced motion is
  on, Screen shake shows Off, greyed: its name and buttons are dim, the
  pointer cannot use them, and the keys pass over the row. Its own
  choice comes back when Reduced motion goes off.
- **Decided, 25 December 2026 (Tyson):** the game is third-person only
  ([design.md](design.md), open question 5), so the CAMERA heading and its
  **Camera view** row (First person / Third person) are removed, and the V
  key no longer switches views: it does nothing. No controls or help text
  mentions a camera view. A `third_person` value left in an old
  `settings.json` is ignored, and the other settings in it are kept.
- Under the heading GRAPHICS is one row: **Effects**, with three
  buttons, High, Low and Off. High is the default. Its dim line: "How
  much dust, debris and sparks the hits throw up. Low or Off can help a
  slow computer." Picking it sets the effects quality at once (see
  "Debris and dust" under "Combat impact" for what each one keeps).
  Low keeps a third of the pieces and at most 34 a hit, 96 on screen, 24 dust puffs and 40 sparks,
  blades and splinters, 2 lights and 1 chunk rebuilt a frame; Off keeps
  8 dust puffs and 1 chunk rebuilt a frame (#188, `quality` in
  `data/effects/emitters.json`). How many blocks may be carved at once
  (`most_blocks`, `most_blocks_per_chunk` in `data/effects/carve.json`)
  is the server's, the same for every player, so the effects quality
  does not change it. It is not picked by itself on a slow computer yet
  (#190).
- The second row under GRAPHICS is **Detail** (#459), with five
  buttons, Ultra, High, Medium, Low and Off. High is the default. Its dim
  line: "How finely the world is drawn. Ultra is for a fast computer, Low
  for a slow one." Picking one changes how the world is drawn from the
  next frame: the fine detail of blocks (planks today) is dropped and
  made again at the new quality, and Off draws every block as before
  #459. The levels and budgets of each are in [Fine detail](detail.md).
  `-detail off|low|medium|high|ultra` sets it for one run, shows on the pane,
  and is not kept; picking a button ends it. It is not picked by itself
  on a slow computer.
- The third row under GRAPHICS is **UI size**, with four buttons,
  Small, Auto, Large and Extra large, smallest first, on a line under
  its name. Auto is the default. Its dim line: "How large the menus and the HUD are. A small window has no room to make them larger." Picking
  one draws the menus and the HUD at it from the next frame (see "Window
  and scale").
- **Pip** has one row, under the heading PIP: **Pip's jokes**, with three
  buttons, Lots, Some and Off. Lots is the default. Its dim line: "How often Pip tells a joke or a funny thought in quiet moments. Quests, hints and lessons are always told."
  It works at once: Off takes away a joke that shows. It is kept as
  `pip_jokes`: `some` or `off`, and left out for Lots. [Pip's jokes](pip.md)
  has the times. Game has no room for one more row in a window of 1024 by 600.
- **Playtest** has one row, under the heading PLAYTEST: **Playtest marks**, Off and
  On, off by default (#622). Its dim line: "Press F9 to mark a moment, with a picture and a note. A world you open also writes down its fights and quests, from its next start. It all stays on this computer."
  It is kept as `playtest`; the launcher reads it when it starts a world. See "The box for a note".
- Below the rows of Game: "More settings are coming.", when there is room for it
  above the pane's foot.
- **Keys:** Up, Down and Tab move between settings, and to the buttons
  that pick the page: they are above the first setting, so Up from it (or
  Down from the last) goes there. Left and Right then turn the page, as
  Enter and Space do. On a setting, Left and Right step
  to the button before or after the chosen one (Off and On, High, Low and Off, Ultra to Off, Small to Extra large), and Enter or Space changes the
  setting to the next one, round again. A click on a button picks it.
  Esc or Back goes back to the hub, on the Settings row.
- A change takes effect at once and is kept at once in `settings.json`,
  beside `window.json` in the game's folder, for example
  `{"reduced_motion":true,"screen_shake_off":false,"seen_sparring_card":false,"effects":"low","ui_size":"large"}`.
  Screen shake is kept as `screen_shake_off`, so a file from before the
  setting, without it, gives the default, On. Effects is kept as
  `effects`: `high`, `low` or `off`. It is left out until the player
  picks one, and a file without it, or with another word, gives High.
  Detail is kept as `detail`: `ultra`, `high`, `medium`, `low` or `off`. It is
  left out until the player picks one, and a file without it, or with
  another word, gives High.
  UI size is kept as `ui_size`: `small`, `large` or `extra_large`. Auto
  (`auto` to `-ui-size`) is left out, and a file without it, or with
  another word, gives Auto.
  The Sound page is kept as `sound` (see below).
  `seen_sparring_card` is not a setting on the pane: it keeps that the
  Sparring teaching card has been seen. The file is replaced in one step. A missing
  or broken file gives the defaults. A picture (`-screenshot`) or a
  measurement (`-bench`) does not read or write the file.
- `-screenshot … -menu settings` takes a picture of Game, `-menu sound` of Sound, `-menu reading` of Reading and `-menu pip` of Pip. Add `-window 1024x600`
  or `-window 1920x1080 -ui-size extra_large` to check it at another
  window and UI size.
- **Not built:** every other setting below.

**The Sound page.** It is heard at once
(see [Sound](audio.md)). Its words are for a child who has just learned to
read: no "volume", "SFX" or "ambience".

| Row | What it is | At first | Its dim line |
|---|---|---|---|
| **Sound** | Off, On | On | "Off makes the whole game silent. The sliders stay where you put them." |
| **Everything** | A slider | 80% | "Makes the whole game louder or quieter." |
| **Quiet when away** | Off, On | On | "On makes the game silent while you use another window." |
| **Effects** | A slider | 100% | "Fights, footsteps, building and buttons." |
| **Voices** | A slider | 100% | "Pip, the giants and everyone else who talks." |
| **Music** | A slider | 100% | "The tunes that play." |
| **Places** | A slider | 100% | "Birds, wind, water and fires around you." |

- With no audio device when the game started, the Sound row's dim line is
  "No speakers found. Connect some and start the game again."
- The first three are under the heading SOUND, in the first column. The
  others are under HOW LOUD IS EACH PART?, in the second.
- A row with a slider is 64 tall (56 in the compact look): the name, the
  slider, and at the right where it is, such as "80%", or "Silent" at 0.
- A slider goes in steps of 5%. Left and Right move it a step, and held
  they keep it moving. Enter and Space do nothing on it. The pointer drags the
  knob, or presses anywhere on the line.
- While Sound is Off the other rows are greyed, and the keys pass over
  them, as with Screen shake.
- A change is heard at once: each frame the sound's director calls
  `g.settings.Sound.tune(mixer, focused)`, with whether the game's window
  is the one in use. The gain is the square of the slider's share, because
  the ear hears that as even steps. Menus follow the Effects slider.
- It is kept in `settings.json` as `sound`, for example
  `"sound":{"off":true,"play_away":true,"overall":35,"music":0}`: the
  sliders are `overall`, `effects`, `voices`, `music` and `places`, from 0 to 100.
  Only what the player has changed is in the file. A number past an end is at that end.

**The Reading page.** Help for players who are learning to read. It has one row:

| Row | What it is | At first | Its dim line |
|---|---|---|---|
| **Read answers to me** | Off, On | Off | "For players who are learning to read. In a talk, point at an answer to hear it. Sound must be on." |

- The Hero reads, as the player's own character would say it. What is read, and when: [Sound](audio.md#answers-read-aloud).
- It is loud by the Voices slider. While Sound is Off the row is greyed.
- It is kept in `sound` as `"reader":"hero"`, and left out for Off.

**The plan:**

- **Categories:** Gameplay, Controls, Graphics, Audio, Accessibility.
- Sliders and toggles preview at once where they can, above all graphics
  and UI scale.
- **Key bindings** for keyboard and for gamepad.
- **Accessibility:** UI scale, colour-blind modes, subtitle options and
  reduced motion.

## The launcher

The launcher follows every standard above, in a look of its own: a warm
campfire scene behind clean, dark panels (issue #540, from the approved
mock-up `design/ui/review/launcher_home_redesign_v2.jpg` on the branch
`design/ui-pass-1`). It is for players from 6 years old: few words, one
clear thing to press, and what is for grown-ups in a place named so.

### The slate look

The kit draws in a `Theme` (`cmd/internal/ui/slate.go`). `Hearth` holds the
game's tokens above and is what a kit starts with. `Slate` is the
launcher's. Every colour of a launcher screen is one of these, or `danger`
and `good` from the table above.

| Slate | Value | Use |
|---|---|---|
| `Ground` | `#14161C` | Behind everything, the sidebar, and the shade over the art |
| `Panel` | `#161820` at 92% | Every card |
| `Raised` | `#20232C` | A button, a field, a row in a card |
| `Hover` | `#242731` | A part under the pointer |
| `Active` | `#2E2A26` | The part that is chosen |
| `Edge` | `#7A633E` | The 1 px line round every card and part |
| `Gold` | `#D9A962` | The chosen part, small headings in capitals, EMBERKEEP |
| `Text`, `Dim` | `#F5F2EC`, `#A9ABB3` | Words, and quieter words |
| `Well` | `#0F1116` | Under an address, and the empty part of a bar |
| `Play` | `#B87235` to `#965522`, edge `#D9A962`, words `#FFFAF2` | The one main button of a screen |
| `Radius` | 12 px | Every card, button and picture |

- **Type:** the sans-serif everywhere. The serif display face is for the
  word EMBERKEEP only.
- **No** wood, stone, parchment or carved frames.
- **Orange `#FF8A24` and red are for danger only.** A test keeps every slate
  colour away from them. REMOVE and YES, REMOVE IT are the kit's
  destructive button.
- **One copper button on a screen.** The rest are outlined.
- A test holds words to a contrast of 4.5 on every body, over the darkest
  and the brightest art.

### The shell

Code: `cmd/launcher/shell.go`, `art.go`, `avatar.go`.

- **Window:** opens at 1280x720, at least 1024x600, with the kit's UI scale
  and the player's text size (`AutoScale`). It is kept
  (`cmd/internal/winkeep`), and F11 or Alt+Enter makes it full
  screen. Pictures (`-snap`) keep a fixed window.
- **Art:** `cmd/launcher/art/hero.jpg` covers the window beside the
  sidebar, its top always in view. It is clear on Home and the first start,
  and 72% shaded behind the other pages. Its README says which pictures are
  placeholders.
- **Sidebar:** 272 wide, or 224 below 1100 design units, always with its
  words: Home, Worlds, Friends, What's New, Settings. The open one has the
  active fill, a line and a gold icon. A gold dot marks What's New until it
  is opened.
- **Player chip** at its foot: the picture (56), the name, and "v2.6.0 ·
  Ready". The status also reads "Checking…", "Getting v2.6.1 · 62%" with a
  bar, "v2.6.0 · Offline", in gold "v2.7.0 is out", with **Update** over
  the chip when nothing runs, or in red "Update failed", with **Try again**
  there. A press on the chip opens the name card.
- **The picture** is a keeper of the game or the first letter of the name.
  There is no way to give a photo.
- **Keys:** Tab goes to the page's parts first, then the sidebar. Enter
  presses the part with the ring, or does the page's main thing. Esc puts
  away a question, then a drawer or a form, then goes Home, and on Home
  ends the launcher if no game or server runs. The hints are at the bottom
  right, and Home has none.

### Home and first start

Code: `cmd/launcher/home.go`.

- **One card** at the foot of the art, 322 tall (266 in a small window):
  CONTINUE WORLD, the world's name as large as fits, "Last played today,
  5:40 PM", **PLAY** (copper), **Play with Family** (outlined), the news
  button, and the world's map at the right (see "World pictures" in
  [the launcher](launcher.md#world-pictures)).
- **No world yet:** WELCOME, "Make your first world", and **New world** in
  place of PLAY. It names the first world of the list.
- **PLAY** says why it cannot be used: "GETTING THE UPDATE…", "OPENING YOUR
  WORLD…", "PLAYING…". When a newer version is out and nothing runs it reads
  "UPDATE" and gets it, also in place of New world.
- **News button:** "New in 2.6 • 25 quests & 16 weapons →".
- **A strip over the card** says what last happened, if something did. An
  address in it is replaced with "that game". Home never leads with a
  notice for grown-ups.
- **First start:** a column at the left with Pip, "Hi, I'm Pip!", "What
  should we call you?", the name ("Your first name or a nickname is
  great."), the pictures and START, beside the art. The name card from the
  chip is the same with SAVE and CANCEL.

### Friends and hosting

Code: `cmd/launcher/friends.go`, and `find.go` for the games at home.

- **Play with Family:** a card for each game, by name, with one large JOIN.
  Games open at home come first: "Dad's game", and in green "Open now · Pine
  Hollow", with "Has a password" and "Version 2.8.0" where they apply. Then
  the games joined before or saved, with "Last joined yesterday". The first
  JOIN is copper. With no games, the card says "Looking for games at home…"
  and HOST A GAME is the copper one. With seven or eight games in a low
  window, what an open game says is beside its name.
- **The cards do not move under a press.** They stay while the mouse button
  or Enter is used. When they move, the keyboard ring is taken off and JOIN
  rests for 0.7 seconds, so that a press does not join another game.
- **JOIN on a game with a password** opens the form for grown-ups with the
  password field ready.
- **Grown-ups: type an address ›** opens a form in place of the games:
  Address, a name, a password, JOIN, SAVE, BACK, and the saved games with
  their addresses.
- **Host a game** at the right, with the world's map where there is room.
- **Hosting:** "Your game is open!", "Ardyn's game • Pine Hollow", three
  steps (press Friends, press JOIN beside the game's name, or type the
  address), the address at 38 with COPY, PLAY and STOP HOSTING. The usual port
  is left out. STOP HOSTING asks first: STAY is the default. With no address
  another computer can use, three steps to get one are shown and no COPY.
- **A question** (STOP HOSTING, PUT BACK, REMOVE…) takes the keyboard off
  every part when it opens. Enter and Esc both give the safe answer; YES
  needs Tab. `keys_test.go` presses the keys in a real window:
  `EMBERKEEP_WINDOW_TEST=1 go test ./cmd/launcher -run TestTwoEnters`.
- **A name somebody typed** is drawn with `lines` or `clip`, so that 24 wide
  letters stay in the card.
- **Not built:** join codes (#540).

### Worlds

Code: `cmd/launcher/worldscreen.go`.

- Every world has a card in rows of three, all six in view at 1024x600: the
  map, the name, when it was played, and PLAY. The chosen one has a 2 px
  gold line and the copper PLAY.
- **+ New world** and **Grown-ups** are at the top right, always in view.
- PLAY on a card never opens another world: while a world is open, the
  others' PLAY rests.
- When a newer version is out and nothing runs, each card's PLAY reads
  UPDATE, and the line under the title says so.
- **The Grown-ups drawer** (348 wide, at the right) has the chosen world,
  ‹ and ›, RENAME, BACKUPS, and under a rule REMOVE…, which asks: NO, KEEP
  IT or YES, REMOVE IT.
- **The name screen** is a card with the name and MAKE IT or RENAME.

### Settings and backups

Code: `cmd/launcher/settings_screen.go`; the game's settings file is changed
by `cmd/internal/prefs`.

- **For you:** Your keeper, Your name, Volume, Text size, one row each.
  The sidebar always opens this tab.
- **Game:** Display, Detail, Effects, Reduced motion, one row
  each (`gameChoices`): what a player sets before the first start. Five
  rows is the most that fits 1024 by 600; a finer setting goes in the game.
- **Grown-ups:** THE GAME'S FILES (OPEN FOLDER, CHANGE FOLDER…), UPDATES
  AND REPAIR (CHECK FOR UPDATES, which says what it found here, and CHECK
  FILES, which goes Home) and LOGS. CHANGE FOLDER… opens a row with CHOOSE…, MOVE and CANCEL.
- **Backups of a world:** the copies, newest first, each with PUT BACK,
  which asks first (NO is the default); BACK UP NOW, OPEN FOLDER and BACK under them.

### What's New

Code: `cmd/launcher/news.go`, `highlights.go`. The files are in
[The launcher and releases](launcher.md#whats-new).

- **Highlights:** "New in Emberkeep!" and three to five cards, each a
  picture, a title and one line.
- **Grown-ups:** the versions at the left (232 wide), three until "Older
  versions" is pressed, and the chosen one's notes, FOR GROWN-UPS first.

### Not built yet

| Wanted | State |
|---|---|
| Join codes | Dropped for now (#540) |
| The final art: hero, highlights, more keepers | Placeholders, listed in `cmd/launcher/art/README.md` |
| A Discord link | There is no invitation link yet |

### Order to build in, as given

1. The version shown, and a basic check for an update
2. The player's name saved and loaded
3. The recent hosts list
4. A Settings button, even if its panel is small
5. A Discord link and a short changelog

Items 1 and 2 work today and need only the new look.

### Two layouts

Not chosen: see "Open decisions".

- **Version 1, with more on show.** The three buttons of today stay
  prominent: PLAY ALONE, HOST A GAME, JOIN A GAME. The version, recent
  hosts, Settings, Changelog and Discord sit at the side and below. Quit
  is at the bottom.
- **Version 2, cleaner and centred.** One large PLAY, with HOST and JOIN
  smaller under it. Version, recent servers, Settings and Discord are
  quieter, so the screen is less crowded.

### Recent hosts

- A row for each server joined: its address and when it was last joined.
  Choosing a row joins it.
- Emberkeep's servers are private and have no name of their own, so a row
  shows the address. A name the player gives a server is an open decision.
- The rows of the Version 2 picture show players online and ping. A
  launcher cannot know these today: a server answers nobody before the
  join. Not planned.
- The list is kept in `launcher.json`, newest first, with a small limit.
- A password is never kept.

## What is built today

| Screen | Today | Where in the code |
|---|---|---|
| Build bar | Drawn with the kit (#311): 8 slots with key numbers, each empty or holding a built-in block (its side tile), one of the player's own blocks (its painted side) or a small thing (its picture, #459), or a blueprint (a small 3D picture of the build, or the block it has most of until the picture is drawn, and a gold house badge, 18 a side, in its lower right corner), with its name under it, cut to fit with …; the chosen slot marked gold. A slot whose own block or blueprint is not known yet reads "My Block" or "Blueprint" and is empty. A ninth cell at the right end is the Build Library's button: the X key chip, a gold book, "Library" under it, outlined gold while the Library is open; a click opens or closes it. The line reads `[R] brush 2` (1/8 to 8), `[Ctrl+Z] undo`, `[N] paint` for a block's slot; G turn, Arrows move, Ctrl+Z undo, J flip for a blueprint's; R turn, Ctrl+Z undo, J flip, Arrows nudge for a small thing's (G turns it too, #637); `[N] painting: right mouse changes the block` while N is held. Keys that do not fit are left out from the end (`barKeys`); to chip, a BUILD MODE tag, and the B key with the mode it leads to. A new player's bar is the 8 building blocks, the first of the built-in blocks; the server keeps the bar (`proto.SetBar`, `proto.Bar`) | `cmd/emberkeep/buildbar.go` |
| Build Library | X in build mode, or the bar's Library button, opens it; X, Esc, the button or a click outside it and the bar closes it. A kit Panel 880 wide (the window less its margins when that is narrower), 12 above the bar, holding: "BUILD LIBRARY" (Heading, Display, Gold) and `[X] close` on the first line; two rows of six cells: the eleven tabs (#637), each a picture and a short name, the shown one marked, and "Reset bar" (Quiet, disabled while the bar is the default) in the last; the tab; a strip along the bottom; and a line of help. The tabs are Favorites, Furniture, Doors & Windows, Building Blocks, Meadow, Crags, Bog, Amberwood, Keep, My Blocks and Blueprints. The first nine are pictures 88 a side, 6 to a row (fewer in a narrow window), each with its name under it and a star in its corner, under small headings, and the wheel turns them a row at a time. An item may be in more than one tab. A small thing goes to a tab by its heading in `data/fittings/fittings.json`: Doors and Windows to Doors & Windows, Garden to Meadow, every other to Furniture, so a new one needs an entry there and nothing else. Blocks go where `libBlockLists` says. The Keep's tab ends in "Ready to place", the Keep's free pieces ([Keep](keep.md#pieces-a-player-may-place)). Gifts a player has not earned, and anything else that is not free, are not shown. A click on a picture puts it in hand and closes the Library, with "Point at a wall and right click" or the like for a small thing; a drag, or pointing at it and pressing 1 to 8, puts it on that slot. A click on its star adds it to Favorites or takes it off. Favorites holds the starred, then "Placed last" (the last 12 placed); with neither it says "Star things you like and they show up here.", and the Library then opens at Building Blocks. The strip shows the same, 44 a side, in every picture tab. Stars and the last placed are kept in `settings.json` on the player's computer (`library`), never sent; My Blocks and the player's own blueprints have no star, as their numbers mean another thing in another world. My Blocks and Blueprints are as before: a grid of 8 slots a row (the bar's slot size), a line "Drag onto the bar, click then a slot, or point and press 1-8", or "Click a slot 1-8" in Cream while an item is clicked (marked gold); My Blocks ends with "+ Paint new block" (the painter on the first unpainted slot), Blueprints with "+ Open Workshop" (not in the workshop); an empty tab says so. The line under a tab with more rows ends in "Turn the wheel for more". While it is open the body stays, the mouse is free, and the toolbar and prompts are not drawn. A tab for creatures (#247) goes after Blueprints. `-workshop -demo -menu librarytab0` to `librarytab10` take a picture of each tab, `librarytabempty` of Favorites with nothing in it, and `library`, `librarymine` and `librarysmall` of three of them as before; `-menu small`, `smallfloor`, `smalldone` and `paint` take those of the tools | `cmd/emberkeep/library.go`, `libtabs.go`, `smalldraw.go`, `smallthings.go`, `paint.go`, `finedemo.go` |
| Put on bar | After a save from the workshop's toolbar, for 15 s, a PlainPanel where a line said goes (above the prompt over the bar): "Saved NAME." and a Primary "Put on bar" button, clicked with the mouse free; it replaces the line said while it shows. Both count down in every frame, also while flying or in a menu, and why the small thing in hand does not go where it is aimed shows before either (`game.lineShown`). Opening the Build Library takes an older line away. The Guide's blueprint panel has a fourth button in its row, and the My Blocks page one under "Paint it": "Put on bar", or "On your bar" (disabled) when the item is on it. The item goes where it is, else in the first empty slot, else in the chosen slot, and that slot is chosen. The middle mouse button picks the block aimed at: a small thing, a building block or the player's own (of a mixed block, the small cube aimed at), chosen on the bar where it is, else put in the chosen slot; another block says "Only the building blocks and your own blocks can be picked". `-workshop -demo -menu offer` takes its picture | `cmd/emberkeep/pick.go` |
| Build preview | The reticule in every view in build mode, the frame of a break, the ghost of a place, and what would be refused in danger orange. See "Build mode aim and preview" | `cmd/emberkeep/preview.go` |
| Fighting bar | Action bar v2: Swing, the four skill slots of the keeper's loadout (#371) with their keys in the tiles and their names in tooltips, Dodge as a small pill, the aimed skill marked, the wait as a sweep with the seconds, the mode pill (Fighting mode or Aiming, the B key dim away from the player's own land), and a line that tells the player why something was refused. See "Action bar" | `cmd/emberkeep/fightbar.go`, `cmd/internal/ui/action.go` |
| Game menu | Esc: Resume, Settings and Save and Exit, with a question before leaving; Leave sparring in a Sparring run and Leave the dungeon in a dungeon (#337: system options only). See "Game menu" | `cmd/emberkeep/menu.go` |
| Codex | The categories, entries as tiles, found and locked pages, search, links. See "Codex" | `cmd/emberkeep/codexpane.go`, `codexdraw.go` |
| Workshop toolbar | In the workshop, with no menu open: two rows of Quiet buttons centred 16 from the top of the screen, barGap apart. First row: Undo, Redo, Save, Save as new, Load, Mirror X, Mirror Z, Clear room. Second row: Select box (Primary while choosing), Fill, Replace, Copy, Paste, Hide layer, Show layer; Fill, Replace and Copy are disabled with no box chosen, Paste with no copy, Hide layer at one layer, Show layer with all shown. Clicks are routed by the game (the HUD only shows during play) and need the mouse free (hold Left Alt). Under the rows a line on a PlainPanel (Body) says "Hold Left Alt to use the toolbar" while the mouse turns the view; with it free, what to click while choosing a box, or "Showing layers 1 to N". Save over a filled blueprint, Load over a build and Clear room ask first: the button turns Destructive and reads "Replace N?", "Replace build?" or "Clear it all?"; another button forgets the question. The chosen box is outlined in light blue (110,200,255), just outside its blocks. `-workshop -demo -menu toolbar` and `-menu box` take its pictures | `cmd/emberkeep/toolbar.go`, `cmd/emberkeep/boxtools.go` |
| Game Guide | Tab: what there is to do and the way to each place. See "Game Guide". On the workshop's page, "Blueprints" with "<", "Page N of 13" and ">" at the right of its line: a page of 8 of the 100 slots (the build bar's slot, showing the blueprint's 3D picture, its number, and its name or Empty below), a "Name of blueprint N" field (letters, digits, spaces, - and _, at most 24) with "Rename" (Quiet, for a filled slot whose name differs) beside it, "Save to N" (Primary, full width; "Replace Blueprint N?" in Destructive after the first click over a filled slot; "Build something to save it", disabled, with an empty workshop), and a row of "Load" (Quiet; "Replace build?" in Destructive after the first click over a build), "Duplicate" (Quiet; to the first empty slot) and "Delete" (Quiet; "Delete it?" in Destructive after the first click). The Blueprints page has the same panel without Save and Load: the library, from anywhere. Save keeps the Guide open, and the slot's name reads "Saving" until the server answers. Below the panel, "Go home" (Quiet). While the keyboard is in the field, the game's letter keys do nothing. A "Tab Guide" key hint above the bar shows beside the hearth, in the grounds and in the workshop | `cmd/emberkeep/guide.go`, `travel.go`, `blueprints.go` |
| Health over a thing | A bar with a trail of what was just lost, the numbers, the harm of each blow (white, outlined, pops in, rises and fades), and a white flash on the thing when a blow lands. See "Hit feedback" | `cmd/emberkeep/travel.go` |
| Enemy telegraphs | The drawing, the playground preview, and the game's hook from the server's `WindUp` and `Cancelled`. See "Telegraphs" | `cmd/internal/telegraph`, `cmd/emberkeep/creatures.go` |
| Creature cues | Spawn cue, attack poses and travel, the open cue's stars, the fall and the defeat shrink. See "Creature cues" | `cmd/emberkeep/creatures.go`, `cmd/emberkeep/reactions.go`, `cmd/internal/figure/stars.go` |
| HUD | In fighting mode the player's health at the bottom left; in both modes the Keeper Level, the XP line and the weapon there, the quest line and the bounties at the top right, and the bar of buttons at the bottom right. No small map: the Map (M) has the land. During a Sparring run, the wave dots and clean-dodge counter. See "HUD" | `cmd/emberkeep/hud.go`, `rpg.go`, `quest_tracker.go`, `sparring.go` |
| Sparring | The ring, "F Spar", "Ready to spar?", the teaching card, wave banners, "Up you get!", a friend's mark, the end screen and "Leave sparring". See "Sparring" | `cmd/emberkeep/sparscreens.go` |
| Dungeons | The Guide's Dungeons page with a card and Go for each Spring dungeon and the Elemental's Garden (locked until each is cleared), the run's banners, the clear screen with Again and Leave and its pointers to Inventory, Character and the Hearth (#338), "Leave the dungeon?", and the props in the world (#324). See "Dungeons" | `cmd/emberkeep/dungeons.go` |
| Keep wards | A ward's banner with its name and enemy levels, the Hearth-Bubble (#609), "Hang on!" and a friend's mark there, "You woke by the hearth" (#443). See "Parties" | `cmd/emberkeep/wards.go`, `hearthbubble.go` |
| Parties | "Your Party" with Invite friends, Join and Start!, the friends' names and health on the HUD, the hearth embers, "Hang on!", the revive ring, "Second wind!", "Keep going?" and "Try again?" (#326). See "Parties" | `cmd/emberkeep/party.go` |
| The Elemental's Garden | The boss bar, the boss's banners, its gold glow and ×2! blows, its mending, lobbed seeds, the Spring Ember, Upgrade Hearth's question, Season 1 complete and the lit hearth (#325). See "The Elemental's Garden" | `cmd/emberkeep/garden.go` |
| Debug text | Lines of plain white text, top left: help, status, tools. Hidden until F3 | `cmd/emberkeep/main.go` |
| The UI kit | Tokens, three fonts, panel, button, slot, field, tag, key cap, bar, slider, tooltip, menu row, icons for the menu, keyboard focus, UI scale 100% to 300% from the window size. `bin/uisheet` shows every part ([picture](images/ui-kit.png)) | `cmd/internal/ui`, `cmd/uisheet` |
| Settings | The game menu's Settings pane: Reduced motion, Screen shake, Effects, Detail and UI size, and the Sound page, kept in `settings.json`. See "Settings" | `cmd/emberkeep/settings.go`, `settings_sound.go` |
| Inventory, character pane, skills, map | Character (P), Weapons (U), Inventory (I) and Talents & Abilities (K), with a bar of buttons at the bottom right and the levels at the bottom left (#337, from My Gear of #323 and Skills & Perks of #322). The Map (M, #542) is a full screen with zones, quests and filters (#546). | `cmd/emberkeep/rpg.go`, `rpgdraw.go`, `lootpane*.go`, `keeperloot.go`, `worldmap.go`, `map_*.go`, `mygear.go`, `levels.go` |
| Launcher | The new shell on the kit: sidebar, player chip, version status, backdrop, key hints, resizable window. Inside it, eight screens of today: home, join, host, hosting, files, worlds, world name, world backups, with flat buttons, text fields and the pixel font. See "The shell" | `cmd/launcher/shell.go`, `window.go` |

Neither program has an icon set or gamepad support, and the launcher is silent. The game's
HUD and the launcher's shell take their scale from the window.

## Where the pictures and the game design differ

The pictures were drawn from the written standard, without the game
design. They are right about **look and layout**. Their **content** is
only an example. A session must not build these parts from a picture:

| The picture shows | The game design says | Build this |
|---|---|---|
| A class and a title: "Emberwarden", "Stoneguard" | There are no classes. The weapon is the role | No class anywhere. Show the player's name and level, and the weapon held |
| Skills in Combat, Nature, Arcane, Crafting and Survival, bought with skill points | Skills belong to a weapon type. Using the weapon levels it; levels unlock skills. Six skills for a weapon type, four in use | Skills grouped by weapon family and weapon type. No skill points |
| "Respec all" for 10,000 coins | A player picks four of six skills freely, outside combat. Twists at levels 3, 5, 7 and 9 are picked from two | No cost to change skills, or a Twist at a hearth (#477) |
| Ranks on a skill ("Rank 2 / 3") | A weapon type has levels, and a mastery at level 10 makes one skill stronger | Show the weapon's level, and mark the mastered skill |
| Level 24, level 12 | Levels are capped at 10 for now | The real level |
| Gold coins, and a coin total | **There is no coin.** The currency is ember essence | An ember essence total |
| Eight gear slots: head, torso, legs, feet, main hand, off hand, amulet, ring | **Ten slots** (#604): helm, chest, legs, boots, gloves, cape, amulet, ring, main hand, off-hand | The ten slots of [Loot and gear](loot_and_gear.md) |
| A weight limit on the inventory | Nothing about weight | No weight, unless it is decided |
| Inventory tabs: Items, Tools, Materials, Quest | The standard asks for weapons, armour, consumables, materials | The standard's filters. Tools and quest items when they exist |
| ATK and DEF numbers | Gear gives damage, armour and health. Traits are proposed | Stats as the game design has them when characters are built (roadmap 7) |
| A blocky character with a cube head | The character has human proportions in a heroic style, about six heads high | The game's own character |
| Pickaxes, ingots, potions, apples | No tools, food or potions are designed | Only items the game has |
| Servers with names, players online and ping | Private servers for a family or friends, joined by address | Addresses and when they were last joined |
| Port 27015 | Emberkeep's port is 27400 | 27400 |
| Mottoes under the name | None is decided | No motto until one is chosen |
| "Character name" | A player has a name, and no separate character | "Your name" |

## Open decisions

Tyson's to make. A session does not choose for him.

1. Decided in #92: **the launcher's layout** is Version 2, one large PLAY
   with host and join smaller, in a sidebar layout.
2. **The fonts:** one face for text, and one for titles. The approved
   mock-up uses Cinzel for titles and Barlow Semi Condensed for text, both
   under the SIL Open Font License. They were shown and not named in the
   approval, so confirm them before U0 puts them in the game.
3. **The fighting bar's slots.** Decided: fighting and building are two
   separate modes, each with a bar of its own. Decided for the Sparring
   playtest (16 December 2026): Swing, Shield Slam and Dodge; Chop and
   Thrust stay swing variety, not skills. Still open: how many slots the
   bar has when a weapon has four skills in use, and whether consumables
   go on it. The mock-up shows six: the attack, four skills and the roll.
13. Decided: B changes between fighting mode and build mode, and build
    mode is refused away from the player's own land.
14. Decided: fighting mode is not needed outside dungeons for now. If
    open-world monsters or combat are ever added, a fight ends build mode.
15. **Which bar is shown in the open world, away from the player's own
    land and outside a dungeon?** Build mode is refused there and no
    fighting is expected. Proposed: the fighting bar, since that is where
    a player changes weapon and picks the four skills in use.
4. **The skills menu:** a tree, or a list in categories. The picture is a
   list in rows.
5. **Quality colours** for gear: chosen, the five rarity colours of #604.
6. **Weight** in the inventory: yes or no.
7. **A name for a recent host,** given by the player: yes or no.
8. **Discord:** the invitation link.
9. Decided in #92: **the changelog's source** is a file in the
   repository, `cmd/launcher/notes.json`, built into the launcher.
10. **The launcher's window:** the system's own frame as today, or a frame
    the launcher draws itself, as the Version 1 picture shows.
11. **A motto** under the name, if any.
12. **Gamepad:** which pads are supported first, and whether the launcher
    needs one too.

## Work packages

Sized so that separate sessions can take one each. A package is one pull
request, or a small stack. "Needs" is what must be merged first.

| # | Package | Needs | Can start now |
|---|---|---|---|
| U0 | **The UI kit.** A package the game and the launcher share: the tokens above, the fonts, a panel, a button, a text field, a slot, a tooltip, focus for keyboard, UI scale. A sheet of every part in every state, as a picture, for review | Decision 2 | **Built.** Fonts: Cinzel Bold for titles, Barlow Semi Condensed for the rest; confirm them (decision 2) |
| L1 | **The launcher in the new look,** in the chosen layout: status of the version, name, the three ways to play, Quit, a place for Logs | U0, decision 1 | After U0 |
| L2 | **Recent hosts** in the launcher: kept, listed, joined with one press | — for the data; L1 for the look | Yes: the list in `launcher.json` and its tests need no new look |
| L3 | **The launcher's Settings panel:** UI scale first. Resolution and full screen need the game to take them | U0, G6 | After U0 |
| L4 | **Changelog and Discord** in the launcher | L1, decisions 8 and 9 | The changelog is **built** (What's New). Discord waits for decision 8 |
| G1 | **The build bar:** today's block hotbar drawn with the kit, with its slots, key hints, selected state and the "build mode" tag | U0 | **Built** |
| G1b | **The two modes:** a mode in the game's state, B to change it, build mode refused off the player's own land, and one bar shown at a time. The fighting bar may be empty until combat exists | G1 | After G1 |
| G2 | **The HUD text** of today moved into kit panels, with a key to hide it | U0 | After U0 |
| G3 | **The map:** the land's hexagons, the heart, roads, whose land is whose, the player's marker, zoom | U0 | **Built:** the Map (M, #542, #546): hexagons, zones, whose land is whose, marks with filters, zoom and drag |
| G6 | **Settings in the game,** small: UI scale, full screen, sound levels later | U0 | **Built in part:** the Settings pane with the UI size (#168). Full screen is F11 or Alt+Enter, and Display in the launcher's Settings. The Sound page is built |
| G4 | **Inventory** | U0, and items in the game (roadmap 7, foundation E) | **Built in part:** the Inventory menu's Backpack holds weapons, armour, charms and materials, with one-click Wear (#323, #337, #604); a general inventory waits |
| G5 | **Character pane** | G4, and armour as items (foundation F) | **Built in part:** the Character menu has the ten slots around the keeper in what they wear, the stats and the weapon (#323, #337, #604) |
| G7 | **Skills menu** | U0, weapons with skills and levels (roadmap 10), decision 4 | **Built:** Talents & Abilities for all four weapon families (#322, #337) |
| G8 | **The fighting bar:** the weapon's skills, cooldowns and costs | G1b, combat (roadmap 6 and 10), decision 3 | **Built in part:** the basic attack, the four skill slots of the loadout (#371), Dodge and their waits are shown; the new skills are built in parts S1 to S4 of [Weapon skills](skills.md) (S1 to S4 built) |
| A1 | **Gamepad** through every panel | U0, decision 12 | No |
| A2 | **UI sounds** | Sound (foundation I) | **Built in the game.** The launcher is silent |

**Where the kit goes.** `cmd/internal/ui`, beside `cmd/internal/figure`:
it draws with the graphics library, so it is not under `internal/`, where
packages do not use it. Tokens are Go constants in one file.

**Each UI pull request:**

- uses tokens and kit parts only, with no colour or size of its own;
- adds or updates a picture in `docs/images`, taken by the program itself
  (`-screenshot` for the game, `-snap` for the launcher);
- works with the keyboard alone;
- is checked at 1024x600, 1280x720 and 1920x1080 (scale 1.5);
- updates this document: "What is built today", and the package's row.

## The approved mock-up

A design canvas with six boards, drawn from the tokens here and from the
game design: the launcher in both layouts, the HUD in fighting mode, the
HUD in build mode, the character pane with the inventory, and the skills
menu. Tyson approved its style on 15 December 2026.

- It is at <https://claude.ai/artifact/MKC6VuXHs6UGpPXvjsBCWR>. It is
  private to Tyson's account: a session of his can read it; nobody else
  can open the link.
- Its content follows the game design: seven gear slots, ember essence,
  skills by weapon, recent hosts by address.
- **Stand-ins in it, not decisions:** the world behind the panels, the
  figure of the character, the line icons, the names and numbers of
  skills and stats, and the colours of gear quality.
- Where the mock-up and the older pictures below differ, the mock-up wins
  for look, and the game design wins for content.

## Reference pictures

Made outside the project to show a look. They are **not** screenshots and
not a specification of content. Nothing in them is used as an asset.

**Skills menu.** For the panel style, the states of a skill, the detail
panel at the right, and the key hints.

![A mock-up of a skills menu: a title, rows of skill icons joined by lines, some with a tick and some with a padlock and a level, a tall panel at the right that describes one skill and its next rank, and key hints in the corners](images/ui-ref-skills.jpg)

**Character pane and inventory.** For the two panels side by side over a
dimmed world, the slots round the figure, the grid, the counts on stacks
and the tabs.

![A mock-up of a character pane and an inventory: at the left a figure with gear slots on both sides and a block of stats below; at the right a grid of items with counts, tabs above it and a bar and a total below](images/ui-ref-character-inventory.jpg)

**Launcher, Version 1.** More on show.

![A mock-up of a launcher: the name of the game, a name field, three buttons to play alone, host or join, a panel of recent hosts with addresses and when each was joined, buttons for settings, changelog and Discord, and a quit button](images/ui-ref-launcher-v1-dense.jpg)

**Launcher, Version 2.** Cleaner and centred.

![A mock-up of a launcher: a flame and castle mark over the name of the game, a name field, one large play button with smaller host and join buttons under it, the version and a list of recent servers at the right, and small buttons for settings and Discord](images/ui-ref-launcher-v2-centred.jpg)

A picture of the action bar was described with these and has not been
added to the repository.
