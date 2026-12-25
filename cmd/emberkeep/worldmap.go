package main

import (
	"image/color"
	"math"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/smallmap"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Map (M): the whole land from above, north up, with the keeper, their
// hearth, their friends, the quest and the doors they know the keys of. It
// is one of the keeper menus (rpg.go), and only the land has one. The
// picture is made from the real blocks, so what is built is on it
// (cmd/internal/smallmap, whole.go). See "The Map" in docs/ui.md.

// mapZooms are how many times nearer than the whole world the Map shows.
var mapZooms = [...]float64{1, 2, 4}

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

// mapKind is what a mark on the Map stands for.
type mapKind int

const (
	mapDoorMark mapKind = iota
	mapGiver
	mapHome
	mapFriend
	mapQuest
	mapYou
	mapKinds
)

// mapWords are the marks' words in the list beside the Map.
var mapWords = [mapKinds]string{
	mapDoorMark: "A door your key opens",
	mapGiver:    "Someone needs you",
	mapHome:     "Your hearth",
	mapFriend:   "A friend",
	mapQuest:    "Your quest",
	mapYou:      "You",
}

// mapReach is how far the largest mark reaches from its place, with its dark
// edge: the back corners of the keeper's arrow, 11.6.
const mapReach = 12

// mapMark is a mark on the Map, at a place in blocks.
type mapMark struct {
	kind mapKind
	x, z float64
	name string // its own, "" for the words of its kind
}

// mapMarks gives the marks on the Map, the ones to draw over others last.
func (g *game) mapMarks() []mapMark {
	var out []mapMark
	for _, d := range g.mapDoors() {
		out = append(out, mapMark{mapDoorMark, d.x, d.z, d.name})
	}
	t := &g.quests.trail
	for _, st := range t.stars {
		out = append(out, mapMark{mapGiver, st.at[0], st.at[2], ""})
	}
	hx, hz := g.land.Grid().Centre(hexgrid.Place(me))
	out = append(out, mapMark{mapHome, hx, hz, ""})
	for _, o := range g.others {
		out = append(out, mapMark{mapFriend, o.shown[0], o.shown[2], o.name})
	}
	if t.on {
		out = append(out, mapMark{mapQuest, t.goal[0], t.goal[2], ""})
	}
	return append(out, mapMark{mapYou, g.player.Pos[0], g.player.Pos[2], ""})
}

// planWorldMap places the Map, a square as large as the room lets it be,
// and the list beside it.
func planWorldMap(room ui.Rect) (pic, list ui.Rect) {
	const least = 220 // the list's width
	side := min(room.H, room.W-rpgGap-least)
	pic = ui.Rect{X: room.X, Y: room.Y + (room.H-side)/2, W: side, H: side}
	x := pic.X + side + rpgGap
	return pic, ui.Rect{X: x, Y: room.Y, W: room.X + room.W - x, H: room.H}
}

// mapPlace gives where a mark is drawn in the picture pic, which shows half
// blocks each way from (cx, cz), and whether it is beyond the edge and
// pinned to the rim. A mark keeps inside the picture.
func mapPlace(pic ui.Rect, cx, cz, half, x, z float64) (px, py float32, out bool) {
	per := float64(pic.W) / 2 / half
	dx, dz, out := smallmap.Place(x-cx, z-cz, half-mapReach/per)
	return pic.X + pic.W/2 + float32(dx*per), pic.Y + pic.H/2 + float32(dz*per), out
}

func (s *scene) drawWorldMap(g *game) {
	k := s.hud
	room, closed := s.rpgFrame("MAP", "", "M / ESC Close  ·  Roll the mouse wheel to look closer", nil)
	if closed {
		g.closeRPG()
		return
	}
	s.whole.update(g)
	pic, list := planWorldMap(room)
	zoom := &g.rpg.mapZoom
	*zoom = max(0, min(len(mapZooms)-1, *zoom-wheelTurns(k, pic)))

	you := g.player.Pos
	cx, cz, half := smallmap.Window(you[0], you[2], mapZooms[*zoom])
	sc := k.Scale()
	k.Box(pic, smallmap.MistInk, ui.Border, ui.BorderWidth)
	src := rl.NewRectangle(float32((cx-half)/smallmap.WholePer), float32((cz-half)/smallmap.WholePer), float32(2*half/smallmap.WholePer), float32(2*half/smallmap.WholePer))
	rl.DrawTexturePro(s.whole.tex, src, pixels(k, pic.Inset(1)), rl.Vector2{}, 0, rl.White)

	marks := g.mapMarks()
	var there [mapKinds]bool
	for _, m := range marks {
		there[m.kind] = true
		x, y, out := mapPlace(pic, cx, cz, half, m.x, m.z)
		if out {
			smallPinMark(sc, x, y, m.x-cx, m.z-cz, mapInk(m.kind))
		} else {
			drawMapMark(sc, m.kind, x, y, g.turned)
		}
		name := m.name
		if name == "" {
			name = mapWords[m.kind]
		} else if m.kind == mapDoorMark {
			name = strings.ToUpper(name[:1]) + name[1:]
		}
		k.Tooltip(ui.Rect{X: x - 9, Y: y - 9, W: 18, H: 18}, name, "")
	}

	// What the marks are, the keeper first, and the zoom under them.
	y := list.Y
	for kind := mapKinds - 1; kind >= 0; kind-- {
		if !there[kind] {
			continue
		}
		drawMapMark(sc, kind, list.X+14, y+14, -math.Pi/2)
		k.Label(list.X+36, y+(28-float32(ui.Body))/2, mapWords[kind], ui.Body, ui.Strong, ui.Text)
		y += 32
	}
	b := ui.Rect{X: list.X, Y: list.Y + list.H - ui.ButtonHeight, W: (list.W - ui.Grid) / 2, H: ui.ButtonHeight}
	if k.Button(b, "Closer", ui.Quiet, *zoom < len(mapZooms)-1) {
		*zoom++
	}
	b.X += b.W + ui.Grid
	if k.Button(b, "Farther", ui.Quiet, *zoom > 0) {
		*zoom--
	}
}

// mapInk is the colour of a mark's kind.
func mapInk(kind mapKind) color.RGBA {
	switch kind {
	case mapHome:
		return ui.Copper
	case mapFriend:
		return ui.Cream
	case mapGiver, mapQuest:
		return ui.WarmGold
	}
	return ui.Gold
}

// drawMapMark draws a mark at (x, y), as the small map draws it. turned is
// the way the keeper faces.
func drawMapMark(sc float32, kind mapKind, x, y float32, turned float64) {
	ink := mapInk(kind)
	switch kind {
	case mapYou:
		sin, cos := math.Sincos(turned)
		smallPointer(sc, x, y, float32(cos), float32(sin), smallArrow, ink)
	case mapHome:
		smallDiamond(sc, x, y, ink)
	case mapFriend:
		rl.DrawCircleV(rl.NewVector2(x*sc, y*sc), (smallDot+smallEdge)*sc, ui.Ground)
		rl.DrawCircleV(rl.NewVector2(x*sc, y*sc), smallDot*sc, ink)
	case mapGiver:
		drawStar(sc, x, y, 6.5, ui.Ground)
		drawStar(sc, x, y, 4.5, ink)
	case mapQuest:
		drawStar(sc, x, y, 10, ui.Ground)
		drawStar(sc, x, y, 7.5, ink)
	case mapDoorMark:
		drawKeyhole(sc, x, y)
	}
}
