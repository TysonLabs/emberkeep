package main

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/smallmap"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Map (M): the land from above, north up, with its hexagons and zones, the
// keeper, friends, quests, secrets and danger. It is one of the keeper menus
// (rpg.go), and only the land has one. The picture is made from the real
// blocks, so what is built is on it (cmd/internal/smallmap, whole.go). What it
// looks at is mapView (map_view.go); the quests' marks are in map_quests.go,
// and the hexagons and zones in map_zones.go. See "Map" in docs/ui.md.

// mapWork is the most time a frame gives to making the picture. It is made
// only while the Map is open.
const mapWork = 4 * time.Millisecond

// wholeView is what the scene keeps of the Map: the picture, its texture,
// and the world it is of.
type wholeView struct {
	m       smallmap.Whole
	tex     rl.Texture2D
	entered int
	land    worldgen.Land
	atOnce  bool // the whole picture in one frame, for a -screenshot
}

func (v *wholeView) unload() {
	if v.tex.ID != 0 {
		rl.UnloadTexture(v.tex)
		v.tex = rl.Texture2D{}
	}
}

// update makes more of the picture, for as long as a frame has for it.
func (v *wholeView) update(g *game) {
	if v.entered != g.entered || v.land != g.land {
		v.m.Reset() // another world, or a new keeper's land in it
		v.entered, v.land = g.entered, g.land
	}
	if !v.m.Begun() {
		v.m.Begin(g.player.Pos[0], g.player.Pos[2])
	}
	began, made := time.Now(), false
	for (v.atOnce || time.Since(began) < mapWork) && v.m.Step(g.valley, g.land.Mist) {
		made = true
	}
	if !made && v.tex.ID != 0 {
		return
	}
	if v.tex.ID == 0 {
		img := rl.GenImageColor(smallmap.WholeSide, smallmap.WholeSide, color.RGBA{})
		v.tex = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.SetTextureFilter(v.tex, rl.FilterBilinear)
	}
	rl.UpdateTexture(v.tex, v.m.Pixels)
}

// mapGroup is what a filter of the Map shows and hides.
type mapGroup int

const (
	mapAlways mapGroup = iota
	mapQuests
	mapFamily
	mapSecrets
	mapDanger
	mapGroups
)

var mapGroupWords = [mapGroups]string{mapQuests: "Quests", mapFamily: "Family", mapSecrets: "Secrets", mapDanger: "Danger"}

// mapKind is what a mark on the Map stands for, the ones drawn first first.
type mapKind int

const (
	mapArch mapKind = iota
	mapWard
	mapFound
	mapDoorMark
	mapKeep
	mapHome
	mapWaystone
	mapGiver
	mapGoing
	mapNew
	mapDone
	mapFriend
	mapQuest
	mapWaypoint
	mapYou
	mapKinds

	// mapSpot is an open spot that was clicked. It has no row in the list.
	mapSpot = mapKinds
)

// mapKindOf says what each kind is called in the list beside the Map, which
// filter it is of, and whether it is pinned to the rim when it is beyond it.
var mapKindOf = [mapSpot + 1]struct {
	words string
	group mapGroup
	pin   bool
}{
	mapArch:     {"A dungeon door", mapAlways, false},
	mapWard:     {"Monsters live here", mapDanger, false},
	mapFound:    {"A secret you found", mapSecrets, false},
	mapDoorMark: {"Your key opens this", mapSecrets, false},
	mapKeep:     {"The Keep's hearth", mapAlways, false},
	mapHome:     {"Your hearth", mapAlways, true},
	mapWaystone: {"A lit Waystone", mapAlways, false},
	mapGiver:    {"Someone needs you", mapQuests, false},
	mapGoing:    {"Not done yet", mapQuests, false},
	mapNew:      {"A new quest", mapQuests, false},
	mapDone:     {"Ready to finish", mapQuests, false},
	mapFriend:   {"A friend", mapFamily, true},
	mapQuest:    {"Go here next", mapQuests, true},
	mapWaypoint: {"Your waypoint", mapAlways, true},
	mapYou:      {"You", mapAlways, true},
	mapSpot:     {"This spot", mapAlways, false},
}

const (
	// mapReach is how far the largest mark reaches from its place, with its
	// dark edge: the back corners of the keeper's arrow, 11.6.
	mapReach = 12
	mapBadge = 9  // a quest mark's radius
	mapLift  = 26 // how far a quest mark stands over its place, clear of the arrow
	mapStem  = 11 // how far the middle of the waypoint's pin is over its point, under a quest mark
	mapNear  = 20 // quest marks nearer than this are one stack
	mapHit   = 13 // how near the pointer is to a mark it is on

	mapListed = 7 // the quests of a stack that are listed
)

// mapMark is a mark on the Map, at a place in blocks.
type mapMark struct {
	kind mapKind
	x, z float64
	y    float64 // 0 where it is not known
	id   string  // tells it from the others of its kind
	name string  // its own, "" for the words of its kind
	line string  // a short line under it
	warp bool    // its card has a button to warp to it: a friend of the party (#609)
}

func (m mapMark) title() string {
	if m.name == "" {
		return mapKindOf[m.kind].words
	}
	return m.name
}

// words is what a kind is called in the list beside the Map of a land.
func (kind mapKind) words(l worldgen.Land) string {
	if kind == mapKeep && !l.HasKeep() {
		return "The Home Keep's hearth"
	}
	return mapKindOf[kind].words
}

func (m mapMark) key() string { return fmt.Sprint(int(m.kind), " ", m.id) }

// mapMarks gives the marks on the Map, the ones to draw over others last.
func (g *game) mapMarks() []mapMark {
	var out []mapMark
	add := func(m mapMark) { out = append(out, m) }
	if !g.land.HasKeep() {
		x, z := g.land.Grid().Centre(hexgrid.Hex{})
		add(mapMark{kind: mapKeep, x: x, z: z, name: "The Central Hearth", line: "The Home Keep: " + homeKeepStage(g.land.KeepStage)})
	} else if x, y, z, ok := g.land.KeepHearth(); ok {
		add(mapMark{kind: mapKeep, x: float64(x) + 0.5, y: float64(y), z: float64(z) + 0.5, name: "The Central Hearth", line: "The warm middle of the Keep."})
	}
	for _, a := range g.land.KeepArches() {
		name := a.Name
		if d := dungeonTier().Any(a.Dungeon); d != nil {
			name = d.Name
		}
		add(mapMark{kind: mapArch, x: float64(a.X0+a.X1) / 2, y: float64(a.Y0), z: float64(a.Z0+a.Z1) / 2, id: a.Name, name: name, line: "A door to a dungeon."})
	}
	if g.land.HasKeep() { // else it is the Home Keep, with no wards and no secret rooms (#549)
		for _, m := range g.wardMarks() {
			add(m)
		}
		for _, r := range g.keepSecrets().Rooms {
			if g.secrets.finds.HasFound(r.ID) {
				add(mapMark{kind: mapFound, x: float64(r.X0+r.X1) / 2, y: float64(r.Y0), z: float64(r.Z0+r.Z1) / 2, id: r.ID, name: capital(r.Name), line: "You found this secret room."})
			}
		}
	}
	for _, d := range g.mapDoors() {
		add(mapMark{kind: mapDoorMark, x: d.x, y: d.y, z: d.z, id: d.name, name: capital(d.name), line: "You know the key of this door."})
	}
	hx, hz := g.land.Grid().Centre(g.land.Layout.Place(me))
	add(mapMark{kind: mapHome, x: hx, z: hz, line: "Home. This land is yours."})
	out = append(out, g.waystoneMarks()...)
	quests := g.questMarks()
	t := &g.quests.trail
	for i, st := range t.stars {
		// One with a ! or a ? needs no star too.
		if !slices.ContainsFunc(quests, func(m mapMark) bool { return math.Hypot(m.x-st.at[0], m.z-st.at[2]) < 1 }) {
			add(mapMark{kind: mapGiver, x: st.at[0], y: st.at[1], z: st.at[2], id: fmt.Sprint(i), line: "You are on a quest for them."})
		}
	}
	for n, o := range g.others {
		m := mapMark{kind: mapFriend, x: o.shown[0], y: o.shown[1], z: o.shown[2], id: fmt.Sprint(n), name: o.name, line: "A friend in your world."}
		if m.warp = g.warpFriendly(n); m.warp {
			m.line = "A friend in your party. You can warp to them at once."
		}
		add(m)
	}
	out = append(out, quests...)
	if goal, ok := g.questGoal(); ok {
		line := "The next step of your quest."
		if o, ok := g.objective(); ok {
			line = o.quest.Name + ": " + o.step.Objective
		}
		add(mapMark{kind: mapQuest, x: goal[0], y: goal[1], z: goal[2], line: line})
	}
	out = append(out, g.waypointMarks()...)
	add(mapMark{kind: mapYou, x: g.player.Pos[0], z: g.player.Pos[2], line: "You are here."})
	slices.SortStableFunc(out, func(a, b mapMark) int {
		return cmp.Or(cmp.Compare(a.kind, b.kind), cmp.Compare(a.id, b.id))
	})
	return out
}

// wardMarks gives the Keep's wards, where monsters live: the one place of the
// land the game knows danger at. Each is where its creatures come out nearest
// to its middle, so the mark is in it whatever its shape.
func (g *game) wardMarks() (out []mapMark) {
	w, err := keep.ShippedWards()
	if err != nil {
		panic(err) // checked by the file's tests
	}
	ox, _, oz := g.land.KeepOrigin()
	for _, wd := range w.Wards {
		var mx, mz float64
		for _, p := range wd.Points {
			mx, mz = mx+p[0]/float64(len(wd.Points)), mz+p[1]/float64(len(wd.Points))
		}
		best, at := math.Inf(1), [2]float64{mx, mz}
		for _, p := range wd.Spawns {
			if d := math.Hypot(p[0]-mx, p[1]-mz); d < best {
				best, at = d, p
			}
		}
		out = append(out, mapMark{kind: mapWard, x: float64(ox) + at[0], z: float64(oz) + at[1], id: wd.Name, name: wd.Name, line: fmt.Sprintf("Monsters, Lv %d–%d.", wd.Levels[0], wd.Levels[1])})
	}
	return out
}

// mapSeen is a mark as it is drawn: where, and the marks it stands for, the
// one it looks like first.
type mapSeen struct {
	x, y  float32
	foot  float32 // how far under it its place is, for a quest's pin
	out   bool    // pinned to the rim
	marks []mapMark
}

// count gives the room of a stack's number, beside its mark and whole in the
// picture. ok is false for a mark alone.
func (m mapSeen) count(pic ui.Rect) (r ui.Rect, ok bool) {
	const wide, rim = 17, ui.BorderWidth
	r = ui.Rect{X: m.x + 12 - wide/2.0, Y: m.y - 9 - wide/2.0, W: wide, H: wide}
	if r.X+wide > pic.X+pic.W-rim {
		r.X = m.x - 12 - wide/2.0 // on its other side: it does not hide the mark
	}
	r.Y = max(r.Y, pic.Y+rim)
	return r, len(m.marks) > 1
}

// marksRoom gives what the marks cover, which no word may.
func marksRoom(seen []mapSeen, pic ui.Rect) (out []ui.Rect) {
	for _, one := range seen {
		out = append(out, ui.Rect{X: one.x - mapReach, Y: one.y - mapReach, W: 2 * mapReach, H: 2 * mapReach})
		if r, ok := one.count(pic); ok {
			out = append(out, r)
		}
	}
	return out
}

// words gives the title and the lines of a mark's tooltip and card.
func (m mapSeen) words() (title, body string) {
	if len(m.marks) == 1 {
		return m.marks[0].title(), m.marks[0].line
	}
	var lines []string
	for i, one := range m.marks {
		if i == mapListed && len(m.marks) > mapListed+1 {
			lines = append(lines, fmt.Sprintf("And %d more.", len(m.marks)-i))
			break
		}
		lines = append(lines, one.line)
	}
	return fmt.Sprintf("%d quests here", len(m.marks)), strings.Join(lines, "\n")
}

func (m mapSeen) has(key string) bool {
	return slices.ContainsFunc(m.marks, func(one mapMark) bool { return one.key() == key })
}

func isBadge(k mapKind) bool { return k == mapNew || k == mapDone || k == mapGoing }

// seeMarks places the marks in the picture, but for those of a filter that is
// off and those beyond the rim that are not pinned to it. The quests' marks
// that would lie on each other are one stack.
func seeMarks(marks []mapMark, v *mapView, pic ui.Rect, off [mapGroups]bool) (out []mapSeen) {
	// A quest's pin stands higher where it would be on the keeper's arrow.
	youX, youY := float32(math.Inf(1)), float32(math.Inf(1))
	if i := slices.IndexFunc(marks, func(m mapMark) bool { return m.kind == mapYou }); i >= 0 {
		youX, youY, _ = mapPlace(pic, v, marks[i].x, marks[i].z, 0)
	}
	for _, m := range marks {
		kind := mapKindOf[m.kind]
		if off[kind.group] {
			continue
		}
		lift := float32(0)
		if isBadge(m.kind) {
			lift = mapLift
		} else if m.kind == mapWaypoint {
			lift = mapStem // its point is at the place
		}
		x, y, beyond := mapPlace(pic, v, m.x, m.z, lift)
		if beyond && m.kind == mapSpot {
			// A click inside the picture can be closer to the edge than mapReach.
			dx, dy := v.at(m.x, m.z)
			beyond = math.Abs(dx) > v.w/2 || math.Abs(dy) > v.h/2
		}
		if beyond && !kind.pin {
			continue
		}
		if isBadge(m.kind) && math.Hypot(float64(x-youX), float64(y-youY)) < mapBadge+mapReach {
			higher := y - youY + mapBadge + mapReach
			if up := y - higher; up > pic.Y+mapReach {
				y, lift = up, lift+higher
			}
		}
		if isBadge(m.kind) {
			i := slices.IndexFunc(out, func(o mapSeen) bool {
				return isBadge(o.marks[0].kind) && math.Hypot(float64(o.x-x), float64(o.y-y)) < mapNear
			})
			if i >= 0 {
				o := &out[i]
				if m.kind > o.marks[0].kind {
					o.x, o.y, o.foot = x, y, lift
				}
				o.marks = append(o.marks, m)
				// It looks like the one that matters most: a quest to finish,
				// then a new one.
				slices.SortStableFunc(o.marks, func(a, b mapMark) int { return cmp.Compare(b.kind, a.kind) })
				continue
			}
		}
		out = append(out, mapSeen{x: x, y: y, foot: lift, out: beyond, marks: []mapMark{m}})
	}
	return out
}

// mapPlace gives where a mark is drawn in the picture, and whether it is
// beyond the edge and pinned to the rim. A mark keeps inside the picture; lift
// is how far over its place it stands.
func mapPlace(pic ui.Rect, v *mapView, x, z float64, lift float32) (px, py float32, out bool) {
	dx, dy := v.at(x, z)
	dy -= float64(lift)
	hw, hh := float64(pic.W)/2-mapReach, float64(pic.H)/2-mapReach
	if far := max(math.Abs(dx)/hw, math.Abs(dy)/hh); far > 1 {
		dx, dy, out = dx/far, dy/far, true
	}
	return pic.X + pic.W/2 + float32(dx), pic.Y + pic.H/2 + float32(dy), out
}

// markAt gives the mark nearest to a point of the screen, or -1 when none is
// under it. Of two as near it is the one on top.
func markAt(seen []mapSeen, x, y float32) int {
	at, best := -1, float64(mapHit)
	for i, one := range seen {
		if d := math.Hypot(float64(one.x-x), float64(one.y-y)); d <= best {
			at, best = i, d
		}
	}
	return at
}

// mapPane is the Map's state while it is open.
type mapPane struct {
	view   mapView
	off    [mapGroups]bool // the filters turned off
	chosen string          // the key of the mark whose card shows
	spot   [2]float64      // the open spot chosen, when it is one
	age    float64         // how long it has been open, for its fade
	going  float64         // how much of the fade out is left, in seconds
	shot   mapShot
	wide   bool // it opens on the whole land: from a waystone
}

// mapShot is what a -menu picture of the Map shows.
type mapShot struct {
	on     bool
	x, z   float64
	blocks float64 // that the picture's short side shows
	tip    string  // the key of the mark whose tooltip shows
}

// mapPlan is where the Map's parts are, in design units.
type mapPlan struct {
	frame, pic, side ui.Rect
	shut             ui.Rect
	near, far, me    ui.Rect // the buttons
	pills            ui.Rect // the room of the filters
}

const (
	mapMargin = 16
	mapHead   = 60
	mapFoot   = 34
	mapSideW  = 216
	mapRow    = 24 // a row of the list
)

// planWorldMap places the Map on a screen of w by h design units.
func planWorldMap(w, h float32) (p mapPlan) {
	p.frame = ui.Rect{X: mapMargin, Y: mapMargin, W: w - 2*mapMargin, H: h - 2*mapMargin}
	f := p.frame
	p.shut = ui.Rect{X: f.X + f.W - 12 - ui.MinTarget, Y: f.Y + (mapHead-ui.MinTarget)/2, W: ui.MinTarget, H: ui.MinTarget}
	p.pills = ui.Rect{X: f.X + 130, Y: p.shut.Y, W: p.shut.X - 16 - f.X - 130, H: ui.MinTarget}
	p.pic = ui.Rect{X: f.X + 12, Y: f.Y + mapHead, W: f.W - 24 - mapSideW - rpgGap, H: f.H - mapHead - mapFoot}
	p.side = ui.Rect{X: p.pic.X + p.pic.W + rpgGap, Y: p.pic.Y, W: mapSideW, H: p.pic.H}
	p.me = ui.Rect{X: p.side.X, Y: p.side.Y + p.side.H - ui.ButtonHeight, W: p.side.W, H: ui.ButtonHeight}
	p.far = ui.Rect{X: p.side.X, Y: p.me.Y - ui.Grid*2 - ui.MinTarget, W: (p.side.W - 8) / 2, H: ui.MinTarget}
	p.near = p.far
	p.near.X += p.far.W + 8
	return p
}

// mapPill is the room of a filter's pill for its words' width.
func mapPill(x, y, words float32) ui.Rect { return ui.Rect{X: x, Y: y, W: words + 48, H: ui.MinTarget} }

// mapShown is how much of the Map shows, from 0 to 1, as it fades in and out.
func (g *game) mapShown() float32 {
	m := &g.rpg.world
	if g.rpg.open != rpgMap {
		if g.inMenu() || g.menu.closing || g.busy() || g.at.realm != proto.Land {
			m.going = 0
		}
		return float32(max(0, m.going/menuFade))
	}
	if g.settings.ReducedMotion || m.shot.on {
		return 1
	}
	return float32(min(1, m.age/menuFade))
}

// mapGoes starts the Map's fade out as it closes.
func (g *game) mapGoes() {
	if !g.settings.ReducedMotion && g.at.realm == proto.Land && !g.busy() {
		g.rpg.world.going = menuFade * float64(g.mapShown())
	}
}

// drawWorldMap draws the Map open, or as it fades out.
func (s *scene) drawWorldMap(g *game) {
	dt := min(0.1, float64(rl.GetFrameTime()))
	g.rpg.world.age += dt
	s.mapLayer.faded(g.mapShown(), func() { s.drawMap(g, dt, true) })
}

// drawMapGoing draws the Map for the moment it takes to fade out. It takes no
// click and no key.
func (s *scene) drawMapGoing(g *game) {
	m := &g.rpg.world
	if g.rpg.open != rpgNone || m.going <= 0 {
		return
	}
	shown := g.mapShown()
	if shown == 0 {
		return
	}
	s.mapLayer.faded(shown, func() { s.drawMap(g, 0, false) })
	m.going -= float64(rl.GetFrameTime())
}

func (s *scene) drawMap(g *game, dt float64, live bool) {
	k, m, still := s.hud, &g.rpg.world, g.settings.ReducedMotion
	v, plan := &m.view, planWorldMap(k.W(), k.H())
	pic, sc := plan.pic, k.Scale()
	s.whole.update(g)
	v.size(float64(pic.W), float64(pic.H), g.player.Pos[0], g.player.Pos[2])
	if m.wide {
		m.wide = false
		v.per = v.near(0)
		v.to = v.per
		v.clamp()
	}
	if m.shot.on {
		v.x, v.z = m.shot.x, m.shot.z
		v.per = v.near(min(v.w, v.h) / m.shot.blocks)
		v.to = v.per
		v.clamp()
	}

	k.Fill(ui.Scrim)
	k.SolidFrame(plan.frame)
	k.Label(plan.frame.X+rpgPad, plan.frame.Y+(mapHead-float32(ui.Title))/2+2, "MAP", ui.Title, ui.Display, ui.Gold)
	// The kit uses buttons on release. A drag may end over any of them.
	controls := live && v.controls() && rl.IsWindowFocused()
	if s.closeButton(plan.shut) && controls {
		g.closeRPG()
	}
	foot := "M / ESC Close  ·  Drag to move  ·  Roll the wheel to look closer  ·  Right-click to set or clear a waypoint"
	k.Label(plan.frame.X+(plan.frame.W-k.Measure(foot, ui.Small, ui.Plain))/2, pic.Y+pic.H+(mapFoot-float32(ui.Small))/2, foot, ui.Small, ui.Plain, ui.TextDim)

	marks := g.mapMarks()
	var there [mapKinds]bool
	var some [mapGroups]bool
	for _, one := range marks {
		if one.kind == mapSpot {
			continue
		}
		there[one.kind], some[mapKindOf[one.kind].group] = true, true
	}
	s.drawMapFilters(m, plan.pills, some, controls)
	s.drawMapList(g.land, plan, there, m.off)
	if k.Button(plan.far, "–", ui.Quiet, v.to > v.near(0)) && controls {
		v.zoom(1/mapPress, 0, 0, still)
	}
	if k.Button(plan.near, "+", ui.Quiet, v.to < v.near(math.Inf(1))) && controls {
		v.zoom(mapPress, 0, 0, still)
	}
	if k.Button(plan.me, "Center on Me", ui.Primary, true) && controls {
		v.look(g.player.Pos[0], g.player.Pos[2], still)
	}

	// The pointer, the wheel and the keys, and the time.
	mx, my, down := k.Pointer()
	seen := seeMarks(marks, v, pic, m.off)
	card := m.card(k, seen, pic)
	on := live && pic.Has(mx, my) && !card.r.Has(mx, my)
	offX, offY := float64(mx-pic.X-pic.W/2), float64(my-pic.Y-pic.H/2)
	if live && !m.shot.on {
		if !rl.IsWindowFocused() {
			v.drop()
		} else if v.pointer(offX, offY, down, on, dt, still) {
			x, z := v.block(offX, offY)
			g.mapClick(seen, mx, my, x, z)
			marks = g.mapMarks()
		} else if on && !v.down && rl.IsMouseButtonPressed(rl.MouseButtonRight) {
			x, z := v.block(offX, offY)
			g.mapRightClick(seen, mx, my, x, z)
			marks = g.mapMarks()
		}
		if w := float64(rl.GetMouseWheelMove()); w != 0 && on {
			v.zoom(math.Pow(mapNotch, max(-3, min(3, w))), offX, offY, still)
		}
		s.mapKeys(v, dt, still)
		v.pass(dt, still)
		seen = seeMarks(marks, v, pic, m.off)
		card = m.card(k, seen, pic)
	}

	// The land.
	in := pixels(k, pic)
	rl.BeginScissorMode(int32(in.X), int32(in.Y), int32(in.Width), int32(in.Height))
	at := func(x, z float64) rl.Vector2 {
		px, py := v.at(x, z)
		return rl.NewVector2((pic.X+pic.W/2+float32(px))*sc, (pic.Y+pic.H/2+float32(py))*sc)
	}
	from, to := at(0, 0), at(mapWorldSide, mapWorldSide)
	rl.DrawTexturePro(s.whole.tex, rl.NewRectangle(0, 0, smallmap.WholeSide, smallmap.WholeSide), rl.NewRectangle(from.X, from.Y, to.X-from.X, to.Y-from.Y), rl.Vector2{}, 0, rl.White)
	s.drawMapLand(g, v.level(), at)
	s.drawMapLabels(g, seen, card.r, pic)
	for _, one := range seen {
		s.drawSeen(one, g.turned, v, pic, one.has(m.chosen))
	}
	rl.EndScissorMode()
	rl.DrawRectangleLinesEx(in, ui.BorderWidth*sc, ui.Border)
	if card.r.W > 0 {
		k.Card(card.r)
		k.Label(card.r.X+14, card.r.Y+12, card.title, ui.Body, ui.Strong, ui.Gold)
		k.Lines(card.r.X+14, card.r.Y+36, card.r.W-28, card.body, ui.Small, ui.Plain, ui.Text)
		if words := waypointWords(card.of.kind); words != "" && k.Button(card.button, words, ui.Quiet, true) && controls {
			g.useWaypoint(card.of)
		}
		words := "Fast Travel"
		if card.of.warp {
			words = "Warp"
		}
		if card.travel.W > 0 && k.Button(card.travel, words, ui.Primary, true) && controls {
			g.warpMark(card.of)
		}
	}
	for _, one := range seen {
		title, body := one.words()
		anchor := ui.Rect{X: one.x - mapHit, Y: one.y - mapHit, W: 2 * mapHit, H: 2 * mapHit}
		if m.shot.tip != "" && one.has(m.shot.tip) {
			k.ShowTooltip(anchor, title, body)
		}
	}
	if i := markAt(seen, mx, my); i >= 0 && on && !v.moved {
		title, body := seen[i].words()
		k.Tooltip(ui.Rect{X: seen[i].x - mapHit, Y: seen[i].y - mapHit, W: 2 * mapHit, H: 2 * mapHit}, title, body)
	}
}

// mapKeys moves the Map by WASD and the arrows, and zooms it by + and −.
func (s *scene) mapKeys(v *mapView, dt float64, still bool) {
	held := func(keys ...int32) float64 {
		if slices.ContainsFunc(keys, rl.IsKeyDown) {
			return 1
		}
		return 0
	}
	v.keys(held(rl.KeyD, rl.KeyRight)-held(rl.KeyA, rl.KeyLeft), held(rl.KeyS, rl.KeyDown)-held(rl.KeyW, rl.KeyUp), dt)
	if rl.IsKeyPressed(rl.KeyEqual) || rl.IsKeyPressed(rl.KeyKpAdd) {
		v.zoom(mapNotch, 0, 0, still)
	}
	if rl.IsKeyPressed(rl.KeyMinus) || rl.IsKeyPressed(rl.KeyKpSubtract) {
		v.zoom(1/mapNotch, 0, 0, still)
	}
}

// mapCard is the card of the mark chosen.
type mapCard struct {
	r           ui.Rect // empty for none
	of          mapMark // the mark it is of: the first of a stack
	button      ui.Rect // its waypoint's, empty for none
	travel      ui.Rect // Fast Travel's or Warp's, empty but for a waystone or a friend of the party
	title, body string
}

// card gives it, at the foot of the picture. One whose mark is gone, or is
// filtered away, has none.
func (m *mapPane) card(k *ui.Kit, seen []mapSeen, pic ui.Rect) mapCard {
	i := slices.IndexFunc(seen, func(o mapSeen) bool { return m.chosen != "" && o.has(m.chosen) })
	if i < 0 {
		return mapCard{}
	}
	title, body := seen[i].words()
	lines := ui.Wrap(body, mapCardW-28, func(t string) float32 { return k.Measure(t, ui.Small, ui.Plain) })
	r, button, travel := cardRoom(seen[i], len(lines), pic)
	return mapCard{r, seen[i].marks[0], button, travel, fitIn(k, title, ui.Body, ui.Strong, mapCardW-28), body}
}

const mapCardW = 300

// cardRoom places the card of a mark with so many lines, and in it the button
// of the waypoint (waypoint.go) and over that a waystone's Fast Travel
// or a friend's Warp.
func cardRoom(of mapSeen, lines int, pic ui.Rect) (r, button, travel ui.Rect) {
	h := 36 + float32(lines)*float32(ui.Small)*1.35 + 12
	if waypointWords(of.marks[0].kind) != "" {
		h += ui.MinTarget + ui.Grid
		button = ui.Rect{W: mapCardW - 28, H: ui.MinTarget}
	}
	if of.marks[0].kind == mapWaystone || of.marks[0].warp {
		h += ui.MinTarget + ui.Grid
		travel = button
	}
	r = ui.Rect{X: pic.X + 10, Y: pic.Y + pic.H - h - 10, W: mapCardW, H: h}
	if of.x < r.X+r.W+mapHit && of.y > r.Y-mapHit {
		r.X = pic.X + pic.W - mapCardW - 10 // it does not cover its own mark
	}
	button.X, button.Y = r.X+14, r.Y+r.H-button.H-12
	if travel.W > 0 {
		travel.X, travel.Y = button.X, button.Y-ui.Grid-travel.H
	}
	return r, button, travel
}

// drawMapFilters draws the pills that show and hide the marks' groups. A
// group with no mark has none: it would hide nothing.
func (s *scene) drawMapFilters(m *mapPane, room ui.Rect, some [mapGroups]bool, controls bool) {
	k, x := s.hud, room.X
	for group := mapQuests; group < mapGroups; group++ {
		if !some[group] {
			continue
		}
		r := mapPill(x, room.Y, k.Measure(mapGroupWords[group], ui.Body, ui.Strong))
		x += r.W + 8
		used, over, ringed := k.Part(r, true)
		if used && controls {
			m.off[group] = !m.off[group]
		}
		body, edge, ink := ui.PanelActive, ui.Gold, ui.Text
		if m.off[group] {
			body, edge, ink = ui.PanelRaised, ui.Border, ui.TextDim
		}
		if over {
			body = ui.SlotHover
		}
		k.Box(r, body, edge, ui.BorderWidth)
		box := ui.Rect{X: r.X + 12, Y: r.Y + (r.H-16)/2, W: 16, H: 16}
		if m.off[group] {
			k.SmallBox(box, ui.Well, ui.Border, ui.BorderWidth) // an empty box: hidden
		} else {
			drawTick(k, box.X, box.Y, box.W, 1)
		}
		k.Label(r.X+36, r.Y+(r.H-float32(ui.Body))/2, mapGroupWords[group], ui.Body, ui.Strong, ink)
		if ringed {
			k.Ring(r)
		}
	}
}

// drawMapList draws what the marks shown are, the keeper first.
func (s *scene) drawMapList(l worldgen.Land, plan mapPlan, there [mapKinds]bool, off [mapGroups]bool) {
	k, y := s.hud, plan.side.Y
	for kind := mapKinds - 1; kind >= 0; kind-- {
		if !there[kind] || off[mapKindOf[kind].group] {
			continue
		}
		s.drawMapMark(kind, plan.side.X+13, y+mapRow/2, -math.Pi/2)
		k.Label(plan.side.X+34, y+(mapRow-float32(ui.Body))/2, kind.words(l), ui.Body, ui.Plain, ui.Text)
		y += mapRow
	}
}

// drawMapLabels draws the land's words and friends' names where they fit.
func (s *scene) drawMapLabels(g *game, seen []mapSeen, card, pic ui.Rect) {
	k, v := s.hud, &g.rpg.world.view
	taken := append(marksRoom(seen, pic), card)
	var want []mapLabel
	for _, l := range g.landLabels(v.level()) {
		l.more = l.under(g.land.Grid().Side, k.Measure(l.more, ui.Small, ui.Strong), v)
		out := mapLabel{text: l.text, more: l.more, ink: l.ink, zone: l.zone, yields: l.yields}
		out.w = max(k.Measure(l.text, ui.Body, ui.Strong), k.Measure(l.more, ui.Small, ui.Strong))
		for _, p := range l.places(g.land.Grid().Side, out.w, v) {
			out.at = append(out.at, [2]float32{pic.X + pic.W/2 + p[0], pic.Y + pic.H/2 + p[1]})
		}
		want = append(want, out)
	}
	for _, one := range seen {
		if m := one.marks[0]; m.kind == mapFriend && !one.out {
			w, off := k.Measure(m.name, ui.Body, ui.Strong), mapReach+mapLabelH/2+1
			want = append(want, mapLabel{w: w, text: m.name, ink: ui.Cream, at: [][2]float32{
				{one.x, one.y + off}, {one.x, one.y - off}, {one.x + mapReach + w/2 + 5, one.y}, {one.x - mapReach - w/2 - 5, one.y},
			}})
		}
	}
	for _, l := range fitLand(want, taken, pic) {
		x, r := l.at[0][0], l.rect(l.at[0])
		k.OutlinedThin(x-k.Measure(l.text, ui.Body, ui.Strong)/2, r.Y+2, l.text, ui.Body, ui.Strong, l.ink)
		if l.more != "" {
			k.OutlinedThin(x-k.Measure(l.more, ui.Small, ui.Strong)/2, r.Y+2+mapLabelH, l.more, ui.Small, ui.Strong, ui.Text)
		}
	}
}

// drawSeen draws a mark at its place: pinned to the rim it points the way,
// and a stack has its count.
func (s *scene) drawSeen(one mapSeen, turned float64, v *mapView, pic ui.Rect, chosen bool) {
	k, m := s.hud, one.marks[0]
	if chosen {
		k.Dot(one.x, one.y, 2*mapHit+4, fadedBy(ui.Gold, 0.25), ui.Gold, ui.SelectWidth)
	}
	if one.out {
		smallPinMark(k.Scale(), one.x, one.y, m.x-v.x, m.z-v.z, mapInk(m.kind))
		return
	}
	if isBadge(m.kind) { // a pin: its foot is at the place
		sc := k.Scale()
		foot := rl.NewVector2(one.x*sc, (one.y+one.foot)*sc)
		rl.DrawLineEx(rl.NewVector2(one.x*sc, one.y*sc), foot, 4*sc, ui.Ground)
		rl.DrawLineEx(rl.NewVector2(one.x*sc, one.y*sc), foot, 2*sc, mapInk(m.kind))
	}
	s.drawMapMark(m.kind, one.x, one.y, turned)
	if r, ok := one.count(pic); ok {
		words, x, y := fmt.Sprint(len(one.marks)), r.X+r.W/2, r.Y+r.H/2
		w := k.Measure(words, ui.Small, ui.Strong)
		k.Dot(x, y, r.W, ui.Ground, ui.Cream, ui.BorderWidth)
		k.Label(x-w/2, y-float32(ui.Small)/2, words, ui.Small, ui.Strong, ui.Cream)
	}
}

// mapInk is the colour of a mark's kind.
func mapInk(kind mapKind) color.RGBA {
	switch kind {
	case mapHome, mapKeep:
		return ui.Copper
	case mapFriend:
		return ui.Cream
	case mapGiver, mapQuest:
		return ui.WarmGold
	case mapWaypoint:
		return ui.Sky
	case mapWard:
		return ui.Ember
	case mapGoing:
		return ui.TextDim
	}
	return ui.Gold
}

// drawMapMark draws a mark at (x, y). turned is the way the keeper faces.
func (s *scene) drawMapMark(kind mapKind, x, y float32, turned float64) {
	k, sc, ink := s.hud, s.hud.Scale(), mapInk(kind)
	disc := func(r float32, c color.RGBA) { rl.DrawCircleV(rl.NewVector2(x*sc, y*sc), r*sc, c) }
	sign := func(words string, c color.RGBA) {
		k.Label(x-k.Measure(words, ui.Body, ui.Strong)/2, y-float32(ui.Body)/2, words, ui.Body, ui.Strong, c)
	}
	switch kind {
	case mapYou:
		sin, cos := math.Sincos(turned)
		smallPointer(sc, x, y, float32(cos), float32(sin), smallArrow, ink)
	case mapHome:
		smallDiamond(sc, x, y, ink)
	case mapKeep:
		smallDiamond(sc, x, y, ink)
		disc(2.5, ui.Cream)
	case mapWaystone: // a pillar with its ember over it
		block := func(top, wide, high float32, c color.RGBA) {
			rl.DrawRectangleV(rl.NewVector2((x-wide/2)*sc, (y+top)*sc), rl.NewVector2(wide*sc, high*sc), c)
		}
		smallDiamond(sc, x, y-4, ui.Ground)
		block(0, 11, 11, ui.Ground)
		block(0, 5, 7, ui.Cream)
		block(6.5, 8, 3, ui.Cream)
		drawStar(sc, x, y-5, 7.5, ui.Ground)
		drawStar(sc, x, y-5, 5.5, ink)
	case mapFriend:
		disc(smallDot+smallEdge, ui.Ground)
		disc(smallDot, ink)
	case mapGiver:
		drawStar(sc, x, y, 6.5, ui.Ground)
		drawStar(sc, x, y, 4.5, ink)
	case mapQuest:
		drawStar(sc, x, y, 10, ui.Ground)
		drawStar(sc, x, y, 7.5, ink)
	case mapWaypoint: // a pin whose point is at the place
		at := func(u, w float32) rl.Vector2 { return rl.NewVector2((x+u)*sc, (y+w)*sc) }
		fillTri(at(-9, 1), at(9, 1), at(0, mapStem+3), ui.Ground)
		disc(9.5, ui.Ground)
		fillTri(at(-7, 2), at(7, 2), at(0, mapStem), ink)
		disc(7.5, ink)
		disc(3, ui.Ground)
	case mapSpot:
		disc(5, ui.Ground)
		disc(3, ink)
	case mapDoorMark:
		drawKeyhole(sc, x, y)
	case mapFound:
		drawSparkle(sc, x-9, y-9, 18, ui.Ground)
		drawSparkle(sc, x-7, y-7, 14, ink)
	case mapNew: // a gold ! on slate
		disc(mapBadge+smallEdge, ui.Ground)
		disc(mapBadge, ink)
		disc(mapBadge-1.5, ui.Ground)
		sign("!", ink)
	case mapDone: // a ? on whole gold
		disc(mapBadge+smallEdge, ui.Ground)
		disc(mapBadge, ink)
		sign("?", ui.TextOnLight)
	case mapGoing: // a ? in a square, not yet round and gold
		k.SmallBox(ui.Rect{X: x - mapBadge, Y: y - mapBadge, W: 2 * mapBadge, H: 2 * mapBadge}, ui.Ground, ink, 1.5)
		sign("?", ink)
	case mapWard:
		at := func(u, w float32) rl.Vector2 { return rl.NewVector2((x+u)*sc, (y+w)*sc) }
		fillTri(at(0, -11), at(-11, 8.5), at(11, 8.5), ui.Ground)
		fillTri(at(0, -8), at(-8, 6.5), at(8, 6.5), ink)
		rl.DrawRectangleV(at(-1, -3.5), rl.NewVector2(2*sc, 5*sc), ui.Ground)
		rl.DrawRectangleV(at(-1, 3), rl.NewVector2(2*sc, 2*sc), ui.Ground)
	case mapArch:
		for _, l := range [...]struct {
			more float32
			c    color.RGBA
		}{{1.5, ui.Ground}, {0, ink}, {-2, ui.Ground}} {
			w := 6 + l.more
			rl.DrawCircleSector(rl.NewVector2(x*sc, y*sc), w*sc, 180, 360, 16, l.c)
			rl.DrawRectangleV(rl.NewVector2((x-w)*sc, y*sc), rl.NewVector2(2*w*sc, (6+max(0, l.more))*sc), l.c)
		}
	}
}
